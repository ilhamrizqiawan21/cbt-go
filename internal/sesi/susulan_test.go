package sesi_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/sesi"
)

func susulanLayanan(t *testing.T, f *mulaiFixture) (*sesi.LayananDB, auth.Pelaku) {
	t.Helper()
	mulaiExec(t, f.c, "INSERT INTO guru_mapel(pengguna_id,mapel_id) SELECT ?,mapel_id FROM ujian WHERE id=?", f.g, f.u)
	// UJ-07 (G-122): susulan adalah penjadwalan, jadi pelaku tes adalah admin.
	admin := mulaiExec(t, f.c, "INSERT INTO pengguna(username,password_hash,nama,peran) VALUES ('admin-susulan','x','Admin Kurikulum','admin')")
	return sesi.BaruLayananDB(f.c, akses.Baru(f.c)), auth.Pelaku{ID: admin, Peran: auth.PeranAdmin}
}

func susulanJendela(t *testing.T, f *mulaiFixture) (time.Time, time.Time) {
	t.Helper()
	var m, s time.Time
	if err := f.c.QueryRow("SELECT NOW()+INTERVAL 1 DAY, NOW()+INTERVAL 1 DAY+INTERVAL 2 HOUR").Scan(&m, &s); err != nil {
		t.Fatal(err)
	}
	return m, s
}

func TestSusulan_JadwalkanLaluMulaiDiJendelaSusulan(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	l, admin := susulanLayanan(t, f)
	ctx := context.Background()
	// Ujian utama sudah lewat: siswa tidak bisa mulai.
	mulaiExec(t, f.c, "UPDATE ujian SET mulai=NOW()-INTERVAL 3 HOUR, selesai=NOW()-INTERVAL 1 HOUR WHERE id=?", f.u)
	mulaiTolak(t, f, sesi.ErrDiLuarJadwal)
	var m, s time.Time
	if err := f.c.QueryRow("SELECT NOW()-INTERVAL 1 MINUTE, NOW()+INTERVAL 2 HOUR").Scan(&m, &s); err != nil {
		t.Fatal(err)
	}
	n, err := l.Jadwalkan(ctx, admin, sesi.JadwalSusulan{UjianID: f.u, SiswaIDs: []uint64{f.p.SiswaID, f.p.SiswaID}, Mulai: m, Selesai: s, Catatan: "  sakit  "})
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	daftar, err := l.DaftarSusulan(ctx, admin, f.u)
	if err != nil || len(daftar) != 1 || daftar[0].Mulai == nil || daftar[0].Catatan != "sakit" || !daftar[0].SesiAda {
		t.Fatalf("daftar %+v err %v", daftar, err)
	}
	v := f.mulai(t)
	if v.Status != sesi.StatusSedangUjian || v.SisaDetik < 3595 || v.SisaDetik > 3600 {
		t.Fatalf("info %+v", v)
	}
	var jml int
	if err := f.c.QueryRow("SELECT COUNT(*) FROM log_aktivitas WHERE aksi='sesi.susulan' AND objek_id=?", f.u).Scan(&jml); err != nil || jml != 1 {
		t.Fatalf("audit %d %v", jml, err)
	}
	// Sudah berjalan: tidak bisa dijadwal ulang dan tidak muncul di daftar.
	if _, err := l.Jadwalkan(ctx, admin, sesi.JadwalSusulan{UjianID: f.u, SiswaIDs: []uint64{f.p.SiswaID}, Mulai: m, Selesai: s}); !errors.Is(err, sesi.ErrSusulanTidakBisa) {
		t.Fatalf("err %v", err)
	}
	if daftar, _ = l.DaftarSusulan(ctx, admin, f.u); len(daftar) != 0 {
		t.Fatalf("daftar %+v", daftar)
	}
}

