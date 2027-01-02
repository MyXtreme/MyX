package competition

import (
	"errors"
	"net/http"
	"time"

	"github.com/MyXtreme/MyX/services/core/internal/identity"
	"github.com/MyXtreme/MyX/services/core/internal/platform/httpx"
	"github.com/MyXtreme/MyX/services/core/internal/platform/ratelimit"
)

// Handler serves the way into a race room.
type Handler struct {
	service      *Service
	optionalUser func(identity.UserHandler) http.HandlerFunc
	trustProxy   bool

	// Per address, as guests have no account. The burst lets a whole class
	// behind one address join at once.
	tickets *ratelimit.Bucket
}

// NewHandler builds the handler. optionalUser is identity's guard for routes
// that guests may use too.
func NewHandler(service *Service, limits *ratelimit.Limits, optionalUser func(identity.UserHandler) http.HandlerFunc, trustProxy bool) *Handler {
	return &Handler{
		service:      service,
		optionalUser: optionalUser,
		trustProxy:   trustProxy,
		tickets:      limits.Bucket("race-tickets", 40, 2*time.Second),
	}
}

// Routes registers the module's routes.
func (h *Handler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/typing/race-tickets", h.limited(h.optionalUser(h.ticket)))
}

func (h *Handler) limited(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if wait, ok := h.tickets.Allow(r.Context(), httpx.ClientIP(r, h.trustProxy)); !ok {
			httpx.WriteRateLimited(w, wait)
			return
		}
		next(w, r)
	}
}

func (h *Handler) ticket(w http.ResponseWriter, r *http.Request, user identity.User) {
	var body struct {
		Room  string
		Quick bool
	}
	if !httpx.ReadJSON(w, r, &body) {
		return
	}
	var ticket Ticket
	var err error
	if body.Quick {
		ticket, err = h.service.IssueQuickTicket(r.Context(), user)
	} else {
		ticket, err = h.service.IssueTicket(r.Context(), user, body.Room)
	}
	switch {
	case errors.Is(err, ErrInvalidRoom):
		httpx.WriteError(w, http.StatusUnprocessableEntity, "invalid-room", err.Error())
	case err != nil:
		httpx.WriteInternalError(w, r, err)
	default:
		httpx.WriteJSON(w, http.StatusCreated, ticket)
	}
}
