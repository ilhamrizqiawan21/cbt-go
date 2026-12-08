// Package testdb menyediakan database MySQL sementara per pengujian.
package testdb

import (
	"context"
	"crypto/rand"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"

	"cbt-go/internal/db"
)

// Baru membuat database sementara unik (cbt_test_<rand8>), menjalankan db.Migrate,
// dan mendaftarkan DROP DATABASE di t.Cleanup. Aman dipakai paralel antar paket.
func Baru(t testing.TB) *sql.DB {
	t.Helper()
	conn, _ := baru(t, nil)
	return conn
}

// BaruDSN mengembalikan DSN database sementara untuk membuka ulang koneksi.
// Koneksi tambahan wajib ditutup pemanggil sebelum cleanup database.
func BaruDSN(t testing.TB) (*sql.DB, string) {
	t.Helper()
	return baru(t, nil)
}

func baru(t testing.TB, h *Hitung) (*sql.DB, string) {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		if os.Getenv("CI") != "" || os.Getenv("CBT_WAJIB_DB") == "1" {
			t.Fatal("TEST_DATABASE_DSN kosong padahal CI atau CBT_WAJIB_DB=1 aktif")
		}
		t.Skip("TEST_DATABASE_DSN kosong: tes [DB] dilewati")
	}

	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_DSN: %v", err)
	}

	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	cfg.ParseTime = true
	cfg.Loc = loc
	if cfg.Params == nil {
		cfg.Params = make(map[string]string)
	}
	cfg.Params["time_zone"] = "'+07:00'"

	namaDB := namaSementara(t)

	adminCfg := cfg.Clone()
	adminCfg.DBName = ""
	adminDSN := adminCfg.FormatDSN()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	adminConn, err := db.Open(ctx, adminDSN)
	if err != nil {
		t.Fatalf("buka koneksi admin MySQL: %v", err)
	}
	if _, err := adminConn.ExecContext(ctx, fmt.Sprintf(
		"CREATE DATABASE `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci",
		namaDB,
	)); err != nil {
		adminConn.Close()
		t.Fatalf("buat database sementara %s: %v", namaDB, err)
	}
	adminConn.Close()

	cfg.DBName = namaDB
	var conn *sql.DB
	if h == nil {
		conn, err = db.Open(ctx, cfg.FormatDSN())
	} else {
		var c driver.Connector
		c, err = mysql.NewConnector(cfg)
		if err == nil {
			conn, err = db.OpenConnector(ctx, &konektorHitung{Connector: c, h: h})
		}
	}
	if err != nil {
		hapusDatabase(t, adminDSN, namaDB)
		t.Fatalf("buka database sementara %s: %v", namaDB, err)
	}

	t.Cleanup(func() {
		conn.Close()
		hapusDatabase(t, adminDSN, namaDB)
	})

	if err := db.Migrate(ctx, conn); err != nil {
		t.Fatalf("migrasi database sementara %s: %v", namaDB, err)
	}

	return conn, cfg.FormatDSN()
}

func namaSementara(t testing.TB) string {
	t.Helper()
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		t.Fatalf("acak nama db: %v", err)
	}
	return "cbt_test_" + hex.EncodeToString(b[:])
}

func hapusDatabase(t testing.TB, adminDSN, namaDB string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	adminConn, err := sql.Open("mysql", adminDSN)
	if err != nil {
		t.Errorf("buka koneksi cleanup %s: %v", namaDB, err)
		return
	}
	defer adminConn.Close()

	if _, err := adminConn.ExecContext(ctx, fmt.Sprintf("DROP DATABASE IF EXISTS `%s`", namaDB)); err != nil {
		t.Errorf("hapus database sementara %s: %v", namaDB, err)
	}
}
