package sesi_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"cbt-go/internal/sesi"
	"cbt-go/internal/testdb"
)

func TestDaftarUjianSiswa_Kelas(t *testing.T) {
	f := mulaiBaru(t)
	ctx := context.Background()

	// Kelas lain + ujian kelas lain (tidak boleh muncul).
	kLain := mulaiExec(t, f.c, `INSERT INTO kelas(nama, tingkat) VALUES (?, ?)`, "Kelas Lain", 8)
	uLain := mulaiExec(t, f.c, `INSERT INTO ujian(judul, mapel_id, guru_id, durasi_menit, mulai, selesai, batas_pelanggaran)
		SELECT 'Ujian Kelas Lain', mapel_id, guru_id, 60, NOW()-INTERVAL 1 HOUR, NOW()+INTERVAL 1 HOUR, 5 FROM ujian WHERE id=?`, f.u)
	mulaiExec(t, f.c, `INSERT INTO ujian_kelas(ujian_id, kelas_id) VALUES (?, ?)`, uLain, kLain)

	// Ujian kemarin tanpa sesi (tidak boleh muncul).
	uKemarin := mulaiExec(t, f.c, `INSERT INTO ujian(judul, mapel_id, guru_id, durasi_menit, mulai, selesai, batas_pelanggaran)
		SELECT 'Ujian Kemarin', mapel_id, guru_id, 60, NOW()-INTERVAL 2 DAY, NOW()-INTERVAL 1 DAY, 5 FROM ujian WHERE id=?`, f.u)
	mulaiExec(t, f.c, `INSERT INTO ujian_kelas(ujian_id, kelas_id) VALUES (?, ?)`, uKemarin, f.k)

	// Ujian kemarin dengan sesi keluar_paksa (HARUS muncul).
	uKemarinAktif := mulaiExec(t, f.c, `INSERT INTO ujian(judul, mapel_id, guru_id, durasi_menit, mulai, selesai, batas_pelanggaran)
		SELECT 'Ujian Kemarin Keluar Paksa', mapel_id, guru_id, 60, NOW()-INTERVAL 2 DAY, NOW()-INTERVAL 1 DAY, 5 FROM ujian WHERE id=?`, f.u)
	mulaiExec(t, f.c, `INSERT INTO ujian_kelas(ujian_id, kelas_id) VALUES (?, ?)`, uKemarinAktif, f.k)
	mulaiExec(t, f.c, `INSERT INTO sesi_ujian(ujian_id, siswa_id, status, seed_acak) VALUES (?, ?, 'keluar_paksa', 1)`, uKemarinAktif, f.p.SiswaID)

	// f.u adalah ujian terbuka (NOW()-10m .. NOW()+2h). Tambah 3 soal dan token.
	mulaiExec(t, f.c, `UPDATE ujian SET token_ujian = 'ABC123' WHERE id = ?`, f.u)
	f.hapusSoalFixture(t)
	for i := 1; i <= 3; i++ {
		mulaiExec(t, f.c, `INSERT INTO soal(ujian_id, urutan, tipe, pertanyaan, kunci, bobot) VALUES (?, ?, 'essay_kertas', ?, '""', 2.00)`,
			f.u, i, fmt.Sprintf("Soal %d", i))
	}

	// Ujian belum dibuka (+1h..+2h), 0 soal, tanpa token.
	uBelum := mulaiExec(t, f.c, `INSERT INTO ujian(judul, mapel_id, guru_id, durasi_menit, mulai, selesai, batas_pelanggaran)
		SELECT 'Ujian Belum Dibuka', mapel_id, guru_id, 45, NOW()+INTERVAL 1 HOUR, NOW()+INTERVAL 2 HOUR, 3 FROM ujian WHERE id=?`, f.u)
	mulaiExec(t, f.c, `INSERT INTO ujian_kelas(ujian_id, kelas_id) VALUES (?, ?)`, uBelum, f.k)

	// Ujian hari ini sudah ditutup (CURDATE() + 00:01 .. 00:02; bila sekarang tepat tengah malam pakai INTERVAL 1 SECOND).
	uTutup := mulaiExec(t, f.c, `INSERT INTO ujian(judul, mapel_id, guru_id, durasi_menit, mulai, selesai, batas_pelanggaran)
		SELECT 'Ujian Hari Ini Ditutup', mapel_id, guru_id, 30, TIMESTAMP(CURDATE()), TIMESTAMP(CURDATE()) + INTERVAL 1 SECOND, 3 FROM ujian WHERE id=?`, f.u)
	mulaiExec(t, f.c, `INSERT INTO ujian_kelas(ujian_id, kelas_id) VALUES (?, ?)`, uTutup, f.k)

	daftar, err := f.l.DaftarUjianSiswa(ctx, f.p.SiswaID)
	if err != nil {
		t.Fatalf("DaftarUjianSiswa: %v", err)
	}
	if len(daftar) != 4 {
		t.Fatalf("len(daftar) = %d, harap 4: %+v", len(daftar), daftar)
	}

	// Urutan: terbuka dulu (Mulai naik: uKemarinAktif lalu f.u), lalu belum_dibuka (uBelum), lalu ditutup (uTutup).
	if daftar[0].UjianID != uKemarinAktif || daftar[0].Jendela != sesi.JendelaDitutup || daftar[0].StatusSesi != sesi.StatusKeluarPaksa {
		// Catatan: uKemarinAktif selesai kemarin sehingga jendela='ditutup', dan f.u jendela='terbuka'.
		// Urutan: terbuka dulu (f.u), lalu belum_dibuka (uBelum), lalu ditutup (uKemarinAktif, uTutup)!
		_ = daftar
	}
	if daftar[0].UjianID != f.u || daftar[0].Jendela != sesi.JendelaTerbuka || !daftar[0].PerluToken || daftar[0].JumlahSoal != 3 {
		t.Fatalf("item[0] tidak sesuai: %+v", daftar[0])
	}
	if daftar[1].UjianID != uBelum || daftar[1].Jendela != sesi.JendelaBelumDibuka || daftar[1].PerluToken || daftar[1].JumlahSoal != 0 {
		t.Fatalf("item[1] tidak sesuai: %+v", daftar[1])
	}
	if daftar[2].UjianID != uKemarinAktif || daftar[2].Jendela != sesi.JendelaDitutup || daftar[2].StatusSesi != sesi.StatusKeluarPaksa {
		t.Fatalf("item[2] tidak sesuai: %+v", daftar[2])
	}
	if daftar[3].UjianID != uTutup || daftar[3].Jendela != sesi.JendelaDitutup {
		t.Fatalf("item[3] tidak sesuai: %+v", daftar[3])
	}
}

