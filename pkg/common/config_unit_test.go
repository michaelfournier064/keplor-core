package platform

import (
	"os"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
)

func setEnv(vars map[string]string) {
	for k, v := range vars {
		os.Setenv(k, v)
	}
}

func TestLoadConfigSuccess(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)
	setEnv(map[string]string{
		"PORT":         "8080",
		"DATABASE_URL": "postgres://user:pass@localhost/db",
		"SMTP_HOST":    "smtp",
		"SMTP_PORT":    "25",
		"SMTP_FROM":    "from@example.com",
		"JWT_SECRET":   "secret",
		"ENV":          "dev",
	})
	cfg, err := LoadConfig()
	if err != nil || cfg.Port != "8080" {
		t.Fatalf("unexpected %v %#v", err, cfg)
	}
}

func TestLoadConfigMissing(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)
	os.Clearenv()
	if _, err := LoadConfig(); err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadConfigInvalidPort(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)
	setEnv(map[string]string{
		"PORT":         "bad",
		"DATABASE_URL": "postgres://user:pass@localhost/db",
		"SMTP_HOST":    "smtp",
		"SMTP_PORT":    "25",
		"SMTP_FROM":    "from@example.com",
		"JWT_SECRET":   "secret",
	})
	if _, err := LoadConfig(); err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadConfigInvalidDB(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)
	setEnv(map[string]string{
		"PORT":         "8080",
		"DATABASE_URL": "not url",
		"SMTP_HOST":    "smtp",
		"SMTP_PORT":    "25",
		"SMTP_FROM":    "from@example.com",
		"JWT_SECRET":   "secret",
	})
	if _, err := LoadConfig(); err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadConfigInvalidTimeout(t *testing.T) {
	seed := time.Now().UnixNano()
	if err := gofakeit.Seed(seed); err != nil {
		t.Fatalf("gofakeit.Seed: %v", err)
	}
	t.Logf("seed=%d", seed)
	setEnv(map[string]string{
		"PORT":             "8080",
		"DATABASE_URL":     "postgres://user:pass@localhost/db",
		"SMTP_HOST":        "smtp",
		"SMTP_PORT":        "25",
		"SMTP_FROM":        "from@example.com",
		"JWT_SECRET":       "secret",
		"SHUTDOWN_TIMEOUT": "bad",
	})
	if _, err := LoadConfig(); err == nil {
		t.Fatal("expected error")
	}
}
