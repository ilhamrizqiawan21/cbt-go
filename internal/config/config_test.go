package config

import "testing"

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
	if c.CookieSecure || c.TrustProxy {
		t.Fatalf("default G-032 harus COOKIE_SECURE=false, TRUST_PROXY=false; dapat %+v", c)
	}
}

func TestLoad_BoolTidakSah(t *testing.T) {
	t.Setenv("DATABASE_DSN", "x")
	t.Setenv("COOKIE_SECURE", "mungkin")
	if _, err := Load(); err == nil {
		t.Fatal("harus error untuk boolean tidak sah")
	}
}
