// Package config membaca konfigurasi dari environment variable.
package config

import (
	"encoding/hex"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Addr         string
	UploadDir    string
	DatabaseDSN  string
	CookieSecure bool // G-032: false untuk ujian lewat LAN HTTP
	AutoMigrate  bool
	// AddrLaptop (G-135): alamat khusus laptop sekolah; kosong = mati.
	AddrLaptop string
	LogLevel   slog.Level
	AppEnv     string
	// BuktiAplikasi (EB-07, G-127): "wajib" = setiap siswa wajib APK sekolah yang lolos
	// key attestation untuk mengerjakan ujian; "ua" = perilaku EB-03 (hanya HP, dikenali dari
	// User-Agent; laptop boleh browser); "bebas" (G-142) = tanpa gerbang aplikasi, browser apa
	// pun boleh ujian. Default wajib.
	BuktiAplikasi string
	// SidikAPK: SHA-256 sertifikat penanda tangan APK yang diterima (hex huruf kecil).
	// Kosong = hanya kunci rilis (perangkat.SidikAPKRilis), diisi main.go.
	SidikAPK []string
	// DirektoriAPK (EB-04): folder berkas cbt-ujian-<versi>.apk yang dibagikan di /unduh/aplikasi.
	DirektoriAPK string
	// BobotSoal (G-143): "guru" = guru mengisi bobot tiap soal (bawaan); "admin" = admin
	// menetapkan poin per tipe soal untuk tiap mapel dan guru tidak mengisi bobot.
	BobotSoal string
}

const (
	BuktiWajib = "wajib"
	BuktiUA    = "ua"
	BuktiBebas = "bebas"

	BobotGuru  = "guru"
	BobotAdmin = "admin"
)

func Load() (Config, error) {
	c := Config{
		Addr:         env("ADDR", ":8080"),
		UploadDir:    env("UPLOAD_DIR", "./data/unggahan"),
		DirektoriAPK: env("APK_DIR", "./data/apk"),
		DatabaseDSN:  os.Getenv("DATABASE_DSN"),
	}
	var err error
	if c.AddrLaptop, err = envAddrLaptop("ADDR_LAPTOP", c.Addr); err != nil {
		return c, err
	}
	if c.CookieSecure, err = envBool("COOKIE_SECURE", false); err != nil {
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
	switch c.BuktiAplikasi = env("BUKTI_APLIKASI", BuktiWajib); c.BuktiAplikasi {
	case BuktiWajib, BuktiUA, BuktiBebas:
	default:
		return c, fmt.Errorf("BUKTI_APLIKASI: nilai tidak sah %q (harus wajib, ua, atau bebas)", c.BuktiAplikasi)
	}
	switch c.BobotSoal = env("BOBOT_SOAL", BobotGuru); c.BobotSoal {
	case BobotGuru, BobotAdmin:
	default:
		return c, fmt.Errorf("BOBOT_SOAL: nilai tidak sah %q (harus guru atau admin)", c.BobotSoal)
	}
	if c.SidikAPK, err = envSidik("APK_SIDIK"); err != nil {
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

// envAddrLaptop membaca alamat khusus laptop (G-135) dan menolak yang bentrok dengan ADDR.
func envAddrLaptop(key, addr string) (string, error) {
	v := os.Getenv(key)
	if v == "" {
		return "", nil
	}
	host, port, err := net.SplitHostPort(v)
	if err != nil {
		return "", fmt.Errorf("%s: alamat tidak sah %q (contoh :8081)", key, v)
	}
	if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
		return "", fmt.Errorf("%s: port tidak sah %q", key, port)
	}
	hostUtama, portUtama, err := net.SplitHostPort(addr)
	if err != nil {
		return "", fmt.Errorf("ADDR: alamat tidak sah %q", addr)
	}
	if port == portUtama && (host == hostUtama || semuaAlamat(host) || semuaAlamat(hostUtama)) {
		return "", fmt.Errorf("%s: %q bentrok dengan ADDR %q", key, v, addr)
	}
	return v, nil
}

func semuaAlamat(host string) bool {
	return host == "" || host == "0.0.0.0" || host == "::"
}

// envSidik membaca daftar SHA-256 hex dipisah koma (titik dua diabaikan, bentuk keytool).
func envSidik(key string) ([]string, error) {
	var out []string
	for _, bagian := range strings.Split(os.Getenv(key), ",") {
		s := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(bagian), ":", ""))
		if s == "" {
			continue
		}
		if _, err := hex.DecodeString(s); err != nil || len(s) != 64 {
			return nil, fmt.Errorf("%s: sidik SHA-256 tidak sah %q", key, bagian)
		}
		out = append(out, s)
	}
	return out, nil
}
