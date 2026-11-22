// Package mail defines the Mailer interface and its implementations.
package mail

import (
	"context"
	"log"
)

// Mailer sends an email message.
type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}

// logMailer writes messages to the server log instead of sending them.
type logMailer struct{}

func (logMailer) Send(ctx context.Context, to, subject, body string) error {
	log.Printf("mail to %s | %s | %s", to, subject, body)
	return nil
}

// noopMailer discards every message. It is meant for tests.
type noopMailer struct{}

func (noopMailer) Send(ctx context.Context, to, subject, body string) error {
	return nil
}

// NewNoop returns a Mailer that discards every message. It is meant for tests.
func NewNoop() Mailer {
	return noopMailer{}
}
