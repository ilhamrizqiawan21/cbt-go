package db_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"cbt-go/internal/db"
	"cbt-go/internal/testdb"
)

func TestZona_NowDBSamaDenganApp(t *testing.T) {
	conn := testdb.Baru(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatalf("load Asia/Jakarta: %v", err)
	}

	var nowDB time.Time
	if err := conn.QueryRowContext(ctx, `SELECT NOW()`).Scan(&nowDB); err != nil {
		t.Fatalf("query NOW(): %v", err)
	}
	nowApp := time.Now().In(jakarta)

	if nowDB.Location().String() != jakarta.String() {
		t.Fatalf("lokasi hasil scan = %q, harap %q", nowDB.Location().String(), jakarta.String())
	}

	selisih := nowApp.Sub(nowDB)
	if selisih < 0 {
		selisih = -selisih
	}
	if selisih >= 2*time.Second {
		t.Fatalf("selisih NOW() DB (%v) dan app (%v) = %v, harap < 2s", nowDB, nowApp, selisih)
	}
}

func TestZona_DatetimeBacaUlangJakarta(t *testing.T) {
	conn := testdb.Baru(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	c, err := conn.Conn(ctx)
	if err != nil {
		t.Fatalf("ambil koneksi tunggal: %v", err)
	}
	defer c.Close()

	if _, err := c.ExecContext(ctx, `CREATE TEMPORARY TABLE uji_zona_dt (waktu DATETIME NOT NULL)`); err != nil {
		t.Fatalf("buat tabel sementara: %v", err)
	}
	if _, err := c.ExecContext(ctx, `INSERT INTO uji_zona_dt (waktu) VALUES ('2026-01-02 08:30:00')`); err != nil {
		t.Fatalf("insert datetime: %v", err)
	}

	var hasil time.Time
	if err := c.QueryRowContext(ctx, `SELECT waktu FROM uji_zona_dt`).Scan(&hasil); err != nil {
		t.Fatalf("scan datetime: %v", err)
	}

	if hasil.Location().String() != "Asia/Jakarta" {
		t.Fatalf("lokasi hasil scan = %q, harap Asia/Jakarta", hasil.Location().String())
	}
	if hasil.Year() != 2026 || hasil.Month() != time.January || hasil.Day() != 2 ||
		hasil.Hour() != 8 || hasil.Minute() != 30 || hasil.Second() != 0 {
		t.Fatalf("waktu hasil scan = %v, harap 2026-01-02 08:30:00 +0700", hasil)
	}
}

func TestCekZonaWaktu_Lulus(t *testing.T) {
	conn := testdb.Baru(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.CekZonaWaktu(ctx, conn); err != nil {
		t.Fatalf("CekZonaWaktu gagal pada koneksi testdb: %v", err)
	}
}

func TestCekZonaWaktu_Tolak(t *testing.T) {
	conn := testdb.Baru(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn.SetMaxOpenConns(1)
	if _, err := conn.ExecContext(ctx, `SET SESSION time_zone = '+00:00'`); err != nil {
		t.Fatalf("set session time_zone: %v", err)
	}

	err := db.CekZonaWaktu(ctx, conn)
	if !errors.Is(err, db.ErrZonaWaktu) {
		t.Fatalf("CekZonaWaktu = %v, harap errors.Is(..., db.ErrZonaWaktu)", err)
	}
}
