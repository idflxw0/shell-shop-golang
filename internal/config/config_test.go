package config

import "testing"

func TestSSHSettingsHaveDefaultsAndCanBeOverridden(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("SSH_CLIENT_ADDR", "")
	t.Setenv("SSH_ADMIN_ADDR", "")
	t.Setenv("SSH_HOST_KEY_PATH", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SSHClientAddr != ":2222" || cfg.SSHAdminAddr != ":2223" || cfg.SSHHostKey != ".ssh/shell_shop_ed25519" {
		t.Errorf("defaults: %+v", cfg)
	}

	t.Setenv("SSH_CLIENT_ADDR", ":3333")
	t.Setenv("SSH_ADMIN_ADDR", "127.0.0.1:4444")
	t.Setenv("SSH_HOST_KEY_PATH", "/data/key")
	cfg, _ = Load()
	if cfg.SSHClientAddr != ":3333" || cfg.SSHAdminAddr != "127.0.0.1:4444" || cfg.SSHHostKey != "/data/key" {
		t.Errorf("overrides: %+v", cfg)
	}
}

func TestLoadRequiresTheDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	if _, err := Load(); err == nil {
		t.Error("a missing DATABASE_URL must be an error")
	}
}

func TestPaymentSettingsDefaultToNoProvider(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("PAYMENT_PROVIDER", "")
	t.Setenv("STRIPE_SECRET_KEY", "")
	cfg, err := Load()
	if err != nil || cfg.PaymentProvider != "local" || cfg.StripeSecretKey != "" {
		t.Errorf("defaults: %+v, %v", cfg, err)
	}

	t.Setenv("PAYMENT_PROVIDER", "stripe")
	t.Setenv("STRIPE_SECRET_KEY", "sk_test_abc")
	cfg, _ = Load()
	if cfg.PaymentProvider != "stripe" || cfg.StripeSecretKey != "sk_test_abc" {
		t.Errorf("overrides: %+v", cfg)
	}
}
