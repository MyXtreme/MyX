package typing

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/MyXtreme/MyX/services/core/internal/identity"
	"github.com/MyXtreme/MyX/services/core/internal/platform/httpx"
	"github.com/MyXtreme/MyX/services/core/internal/platform/ratelimit"
	"github.com/MyXtreme/MyX/services/core/internal/typing/metrics"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
	"github.com/MyXtreme/MyX/services/core/internal/typing/recording"
)

// maxUploadBytes fits any honest run: a minute of fast typing is about
// 150 KB of JSON, and a very slow word test grows by 12 KB a minute.
const maxUploadBytes = 1 << 20

// Handler serves /v1/typing/*.
type Handler struct {
	service     *Service
	requireUser func(identity.UserHandler) http.HandlerFunc
	uploads     *ratelimit.Bucket // per user; the burst lets a full outbox through
}

// NewHandler builds the handler. requireUser is identity's guard: it answers
// 401 itself and passes the signed-in user on.
func NewHandler(service *Service, requireUser func(identity.UserHandler) http.HandlerFunc) *Handler {
	return &Handler{service: service, requireUser: requireUser, uploads: ratelimit.NewBucket(30, 2*time.Second)}
}

// Routes registers the module's routes.
func (h *Handler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/typing/sessions", h.requireUser(h.submit))
	mux.HandleFunc("GET /v1/typing/sessions", h.requireUser(h.history))
	mux.HandleFunc("GET /v1/typing/sessions/{id}", h.requireUser(h.session))
}

func (h *Handler) submit(w http.ResponseWriter, r *http.Request, user identity.User) {
	if wait, ok := h.uploads.Allow(user.ID.String()); !ok {
		httpx.WriteRateLimited(w, wait)
		return
	}
	var body struct{ Session json.RawMessage }
	if !httpx.ReadUpload(w, r, &body, maxUploadBytes) {
		return
	}
	session, err := decodeSession(body.Session)
	if err != nil {
		h.reject(w, r, user, "", err)
		return
	}
	run, err := h.service.Submit(r.Context(), user.ID, session)
	if err != nil {
		id := ""
		if session.Header.ID != nil {
			id = *session.Header.ID
		}
		h.reject(w, r, user, id, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, run)
}

var (
	errUnsupportedVersion = errors.New("this server can't replay the session's recordVersion")
	errMalformed          = errors.New("the session does not have the shape of a TypingSession")
)

// decodeSession reads the version before the rest: a record from another
// version may have fields this one doesn't know, and its client should be
// told to update, not that the run is broken.
func decodeSession(raw json.RawMessage) (session model.TypingSession, err error) {
	var version struct {
		Header struct{ RecordVersion int }
	}
	if err := json.Unmarshal(raw, &version); err != nil {
		return session, fmt.Errorf("%w: %w", errMalformed, err)
	}
	if version.Header.RecordVersion != model.RecordVersion {
		return session, errUnsupportedVersion
	}
	if err := httpx.DecodeJSON(bytes.NewReader(raw), &session); err != nil {
		return session, fmt.Errorf("%w: %w", errMalformed, err)
	}
	return session, nil
}

// reject answers for a run that wasn't stored. The client never sends most of
// these again, and an honest run ends up here only through a bug on one side,
// so each is logged with the details the client doesn't get.
func (h *Handler) reject(w http.ResponseWriter, r *http.Request, user identity.User, id string, err error) {
	status, code, message := http.StatusUnprocessableEntity, "invalid-session", err.Error()
	_, invalid := errors.AsType[*metrics.InvalidSessionError](err)
	_, mismatch := errors.AsType[*recording.Mismatch](err)
	switch {
	case errors.Is(err, errUnsupportedVersion):
		code = "update-client"
	case errors.Is(err, ErrTaken):
		status, code = http.StatusConflict, "session-conflict"
	case mismatch:
		code, message = "inconsistent-session", "the key log does not explain the rest of the session"
	case errors.Is(err, errMalformed):
		message = errMalformed.Error()
	case invalid, errors.Is(err, ErrInvalidID):
	default:
		httpx.WriteInternalError(w, r, err)
		return
	}
	slog.WarnContext(r.Context(), "session rejected", "code", code, "user", user.ID.String(), "session", id, "err", err)
	httpx.WriteError(w, status, code, message)
}

type historyResponse struct {
	Items []Run   `json:"items"`
	Next  *string `json:"next"`
}

func (h *Handler) history(w http.ResponseWriter, r *http.Request, user identity.User) {
	runs, next, err := h.service.History(r.Context(), user.ID, r.URL.Query().Get("cursor"))
	switch {
	case errors.Is(err, ErrInvalidCursor):
		httpx.WriteError(w, http.StatusBadRequest, "invalid-request", err.Error())
		return
	case err != nil:
		httpx.WriteInternalError(w, r, err)
		return
	}
	response := historyResponse{Items: runs}
	if next != "" {
		response.Next = &next
	}
	httpx.WriteJSON(w, http.StatusOK, response)
}

type sessionResponse struct {
	Run     Run             `json:"run"`
	Session json.RawMessage `json:"session"`
}

func (h *Handler) session(w http.ResponseWriter, r *http.Request, user identity.User) {
	var id pgtype.UUID
	if err := id.Scan(r.PathValue("id")); err != nil {
		writeReadError(w, r, ErrNotFound)
		return
	}
	run, err := h.service.Run(r.Context(), user.ID, id)
	if err != nil {
		writeReadError(w, r, err)
		return
	}
	record, err := h.service.Record(r.Context(), user.ID, id)
	if err != nil {
		writeReadError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, sessionResponse{Run: run, Session: record})
}

func writeReadError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "not-found", err.Error())
		return
	}
	httpx.WriteInternalError(w, r, err)
}
