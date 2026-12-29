package laporan_test

import (
	"context"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/laporan"
	"cbt-go/internal/testdb"
)

func TestRingkasanSekolah(t *testing.T) {
	conn := testdb.Baru(t)
	lay := laporan.Baru(conn, akses.Baru(conn))
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	resK, err := conn.ExecContext(ctx, `INSERT INTO kelas (nama, tingkat) VALUES ('VII A', 7)`)
	if err != nil {
		t.Fatal(err)
	}
	kelasID, _ := resK.LastInsertId()

	// 2 aktif L, 1 aktif P, 1 nonaktif L, 1 lulus P
	for _, q := range []string{
		`INSERT INTO siswa (nis, nomor_peserta, nama, jenis_kelamin, kelas_id, aktif) VALUES ('S1', 'NP1', 'Andi', 'L', ?, 1)`,
		`INSERT INTO siswa (nis, nomor_peserta, nama, jenis_kelamin, kelas_id, aktif) VALUES ('S2', 'NP2', 'Budi', 'L', ?, 1)`,
		`INSERT INTO siswa (nis, nomor_peserta, nama, jenis_kelamin, kelas_id, aktif) VALUES ('S3', 'NP3', 'Citra', 'P', ?, 1)`,
		`INSERT INTO siswa (nis, nomor_peserta, nama, jenis_kelamin, kelas_id, aktif) VALUES ('S4', 'NP4', 'Dedi', 'L', ?, 0)`,
		`INSERT INTO siswa (nis, nomor_peserta, nama, jenis_kelamin, kelas_id, aktif, lulus_pada) VALUES ('S5', 'NP5', 'Eka', 'P', ?, 0, NOW())`,
	} {
		if _, err := conn.ExecContext(ctx, q, kelasID); err != nil {
			t.Fatal(err)
		}
	}

	// Buat 1 ujian + sesi + 2 pelanggaran hari ini + 1 pelanggaran kemarin
	resM, err := conn.ExecContext(ctx, `INSERT INTO mapel (kode, nama) VALUES ('MTK', 'Matematika')`)
	if err != nil {
		t.Fatal(err)
	}
	mapelID, _ := resM.LastInsertId()
	resP, err := conn.ExecContext(ctx, `INSERT INTO pengguna (username, nama, password_hash, peran) VALUES ('adm_rs', 'Admin', 'hash', 'admin')`)
	if err != nil {
		t.Fatal(err)
	}
	admID, _ := resP.LastInsertId()
	resU, err := conn.ExecContext(ctx, `INSERT INTO ujian (judul, mapel_id, durasi_menit, mulai, selesai, guru_id) VALUES ('PTS', ?, 60, NOW() - INTERVAL 1 HOUR, NOW() + INTERVAL 1 HOUR, ?)`, mapelID, admID)
	if err != nil {
		t.Fatal(err)
	}
	ujianID, _ := resU.LastInsertId()
	var siswa1 uint64
	if err := conn.QueryRowContext(ctx, `SELECT id FROM siswa WHERE nis = 'S1'`).Scan(&siswa1); err != nil {
		t.Fatal(err)
	}
	resS, err := conn.ExecContext(ctx, `INSERT INTO sesi_ujian (ujian_id, siswa_id, status, seed_acak) VALUES (?, ?, 'sedang_ujian', 1)`, ujianID, siswa1)
	if err != nil {
		t.Fatal(err)
	}
	sesiID, _ := resS.LastInsertId()
	if _, err := conn.ExecContext(ctx, `INSERT INTO pelanggaran (sesi_id, jenis, dicatat_pada) VALUES (?, 'pindah_tab', NOW()), (?, 'keluar_layar_penuh', NOW()), (?, 'pindah_tab', NOW() - INTERVAL 2 DAY)`, sesiID, sesiID, sesiID); err != nil {
		t.Fatal(err)
	}

	rs, err := lay.RingkasanSekolah(ctx)
	if err != nil {
		t.Fatalf("RingkasanSekolah: %v", err)
	}
	if rs.SiswaTotal != 5 || rs.SiswaAktif != 3 || rs.SiswaLaki != 2 || rs.SiswaPerempuan != 1 {
		t.Fatalf("ringkasan siswa salah: %+v", rs)
	}
	if rs.PelanggaranHariIni != 2 {
		t.Fatalf("PelanggaranHariIni=%d, harap 2", rs.PelanggaranHariIni)
	}
}
