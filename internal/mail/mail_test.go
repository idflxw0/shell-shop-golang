package mail

import (
	"context"
	"testing"
)

func TestNew(t *testing.T) {
	tests := []struct {
		provider string
		wantType string
		wantErr  bool
	}{
		{"smtp", "mail.smtpMailer", false},
		{"log", "mail.logMailer", false},
		{"", "", true},
		{"sendgrid", "", true},
	}
	for _, tc := range tests {
		t.Run("provider="+tc.provider, func(t *testing.T) {
			m, err := New(tc.provider, "mailpit:1025", "no-reply@shop.local")
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got mailer %T", m)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := typeName(m); got != tc.wantType {
				t.Errorf("got %s, want %s", got, tc.wantType)
			}
		})
	}
}

func typeName(m Mailer) string {
	switch m.(type) {
	case smtpMailer:
		return "mail.smtpMailer"
	case logMailer:
		return "mail.logMailer"
	case noopMailer:
		return "mail.noopMailer"
	}
	return "unknown"
}

func TestSMTPMailerRejectsHeaderInjection(t *testing.T) {
	m := smtpMailer{addr: "127.0.0.1:1", from: "no-reply@shop.local"}

	// The check happens before any network access, so no server is needed.
	err := m.Send(context.Background(), "victim@example.com\r\nBcc: spy@example.com", "Hi", "body")
	if err == nil {
		t.Error("a line break in the recipient must be rejected")
	}
	err = m.Send(context.Background(), "victim@example.com", "Hi\r\nBcc: spy@example.com", "body")
	if err == nil {
		t.Error("a line break in the subject must be rejected")
	}
}

func TestLogAndNoopMailers(t *testing.T) {
	for _, m := range []Mailer{logMailer{}, NewNoop()} {
		if err := m.Send(context.Background(), "a@b.co", "subject", "body"); err != nil {
			t.Errorf("%T: %v", m, err)
		}
	}
}
