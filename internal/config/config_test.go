package config

import (
	"log/slog"
	"testing"
)

func TestLoad_WajibDSN(t *testing.T) {
	t.Setenv("DATABASE_DSN", "")
	if _, err := Load(); err == nil {
		t.Fatal("harus error bila DATABASE_DSN kosong")
	}
}

func TestLoad_DefaultLAN(t *testing.T) {
	t.Setenv("DATABASE_DSN", "u:p@tcp(localhost:3306)/x")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.CookieSecure {
		t.Fatalf("default G-032 harus COOKIE_SECURE=false; dapat %+v", c)
	}
}

func TestLoad_TrustProxyDiabaikan(t *testing.T) {
	t.Setenv("DATABASE_DSN", "u:p@tcp(localhost:3306)/x")
	t.Setenv("TRUST_PROXY", "bukan-bool")
	if _, err := Load(); err != nil {
		t.Fatalf("TRUST_PROXY lama harus diabaikan, dapat error: %v", err)
	}
}

func TestLoad_BoolTidakSah(t *testing.T) {
	t.Setenv("DATABASE_DSN", "x")
	t.Setenv("COOKIE_SECURE", "mungkin")
	if _, err := Load(); err == nil {
		t.Fatal("harus error untuk boolean tidak sah")
	}
}

func TestConfig_LogLevel(t *testing.T) {
	t.Setenv("DATABASE_DSN", "u:p@tcp(localhost:3306)/x")

	t.Run("default info", func(t *testing.T) {
		t.Setenv("LOG_LEVEL", "")
		c, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if c.LogLevel != slog.LevelInfo {
			t.Fatalf("mau info, dapat %v", c.LogLevel)
		}
	})

	kasus := []struct {
		raw  string
		want slog.Level
	}{
		{"debug", slog.LevelDebug},
		{"info", slog.LevelInfo},
		{"warn", slog.LevelWarn},
		{"error", slog.LevelError},
		{"DEBUG", slog.LevelDebug},
	}
	for _, tc := range kasus {
		t.Run(tc.raw, func(t *testing.T) {
			t.Setenv("LOG_LEVEL", tc.raw)
			c, err := Load()
			if err != nil {
				t.Fatal(err)
			}
			if c.LogLevel != tc.want {
				t.Fatalf("mau %v, dapat %v", tc.want, c.LogLevel)
			}
		})
	}

	t.Run("nilai tidak sah", func(t *testing.T) {
		t.Setenv("LOG_LEVEL", "trace")
		if _, err := Load(); err == nil {
			t.Fatal("harus error untuk LOG_LEVEL tidak sah")
		}
	})
}

func TestConfig_AppEnv(t *testing.T) {
	t.Setenv("DATABASE_DSN", "u:p@tcp(localhost:3306)/x")

	t.Run("default produksi", func(t *testing.T) {
		t.Setenv("APP_ENV", "")
		c, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if c.AppEnv != "produksi" {
			t.Fatalf("mau produksi, dapat %q", c.AppEnv)
		}
	})

	for _, env := range []string{"dev", "produksi"} {
		t.Run(env, func(t *testing.T) {
			t.Setenv("APP_ENV", env)
			c, err := Load()
			if err != nil {
				t.Fatal(err)
			}
			if c.AppEnv != env {
				t.Fatalf("mau %q, dapat %q", env, c.AppEnv)
			}
		})
	}

	t.Run("tidak sah", func(t *testing.T) {
		t.Setenv("APP_ENV", "staging")
		if _, err := Load(); err == nil {
			t.Fatal("harus error untuk APP_ENV tidak sah")
		}
	})
}
