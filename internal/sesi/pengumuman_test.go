package sesi_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/sesi"
)

func TestPengumuman_AlurSatuUjianDanSemua(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	l, _ := susulanLayanan(t, f)
	guru := auth.Pelaku{ID: f.g, Peran: auth.PeranGuru} // pengampu mapel ujian
	ctx := context.Background()
	v := f.mulai(t)
	if got, err := l.PengumumanBaru(ctx, f.p, v.SesiID, 0); err != nil || len(got) != 0 {
		t.Fatalf("awal: %+v %v", got, err)
	}
	id1, err := l.Umumkan(ctx, guru, f.u, "  Sisa waktu 10 menit.  ")
	if err != nil || id1 == 0 {
		t.Fatalf("id %d err %v", id1, err)
	}
	admin := auth.Pelaku{ID: mulaiExec(t, f.c, "INSERT INTO pengguna(username,password_hash,nama,peran) VALUES ('adm-u','x','Admin','admin')"), Peran: auth.PeranAdmin}
	id2, err := l.Umumkan(ctx, admin, 0, "Listrik padam sebentar.")
	if err != nil {
		t.Fatal(err)
	}
	// Ujian lain tidak boleh bocor.
	m := mulaiExec(t, f.c, "INSERT INTO mapel(kode,nama) VALUES ('LN','Lain')")
	u2 := mulaiExec(t, f.c, "INSERT INTO ujian(judul,mapel_id,guru_id,durasi_menit,mulai,selesai) VALUES ('Lain',?,?,60,NOW(),NOW()+INTERVAL 2 HOUR)", m, f.g)
	if _, err := l.Umumkan(ctx, admin, u2, "Bukan untuk kelas ini."); err != nil {
		t.Fatal(err)
	}
	got, err := l.PengumumanBaru(ctx, f.p, v.SesiID, 0)
	if err != nil || len(got) != 2 || got[0].ID != id1 || got[0].Pesan != "Sisa waktu 10 menit." || got[1].ID != id2 {
		t.Fatalf("got %+v err %v", got, err)
	}
	if got, err = l.PengumumanBaru(ctx, f.p, v.SesiID, id1); err != nil || len(got) != 1 || got[0].ID != id2 {
		t.Fatalf("sejak: %+v %v", got, err)
	}
	if got, err = l.PengumumanBaru(ctx, f.p, v.SesiID, id2); err != nil || len(got) != 0 {
		t.Fatalf("habis: %+v %v", got, err)
	}
	var n int
	if err := f.c.QueryRow("SELECT COUNT(*) FROM log_aktivitas WHERE aksi='pengumuman.kirim' AND detail LIKE '%Sisa waktu%'").Scan(&n); err != nil || n != 0 {
		t.Fatalf("isi pesan tidak boleh masuk audit: %d %v", n, err)
	}
}

func TestPengumuman_Otorisasi(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	l, _ := susulanLayanan(t, f)
	guru := auth.Pelaku{ID: f.g, Peran: auth.PeranGuru} // pengampu mapel ujian (guru_mapel dari susulanLayanan)
	ctx := context.Background()
	if _, err := l.Umumkan(ctx, guru, 0, "semua"); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru ke semua: %v", err)
	}
	lain := mulaiExec(t, f.c, "INSERT INTO pengguna(username,password_hash,nama,peran) VALUES ('guru-x','x','G','guru')")
	if _, err := l.Umumkan(ctx, auth.Pelaku{ID: lain, Peran: auth.PeranGuru}, f.u, "x"); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru lain: %v", err)
	}
	for _, pesan := range []string{"", "   ", strings.Repeat("a", 301)} {
		if _, err := l.Umumkan(ctx, guru, f.u, pesan); !errors.Is(err, sesi.ErrInputTidakSah) {
			t.Fatalf("pesan %q: %v", pesan, err)
		}
	}
}

