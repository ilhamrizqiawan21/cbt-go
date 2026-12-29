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

func TestMigrasi_PulihSetelahDDL(t *testing.T) {
	conn := testdb.Baru(t)
	ctx := context.Background()
	// Bentuk keadaan setelah DDL commit tetapi proses berhenti sebelum mencatat migrasi.
	if _, err := conn.ExecContext(ctx, "DELETE FROM schema_migrations WHERE versi IN (?,?,?,?,?,?)",
		"00010_pin_mapel.sql", "00011_hapus_pin_siswa.sql", "00012_bank_soal.sql", "00014_sesi_jejak_perangkat.sql", "00015_riwayat_peserta_ujian.sql", "00016_ruang.sql"); err != nil {
		t.Fatal(err)
	}
	selesai := make(chan error, 2)
	for range 2 {
		go func() { selesai <- db.Migrate(ctx, conn) }()
	}
	for range 2 {
		if err := <-selesai; err != nil {
			t.Errorf("migrasi tidak dapat dilanjutkan: %v", err)
		}
	}
}

func TestMigrasi_TolakSkemaParsialYangMenyimpang(t *testing.T) {
	conn := testdb.Baru(t)
	ctx := context.Background()
	if _, err := conn.ExecContext(ctx, "DELETE FROM schema_migrations WHERE versi = ?", "00014_sesi_jejak_perangkat.sql"); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(ctx, "ALTER TABLE sesi_ujian DROP COLUMN putus_terlama_detik"); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, conn); err == nil {
		t.Fatal("versi tercatat walau hanya sebagian kolom tersedia")
	}
}

func TestMigrasi_NomorPesertaDataLama(t *testing.T) {
	conn := testdb.Baru(t)
	ctx := context.Background()

	// Pulihkan bentuk tabel sebelum 00021 pada database uji yang baru dibuat.
	for _, q := range []string{
		"DROP INDEX uq_siswa_nomor_peserta ON siswa",
		"ALTER TABLE siswa DROP COLUMN nomor_peserta",
		"DELETE FROM schema_migrations WHERE versi IN ('00021_nomor_peserta.sql', '00022_nomor_peserta_unik.sql')",
		"INSERT INTO kelas (id, nama, tingkat) VALUES (1, '7A', 7)",
		"INSERT INTO siswa (nis, nama, kelas_id) VALUES ('0012', 'Siswa Uji', 1)",
	} {
		if _, err := conn.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Migrate(ctx, conn); err != nil {
		t.Fatal(err)
	}

	var nis, nomor string
	err := conn.QueryRowContext(ctx, "SELECT nis, nomor_peserta FROM siswa WHERE nis = ?", "0012").Scan(&nis, &nomor)
	if err != nil || nis != "0012" || nomor != "" {
		t.Fatalf("NIS atau nomor peserta tidak sesuai: %q, %q, %v", nis, nomor, err)
	}
}
