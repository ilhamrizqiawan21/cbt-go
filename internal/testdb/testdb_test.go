package testdb

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"

	"cbt-go/internal/db"
)

func TestTestDB_ZonaWaktu(t *testing.T) {
	conn := Baru(t)

	var tz string
	if err := conn.QueryRow(`SELECT @@session.time_zone`).Scan(&tz); err != nil {
		t.Fatalf("gagal cek zona waktu sesi: %v", err)
	}
	if tz != "+07:00" {
		t.Fatalf("zona waktu sesi harus +07:00, dapat %q", tz)
	}
}

func TestTestDB_DibersihkanSetelahTes(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		if os.Getenv("CI") != "" || os.Getenv("CBT_WAJIB_DB") == "1" {
			t.Fatal("TEST_DATABASE_DSN kosong padahal CI atau CBT_WAJIB_DB=1 aktif")
		}
		t.Skip("TEST_DATABASE_DSN kosong: tes [DB] dilewati")
	}

	var namaDB string
	t.Run("sementara", func(t *testing.T) {
		conn := Baru(t)
		if err := conn.QueryRow(`SELECT DATABASE()`).Scan(&namaDB); err != nil {
			t.Fatalf("gagal ambil nama DB sementara: %v", err)
		}
		if namaDB == "" {
			t.Fatal("nama DB sementara tidak boleh kosong")
		}
	})

	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("gagal parse TEST_DATABASE_DSN: %v", err)
	}
	cfg.DBName = ""

	adminConn, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatalf("gagal buka koneksi terpisah: %v", err)
	}
	defer adminConn.Close()

	var ada int
	err = adminConn.QueryRow(`SELECT COUNT(*) FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?`, namaDB).Scan(&ada)
	if err != nil {
		t.Fatalf("gagal cek information_schema.SCHEMATA: %v", err)
	}
	if ada != 0 {
		t.Fatalf("database sementara %q masih ada setelah cleanup", namaDB)
	}
}

func TestBaruDSN(t *testing.T) {
	conn, dsn := BaruDSN(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.ParseTime || cfg.Loc.String() != "Asia/Jakarta" || cfg.Params["time_zone"] != "'+07:00'" {
		t.Fatalf("konfigurasi DSN tidak sesuai")
	}
	var nama string
	if err := conn.QueryRowContext(ctx, "SELECT DATABASE()").Scan(&nama); err != nil {
		t.Fatal(err)
	}
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	ulang, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := ulang.Close(); err != nil {
			t.Error(err)
		}
	})
	var nama2, zona string
	var n int
	if err := ulang.QueryRowContext(ctx, "SELECT DATABASE(), @@session.time_zone").Scan(&nama2, &zona); err != nil {
		t.Fatal(err)
	}
	if err := ulang.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if nama != nama2 || zona != "+07:00" || n == 0 {
		t.Fatalf("database=%s/%s zona=%s migrasi=%d", nama, nama2, zona, n)
	}
}
