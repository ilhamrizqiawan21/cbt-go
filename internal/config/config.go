// Package config membaca konfigurasi dari environment variable.
package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Addr         string
	DatabaseDSN  string
	CookieSecure bool // G-032: false untuk ujian lewat LAN HTTP
	TrustProxy   bool // G-032: false; jangan percaya X-Forwarded-For
	AutoMigrate  bool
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
