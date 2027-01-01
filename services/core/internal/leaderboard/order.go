package leaderboard

import (
	"context"
	"errors"
	"math"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/redis/go-redis/v9"
)

const (
	// completeMark is a member of every set that holds the whole board. Its
	// score of 0 keeps it last. A run can arrive when there is no set, after
	// Redis was wiped, and then starts one with a single user in it: without
	// the mark that would pass for the board.
	completeMark = "complete"

	// orderTTL is when a set is built anew, which also drops deleted users.
	orderTTL = 24 * time.Hour

	// batch is how many users one command adds.
	batch = 1000
)

// errIncomplete means the set has to be built first.
var errIncomplete = errors.New("the board is not in Redis")

// order is the boards' order: a sorted set of user ids for each.
type order struct {
	redis  *redis.Client
	prefix string
}

// scored is a user's best on a board.
type scored struct {
	userID pgtype.UUID
	wpm    float64
	at     time.Time
}

// score packs the speed and the time into the one number a sorted set
// compares: hundredths of a WPM above 32 bits of seconds, counted down, so of
// two equal speeds the older one wins. Both fit a float64's 53 exact bits.
func (s scored) score() float64 {
	const seconds = 1 << 32
	return math.Round(s.wpm*100)*seconds + float64(seconds-1-s.at.Unix())
}

func (s scored) member() redis.Z { return redis.Z{Score: s.score(), Member: s.userID.String()} }

func (o order) key(board, period string) string { return o.prefix + board + ":" + period }

// raise adds a user, or moves them up. Redis keeps the higher score (GT), so
// neither a late nor a repeated write can lower one.
func (o order) raise(ctx context.Context, board, period string, entry scored) error {
	key := o.key(board, period)
	_, err := o.redis.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		pipe.ZAddGT(ctx, key, entry.member())
		pipe.ExpireNX(ctx, key, orderTTL)
		return nil
	})
	return err
}

// complete adds the whole board and marks it as such.
func (o order) complete(ctx context.Context, board, period string, entries []scored) error {
	key := o.key(board, period)
	_, err := o.redis.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		for some := range slices.Chunk(entries, batch) {
			members := make([]redis.Z, len(some))
			for i, entry := range some {
				members[i] = entry.member()
			}
			pipe.ZAddGT(ctx, key, members...)
		}
		pipe.ZAdd(ctx, key, redis.Z{Score: 0, Member: completeMark})
		pipe.Expire(ctx, key, orderTTL)
		return nil
	})
	return err
}

// ranking is the head of a board, and one user's place on it.
type ranking struct {
	users   []pgtype.UUID // the best, in order
	rank    int           // from 1; 0 when the user isn't on the board
	players int
}

// read returns errIncomplete when the board has to be built first.
func (o order) read(ctx context.Context, board, period string, userID pgtype.UUID) (ranking, error) {
	key := o.key(board, period)
	var mark *redis.FloatCmd
	var top *redis.StringSliceCmd
	var rank, size *redis.IntCmd
	// One transaction, so the four answers are about the same board.
	_, err := o.redis.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		mark = pipe.ZScore(ctx, key, completeMark)
		top = pipe.ZRevRange(ctx, key, 0, topSize-1)
		rank = pipe.ZRevRank(ctx, key, userID.String())
		size = pipe.ZCard(ctx, key)
		return nil
	})
	// Nil only says that the mark or the user isn't there.
	if err != nil && !errors.Is(err, redis.Nil) {
		return ranking{}, err
	}
	if errors.Is(mark.Err(), redis.Nil) {
		return ranking{}, errIncomplete
	}
	if err := errors.Join(mark.Err(), top.Err(), size.Err()); err != nil {
		return ranking{}, err
	}
	out := ranking{players: int(size.Val()) - 1}
	for _, member := range top.Val() {
		if member == completeMark {
			continue
		}
		var id pgtype.UUID
		if err := id.Scan(member); err != nil {
			return ranking{}, err
		}
		out.users = append(out.users, id)
	}
	switch err := rank.Err(); {
	case err == nil:
		out.rank = int(rank.Val()) + 1
	case !errors.Is(err, redis.Nil):
		return ranking{}, err
	}
	return out, nil
}
