// Package mailer sends transactional email over SMTP.
package mailer

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"mime/multipart"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"slices"
	"strings"
	"time"
)

// Message is one email with a plain text and an HTML body.
type Message struct {
	To      string
	Subject string
	Text    string
	HTML    string
	// Headers are extra headers, such as List-Unsubscribe.
	Headers map[string]string
}

// Sender delivers messages.
type Sender interface {
	Send(ctx context.Context, m Message) error
}

// SMTP sends through an SMTP server. Auth is used only when User is set, and
// net/smtp refuses to send credentials unless the connection uses TLS or the
// server is on localhost.
type SMTP struct {
	Addr     string // host:port
	User     string
	Password string
	From     string // "CertDaily <oi@example.com>"
	// ReplyTo, when set, is where replies go, such as a support address.
	ReplyTo string
}

func (s SMTP) Send(ctx context.Context, m Message) error {
	from, err := mail.ParseAddress(s.From)
	if err != nil {
		return fmt.Errorf("mail from: %w", err)
	}
	to, err := mail.ParseAddress(m.To)
	if err != nil {
		return fmt.Errorf("mail to: %w", err)
	}
	if strings.ContainsAny(m.Subject, "\r\n") {
		return errors.New("subject must be a single line")
	}
	for k, v := range m.Headers {
		if strings.ContainsAny(k, "\r\n: ") || strings.ContainsAny(v, "\r\n") {
			return fmt.Errorf("invalid header %q", k)
		}
	}
	if s.ReplyTo != "" {
		reply, err := mail.ParseAddress(s.ReplyTo)
		if err != nil {
			return fmt.Errorf("mail reply-to: %w", err)
		}
		m.Headers = withHeader(m.Headers, "Reply-To", reply.String())
	}
	body, err := build(from, to, m)
	if err != nil {
		return err
	}
	var auth smtp.Auth
	if s.User != "" {
		host, _, _ := net.SplitHostPort(s.Addr)
		auth = smtp.PlainAuth("", s.User, s.Password, host)
	}
	done := make(chan error, 1)
	go func() { done <- smtp.SendMail(s.Addr, auth, from.Address, []string{to.Address}, body) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// withHeader returns a copy of headers with one more header.
func withHeader(headers map[string]string, key, value string) map[string]string {
	out := make(map[string]string, len(headers)+1)
	for k, v := range headers {
		out[k] = v
	}
	out[key] = value
	return out
}

func build(from, to *mail.Address, m Message) ([]byte, error) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	id := make([]byte, 12)
	_, _ = rand.Read(id)
	_, domain, _ := strings.Cut(from.Address, "@")
	headers := make([]string, 0, 7+len(m.Headers))
	headers = append(headers,
		"From: "+from.String(),
		"To: "+to.String(),
		"Subject: "+mime.QEncoding.Encode("utf-8", m.Subject),
		"Date: "+time.Now().Format(time.RFC1123Z),
		"Message-ID: <"+hex.EncodeToString(id)+"@"+domain+">",
	)
	keys := make([]string, 0, len(m.Headers))
	for k := range m.Headers {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		headers = append(headers, k+": "+m.Headers[k])
	}
	headers = append(headers,
		"MIME-Version: 1.0",
		"Content-Type: multipart/alternative; boundary="+mw.Boundary(),
	)
	head := strings.Join(headers, "\r\n") + "\r\n\r\n"
	for _, part := range []struct{ kind, body string }{{"text/plain", m.Text}, {"text/html", m.HTML}} {
		w, err := mw.CreatePart(textproto.MIMEHeader{
			"Content-Type":              {part.kind + "; charset=utf-8"},
			"Content-Transfer-Encoding": {"8bit"},
		})
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(strings.ReplaceAll(part.body, "\n", "\r\n"))); err != nil {
			return nil, err
		}
	}
	if err := mw.Close(); err != nil {
		return nil, err
	}
	return append([]byte(head), buf.Bytes()...), nil
}

// Log writes messages to the log instead of sending them. Only for local
// development: the log then holds working sign-in links.
type Log struct{ Log *slog.Logger }

func (l Log) Send(_ context.Context, m Message) error {
	l.Log.Warn("Email not sent: no SMTP server configured", "to", m.To, "subject", m.Subject, "text", m.Text)
	return nil
}
