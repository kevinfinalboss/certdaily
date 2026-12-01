package mailer

import (
	"net/mail"
	"strings"
	"testing"
)

func TestBuildAddsHeadersAndRejectsInjection(t *testing.T) {
	from, _ := mail.ParseAddress("CertDaily <oi@certdaily.test>")
	to, _ := mail.ParseAddress("ana@example.com")
	raw, err := build(from, to, Message{
		Subject: "Olá, você",
		Text:    "texto",
		HTML:    "<p>html</p>",
		Headers: map[string]string{"List-Unsubscribe": "<https://x/u?token=t>", "List-Unsubscribe-Post": "List-Unsubscribe=One-Click"},
	})
	if err != nil {
		t.Fatal(err)
	}
	msg := string(raw)
	for _, want := range []string{"List-Unsubscribe: <https://x/u?token=t>\r\n", "List-Unsubscribe-Post: List-Unsubscribe=One-Click\r\n", "=?utf-8?q?"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("missing %q in\n%s", want, msg)
		}
	}
	err = SMTP{Addr: "127.0.0.1:1", From: "x@y.z"}.Send(t.Context(), Message{To: "a@b.c", Subject: "s", Headers: map[string]string{"X": "a\r\nBcc: evil@x"}})
	if err == nil || !strings.Contains(err.Error(), "invalid header") {
		t.Fatalf("header injection: %v", err)
	}
}

func TestReplyToIsValidated(t *testing.T) {
	err := SMTP{Addr: "127.0.0.1:1", From: "x@y.z", ReplyTo: "not an address"}.Send(t.Context(), Message{To: "a@b.c", Subject: "s"})
	if err == nil || !strings.Contains(err.Error(), "reply-to") {
		t.Fatalf("bad reply-to: %v", err)
	}
	h := withHeader(map[string]string{"A": "1"}, "Reply-To", "CertDaily <suporte@certdaily.test>")
	if h["A"] != "1" || h["Reply-To"] == "" {
		t.Fatalf("headers %v", h)
	}
}
