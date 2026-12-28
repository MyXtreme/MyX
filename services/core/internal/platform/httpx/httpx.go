// Package httpx holds the HTTP rules every module shares: the error shape,
// strict JSON bodies, CSRF protection and the client's address.
package httpx

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"
)

const (
	// CSRFHeader must be on every unsafe request. A foreign page cannot send
	// a custom header without a CORS preflight, which we never grant.
	CSRFHeader = "X-MyX-CSRF"

	maxBodyBytes = 16 << 10
)

// Error is the body of every failed request. Clients map the code; the
// message is for people reading logs.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// WriteJSON sends value with the given status.
func WriteJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Warn("write response", "err", err)
	}
}

// WriteError sends the shared error shape.
func WriteError(w http.ResponseWriter, status int, code, message string) {
	WriteJSON(w, status, Error{Code: code, Message: message})
}

// WriteRateLimited sends 429 with a Retry-After of at least a second.
func WriteRateLimited(w http.ResponseWriter, retryAfter time.Duration) {
	seconds := max(1, int(math.Ceil(retryAfter.Seconds())))
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	WriteError(w, http.StatusTooManyRequests, "rate-limited", "too many attempts, try again later")
}

// WriteInternalError logs an unexpected error and hides it from the client.
func WriteInternalError(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	WriteError(w, http.StatusInternalServerError, "internal", "something went wrong")
}

// ReadJSON decodes one JSON value with no unknown fields into dst. On failure
// it writes the response itself and returns false.
func ReadJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	return writeReadError(w, DecodeJSON(http.MaxBytesReader(w, r.Body, maxBodyBytes), dst))
}

// ReadUpload is ReadJSON for a body too large for it, gzipped or not. The
// limit counts unpacked bytes too, so a small body can't unpack into a huge
// one.
func ReadUpload(w http.ResponseWriter, r *http.Request, dst any, maxBytes int64) bool {
	body := http.MaxBytesReader(w, r.Body, maxBytes)
	if r.Header.Get("Content-Encoding") == "gzip" {
		unpacked, err := gzip.NewReader(body)
		if err != nil {
			return writeReadError(w, err)
		}
		body = http.MaxBytesReader(w, unpacked, maxBytes)
	}
	return writeReadError(w, DecodeJSON(body, dst))
}

// DecodeJSON reads exactly one JSON value with no unknown fields.
func DecodeJSON(r io.Reader, dst any) error {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return errors.Join(errors.New("data after the JSON body"), err)
	}
	return nil
}

// writeReadError answers for a body that could not be read. It returns true,
// and writes nothing, when there was no error.
func writeReadError(w http.ResponseWriter, err error) bool {
	if err == nil {
		return true
	}
	if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
		WriteError(w, http.StatusRequestEntityTooLarge, "body-too-large", "the request body is too large")
	} else {
		WriteError(w, http.StatusBadRequest, "invalid-request", "the request body is not valid")
	}
	return false
}

// Guard wraps the whole API: unsafe methods need the CSRF header, and no
// response is cached unless a handler says otherwise.
func Guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			if r.Header.Get(CSRFHeader) == "" {
				WriteError(w, http.StatusForbidden, "csrf", "missing "+CSRFHeader+" header")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// ClientIP returns the key to rate-limit a client by. IPv6 clients usually
// own a whole /64, so they are grouped by it.
func ClientIP(r *http.Request, trustProxy bool) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if trustProxy {
		// The last entry is the one our own proxy added; earlier ones are
		// whatever the client claimed.
		if values := r.Header.Values("X-Forwarded-For"); len(values) > 0 {
			parts := strings.Split(values[len(values)-1], ",")
			host = strings.TrimSpace(parts[len(parts)-1])
		}
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	addr = addr.Unmap().WithZone("")
	if addr.Is6() {
		if prefix, err := addr.Prefix(64); err == nil {
			return prefix.String()
		}
	}
	return addr.String()
}
