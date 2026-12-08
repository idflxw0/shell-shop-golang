// Package config loads the configuration from environment variables.
package config

import (
	"errors"
	"os"
)

type Config struct {
	ListenAddr      string
	DatabaseURL     string
	SMTPAddr        string
	MailProvider    string
	MailFrom        string
	AdminEmail      string
	AdminPassword   string
	SSHClientAddr   string // where the client app is served over SSH
	SSHAdminAddr    string // where the admin app is served over SSH
	SSHHostKey      string // file of the SSH host key, created at the first start
	PaymentProvider string // "local" (no payment provider) or "stripe" (Stripe test mode)
	StripeSecretKey string // a Stripe test key (sk_test_...), needed when PaymentProvider is "stripe"
}

func Load() (Config, error) {
	var cfg Config
	cfg.ListenAddr = os.Getenv("LISTEN_ADDR")
	if cfg.ListenAddr == "" {
		cfg.ListenAddr = ":8080" // Default listen address
	}
	cfg.SMTPAddr = os.Getenv("SMTP_ADDR")
	if cfg.SMTPAddr == "" {
		cfg.SMTPAddr = "mailpit:1025" // Default SMTP address
	}
	cfg.MailProvider = os.Getenv("MAIL_PROVIDER")
	if cfg.MailProvider == "" {
		cfg.MailProvider = "smtp" // Default mail provider
	}
	cfg.MailFrom = os.Getenv("MAIL_FROM")
	if cfg.MailFrom == "" {
		cfg.MailFrom = "no-reply@shop.local" // Default sender address
	}
	cfg.SSHClientAddr = envOr("SSH_CLIENT_ADDR", ":2222")
	cfg.SSHAdminAddr = envOr("SSH_ADMIN_ADDR", ":2223")
	cfg.SSHHostKey = envOr("SSH_HOST_KEY_PATH", ".ssh/shell_shop_ed25519")
	cfg.PaymentProvider = envOr("PAYMENT_PROVIDER", "local")
	cfg.StripeSecretKey = os.Getenv("STRIPE_SECRET_KEY")
	cfg.AdminEmail = os.Getenv("ADMIN_EMAIL")
	cfg.AdminPassword = os.Getenv("ADMIN_PASSWORD")
	cfg.DatabaseURL = os.Getenv("DATABASE_URL")
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL environment variable is not set")
	}
	return cfg, nil
}

// envOr returns the environment variable, or the fallback when it is empty.
func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
