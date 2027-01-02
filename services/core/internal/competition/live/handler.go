package live

import (
	"net/http"
	"time"

	"github.com/coder/websocket"

	"github.com/MyXtreme/MyX/services/core/internal/platform/httpx"
	"github.com/MyXtreme/MyX/services/core/internal/platform/ratelimit"
)

// maxConnections keeps the memory of a small server safe. A connection takes
// about 50 KB.
const maxConnections = 2000

// Handler opens the connections to the rooms.
type Handler struct {
	hub        *Hub
	origin     string
	trustProxy bool
	free       chan struct{}     // a place for every connection
	arrivals   *ratelimit.Bucket // per address
}

// NewHandler builds the handler. Only pages from origin, a host, may connect.
func NewHandler(hub *Hub, limits *ratelimit.Limits, origin string, trustProxy bool) *Handler {
	return &Handler{
		hub: hub, origin: origin, trustProxy: trustProxy,
		free:     make(chan struct{}, maxConnections),
		arrivals: limits.Bucket("race-connections", 60, time.Second),
	}
}

// Routes registers the one address that all rooms share.
func (h *Handler) Routes(mux *http.ServeMux) { mux.Handle("GET /rt", h) }

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if wait, ok := h.arrivals.Allow(r.Context(), httpx.ClientIP(r, h.trustProxy)); !ok {
		httpx.WriteRateLimited(w, wait)
		return
	}
	select {
	case h.free <- struct{}{}:
		defer func() { <-h.free }()
	default:
		httpx.WriteError(w, http.StatusServiceUnavailable, "internal", "too many connections")
		return
	}
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{h.origin}})
	if err != nil {
		return // Accept has answered
	}
	defer func() { _ = conn.CloseNow() }()
	h.hub.serve(conn)
}
