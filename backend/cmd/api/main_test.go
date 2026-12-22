package main

import (
	"os"
	"strings"
	"testing"
)

func TestInvalidOrigin(t *testing.T) {
	t.Setenv("JWT_SECRET", strings.Repeat("a", 32))
	t.Setenv("APP_ORIGIN", "null")
	if _, err := loadConfig(); err == nil {
		t.Fatal("invalid configuration accepted")
	}
}

func TestMissingOrigin(t *testing.T) {
	t.Setenv("JWT_SECRET", strings.Repeat("a", 32))
	t.Setenv("APP_ORIGIN", "")
	if _, err := loadConfig(); err == nil {
		t.Fatal("invalid configuration accepted")
	}
}

func TestShortSecret(t *testing.T) {
	t.Setenv("APP_ORIGIN", "http://localhost:5173")
	t.Setenv("JWT_SECRET", strings.Repeat("a", 31))
	if _, err := loadConfig(); err == nil {
		t.Fatal("invalid configuration accepted")
	}
}

func TestEmptySecret(t *testing.T) {
	t.Setenv("APP_ORIGIN", "http://localhost:5173")
	t.Setenv("JWT_SECRET", "")
	if _, err := loadConfig(); err == nil {
		t.Fatal("invalid configuration accepted")
	}
}

func TestMissingSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	if err := os.Unsetenv("JWT_SECRET"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APP_ORIGIN", "http://localhost:5173")
	if _, err := loadConfig(); err == nil {
		t.Fatal("missing key accepted")
	}
}

func TestConfiguredServer(t *testing.T) {
	t.Setenv("JWT_SECRET", strings.Repeat("a", 32))
	t.Setenv("APP_ORIGIN", "http://localhost:5173")
	cfg, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Origin != "http://localhost:5173" || len(cfg.Secret) != 32 {
		t.Fatal("invalid config")
	}
}