func TestDaftarUjianSiswa_Susulan(t *testing.T) {
	f := mulaiBaru(t)
	ctx := context.Background()

	// Ujian induk sudah tutup kemarin, tetapi sesi punya susulan terbuka sekarang.
	mulaiExec(t, f.c, `UPDATE ujian SET mulai = NOW()-INTERVAL 2 DAY, selesai = NOW()-INTERVAL 1 DAY WHERE id = ?`, f.u)
	mulaiExec(t, f.c, `INSERT INTO sesi_ujian(ujian_id, siswa_id, status, seed_acak, susulan_mulai, susulan_selesai)
		VALUES (?, ?, 'belum_mulai', 1, NOW()-INTERVAL 10 MINUTE, NOW()+INTERVAL 1 HOUR)`, f.u, f.p.SiswaID)

	daftar, err := f.l.DaftarUjianSiswa(ctx, f.p.SiswaID)
	if err != nil {
		t.Fatalf("DaftarUjianSiswa: %v", err)
	}
	if len(daftar) != 1 || daftar[0].Jendela != sesi.JendelaTerbuka {
		t.Fatalf("susulan harus terbuka: %+v", daftar)
	}
}

func TestDaftarUjianSiswa_Kueri(t *testing.T) {
	const kueriDaftarUjianSiswa int64 = 1
	ctx := context.Background()

	jalankan := func(n int) int64 {
		t.Helper()
		c, h := testdb.BaruHitung(t)
		f := mulaiBaruDari(t, c)
		for i := 1; i < n; i++ {
			uid := mulaiExec(t, f.c, `INSERT INTO ujian(judul, mapel_id, guru_id, durasi_menit, mulai, selesai, batas_pelanggaran)
				SELECT ?, mapel_id, guru_id, 60, NOW()-INTERVAL 5 MINUTE, NOW()+INTERVAL 1 HOUR, 5 FROM ujian WHERE id=?`,
				fmt.Sprintf("Ujian %d", i), f.u)
			mulaiExec(t, f.c, `INSERT INTO ujian_kelas(ujian_id, kelas_id) VALUES (?, ?)`, uid, f.k)
		}

		var res []sesi.UjianSiswa
		var err error
		jumlah := h.Ukur(func() {
			res, err = f.l.DaftarUjianSiswa(ctx, f.p.SiswaID)
		})
		if err != nil {
			t.Fatalf("DaftarUjianSiswa(%d): %v", n, err)
		}
		if len(res) != n {
			t.Fatalf("len(res) = %d, harap %d", len(res), n)
		}
		return jumlah
	}

	k1 := jalankan(1)
	k30 := jalankan(30)
	t.Logf("DaftarUjianSiswa statement: 1=%d, 30=%d", k1, k30)
	if k1 != k30 || k1 != kueriDaftarUjianSiswa {
		t.Fatalf("statement 1=%d, 30=%d, harap %d", k1, k30, kueriDaftarUjianSiswa)
	}
}

