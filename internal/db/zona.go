package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// ErrZonaWaktu menandakan zona waktu sesi MySQL bukan +07:00.
var ErrZonaWaktu = errors.New("db: zona waktu sesi bukan +07:00")

// CekZonaWaktu membaca SELECT @@session.time_zone pada satu koneksi pool.
// Nilai "+07:00" -> nil. Nilai lain -> fmt.Errorf("%w: didapat %q (tambahkan time_zone=%%27%%2B07%%3A00%%27 ke DSN)", ErrZonaWaktu, nilai).
// Gagal query -> fmt.Errorf("db: cek zona waktu: %w", err).
func CekZonaWaktu(ctx context.Context, conn *sql.DB) error {
	var nilai string
	if err := conn.QueryRowContext(ctx, `SELECT @@session.time_zone`).Scan(&nilai); err != nil {
		return fmt.Errorf("db: cek zona waktu: %w", err)
	}
	if nilai != "+07:00" {
		return fmt.Errorf("%w: didapat %q (tambahkan time_zone=%%27%%2B07%%3A00%%27 ke DSN)", ErrZonaWaktu, nilai)
	}
	return nil
}
