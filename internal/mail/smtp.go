package mail

import (
	"context"
	"errors"
	"net/smtp"
	"strings"
)

// smtpMailer sends messages through an SMTP server such as Mailpit.
type smtpMailer struct {
	addr string // host:port, for example mailpit:1025
	from string
}

// Send delivers a plain-text message to one recipient.
func (m smtpMailer) Send(ctx context.Context, to, subject, body string) error {
	// A line break in a header value would let a caller inject extra headers
	// (for example a Bcc), so it is rejected.
	if strings.ContainsAny(to+subject+m.from, "\r\n") {
		return errors.New("mail: line break in a header value")
	}

	msg := "From: " + m.from + "\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n" +
		"\r\n" +
		body

	// Mailpit needs no authentication, so the auth argument is nil.
	return smtp.SendMail(m.addr, nil, m.from, []string{to}, []byte(msg))
}
