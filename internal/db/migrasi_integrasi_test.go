package db_test

import (
	"context"
	"strings"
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
	// 00016 tidak ikut: ruang diubah lagi oleh 00025, padahal pemulihan CREATE membandingkan
	// tabel dengan bentuk tepat setelah migrasinya. Keadaan itu tidak terjadi di lapangan karena
	// 00025 baru berjalan setelah 00016 tercatat.
	versi := []any{
		"00010_pin_mapel.sql", "00011_hapus_pin_siswa.sql", "00012_bank_soal.sql", "00014_sesi_jejak_perangkat.sql",
		"00015_riwayat_peserta_ujian.sql", "00017_sesi_login_bukti_aplikasi.sql", "00018_mapel_bobot.sql",
		"00019_verifikasi_soal.sql", "00020_huruf_opsi.sql", "00021_nomor_peserta.sql", "00022_nomor_peserta_unik.sql",
		"00023_jenis_kelamin.sql", "00024_pengawas_ruang.sql", "00025_ruang_sisi.sql",
	}
	ph := strings.TrimSuffix(strings.Repeat("?,", len(versi)), ",")
	if _, err := conn.ExecContext(ctx, "DELETE FROM schema_migrations WHERE versi IN ("+ph+")", versi...); err != nil {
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
