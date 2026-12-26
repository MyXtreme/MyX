package mail

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// fakeSMTP serves one connection and returns every line the client sent.
func fakeSMTP(t *testing.T, offerTLS bool) (addr string, roots *x509.CertPool, lines <-chan []string) {
	t.Helper()
	// httptest already has a certificate for 127.0.0.1.
	https := httptest.NewTLSServer(nil)
	t.Cleanup(https.Close)
	roots = x509.NewCertPool()
	roots.AddCert(https.Certificate())
	serverTLS := &tls.Config{Certificates: https.TLS.Certificates}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	out := make(chan []string, 1)
	go func() {
		var got []string
		defer func() { out <- got }()
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		reply := func(s string) { _, _ = fmt.Fprint(conn, s+"\r\n") }
		in := bufio.NewScanner(conn)
		secure, inData := false, false
		reply("220 fake")
		for in.Scan() {
			line := in.Text()
			got = append(got, line)
			verb, _, _ := strings.Cut(line, " ")
			switch {
			case inData:
				if line == "." {
					inData = false
					reply("250 queued")
				}
			case verb == "EHLO" && !secure && offerTLS:
				reply("250-fake\r\n250 STARTTLS")
			case verb == "EHLO":
				reply("250-fake\r\n250 AUTH PLAIN")
			case verb == "STARTTLS" && offerTLS:
				reply("220 go")
				conn = tls.Server(conn, serverTLS)
				in = bufio.NewScanner(conn)
				secure = true
			case verb == "STARTTLS":
				reply("502 no")
			case verb == "AUTH":
				reply("235 ok")
			case verb == "DATA":
				inData = true
				reply("354 go")
			case verb == "QUIT":
				reply("221 bye")
				return
			default:
				reply("250 ok")
			}
		}
	}()
	return ln.Addr().String(), roots, out
}

func TestSMTPSenderDelivers(t *testing.T) {
	addr, roots, lines := fakeSMTP(t, true)
	s, err := NewSMTPSender(addr, "user", "secret", "MyX <no-reply@myx.example>")
	if err != nil {
		t.Fatal(err)
	}
	s.tls.RootCAs = roots
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	if err := s.Send(ctx, Message{To: "a@b.example", Subject: "Hi", Body: "one\ntwo"}); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(<-lines, "\n")
	for _, want := range []string{"MAIL FROM:<no-reply@myx.example>", "RCPT TO:<a@b.example>", "Subject: Hi", "one\ntwo"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func TestSMTPSenderRefusesPlaintext(t *testing.T) {
	addr, _, lines := fakeSMTP(t, false)
	s, err := NewSMTPSender(addr, "user", "secret", "no-reply@myx.example")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	if err := s.Send(ctx, Message{To: "a@b.example", Subject: "Hi", Body: "secret link"}); err == nil {
		t.Fatal("want an error without STARTTLS")
	}
	if got := strings.Join(<-lines, "\n"); strings.Contains(got, "AUTH") || strings.Contains(got, "secret") {
		t.Errorf("sent something in clear:\n%s", got)
	}
}

func TestFormatRefusesHeaderInjection(t *testing.T) {
	s, err := NewSMTPSender("localhost:587", "u", "p", "a@b.example")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.format(Message{To: "a@b.example\r\nBcc: c@d.example"}); err == nil {
		t.Error("want an error")
	}
}