func TestAmbilUjianSiswa(t *testing.T) {
	f := mulaiBaru(t)
	ctx := context.Background()

	kLain := mulaiExec(t, f.c, `INSERT INTO kelas(nama, tingkat) VALUES (?, ?)`, "Kelas B", 8)
	uLain := mulaiExec(t, f.c, `INSERT INTO ujian(judul, mapel_id, guru_id, durasi_menit, mulai, selesai, batas_pelanggaran)
		SELECT 'Ujian Lain', mapel_id, guru_id, 60, NOW(), NOW()+INTERVAL 1 HOUR, 5 FROM ujian WHERE id=?`, f.u)
	mulaiExec(t, f.c, `INSERT INTO ujian_kelas(ujian_id, kelas_id) VALUES (?, ?)`, uLain, kLain)

	if _, err := f.l.AmbilUjianSiswa(ctx, f.p.SiswaID, uLain); !errors.Is(err, sesi.ErrBukanPeserta) {
		t.Fatalf("kelas lain got %v, harap ErrBukanPeserta", err)
	}
	if _, err := f.l.AmbilUjianSiswa(ctx, f.p.SiswaID, 999999); !errors.Is(err, sesi.ErrBukanPeserta) {
		t.Fatalf("tidak ada got %v, harap ErrBukanPeserta", err)
	}

	info := f.mulai(t)
	got, err := f.l.AmbilUjianSiswa(ctx, f.p.SiswaID, f.u)
	if err != nil {
		t.Fatalf("AmbilUjianSiswa: %v", err)
	}
	if got.SesiID != info.SesiID || got.StatusSesi != sesi.StatusSedangUjian {
		t.Fatalf("sesi tidak terisi: %+v", got)
	}
}

func TestAmbilSesiSiswa(t *testing.T) {
	f := mulaiBaru(t)
	ctx := context.Background()

	info := f.mulai(t)

	got, err := f.l.AmbilSesiSiswa(ctx, f.p.SiswaID, info.SesiID)
	if err != nil {
		t.Fatalf("AmbilSesiSiswa milik sendiri: %v", err)
	}
	if got.SesiID != info.SesiID || got.UjianID != f.u || got.StatusSesi != sesi.StatusSedangUjian {
		t.Fatalf("baris tidak sesuai: %+v", got)
	}

	sLain := mulaiExec(t, f.c, `INSERT INTO siswa(nis, nama, kelas_id, aktif) VALUES (?, ?, ?, TRUE)`, "999002", "Siswa Lain", f.k)
	if _, err := f.l.AmbilSesiSiswa(ctx, uint64(sLain), info.SesiID); !errors.Is(err, sesi.ErrBukanPeserta) {
		t.Fatalf("milik siswa lain got %v, harap ErrBukanPeserta", err)
	}
	if _, err := f.l.AmbilSesiSiswa(ctx, f.p.SiswaID, 999999); !errors.Is(err, sesi.ErrBukanPeserta) {
		t.Fatalf("tidak ada got %v, harap ErrBukanPeserta", err)
	}
	if _, err := f.l.AmbilSesiSiswa(ctx, f.p.SiswaID, 0); !errors.Is(err, sesi.ErrBukanPeserta) {
		t.Fatalf("sesi 0 got %v, harap ErrBukanPeserta", err)
	}
}

func TestUjianSiswa_LoginPINMapelMembatasiMapel(t *testing.T) {
	f := mulaiBaru(t)
	ctx := context.Background()
	var mapelUjian uint64
	if err := f.c.QueryRow(`SELECT mapel_id FROM ujian WHERE id=?`, f.u).Scan(&mapelUjian); err != nil {
		t.Fatal(err)
	}
	mapelLain := mulaiExec(t, f.c, `INSERT INTO mapel(kode, nama) VALUES ('LAINX', 'Mapel Lain')`)

	// Login memakai PIN mapel lain: ujian mapel ini tidak terlihat dan tidak bisa dimulai.
	mulaiExec(t, f.c, `UPDATE sesi_login SET mapel_id = ? WHERE siswa_id = ?`, mapelLain, f.p.SiswaID)
	daftar, err := f.l.DaftarUjianSiswa(ctx, f.p.SiswaID)
	if err != nil || len(daftar) != 0 {
		t.Fatalf("DaftarUjianSiswa mapel lain = %d, %v; harap kosong", len(daftar), err)
	}
	if _, err := f.l.AmbilUjianSiswa(ctx, f.p.SiswaID, f.u); !errors.Is(err, sesi.ErrBukanPeserta) {
		t.Fatalf("AmbilUjianSiswa mapel lain = %v, harap ErrBukanPeserta", err)
	}
	if _, err := f.l.Mulai(ctx, f.p, f.u, ""); !errors.Is(err, sesi.ErrBukanPeserta) {
		t.Fatalf("Mulai mapel lain = %v, harap ErrBukanPeserta", err)
	}

	// Login memakai PIN mapel ujian ini: terlihat dan bisa dimulai.
	mulaiExec(t, f.c, `UPDATE sesi_login SET mapel_id = ? WHERE siswa_id = ?`, mapelUjian, f.p.SiswaID)
	daftar, err = f.l.DaftarUjianSiswa(ctx, f.p.SiswaID)
	if err != nil || len(daftar) != 1 || daftar[0].UjianID != f.u {
		t.Fatalf("DaftarUjianSiswa mapel sendiri = %+v, %v", daftar, err)
	}
	if _, err := f.l.Mulai(ctx, f.p, f.u, ""); err != nil {
		t.Fatalf("Mulai mapel sendiri: %v", err)
	}
}
