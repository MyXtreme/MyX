package profile

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/MyXtreme/MyX/services/core/internal/identity"
	"github.com/MyXtreme/MyX/services/core/internal/platform/httpx"
)

// Handler serves /v1/me/preferences.
type Handler struct {
	service     *Service
	requireUser func(identity.UserHandler) http.HandlerFunc
}

// NewHandler builds the handler. requireUser is identity's guard: it answers
// 401 itself and passes the signed-in user on.
func NewHandler(service *Service, requireUser func(identity.UserHandler) http.HandlerFunc) *Handler {
	return &Handler{service: service, requireUser: requireUser}
}

// Routes registers the module's routes.
func (h *Handler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/me/preferences", h.requireUser(h.getPreferences))
	mux.HandleFunc("PUT /v1/me/preferences", h.requireUser(h.putPreference))
}

type entryResponse struct {
	Value     json.RawMessage `json:"value"`
	UpdatedAt time.Time       `json:"updatedAt"`
}

type preferencesResponse struct {
	Entries map[string]entryResponse `json:"entries"`
}

func (h *Handler) getPreferences(w http.ResponseWriter, r *http.Request, user identity.User) {
	saved, err := h.service.Preferences(r.Context(), user.ID)
	if err != nil {
		httpx.WriteInternalError(w, r, err)
		return
	}
	// Made, not declared: a nil map would be sent as null.
	entries := make(map[string]entryResponse, len(saved))
	for key, p := range saved {
		entries[key] = entryResponse{Value: p.Value, UpdatedAt: p.UpdatedAt.UTC()}
	}
	httpx.WriteJSON(w, http.StatusOK, preferencesResponse{Entries: entries})
}

func (h *Handler) putPreference(w http.ResponseWriter, r *http.Request, user identity.User) {
	var body struct {
		Key       string
		Value     json.RawMessage
		UpdatedAt time.Time
	}
	if !httpx.ReadJSON(w, r, &body) {
		return
	}
	err := h.service.PutPreference(r.Context(), user.ID, body.Key, Preference{Value: body.Value, UpdatedAt: body.UpdatedAt})
	switch {
	case errors.Is(err, ErrInvalidPreference):
		httpx.WriteError(w, http.StatusUnprocessableEntity, "invalid-preference", err.Error())
	case err != nil:
		httpx.WriteInternalError(w, r, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
