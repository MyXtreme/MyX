// Package competition is the API's side of live races: the tickets that let
// people into a race room, and the races that are over. The rooms themselves
// are in the package room.
package competition

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/MyXtreme/MyX/services/core/internal/competition/competitiondb"
	"github.com/MyXtreme/MyX/services/core/internal/competition/room"
	"github.com/MyXtreme/MyX/services/core/internal/identity"
	"github.com/MyXtreme/MyX/services/core/internal/typing"
)

const (
	// ticketTTL is how long a ticket waits for its connection, which a client
	// opens right away.
	ticketTTL = time.Minute

	codeLength = 6
	// codeLetters has no vowels, so a code never spells a word, and nothing that
	// looks like something else, such as 0 and O.
	codeLetters = "BCDFGHJKMNPQRSTVWXYZ23456789"
	digits      = "0123456789"
)

var (
	ErrInvalidRoom   = errors.New("no room can have this code")
	ErrInvalidTicket = errors.New("this ticket is unknown, used or too old")
)

// Ticket lets whoever holds it into a room, once. That is all it is good for.
type Ticket struct {
	Room   string `json:"room"`   // its code, which friends need to join; empty for a quick match
	Ticket string `json:"ticket"` // a secret
	URL    string `json:"url"`    // where to connect with it
}

// Entry is what a ticket says.
type Entry struct {
	Quick  bool        `json:"quick"` // into a quick match, with whoever is there
	Room   string      `json:"room"`  // or into the private room with this code
	Player room.Player `json:"player"`
}

// Service issues tickets and keeps the races that are over. HTTP lives in
// Handler.
type Service struct {
	pool        *pgxpool.Pool
	db          *competitiondb.Queries
	redis       *redis.Client
	prefix      string
	realtimeURL string
}

// NewService builds the service. Its keys in Redis start with prefix; the
// rooms are reached at realtimeURL.
func NewService(pool *pgxpool.Pool, client *redis.Client, prefix, realtimeURL string) *Service {
	return &Service{
		pool: pool, db: competitiondb.New(pool),
		redis: client, prefix: prefix + "race-ticket:", realtimeURL: realtimeURL,
	}
}

// IssueTicket lets the user into the room with that code, or into a new one
// when the code is "". A guest is the zero User and gets a made-up name.
//
// Nothing is checked about the room itself: it opens when somebody enters it,
// so the link to one that is long gone still works.
func (s *Service) IssueTicket(ctx context.Context, user identity.User, code string) (Ticket, error) {
	if code = strings.ToUpper(code); code == "" {
		code = pick(codeLength, codeLetters)
	} else if len(code) != codeLength || strings.Trim(code, codeLetters) != "" {
		return Ticket{}, ErrInvalidRoom
	}
	return s.issue(ctx, Entry{Room: code, Player: playerOf(user, code)})
}

// IssueQuickTicket lets the user into a quick match.
func (s *Service) IssueQuickTicket(ctx context.Context, user identity.User) (Ticket, error) {
	return s.issue(ctx, Entry{Quick: true, Player: playerOf(user, "")})
}

func (s *Service) issue(ctx context.Context, entry Entry) (Ticket, error) {
	packed, err := json.Marshal(entry)
	if err != nil {
		return Ticket{}, err
	}
	// Not signed but looked up: a ticket counts once, and only a shared memory
	// of the used ones can tell. So that memory may as well hold the ticket.
	ticket := rand.Text()
	if err := s.redis.Set(ctx, s.prefix+ticket, packed, ticketTTL).Err(); err != nil {
		return Ticket{}, err
	}
	return Ticket{Room: entry.Room, Ticket: ticket, URL: s.realtimeURL}, nil
}

// RedeemTicket uses up a ticket and returns what it was good for.
func (s *Service) RedeemTicket(ctx context.Context, ticket string) (entry Entry, err error) {
	packed, err := s.redis.GetDel(ctx, s.prefix+ticket).Bytes()
	if errors.Is(err, redis.Nil) {
		return Entry{}, ErrInvalidTicket
	}
	if err != nil {
		return Entry{}, err
	}
	err = json.Unmarshal(packed, &entry)
	return entry, err
}

// playerOf is who the user is in the room. Their id is the same with every
// ticket to it, so a second tab takes over from the first. The others see that
// id, so it must not lead to the account: it is of no use outside the room.
func playerOf(user identity.User, code string) room.Player {
	if !user.ID.Valid {
		return room.Player{ID: pick(10, codeLetters), Name: "guest-" + pick(4, digits)}
	}
	sum := sha256.Sum256([]byte(code + user.ID.String()))
	return room.Player{ID: hex.EncodeToString(sum[:5]), Name: user.Username, UserID: user.ID}
}

// pick returns n random letters. Some come up a little more often than others
// when their number doesn't divide 256, which does no harm here.
func pick(n int, letters string) string {
	picked := make([]byte, n)
	_, _ = rand.Read(picked) // never fails
	for i, b := range picked {
		picked[i] = letters[int(b)%len(letters)]
	}
	return string(picked)
}

// SaveRace stores a race for its signed-in players. Guests and recordings only
// count, and a race without users leaves nothing behind.
func (s *Service) SaveRace(ctx context.Context, race room.Result) error {
	users := map[string]pgtype.UUID{}
	for _, lane := range race.Lanes {
		if lane.Player.UserID.Valid {
			users[lane.Player.ID] = lane.Player.UserID
		}
	}
	if len(users) == 0 {
		return nil
	}
	var passageID pgtype.Text // null for random words
	if passage := race.Script.Passage; passage != nil {
		passageID = pgtype.Text{String: passage.ID, Valid: true}
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		db := s.db.WithTx(tx)
		mode := race.Script.Mode
		id, err := db.InsertRace(ctx, competitiondb.InsertRaceParams{
			StartedAt:   pgtype.Timestamptz{Time: race.StartedAt, Valid: true},
			CompleteOn:  string(mode.CompleteOn),
			Amount:      int32(mode.Amount),
			Punctuation: mode.Difficulty.Punctuation,
			Numbers:     mode.Difficulty.Numbers,
			Uppercase:   mode.Difficulty.Uppercase,
			PassageID:   passageID,
			Players:     int32(len(race.Lanes)),
		})
		if err != nil {
			return err
		}
		for _, place := range race.Places {
			userID, ok := users[place.ID]
			if !ok {
				continue
			}
			// In a savepoint: one who has deleted their account meanwhile must not
			// cost the others the race.
			if err := pgx.BeginFunc(ctx, tx, func(tx pgx.Tx) error {
				return s.db.WithTx(tx).InsertParticipant(ctx, competitiondb.InsertParticipantParams{
					RaceID:   id,
					UserID:   userID,
					TicketID: race.Tickets[place.ID],
					Place:    pgtype.Int4{Int32: int32(place.Place), Valid: place.Place > 0},
					Wpm:      place.WPM,
					Accuracy: place.Accuracy,
				})
			}); err != nil && !identity.IsGone(err) {
				return err
			}
		}
		return nil
	})
}

// Placings tells how the races ended that these tickets were for. It leaves out
// the players who didn't finish.
func (s *Service) Placings(ctx context.Context, tickets []pgtype.UUID) (map[pgtype.UUID]typing.Placing, error) {
	rows, err := s.db.ListPlacings(ctx, tickets)
	if err != nil {
		return nil, err
	}
	placings := make(map[pgtype.UUID]typing.Placing, len(rows))
	for _, row := range rows {
		placings[row.TicketID] = typing.Placing{Place: int(row.Place), Players: int(row.Players)}
	}
	return placings, nil
}