func TestPengumuman_BacaTerbatasSesiSendiri(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	l, _ := susulanLayanan(t, f)
	ctx := context.Background()
	v := f.mulai(t)
	asing := f.p
	asing.SiswaID += 9999
	if _, err := l.PengumumanBaru(ctx, asing, v.SesiID, 0); !errors.Is(err, sesi.ErrSesiTidakAda) {
		t.Fatalf("siswa lain: %v", err)
	}
	salah := f.p
	salah.DeviceHash = mulaiHash("lain")
	if _, err := l.PengumumanBaru(ctx, salah, v.SesiID, 0); !errors.Is(err, sesi.ErrTokenLama) {
		t.Fatalf("perangkat lama: %v", err)
	}
	if _, err := l.PengumumanBaru(ctx, f.p, v.SesiID+9999, 0); !errors.Is(err, sesi.ErrSesiTidakAda) {
		t.Fatalf("sesi tak ada: %v", err)
	}
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET status='selesai' WHERE id=?", v.SesiID)
	if _, err := l.PengumumanBaru(ctx, f.p, v.SesiID, 0); !errors.Is(err, sesi.ErrSesiTidakAktif) {
		t.Fatalf("selesai: %v", err)
	}
}

func TestPengumuman_RiwayatDanTarik(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	l, _ := susulanLayanan(t, f)
	ctx := context.Background()
	guru := auth.Pelaku{ID: f.g, Peran: auth.PeranGuru}
	admin := auth.Pelaku{ID: mulaiExec(t, f.c, "INSERT INTO pengguna(username,password_hash,nama,peran) VALUES ('adm-r','x','Admin R','admin')"), Peran: auth.PeranAdmin}
	v := f.mulai(t)
	kirim := func(p auth.Pelaku, u uint64, pesan string) uint64 {
		t.Helper()
		id, err := l.Umumkan(ctx, p, u, pesan)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	// Pengumuman semua ujian dari masa sebelum ujian ini tidak ikut riwayatnya.
	mulaiExec(t, f.c, "INSERT INTO pengumuman(ujian_id,pesan,dibuat_oleh,dibuat_pada) VALUES (NULL,'Lama',?,NOW()-INTERVAL 3 DAY)", admin.ID)
	satu, semua := kirim(guru, f.u, "Satu"), kirim(admin, 0, "Semua")
	d, err := l.RiwayatPengumuman(ctx, guru, f.u)
	if err != nil || len(d) != 2 || d[0].ID != semua || !d[0].Semua || d[0].Oleh != "Admin R" || d[1].ID != satu || d[1].Semua || d[1].Pesan != "Satu" {
		t.Fatalf("riwayat %+v %v", d, err)
	}
	if err := l.TarikPengumuman(ctx, guru, f.u, semua); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru menarik pengumuman semua ujian: %v", err)
	}
	if err := l.TarikPengumuman(ctx, guru, f.u, satu); err != nil {
		t.Fatal(err)
	}
	if err := l.TarikPengumuman(ctx, guru, f.u, satu); !errors.Is(err, sesi.ErrPengumumanTidakAda) {
		t.Fatalf("tarik dua kali: %v", err)
	}
	m := mulaiExec(t, f.c, "INSERT INTO mapel(kode,nama) VALUES ('LR','Lain')")
	u2 := mulaiExec(t, f.c, "INSERT INTO ujian(judul,mapel_id,guru_id,durasi_menit,mulai,selesai) VALUES ('Lain',?,?,60,NOW(),NOW()+INTERVAL 2 HOUR)", m, f.g)
	lain := kirim(admin, u2, "Ujian lain")
	if err := l.TarikPengumuman(ctx, guru, f.u, lain); !errors.Is(err, sesi.ErrPengumumanTidakAda) {
		t.Fatalf("tarik milik ujian lain: %v", err)
	}
	if err := l.TarikPengumuman(ctx, admin, f.u, semua); err != nil {
		t.Fatal(err)
	}
	if got, err := l.PengumumanBaru(ctx, f.p, v.SesiID, 0); err != nil || len(got) != 0 {
		t.Fatalf("siswa masih melihat: %+v %v", got, err)
	}
	var n int
	if err := f.c.QueryRow("SELECT COUNT(*) FROM log_aktivitas WHERE aksi='pengumuman.tarik' AND CAST(detail AS CHAR) NOT LIKE '%Satu%'").Scan(&n); err != nil || n != 2 {
		t.Fatalf("audit %d %v", n, err)
	}
}
