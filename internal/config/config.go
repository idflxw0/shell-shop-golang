// Package config loads the configuration from environment variables.
package config

import (
	"errors"
	"os"
)

type Config struct {
	ListenAddr    string
	DatabaseURL   string
	SMTPAddr      string
	MailProvider  string
	MailFrom      string
	AdminEmail    string
	AdminPassword string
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
	cfg.AdminEmail = os.Getenv("ADMIN_EMAIL")
	cfg.AdminPassword = os.Getenv("ADMIN_PASSWORD")
	cfg.DatabaseURL = os.Getenv("DATABASE_URL")
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL environment variable is not set")
	}
	return cfg, nil
}
