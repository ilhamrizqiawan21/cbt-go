package db_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"cbt-go/internal/db"
	"cbt-go/internal/testdb"
)

func TestDalamTx_CommitSaatSukses(t *testing.T) {
	conn := testdb.Baru(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := db.DalamTx(ctx, conn, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO pengaturan (kunci, nilai) VALUES (?, ?)`, "tx_sukses", "ok")
		return err
	})
	if err != nil {
		t.Fatalf("DalamTx gagal: %v", err)
	}

	var nilai string
	if err := conn.QueryRowContext(ctx, `SELECT nilai FROM pengaturan WHERE kunci = ?`, "tx_sukses").Scan(&nilai); err != nil {
		t.Fatalf("baris seharusnya tersimpan setelah commit: %v", err)
	}
	if nilai != "ok" {
		t.Fatalf("nilai = %q, ingin %q", nilai, "ok")
	}
}

func TestDalamTx_RollbackSaatError(t *testing.T) {
	conn := testdb.Baru(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	errSentinel := errors.New("gagal bisnis")
	err := db.DalamTx(ctx, conn, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO pengaturan (kunci, nilai) VALUES (?, ?)`, "tx_err", "batal"); err != nil {
			return err
		}
		return errSentinel
	})
	if !errors.Is(err, errSentinel) {
		t.Fatalf("error = %v, ingin errors.Is(..., errSentinel)", err)
	}

	var jumlah int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM pengaturan WHERE kunci = ?`, "tx_err").Scan(&jumlah); err != nil {
		t.Fatalf("cek count: %v", err)
	}
	if jumlah != 0 {
		t.Fatalf("jumlah = %d, ingin 0 setelah rollback", jumlah)
	}
}

func TestDalamTx_RollbackSaatPanic(t *testing.T) {
	conn := testdb.Baru(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	const nilaiPanic = "ledakan-uji"
	var tertangkap any

	func() {
		defer func() {
			tertangkap = recover()
		}()
		_ = db.DalamTx(ctx, conn, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, `INSERT INTO pengaturan (kunci, nilai) VALUES (?, ?)`, "tx_panic", "batal"); err != nil {
				return err
			}
			panic(nilaiPanic)
		})
	}()

	if tertangkap != nilaiPanic {
		t.Fatalf("panic tertangkap = %v, ingin %v", tertangkap, nilaiPanic)
	}

	var jumlah int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM pengaturan WHERE kunci = ?`, "tx_panic").Scan(&jumlah); err != nil {
		t.Fatalf("cek count: %v", err)
	}
	if jumlah != 0 {
		t.Fatalf("jumlah = %d, ingin 0 setelah rollback panic", jumlah)
	}
}
