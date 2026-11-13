package config

import (
	"testing"
	"time"
)

func TestLoadMarket(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("PORT", "9000")
	c, err := Load[Market]()
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTP.Port != "9000" || c.DB.MaxConns != 10 || c.HTTP.ShutdownTimeout != 10*time.Second || c.Log.Level != "info" {
		t.Fatalf("unexpected config: %+v", c)
	}
}

func TestLoadMarketMissingDB(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	if _, err := Load[Market](); err == nil {
		t.Fatal("want error when DATABASE_URL is missing")
	}
}
