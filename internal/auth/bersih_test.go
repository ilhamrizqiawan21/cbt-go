package auth_test

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/db"
	"cbt-go/internal/testdb"
)

func siapkanPenggunaSesiTes(t *testing.T, conn *sql.DB) uint64 {
	t.Helper()
	res, err := conn.Exec(`INSERT INTO pengguna (username, password_hash, nama, peran) VALUES ('pembersih', 'x', 'Pembersih', 'admin')`)
	if err != nil {
		t.Fatalf("buat pengguna tes: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("ambil id pengguna tes: %v", err)
	}
	return uint64(id)
}

func TestBersihkanSesi_HanyaKedaluwarsa(t *testing.T) {
	conn := testdb.Baru(t)
	uid := siapkanPenggunaSesiTes(t, conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for i := range 3 {
		if _, err := conn.ExecContext(ctx,
			`INSERT INTO sesi_login (token_hash, pengguna_id, kedaluwarsa) VALUES (?, ?, NOW() - INTERVAL 1 MINUTE)`,
			fmt.Sprintf("exp-%060d", i), uid,
		); err != nil {
			t.Fatalf("insert sesi kedaluwarsa: %v", err)
		}
	}
	for i := range 2 {
		if _, err := conn.ExecContext(ctx,
			`INSERT INTO sesi_login (token_hash, pengguna_id, kedaluwarsa) VALUES (?, ?, NOW() + INTERVAL 1 HOUR)`,
			fmt.Sprintf("ok-%061d", i), uid,
		); err != nil {
			t.Fatalf("insert sesi sah: %v", err)
		}
	}

	terhapus, err := auth.BersihkanSesi(ctx, conn)
	if err != nil {
		t.Fatalf("BersihkanSesi gagal: %v", err)
	}
	if terhapus != 3 {
		t.Fatalf("terhapus = %d, harap 3", terhapus)
	}

	var sisa int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM sesi_login`).Scan(&sisa); err != nil {
		t.Fatalf("hitung sisa sesi_login: %v", err)
	}
	if sisa != 2 {
		t.Fatalf("sisa = %d, harap 2", sisa)
	}
}

func TestBersihkanSesi_Batch(t *testing.T) {
	conn := testdb.Baru(t)
	uid := siapkanPenggunaSesiTes(t, conn)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	total := auth.BatasHapusSesi + 5
	if err := db.DalamTx(ctx, conn, func(tx *sql.Tx) error {
		stmt, err := tx.PrepareContext(ctx, `INSERT INTO sesi_login (token_hash, pengguna_id, kedaluwarsa) VALUES (?, ?, NOW() - INTERVAL 1 MINUTE)`)
		if err != nil {
			return err
		}
		defer stmt.Close()
		for i := range total {
			if _, err := stmt.ExecContext(ctx, fmt.Sprintf("batch-%058d", i), uid); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("tanam %d sesi kedaluwarsa: %v", total, err)
	}

	terhapus, err := auth.BersihkanSesi(ctx, conn)
	if err != nil {
		t.Fatalf("BersihkanSesi gagal: %v", err)
	}
	if terhapus != int64(total) {
		t.Fatalf("terhapus = %d, harap %d", terhapus, total)
	}

	var sisa int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM sesi_login`).Scan(&sisa); err != nil {
		t.Fatalf("hitung sisa sesi_login: %v", err)
	}
	if sisa != 0 {
		t.Fatalf("sisa = %d, harap 0", sisa)
	}
}

func TestJalankanPembersihSesi_BerhentiSaatCtxSelesai(t *testing.T) {
	conn := testdb.Baru(t)
	uid := siapkanPenggunaSesiTes(t, conn)
	if _, err := conn.Exec(
		`INSERT INTO sesi_login (token_hash, pengguna_id, kedaluwarsa) VALUES (?, ?, NOW() - INTERVAL 1 MINUTE)`,
		fmt.Sprintf("job-%060d", 1), uid,
	); err != nil {
		t.Fatalf("tanam sesi kedaluwarsa: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	selesai := make(chan struct{})
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	go func() {
		auth.JalankanPembersihSesi(ctx, conn, 10*time.Millisecond, log)
		close(selesai)
	}()

	// Tunggu sebentar agar pembersihan awal berjalan sebelum membatalkan context.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		var sisa int
		if err := conn.QueryRow(`SELECT COUNT(*) FROM sesi_login`).Scan(&sisa); err == nil && sisa == 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	cancel()

	select {
	case <-selesai:
	case <-time.After(1 * time.Second):
		t.Fatal("JalankanPembersihSesi tidak berhenti dalam 1 detik setelah ctx dibatalkan")
	}

	var sisa int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM sesi_login`).Scan(&sisa); err != nil {
		t.Fatalf("hitung sisa sesi_login: %v", err)
	}
	if sisa != 0 {
		t.Fatalf("sisa = %d, harap 0", sisa)
	}
}
