package httpx

import (
	"bytes"
	"compress/gzip"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGuardNeedsHeaderOnUnsafeMethods(t *testing.T) {
	h := Guard(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	tests := []struct {
		method, header string
		want           int
	}{
		{"GET", "", http.StatusNoContent},
		{"POST", "", http.StatusForbidden},
		{"PUT", "", http.StatusForbidden},
		{"DELETE", "", http.StatusForbidden},
		{"POST", "1", http.StatusNoContent},
	}
	for _, tt := range tests {
		req := httptest.NewRequest(tt.method, "/", nil)
		if tt.header != "" {
			req.Header.Set(CSRFHeader, tt.header)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tt.want {
			t.Errorf("%s with header %q = %d, want %d", tt.method, tt.header, rec.Code, tt.want)
		}
	}
}

func TestWriteInternalErrorHidesTheCause(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteInternalError(rec, httptest.NewRequest("GET", "/", nil), errors.New("password=1234"))
	body := rec.Body.String()
	if rec.Code != http.StatusInternalServerError || !strings.Contains(body, `"internal"`) || strings.Contains(body, "1234") {
		t.Errorf("got %d %s", rec.Code, body)
	}
}

func TestReadJSON(t *testing.T) {
	tests := map[string]struct {
		body string
		want int
	}{
		"valid":         {`{"a":"x"}`, http.StatusOK},
		"unknown field": {`{"a":"x","b":1}`, http.StatusBadRequest},
		"two values":    {`{"a":"x"}{}`, http.StatusBadRequest},
		"empty":         {``, http.StatusBadRequest},
		"too large":     {`{"a":"` + strings.Repeat("x", maxBodyBytes) + `"}`, http.StatusRequestEntityTooLarge},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var dst struct{ A string }
			rec := httptest.NewRecorder()
			ok := ReadJSON(rec, httptest.NewRequest("POST", "/", strings.NewReader(tt.body)), &dst)
			if ok != (tt.want == http.StatusOK) || rec.Code != tt.want {
				t.Errorf("ok %v, status %d; want status %d", ok, rec.Code, tt.want)
			}
		})
	}
}

func TestReadUpload(t *testing.T) {
	const limit = 1000
	zipped := func(body string) string {
		var out bytes.Buffer
		w := gzip.NewWriter(&out)
		_, _ = w.Write([]byte(body))
		_ = w.Close()
		return out.String()
	}
	valid := `{"a":"` + strings.Repeat("x", 900) + `"}`
	tooLarge := `{"a":"` + strings.Repeat("x", limit) + `"}`
	tests := map[string]struct {
		body, encoding string
		want           int
	}{
		"plain":                {valid, "", http.StatusOK},
		"gzipped":              {zipped(valid), "gzip", http.StatusOK},
		"plain, too large":     {tooLarge, "", http.StatusRequestEntityTooLarge},
		"unpacks to too large": {zipped(tooLarge), "gzip", http.StatusRequestEntityTooLarge},
		"not gzip":             {valid, "gzip", http.StatusBadRequest},
		"cut off":              {zipped(valid)[:20], "gzip", http.StatusBadRequest},
		"unknown field":        {zipped(`{"b":1}`), "gzip", http.StatusBadRequest},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var dst struct{ A string }
			rec := httptest.NewRecorder()
			req := httptest.NewRequest("POST", "/", strings.NewReader(tt.body))
			req.Header.Set("Content-Encoding", tt.encoding)
			ok := ReadUpload(rec, req, &dst, limit)
			if ok != (tt.want == http.StatusOK) || rec.Code != tt.want {
				t.Errorf("ok = %v, status = %d, want %d", ok, rec.Code, tt.want)
			}
		})
	}
}

func TestClientIP(t *testing.T) {
	tests := []struct {
		remote, forwarded string
		trust             bool
		want              string
	}{
		{"1.2.3.4:5", "", false, "1.2.3.4"},
		{"1.2.3.4:5", "9.9.9.9", false, "1.2.3.4"},
		{"10.0.0.1:5", "6.6.6.6, 9.9.9.9", true, "9.9.9.9"},
		{"[2001:db8::1]:5", "", false, "2001:db8::/64"},
		{"[::ffff:1.2.3.4]:5", "", false, "1.2.3.4"},
	}
	for _, tt := range tests {
		req := httptest.NewRequest("GET", "/", nil)
		req.RemoteAddr = tt.remote
		if tt.forwarded != "" {
			req.Header.Set("X-Forwarded-For", tt.forwarded)
		}
		if got := ClientIP(req, tt.trust); got != tt.want {
			t.Errorf("ClientIP(%q, %q, %v) = %q, want %q", tt.remote, tt.forwarded, tt.trust, got, tt.want)
		}
	}
}
