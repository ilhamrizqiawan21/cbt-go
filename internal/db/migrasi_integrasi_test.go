package db_test

import (
	"context"
	"testing"
	"time"

	"cbt-go/internal/db"
	"cbt-go/internal/testdb"
)

func TestMigrasi_Integrasi(t *testing.T) {
	conn := testdb.Baru(t)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	tabelWajib := []string{
		"pengguna",
		"kelas",
		"siswa",
		"mapel",
		"guru_mapel",
		"sesi_login",
		"ujian",
		"ujian_kelas",
		"soal",
		"sesi_ujian",
		"jawaban",
		"nilai_essay",
		"pelanggaran",
		"buka_kunci",
		"log_aktivitas",
		"pengaturan",
	}

	rows, err := conn.QueryContext(ctx, `SELECT TABLE_NAME FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE()`)
	if err != nil {
		t.Fatalf("gagal daftar tabel: %v", err)
	}
	defer rows.Close()

	ada := make(map[string]bool)
	for rows.Next() {
		var nama string
		if err := rows.Scan(&nama); err != nil {
			t.Fatalf("gagal scan nama tabel: %v", err)
		}
		ada[nama] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("error iterasi tabel: %v", err)
	}

	for _, tbl := range tabelWajib {
		if !ada[tbl] {
			t.Fatalf("tabel wajib %q tidak ditemukan setelah migrasi", tbl)
		}
	}

	// Jalankan Migrate kedua kali untuk memastikan idempoten.
	if err := db.Migrate(ctx, conn); err != nil {
		t.Fatalf("Migrate kedua gagal: %v", err)
	}

	var total, unik int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*), COUNT(DISTINCT versi) FROM schema_migrations`).Scan(&total, &unik); err != nil {
		t.Fatalf("gagal cek schema_migrations: %v", err)
	}
	if total == 0 || total != unik {
		t.Fatalf("schema_migrations tidak idempoten: total=%d unik=%d", total, unik)
	}
}
