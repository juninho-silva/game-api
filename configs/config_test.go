package configs

import (
	"os"
	"testing"
)

func TestLoadConfig_Defaults(t *testing.T) {
	// ensure environment vars are unset for predictable defaults
	os.Unsetenv("SERVER_ADDRESS")
	os.Unsetenv("ENVIRONMENT")

	cfg := LoadConfig()

	if cfg.ServerAddress != ":8080" {
		t.Errorf("expected default address :8080, got %s", cfg.ServerAddress)
	}
	if cfg.Environment != "development" {
		t.Errorf("expected default environment development, got %s", cfg.Environment)
	}
}

func TestLoadConfig_WithEnv(t *testing.T) {
	os.Setenv("SERVER_ADDRESS", ":9999")
	os.Setenv("ENVIRONMENT", "production")
	defer func() {
		os.Unsetenv("SERVER_ADDRESS")
		os.Unsetenv("ENVIRONMENT")
	}()

	cfg := LoadConfig()

	if cfg.ServerAddress != ":9999" {
		t.Errorf("expected SERVER_ADDRESS to be respected, got %s", cfg.ServerAddress)
	}
	if cfg.Environment != "production" {
		t.Errorf("expected ENVIRONMENT to be respected, got %s", cfg.Environment)
	}
}
