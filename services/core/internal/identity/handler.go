package identity

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/MyXtreme/MyX/services/core/internal/platform/httpx"
	"github.com/MyXtreme/MyX/services/core/internal/platform/ratelimit"
)

const cookieName = "myx_session"

// Handler serves /v1/auth/* and /v1/me.
type Handler struct {
	service       *Service
	secureCookies bool
	trustProxy    bool

	// Three limits, each for a different attack.
	perIP     *ratelimit.Bucket  // one client trying many accounts
	passwords *ratelimit.Backoff // many clients trying one account
	emails    *ratelimit.Bucket  // flooding someone's inbox
}

// NewHandler builds the handler.
func NewHandler(service *Service, limits *ratelimit.Limits, secureCookies, trustProxy bool) *Handler {
	return &Handler{
		service:       service,
		secureCookies: secureCookies,
		trustProxy:    trustProxy,
		perIP:         limits.Bucket("ip", 20, 3*time.Second),
		passwords:     limits.Backoff("passwords", 5, 30*time.Second, 15*time.Minute, time.Hour),
		emails:        limits.Bucket("emails", 3, 10*time.Minute),
	}
}

// Routes registers the module's routes.
func (h *Handler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/auth/sign-up", h.limited(h.signUp))
	mux.HandleFunc("POST /v1/auth/sign-in", h.limited(h.signIn))
	mux.HandleFunc("POST /v1/auth/sign-out", h.signOut)
	mux.HandleFunc("POST /v1/auth/verify-email", h.limited(h.verifyEmail))
	mux.HandleFunc("POST /v1/auth/verify-email/resend", h.limited(h.RequireUser(h.resendVerification)))
	mux.HandleFunc("POST /v1/auth/password-reset", h.limited(h.requestReset))
	mux.HandleFunc("POST /v1/auth/password-reset/confirm", h.limited(h.confirmReset))
	mux.HandleFunc("GET /v1/me", h.RequireUser(h.me))
	mux.HandleFunc("PATCH /v1/me", h.limited(h.RequireUser(h.updateMe)))
	// Not DELETE /v1/me: it has a body, which some proxies drop from a DELETE.
	mux.HandleFunc("POST /v1/me/delete", h.limited(h.RequireUser(h.deleteMe)))
}

// UserHandler is a handler that runs only for a signed-in user.
type UserHandler func(w http.ResponseWriter, r *http.Request, user User)

// RequireUser answers 401 unless the request has a valid session. Other
// modules wrap their own routes with it.
func (h *Handler) RequireUser(next UserHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(cookieName)
		if err != nil {
			writeServiceError(w, r, ErrUnauthenticated)
			return
		}
		user, err := h.service.UserBySession(r.Context(), cookie.Value)
		if err != nil {
			writeServiceError(w, r, err)
			return
		}
		next(w, r, user)
	}
}

// OptionalUser is RequireUser for routes that guests may use too. A guest is
// the zero User, whose ID is not Valid.
func (h *Handler) OptionalUser(next UserHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var user User
		if cookie, err := r.Cookie(cookieName); err == nil {
			user, err = h.service.UserBySession(r.Context(), cookie.Value)
			if err != nil && !errors.Is(err, ErrUnauthenticated) {
				writeServiceError(w, r, err)
				return
			}
		}
		next(w, r, user)
	}
}

func (h *Handler) limited(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if wait, ok := h.perIP.Allow(r.Context(), httpx.ClientIP(r, h.trustProxy)); !ok {
			httpx.WriteRateLimited(w, wait)
			return
		}
		next(w, r)
	}
}

type userResponse struct {
	ID            string `json:"id"`
	Username      string `json:"username"`
	Name          string `json:"name"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"emailVerified"`
}

func writeUser(w http.ResponseWriter, status int, user User) {
	httpx.WriteJSON(w, status, userResponse{
		ID: user.ID.String(), Username: user.Username, Name: user.Name, Email: user.Email, EmailVerified: user.EmailVerified,
	})
}

func (h *Handler) me(w http.ResponseWriter, _ *http.Request, user User) {
	writeUser(w, http.StatusOK, user)
}

func (h *Handler) updateMe(w http.ResponseWriter, r *http.Request, user User) {
	// Starts as what the user has, so a field left out stays as it is.
	body := struct{ Username, Name string }{user.Username, user.Name}
	if !httpx.ReadJSON(w, r, &body) {
		return
	}
	user, err := h.service.Rename(r.Context(), user, body.Username, body.Name)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeUser(w, http.StatusOK, user)
}

