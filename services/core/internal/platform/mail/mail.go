// Package mail sends plain-text emails: to the log in development, through
// the provider's SMTP endpoint in production.
package mail

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"
)

// Message is one plain-text email.
type Message struct {
	To, Subject, Body string
}

// Sender delivers a message or reports why it could not.
type Sender interface {
	Send(ctx context.Context, msg Message) error
}

// LogSender writes emails to the log instead of sending them. The log then
// holds working sign-in links, so it is for development only.
type LogSender struct{}

// Send logs msg.
func (LogSender) Send(ctx context.Context, msg Message) error {
	slog.InfoContext(ctx, "email (not sent)", "to", msg.To, "subject", msg.Subject, "body", msg.Body)
	return nil
}

// SMTPSender submits emails to a provider over STARTTLS (usually port 587).
type SMTPSender struct {
	addr, host string
	from       *mail.Address
	auth       smtp.Auth
	tls        *tls.Config
}

// NewSMTPSender checks its settings; it does not connect yet.
func NewSMTPSender(addr, username, password, from string) (*SMTPSender, error) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, fmt.Errorf("SMTP_ADDR: %w", err)
	}
	sender, err := mail.ParseAddress(from)
	if err != nil {
		return nil, fmt.Errorf("MAIL_FROM: %w", err)
	}
	return &SMTPSender{
		addr: addr,
		host: host,
		from: sender,
		auth: smtp.PlainAuth("", username, password, host),
		tls:  &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12},
	}, nil
}

// Send delivers msg to the provider before ctx ends.
func (s *SMTPSender) Send(ctx context.Context, msg Message) error {
	data, err := s.format(msg)
	if err != nil {
		return err
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", s.addr)
	if err != nil {
		return err
	}
	// net/smtp knows no context, so the deadline goes on the connection.
	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			return errors.Join(err, conn.Close())
		}
	}
	client, err := smtp.NewClient(conn, s.host)
	if err != nil {
		return errors.Join(err, conn.Close())
	}
	defer func() { _ = client.Close() }()

	// Fails when the server offers no TLS: links must not travel in clear.
	if err := client.StartTLS(s.tls); err != nil {
		return fmt.Errorf("starttls: %w", err)
	}
	if err := client.Auth(s.auth); err != nil {
		return fmt.Errorf("auth: %w", err)
	}
	if err := client.Mail(s.from.Address); err != nil {
		return err
	}
	if err := client.Rcpt(msg.To); err != nil {
		return err
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(data); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return client.Quit()
}

func (s *SMTPSender) format(msg Message) ([]byte, error) {
	// A line break in a header would let a value add headers of its own.
	if strings.ContainsAny(msg.To+msg.Subject, "\r\n") {
		return nil, errors.New("line break in an email header")
	}
	headers := []string{
		"From: " + s.from.String(),
		"To: <" + msg.To + ">",
		"Subject: " + mime.QEncoding.Encode("utf-8", msg.Subject),
		"Date: " + time.Now().Format(time.RFC1123Z),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=utf-8",
		"Content-Transfer-Encoding: 8bit",
	}
	body := strings.ReplaceAll(msg.Body, "\n", "\r\n")
	return []byte(strings.Join(headers, "\r\n") + "\r\n\r\n" + body + "\r\n"), nil
}