func TestSusulan_Validasi(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	l, admin := susulanLayanan(t, f)
	ctx := context.Background()
	m, s := susulanJendela(t, f)
	ok := sesi.JadwalSusulan{UjianID: f.u, SiswaIDs: []uint64{f.p.SiswaID}, Mulai: m, Selesai: s}
	cases := []struct {
		nama string
		ubah func(*sesi.JadwalSusulan)
		want error
	}{
		{"tanpa siswa", func(j *sesi.JadwalSusulan) { j.SiswaIDs = nil }, sesi.ErrInputTidakSah},
		{"id nol", func(j *sesi.JadwalSusulan) { j.SiswaIDs = []uint64{0} }, sesi.ErrInputTidakSah},
		{"selesai sebelum mulai", func(j *sesi.JadwalSusulan) { j.Selesai = j.Mulai.Add(-time.Hour) }, sesi.ErrJendelaSusulan},
		{"lebih pendek dari durasi", func(j *sesi.JadwalSusulan) { j.Selesai = j.Mulai.Add(30 * time.Minute) }, sesi.ErrJendelaSusulan},
		{"catatan terlalu panjang", func(j *sesi.JadwalSusulan) { j.Catatan = string(make([]rune, 256)) + "x" }, sesi.ErrInputTidakSah},
		{"bukan peserta", func(j *sesi.JadwalSusulan) { j.SiswaIDs = []uint64{f.p.SiswaID + 9999} }, sesi.ErrBukanPeserta},
	}
	for _, c := range cases {
		j := ok
		c.ubah(&j)
		if _, err := l.Jadwalkan(ctx, admin, j); !errors.Is(err, c.want) {
			t.Errorf("%s: err %v want %v", c.nama, err, c.want)
		}
	}
	var n int
	if err := f.c.QueryRow("SELECT COUNT(*) FROM sesi_ujian").Scan(&n); err != nil || n != 0 {
		t.Fatalf("tidak boleh ada sesi dibuat: %d %v", n, err)
	}
}

func TestSusulan_SiswaTidakAktifDanAtomik(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	l, admin := susulanLayanan(t, f)
	lain := mulaiExec(t, f.c, "INSERT INTO siswa(nis,nama,kelas_id,aktif) VALUES ('sus-2','Nonaktif',?,FALSE)", f.k)
	m, s := susulanJendela(t, f)
	_, err := l.Jadwalkan(context.Background(), admin, sesi.JadwalSusulan{UjianID: f.u, SiswaIDs: []uint64{f.p.SiswaID, lain}, Mulai: m, Selesai: s})
	if !errors.Is(err, sesi.ErrBukanPeserta) {
		t.Fatalf("err %v", err)
	}
	var n int
	if err := f.c.QueryRow("SELECT COUNT(*) FROM sesi_ujian").Scan(&n); err != nil || n != 0 {
		t.Fatalf("atomik: %d %v", n, err)
	}
}

func TestSusulan_GuruLainDitolak(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	l, _ := susulanLayanan(t, f)
	lain := mulaiExec(t, f.c, "INSERT INTO pengguna(username,password_hash,nama,peran) VALUES ('guru-lain','x','Guru Lain','guru')")
	m, s := susulanJendela(t, f)
	_, err := l.Jadwalkan(context.Background(), auth.Pelaku{ID: lain, Peran: auth.PeranGuru}, sesi.JadwalSusulan{UjianID: f.u, SiswaIDs: []uint64{f.p.SiswaID}, Mulai: m, Selesai: s})
	if !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("err %v", err)
	}
	pengampu := auth.Pelaku{ID: f.g, Peran: auth.PeranGuru}
	if _, err := l.Jadwalkan(context.Background(), pengampu, sesi.JadwalSusulan{UjianID: f.u, SiswaIDs: []uint64{f.p.SiswaID}, Mulai: m, Selesai: s}); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru pengampu menjadwalkan susulan: %v", err)
	}
	if err := l.BatalkanSusulan(context.Background(), pengampu, f.u, f.p.SiswaID); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru pengampu membatalkan susulan: %v", err)
	}
	if _, err := l.DaftarSusulan(context.Background(), pengampu, f.u); err != nil {
		t.Fatalf("guru pengampu membaca daftar susulan: %v", err)
	}
	// SE-07 (QA-07 HO-403): reset menghapus jawaban, jadi hanya admin; guru pengampu ditolak.
	f.mulai(t)
	for _, siswaID := range []uint64{f.p.SiswaID, 0} {
		if _, err := l.ResetSesi(context.Background(), pengampu, f.u, siswaID); !errors.Is(err, akses.ErrTidakBerwenang) {
			t.Fatalf("guru pengampu reset siswa=%d: %v", siswaID, err)
		}
	}
	var n int
	if err := f.c.QueryRow("SELECT COUNT(*) FROM sesi_ujian WHERE ujian_id=?", f.u).Scan(&n); err != nil || n != 1 {
		t.Fatalf("sesi harus utuh: %d %v", n, err)
	}
}

