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

func TestConfig_BuktiAplikasi(t *testing.T) {
	t.Setenv("DATABASE_DSN", "u:p@tcp(localhost:3306)/x")
	t.Setenv("BUKTI_APLIKASI", "")
	t.Setenv("APK_SIDIK", "")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.DirektoriAPK != "./data/apk" {
		t.Fatalf("APK_DIR bawaan = %q", c.DirektoriAPK)
	}
	if c.BuktiAplikasi != BuktiWajib || c.SidikAPK != nil {
		t.Fatalf("default = %q %v, ingin wajib tanpa sidik tambahan", c.BuktiAplikasi, c.SidikAPK)
	}
	t.Setenv("BUKTI_APLIKASI", "ua")
	t.Setenv("APK_SIDIK", "FD:04:CC:61:45:AA:C6:51:7A:D7:72:C2:16:3B:F1:FB:8C:FC:A1:27:78:A4:F8:70:E0:1B:05:E6:46:6E:D9:EE, 51ba1ccf5ece70b6842e2c8d29708b3a710232aa3108f8763f8ccd6b999496c8")
	if c, err = Load(); err != nil {
		t.Fatal(err)
	}
	if c.BuktiAplikasi != BuktiUA || len(c.SidikAPK) != 2 || c.SidikAPK[0] != "fd04cc6145aac6517ad772c2163bf1fb8cfca12778a4f870e01b05e6466ed9ee" {
		t.Fatalf("dapat %q %v", c.BuktiAplikasi, c.SidikAPK)
	}
	t.Setenv("BUKTI_APLIKASI", "bebas")
	t.Setenv("APK_SIDIK", "")
	if c, err = Load(); err != nil || c.BuktiAplikasi != BuktiBebas {
		t.Fatalf("bebas: dapat %q err=%v", c.BuktiAplikasi, err)
	}
	for k, v := range map[string]string{"BUKTI_APLIKASI": "longgar", "APK_SIDIK": "abc"} {
		t.Run(k, func(t *testing.T) {
			t.Setenv(k, v)
			if _, err := Load(); err == nil {
				t.Fatalf("%s=%q harus ditolak", k, v)
			}
		})
	}
}

func TestConfig_AddrLaptop(t *testing.T) {
	t.Setenv("DATABASE_DSN", "u:p@tcp(localhost:3306)/x")
	kasus := []struct {
		nama, addr, laptop string
		galat              bool
	}{
		{"kosong = mati", "", "", false},
		{"port lain", ":8080", ":8081", false},
		{"IP lain port sama", "192.168.1.18:8080", "192.168.1.19:8080", false},
		{"sama persis", ":8080", ":8080", true},
		{"sama dengan ADDR bawaan", "", ":8080", true},
		{"semua alamat bentrok port", ":8080", "192.168.1.19:8080", true},
		{"tanpa port", "", "192.168.1.19", true},
		{"port bukan angka", "", ":laptop", true},
		{"port di luar batas", "", ":70000", true},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			t.Setenv("ADDR", k.addr)
			t.Setenv("ADDR_LAPTOP", k.laptop)
			c, err := Load()
			if (err != nil) != k.galat {
				t.Fatalf("err=%v, mau galat=%v", err, k.galat)
			}
			if err == nil && c.AddrLaptop != k.laptop {
				t.Fatalf("AddrLaptop=%q, mau %q", c.AddrLaptop, k.laptop)
			}
		})
	}
}

func TestConfig_BobotSoal(t *testing.T) {
	t.Setenv("DATABASE_DSN", "u:p@tcp(localhost:3306)/x")
	for _, k := range []struct{ env, ingin string }{{"", BobotGuru}, {"guru", BobotGuru}, {"admin", BobotAdmin}} {
		t.Setenv("BOBOT_SOAL", k.env)
		c, err := Load()
		if err != nil || c.BobotSoal != k.ingin {
			t.Fatalf("BOBOT_SOAL=%q: dapat %q err=%v, ingin %q", k.env, c.BobotSoal, err, k.ingin)
		}
	}
	t.Setenv("BOBOT_SOAL", "mapel")
	if _, err := Load(); err == nil {
		t.Fatal("BOBOT_SOAL=mapel harus ditolak")
	}
}
