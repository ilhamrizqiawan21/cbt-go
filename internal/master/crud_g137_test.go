package master_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"cbt-go/internal/master"
	"cbt-go/internal/testdb"
)

// TestSiswa_NonaktifSatuanMenolakSaatUjian: aturan ubah satuan sama dengan aksi massal (G-137).
func TestSiswa_NonaktifSatuanMenolakSaatUjian(t *testing.T) {
	conn := testdb.Baru(t)
	ctx := context.Background()
	admin := seedPengguna(t, conn, "admin_satuan", "admin", true)
	l := master.BaruLayanan(conn)
	kelas, err := l.BuatKelas(ctx, admin, "8S", 8)
	if err != nil {
		t.Fatal(err)
	}
	m := master.MasukanSiswa{NIS: "S-01", Nama: "Satu", KelasID: kelas.ID}
	s, err := l.BuatSiswa(ctx, admin, m)
	if err != nil {
		t.Fatal(err)
	}
	jalankan := func(q string, args ...any) uint64 {
		t.Helper()
		r, err := conn.Exec(q, args...)
		if err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		id, _ := r.LastInsertId()
		return uint64(id)
	}
	mapel := jalankan(`INSERT INTO mapel (kode,nama) VALUES ('SAT','Satuan')`)
	ujian := jalankan(`INSERT INTO ujian (judul,mapel_id,guru_id,durasi_menit,mulai,selesai) VALUES ('U',?,?,60,NOW(),NOW()+INTERVAL 2 HOUR)`, mapel, admin)
	jalankan(`INSERT INTO sesi_login (token_hash, siswa_id, kedaluwarsa) VALUES ('tok-satuan', ?, NOW() + INTERVAL 1 HOUR)`, s.ID)
	for _, status := range []string{"sedang_ujian", "keluar_paksa"} {
		jalankan(`DELETE FROM sesi_ujian WHERE siswa_id=?`, s.ID)
		jalankan(`INSERT INTO sesi_ujian (ujian_id,siswa_id,status,seed_acak) VALUES (?,?,?,1)`, ujian, s.ID, status)
		if _, err := l.UbahSiswa(ctx, admin, s.ID, m, false); !errors.Is(err, master.ErrSiswaMassalSedangUjian) {
			t.Fatalf("nonaktif saat %s: err=%v, harap ErrSiswaMassalSedangUjian", status, err)
		}
	}
	// Mengubah nama tanpa menonaktifkan tetap boleh selama ujian.
	if _, err := l.UbahSiswa(ctx, admin, s.ID, master.MasukanSiswa{NIS: "S-01", Nama: "Satu B", KelasID: kelas.ID}, true); err != nil {
		t.Fatalf("ubah nama saat ujian: %v", err)
	}
	jalankan(`UPDATE sesi_ujian SET status='selesai' WHERE siswa_id=?`, s.ID)
	if _, err := l.UbahSiswa(ctx, admin, s.ID, m, false); err != nil {
		t.Fatalf("nonaktif sesudah selesai: %v", err)
	}
	var login int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM sesi_login WHERE siswa_id=?`, s.ID).Scan(&login); err != nil || login != 0 {
		t.Fatalf("sesi login tersisa=%d err=%v, harap 0", login, err)
	}
}

func TestAksiMassalSiswa_BatalLulus(t *testing.T) {
	conn := testdb.Baru(t)
	ctx := context.Background()
	admin := seedPengguna(t, conn, "admin_batal", "admin", true)
	l := master.BaruLayanan(conn)
	kelas, err := l.BuatKelas(ctx, admin, "9B", 9)
	if err != nil {
		t.Fatal(err)
	}
	var ids []uint64
	for _, nis := range []string{"B-1", "B-2"} {
		s, err := l.BuatSiswa(ctx, admin, master.MasukanSiswa{NIS: nis, Nama: nis, KelasID: kelas.ID})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, s.ID)
	}
	if err := l.AksiMassalSiswa(ctx, admin, ids[:1], master.AksiSiswaLuluskan, 0); err != nil {
		t.Fatal(err)
	}
	if err := l.AksiMassalSiswa(ctx, admin, ids, master.AksiSiswaBatalLulus, 0); !errors.Is(err, master.ErrSiswaBelumLulus) {
		t.Fatalf("campuran belum lulus: err=%v, harap ErrSiswaBelumLulus", err)
	}
	if s, _ := l.AmbilSiswa(ctx, ids[0]); !s.Lulus {
		t.Fatal("aksi yang ditolak tidak boleh mengubah siswa")
	}
	if err := l.AksiMassalSiswa(ctx, admin, ids[:1], master.AksiSiswaBatalLulus, 0); err != nil {
		t.Fatalf("batal lulus: %v", err)
	}
	s, err := l.AmbilSiswa(ctx, ids[0])
	if err != nil || s.Lulus || !s.Aktif || s.KelasID != kelas.ID {
		t.Fatalf("sesudah batal lulus: %+v err=%v", s, err)
	}
	var n int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas WHERE aksi='siswa.massal' AND detail LIKE '%batal_lulus%'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("audit batal lulus=%d err=%v", n, err)
	}
}

func TestHapusKelasDanMapel_SebabPenolakan(t *testing.T) {
	conn := testdb.Baru(t)
	ctx := context.Background()
	admin := seedPengguna(t, conn, "admin_sebab", "admin", true)
	guru := seedPengguna(t, conn, "guru_sebab", "guru", true)
	l := master.BaruLayanan(conn)
	kelas := map[string]uint64{}
	for _, nama := range []string{"siswa", "ujian", "guru", "riwayat"} {
		k, err := l.BuatKelas(ctx, admin, nama, 7)
		if err != nil {
			t.Fatal(err)
		}
		kelas[nama] = k.ID
	}
	jalankan := func(q string, args ...any) uint64 {
		t.Helper()
		r, err := conn.Exec(q, args...)
		if err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		id, _ := r.LastInsertId()
		return uint64(id)
	}
	s, err := l.BuatSiswa(ctx, admin, master.MasukanSiswa{NIS: "SB-1", Nama: "A", KelasID: kelas["siswa"]})
	if err != nil {
		t.Fatal(err)
	}
	mUjian, err := l.Buat(ctx, admin, "MUJ", "Ujian")
	if err != nil {
		t.Fatal(err)
	}
	mBank, err := l.Buat(ctx, admin, "MBK", "Bank")
	if err != nil {
		t.Fatal(err)
	}
	ujian := jalankan(`INSERT INTO ujian (judul,mapel_id,guru_id,durasi_menit,mulai,selesai) VALUES ('U',?,?,60,NOW(),NOW()+INTERVAL 2 HOUR)`, mUjian.ID, guru)
	jalankan(`INSERT INTO ujian_kelas (ujian_id,kelas_id) VALUES (?,?)`, ujian, kelas["ujian"])
	jalankan(`INSERT INTO guru_mapel (pengguna_id,mapel_id) VALUES (?,?)`, guru, mUjian.ID)
	jalankan(`INSERT INTO guru_mapel_kelas (pengguna_id,mapel_id,kelas_id) VALUES (?,?,?)`, guru, mUjian.ID, kelas["guru"])
	jalankan(`INSERT INTO riwayat_peserta_ujian (ujian_id,siswa_id,kelas_id) VALUES (?,?,?)`, ujian, s.ID, kelas["riwayat"])
	jalankan(`INSERT INTO bank_soal (mapel_id,tingkat,tipe,pertanyaan,bobot,pemilik_id) VALUES (?,7,'essay_kertas','P',1,?)`, mBank.ID, guru)

	for nama, harap := range map[string]error{
		"siswa": master.ErrKelasPunyaSiswa, "ujian": master.ErrKelasDipakaiUjian,
		"guru": master.ErrKelasDipakaiGuru, "riwayat": master.ErrKelasPunyaRiwayat,
	} {
		err := l.HapusKelas(ctx, admin, kelas[nama])
		if !errors.Is(err, harap) || !errors.Is(err, master.ErrKelasDipakai) {
			t.Errorf("hapus kelas %s: err=%v, harap %v", nama, err, harap)
		}
	}
	if err := l.Hapus(ctx, admin, mUjian.ID); !errors.Is(err, master.ErrMapelDipakai) || errors.Is(err, master.ErrMapelPunyaBankSoal) {
		t.Errorf("hapus mapel berujian: %v", err)
	}
	if err := l.Hapus(ctx, admin, mBank.ID); !errors.Is(err, master.ErrMapelPunyaBankSoal) || !errors.Is(err, master.ErrMapelDipakai) {
		t.Errorf("hapus mapel berbank soal: %v", err)
	}
}

func TestTahunAjaran_UbahDanHapusAktif(t *testing.T) {
	conn := testdb.Baru(t)
	ctx := context.Background()
	admin := seedPengguna(t, conn, "admin_ta2", "admin", true)
	l := master.BaruLayanan(conn)
	a, err := l.BuatTahunAjaran(ctx, admin, "2026/2027", "ganjil", true)
	if err != nil {
		t.Fatal(err)
	}
	b, err := l.BuatTahunAjaran(ctx, admin, "2027/2028", "ganjil", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.UbahTahunAjaran(ctx, admin, b.ID, "2026/2027", "ganjil"); !errors.Is(err, master.ErrTahunAjaranAda) {
		t.Fatalf("ubah jadi duplikat: %v", err)
	}
	if _, err := l.UbahTahunAjaran(ctx, admin, b.ID, "2026/2030", "ganjil"); !errors.Is(err, master.ErrInputTahunAjaran) {
		t.Fatalf("ubah tidak sah: %v", err)
	}
	if _, err := l.UbahTahunAjaran(ctx, admin, 99999, "2030/2031", "ganjil"); !errors.Is(err, master.ErrTahunAjaranTidakAda) {
		t.Fatalf("ubah asing: %v", err)
	}
	got, err := l.UbahTahunAjaran(ctx, admin, b.ID, "2026 / 2027", "genap")
	if err != nil || got.Nama != "2026/2027" || got.Semester != "genap" || got.Aktif {
		t.Fatalf("ubah: %+v %v", got, err)
	}
	if err := l.HapusTahunAjaran(ctx, admin, a.ID); !errors.Is(err, master.ErrTahunAjaranAktif) {
		t.Fatalf("hapus yang aktif: %v", err)
	}
	var n int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas WHERE aksi='tahun_ajaran.ubah'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("audit ubah=%d err=%v", n, err)
	}
}

func TestDaftarSiswa_SaringStatusDanUrut(t *testing.T) {
	conn := testdb.Baru(t)
	ctx := context.Background()
	admin := seedPengguna(t, conn, "admin_urut", "admin", true)
	l := master.BaruLayanan(conn)
	k9, err := l.BuatKelas(ctx, admin, "9A", 9)
	if err != nil {
		t.Fatal(err)
	}
	k7, err := l.BuatKelas(ctx, admin, "7A", 7)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]uint64{}
	for _, s := range []struct {
		nis, nama string
		kelas     uint64
	}{{"3", "Ani", k9.ID}, {"1", "Budi", k9.ID}, {"2", "Citra", k7.ID}} {
		baru, err := l.BuatSiswa(ctx, admin, master.MasukanSiswa{NIS: "arsip-" + s.nis, NomorPeserta: &s.nis, Nama: s.nama, KelasID: s.kelas})
		if err != nil {
			t.Fatal(err)
		}
		ids[s.nama] = baru.ID
	}
	if err := l.AksiMassalSiswa(ctx, admin, []uint64{ids["Ani"]}, master.AksiSiswaLuluskan, 0); err != nil {
		t.Fatal(err)
	}
	if err := l.AksiMassalSiswa(ctx, admin, []uint64{ids["Citra"]}, master.AksiSiswaNonaktifkan, 0); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		f     master.FilterSiswa
		harap string
	}{
		{master.FilterSiswa{}, "Citra Ani Budi"},
		{master.FilterSiswa{Turun: true}, "Ani Budi Citra"},
		{master.FilterSiswa{Urut: "nis"}, "Budi Citra Ani"},
		{master.FilterSiswa{Urut: "nama", Turun: true}, "Citra Budi Ani"},
		{master.FilterSiswa{Urut: "status"}, "Budi Citra Ani"},
		{master.FilterSiswa{Status: "aktif"}, "Budi"},
		{master.FilterSiswa{Status: "nonaktif"}, "Citra"},
		{master.FilterSiswa{Status: "lulus"}, "Ani"},
	} {
		hasil, err := l.DaftarSiswa(ctx, tc.f)
		if err != nil {
			t.Fatalf("%+v: %v", tc.f, err)
		}
		var nama []string
		for _, s := range hasil.Siswa {
			nama = append(nama, s.Nama)
		}
		if got := strings.Join(nama, " "); got != tc.harap || hasil.Total != len(nama) {
			t.Errorf("%+v: %q total=%d, harap %q", tc.f, got, hasil.Total, tc.harap)
		}
	}
	// MS-10: saringan tanpa nomor dan jumlah siswa aktif tanpa nomor (tidak ikut saringan lain).
	kosong := ""
	dina, err := l.BuatSiswa(ctx, admin, master.MasukanSiswa{NIS: "arsip-4", NomorPeserta: &kosong, Nama: "Dina", KelasID: k7.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.BuatSiswa(ctx, admin, master.MasukanSiswa{NIS: "arsip-5", NomorPeserta: &kosong, Nama: "Eko", KelasID: k9.ID}); err != nil {
		t.Fatal(err)
	}
	if err := l.AksiMassalSiswa(ctx, admin, []uint64{dina.ID}, master.AksiSiswaNonaktifkan, 0); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		f     master.FilterSiswa
		harap string
	}{
		{master.FilterSiswa{TanpaNomor: true}, "Dina Eko"},
		{master.FilterSiswa{TanpaNomor: true, Status: "aktif"}, "Eko"},
		{master.FilterSiswa{TanpaNomor: true, KelasID: k7.ID}, "Dina"},
		{master.FilterSiswa{Cari: "Budi"}, "Budi"},
	} {
		hasil, err := l.DaftarSiswa(ctx, tc.f)
		if err != nil {
			t.Fatalf("%+v: %v", tc.f, err)
		}
		var nama []string
		for _, s := range hasil.Siswa {
			nama = append(nama, s.Nama)
		}
		if got := strings.Join(nama, " "); got != tc.harap || hasil.Total != len(nama) || hasil.TanpaNomor != 1 {
			t.Errorf("%+v: %q total=%d tanpa nomor=%d, harap %q dan 1", tc.f, got, hasil.Total, hasil.TanpaNomor, tc.harap)
		}
	}
	for _, f := range []master.FilterSiswa{{Status: "x"}, {Urut: "nama; DROP"}} {
		if _, err := l.DaftarSiswa(ctx, f); !errors.Is(err, master.ErrInputSiswa) {
			t.Errorf("%+v: err=%v, harap ErrInputSiswa", f, err)
		}
	}
}

func TestGuru_NIPOlehAdmin(t *testing.T) {
	conn := testdb.Baru(t)
	ctx := context.Background()
	admin := seedPengguna(t, conn, "admin_nip", "admin", true)
	l := master.BaruLayanan(conn)
	nip := func(s string) *string { return &s }
	g, _, err := l.BuatGuru(ctx, admin, master.MasukanGuru{Username: "guru.nip", Nama: "Guru", NIP: nip(" 1987  01 ")})
	if err != nil || g.NIP != "1987 01" {
		t.Fatalf("buat: %+v %v", g, err)
	}
	if g, err = l.UbahGuru(ctx, admin, g.ID, master.MasukanGuru{Username: "guru.nip", Nama: "Guru"}, true); err != nil || g.NIP != "1987 01" {
		t.Fatalf("NIP nil harus mempertahankan nilai lama: %+v %v", g, err)
	}
	if g, err = l.UbahGuru(ctx, admin, g.ID, master.MasukanGuru{Username: "guru.nip", Nama: "Guru", NIP: nip("")}, true); err != nil || g.NIP != "" {
		t.Fatalf("NIP kosong harus menghapus: %+v %v", g, err)
	}
	if _, err = l.UbahGuru(ctx, admin, g.ID, master.MasukanGuru{Username: "guru.nip", Nama: "Guru", NIP: nip("a!")}, true); !errors.Is(err, master.ErrInputGuru) {
		t.Fatalf("NIP tidak sah: %v", err)
	}
}
