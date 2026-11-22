package mail

import "fmt"

// New returns the Mailer selected by provider: "smtp" sends through the SMTP
// server at smtpAddr, "log" only writes messages to the server log.
// An unknown provider is an error, so a typo in the configuration is caught at startup.
func New(provider, smtpAddr, from string) (Mailer, error) {
	switch provider {
	case "smtp":
		return smtpMailer{addr: smtpAddr, from: from}, nil
	case "log":
		return logMailer{}, nil
	default:
		return nil, fmt.Errorf("mail: unknown MAIL_PROVIDER %q (expected \"smtp\" or \"log\")", provider)
	}
}