func TestSusulan_Batalkan(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	l, admin := susulanLayanan(t, f)
	ctx := context.Background()
	m, s := susulanJendela(t, f)
	if err := l.BatalkanSusulan(ctx, admin, f.u, f.p.SiswaID); !errors.Is(err, sesi.ErrSesiTidakAda) {
		t.Fatalf("tanpa jadwal: %v", err)
	}
	if _, err := l.Jadwalkan(ctx, admin, sesi.JadwalSusulan{UjianID: f.u, SiswaIDs: []uint64{f.p.SiswaID}, Mulai: m, Selesai: s}); err != nil {
		t.Fatal(err)
	}
	if err := l.BatalkanSusulan(ctx, admin, f.u, f.p.SiswaID); err != nil {
		t.Fatal(err)
	}
	daftar, _ := l.DaftarSusulan(ctx, admin, f.u)
	if len(daftar) != 1 || daftar[0].Mulai != nil {
		t.Fatalf("daftar %+v", daftar)
	}
	f.mulai(t) // ujian utama masih terbuka: sesi belum_mulai tetap bisa dimulai
}

func TestResetSesi(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	l, admin := susulanLayanan(t, f)
	ctx := context.Background()
	v := f.mulai(t)
	f.hapusSoalFixture(t)
	soal := mulaiExec(t, f.c, "INSERT INTO soal(ujian_id,urutan,tipe,pertanyaan,opsi,kunci) VALUES (?,1,'pg','Q','{}','{}')", f.u)
	mulaiExec(t, f.c, "INSERT INTO jawaban(sesi_id,soal_id,isi,versi) VALUES (?,?,'{}',1)", v.SesiID, soal)
	mulaiExec(t, f.c, "INSERT INTO pelanggaran(sesi_id,jenis) VALUES (?,'blur')", v.SesiID)
	if _, err := l.ResetSesi(ctx, admin, f.u, f.p.SiswaID+9999); !errors.Is(err, sesi.ErrSesiTidakAda) {
		t.Fatalf("siswa tanpa sesi: %v", err)
	}
	h, err := l.ResetSesi(ctx, admin, f.u, f.p.SiswaID)
	if err != nil || h.Jumlah != 1 {
		t.Fatalf("h=%+v err=%v", h, err)
	}
	for _, tb := range []string{"sesi_ujian", "jawaban", "pelanggaran"} {
		var n int
		if err := f.c.QueryRow("SELECT COUNT(*) FROM " + tb).Scan(&n); err != nil || n != 0 {
			t.Fatalf("%s: %d %v", tb, n, err)
		}
	}
	if err := f.c.QueryRow("SELECT COUNT(*) FROM soal WHERE id=?", soal).Scan(new(int)); err != nil {
		t.Fatal(err)
	}
	f.mulai(t) // dapat mengerjakan dari awal lagi
	if h, err = l.ResetSesi(ctx, admin, f.u, 0); err != nil || h.Jumlah != 1 {
		t.Fatalf("semua: %+v %v", h, err)
	}
	var n int
	if err := f.c.QueryRow("SELECT COUNT(*) FROM log_aktivitas WHERE aksi='sesi.reset'").Scan(&n); err != nil || n != 2 {
		t.Fatalf("audit %d %v", n, err)
	}
}