func (h *Handler) deleteMe(w http.ResponseWriter, r *http.Request, user User) {
	var body struct{ Password string }
	if !httpx.ReadJSON(w, r, &body) {
		return
	}
	if len(body.Password) > maxPasswordRunes*4 {
		writeServiceError(w, r, ErrWrongPassword)
		return
	}
	// Counted together with sign-ins, or this would be a second way to guess.
	account := strings.ToLower(user.Email)
	if wait, ok := h.passwords.Attempt(r.Context(), account); !ok {
		httpx.WriteRateLimited(w, wait)
		return
	}
	if err := h.service.Delete(r.Context(), user, body.Password); err != nil {
		writeServiceError(w, r, err)
		return
	}
	h.passwords.Reset(r.Context(), account)
	h.setCookie(w, "", -1)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) signUp(w http.ResponseWriter, r *http.Request) {
	var body struct{ Email, Username, Password string }
	if !httpx.ReadJSON(w, r, &body) {
		return
	}
	user, session, err := h.service.SignUp(r.Context(), body.Email, body.Username, body.Password)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	h.startSession(w, r, session)
	writeUser(w, http.StatusCreated, user)
}

func (h *Handler) signIn(w http.ResponseWriter, r *http.Request) {
	var body struct{ Email, Password string }
	if !httpx.ReadJSON(w, r, &body) {
		return
	}
	// No account can have such an email or password, so skip the work.
	if checkEmail(body.Email) != nil || len(body.Password) > maxPasswordRunes*4 {
		writeServiceError(w, r, ErrInvalidCredentials)
		return
	}
	account := strings.ToLower(body.Email)
	if wait, ok := h.passwords.Attempt(r.Context(), account); !ok {
		httpx.WriteRateLimited(w, wait)
		return
	}
	user, session, err := h.service.SignIn(r.Context(), body.Email, body.Password)
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	h.passwords.Reset(r.Context(), account)
	h.startSession(w, r, session)
	writeUser(w, http.StatusOK, user)
}

func (h *Handler) signOut(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(cookieName); err == nil {
		if err := h.service.SignOut(r.Context(), cookie.Value); err != nil {
			writeServiceError(w, r, err)
			return
		}
	}
	h.setCookie(w, "", -1)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) verifyEmail(w http.ResponseWriter, r *http.Request) {
	var body struct{ Token string }
	if !httpx.ReadJSON(w, r, &body) {
		return
	}
	if err := h.service.VerifyEmail(r.Context(), body.Token); err != nil {
		writeServiceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) resendVerification(w http.ResponseWriter, r *http.Request, user User) {
	if wait, ok := h.emails.Allow(r.Context(), strings.ToLower(user.Email)); !ok {
		httpx.WriteRateLimited(w, wait)
		return
	}
	if err := h.service.SendVerification(r.Context(), user); err != nil {
		writeServiceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

func (h *Handler) requestReset(w http.ResponseWriter, r *http.Request) {
	var body struct{ Email string }
	if !httpx.ReadJSON(w, r, &body) {
		return
	}
	if err := checkEmail(body.Email); err != nil {
		writeServiceError(w, r, err)
		return
	}
	// Counted whether or not the account exists, so 429 reveals nothing.
	if wait, ok := h.emails.Allow(r.Context(), strings.ToLower(body.Email)); !ok {
		httpx.WriteRateLimited(w, wait)
		return
	}
	if err := h.service.RequestPasswordReset(r.Context(), body.Email); err != nil {
		writeServiceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

func (h *Handler) confirmReset(w http.ResponseWriter, r *http.Request) {
	var body struct{ Token, Password string }
	if !httpx.ReadJSON(w, r, &body) {
		return
	}
	if err := h.service.ResetPassword(r.Context(), body.Token, body.Password); err != nil {
		writeServiceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// startSession sets the new cookie and ends the session it replaces, which
// nobody could reach any more.
func (h *Handler) startSession(w http.ResponseWriter, r *http.Request, session string) {
	if old, err := r.Cookie(cookieName); err == nil {
		if err := h.service.SignOut(r.Context(), old.Value); err != nil {
			slog.WarnContext(r.Context(), "end replaced session", "err", err)
		}
	}
	h.setCookie(w, session, int(sessionTTL.Seconds()))
}

func (h *Handler) setCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteLaxMode,
	})
}

// writeServiceError maps the service's errors to the contract's codes.
// Anything unknown is logged and hidden.
func writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	for _, known := range []struct {
		err    error
		status int
		code   string
	}{
		{ErrInvalidEmail, http.StatusUnprocessableEntity, "invalid-email"},
		{ErrInvalidUsername, http.StatusUnprocessableEntity, "invalid-username"},
		{ErrInvalidName, http.StatusUnprocessableEntity, "invalid-name"},
		{ErrInvalidPassword, http.StatusUnprocessableEntity, "invalid-password"},
		{ErrInvalidToken, http.StatusUnprocessableEntity, "invalid-token"},
		{ErrEmailTaken, http.StatusConflict, "email-taken"},
		{ErrUsernameTaken, http.StatusConflict, "username-taken"},
		{ErrInvalidCredentials, http.StatusUnauthorized, "invalid-credentials"},
		{ErrWrongPassword, http.StatusForbidden, "wrong-password"},
		{ErrUnauthenticated, http.StatusUnauthorized, "unauthenticated"},
	} {
		if errors.Is(err, known.err) {
			httpx.WriteError(w, known.status, known.code, known.err.Error())
			return
		}
	}
	httpx.WriteInternalError(w, r, err)
}
