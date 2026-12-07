// Package config membaca konfigurasi dari environment variable.
package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Addr         string
	DatabaseDSN  string
	CookieSecure bool // G-032: false untuk ujian lewat LAN HTTP
	TrustProxy   bool // G-032: false; jangan percaya X-Forwarded-For
	AutoMigrate  bool
	LogLevel     slog.Level
	AppEnv       string
}

func Load() (Config, error) {
	c := Config{
		Addr:        env("ADDR", ":8080"),
		DatabaseDSN: os.Getenv("DATABASE_DSN"),
	}
	var err error
	if c.CookieSecure, err = envBool("COOKIE_SECURE", false); err != nil {
		return c, err
	}
	if c.TrustProxy, err = envBool("TRUST_PROXY", false); err != nil {
		return c, err
	}
	if c.AutoMigrate, err = envBool("AUTO_MIGRATE", true); err != nil {
		return c, err
	}
	if c.LogLevel, err = envLogLevel("LOG_LEVEL", slog.LevelInfo); err != nil {
		return c, err
	}
	if c.AppEnv, err = envAppEnv("APP_ENV", "produksi"); err != nil {
		return c, err
	}
	if c.DatabaseDSN == "" {
		return c, fmt.Errorf("DATABASE_DSN wajib diisi")
	}
	return c, nil
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envBool(key string, def bool) (bool, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s: nilai boolean tidak sah %q", key, v)
	}
	return b, nil
}

func envLogLevel(key string, def slog.Level) (slog.Level, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	switch strings.ToLower(v) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("%s: nilai level log tidak sah %q", key, v)
	}
}

func envAppEnv(key, def string) (string, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	switch v {
	case "dev", "produksi":
		return v, nil
	default:
		return "", fmt.Errorf("%s: nilai APP_ENV tidak sah %q (harus dev atau produksi)", key, v)
	}
}
