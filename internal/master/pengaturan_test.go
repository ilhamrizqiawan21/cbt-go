package master_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/galat"
	"cbt-go/internal/master"
	"cbt-go/internal/testdb"
)

func hitungBaris(t *testing.T, conn *sql.DB, tabel string) int {
	t.Helper()
	var n int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM ` + tabel).Scan(&n); err != nil {
		t.Fatalf("hitung %s: %v", tabel, err)
	}
	return n
}

func TestPengaturan_BawaanSaatTabelKosong(t *testing.T) {
	conn := testdb.Baru(t)
	l := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	p, err := l.AmbilPengaturan(ctx)
	if err != nil {
		t.Fatalf("AmbilPengaturan: %v", err)
	}
	if p.NamaSekolah != master.NamaSekolahBawaan || p.KopLaporan != "" || p.WarnaDasar != master.WarnaDasarBawaan {
		t.Fatalf("bawaan salah: %+v", p)
	}
	if n := hitungBaris(t, conn, "pengaturan"); n != 0 {
		t.Fatalf("AmbilPengaturan menulis %d baris", n)
	}
}

func TestPengaturan_UbahLaluAmbilDanAudit(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_p1", "admin", true)
	l := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	hasil, err := l.UbahPengaturan(ctx, adminID, master.Pengaturan{NamaSekolah: "SMP Uji Nusantara", KopLaporan: "Yayasan Uji\nJl. Contoh 1", WarnaDasar: "teal"})
	if err != nil {
		t.Fatalf("UbahPengaturan: %v", err)
	}
	if hasil.NamaSekolah != "SMP Uji Nusantara" || hasil.WarnaDasar != "teal" {
		t.Fatalf("hasil: %+v", hasil)
	}
	p, err := l.AmbilPengaturan(ctx)
	if err != nil || p != hasil {
		t.Fatalf("ambil = %+v, %v; ingin %+v", p, err, hasil)
	}
	if _, err := l.UbahPengaturan(ctx, adminID, master.Pengaturan{NamaSekolah: "SMP Dua", KopLaporan: ""}); err != nil {
		t.Fatalf("ubah kedua: %v", err)
	}
	if n := hitungBaris(t, conn, "pengaturan"); n != 3 {
		t.Fatalf("baris pengaturan = %d, ingin 3", n)
	}
	p, _ = l.AmbilPengaturan(ctx)
	if p.NamaSekolah != "SMP Dua" || p.KopLaporan != "" {
		t.Fatalf("nilai kedua: %+v", p)
	}

	rows, err := conn.Query(`SELECT pengguna_id, objek, detail FROM log_aktivitas WHERE aksi = 'pengaturan.ubah' ORDER BY id`)
	if err != nil {
		t.Fatalf("query log: %v", err)
	}
	defer rows.Close()
	var n int
	for rows.Next() {
		var pid uint64
		var objek, detail string
		if err := rows.Scan(&pid, &objek, &detail); err != nil {
			t.Fatal(err)
		}
		n++
		if pid != adminID || objek != "pengaturan" {
			t.Fatalf("log: pelaku %d objek %q", pid, objek)
		}
		if !strings.Contains(detail, "nama_sekolah") || !strings.Contains(detail, "panjang_kop") {
			t.Fatalf("detail kurang kunci: %s", detail)
		}
		if strings.Contains(detail, "Yayasan") || strings.Contains(detail, "Jl. Contoh") {
			t.Fatalf("isi kop bocor ke log: %s", detail)
		}
	}
	if n != 2 {
		t.Fatalf("log pengaturan.ubah = %d, ingin 2", n)
	}
}

func TestPengaturan_Normalisasi(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_p2", "admin", true)
	l := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	hasil, err := l.UbahPengaturan(ctx, adminID, master.Pengaturan{NamaSekolah: "  SMP Rapi \t", KopLaporan: "  a\r\nb\rc  "})
	if err != nil {
		t.Fatalf("UbahPengaturan: %v", err)
	}
	if hasil.NamaSekolah != "SMP Rapi" || hasil.KopLaporan != "a\nb\nc" {
		t.Fatalf("hasil: %q %q", hasil.NamaSekolah, hasil.KopLaporan)
	}
	p, _ := l.AmbilPengaturan(ctx)
	if p != hasil {
		t.Fatalf("tersimpan %+v != hasil %+v", p, hasil)
	}
}

func TestPengaturan_BatasRune(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_p3", "admin", true)
	l := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if _, err := l.UbahPengaturan(ctx, adminID, master.Pengaturan{NamaSekolah: strings.Repeat("é", 150), KopLaporan: strings.Repeat("語", 500)}); err != nil {
		t.Fatalf("batas tepat harus diterima: %v", err)
	}
	awal, _ := l.AmbilPengaturan(ctx)
	logAwal := hitungBaris(t, conn, "log_aktivitas")

	tolak := []master.Pengaturan{
		{NamaSekolah: strings.Repeat("é", 151)},
		{NamaSekolah: ""},
		{NamaSekolah: " \t "},
		{NamaSekolah: "Ok", KopLaporan: strings.Repeat("語", 501)},
	}
	for i, in := range tolak {
		_, err := l.UbahPengaturan(ctx, adminID, in)
		if !errors.Is(err, master.ErrInputPengaturan) || !errors.Is(err, galat.ErrTidakValid) {
			t.Fatalf("kasus %d: err = %v", i, err)
		}
	}
	akhir, _ := l.AmbilPengaturan(ctx)
	if akhir != awal {
		t.Fatalf("DB berubah oleh input tak sah")
	}
	if n := hitungBaris(t, conn, "log_aktivitas"); n != logAwal {
		t.Fatalf("input tak sah menulis log (%d -> %d)", logAwal, n)
	}
}

func TestWarnaDasarSahTujuhPilihan(t *testing.T) {
	for _, w := range []string{"indigo", "biru", "biru-cerah", "teal", "hijau", "jingga", "beri"} {
		if !master.WarnaDasarSah(w) {
			t.Errorf("warna %q seharusnya sah", w)
		}
	}
	for _, w := range []string{"", "merah", "Indigo", "ungu"} {
		if master.WarnaDasarSah(w) {
			t.Errorf("warna %q seharusnya ditolak", w)
		}
	}
	if len(master.DaftarWarnaDasar) != 7 {
		t.Errorf("harap 7 warna, dapat %d", len(master.DaftarWarnaDasar))
	}
}

func TestPengaturan_ProfilSekolahLengkap(t *testing.T) {
	conn := testdb.Baru(t)
	adminID := seedPengguna(t, conn, "admin_p4", "admin", true)
	l := master.BaruLayanan(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	masuk := master.Pengaturan{
		NamaSekolah:   "MTs Nusantara",
		WarnaDasar:    "biru",
		KopLaporan:    "Yayasan Pendidikan",
		NPSN:          " 20212345 ",
		Alamat:        "Jl. Merdeka No. 10\r\nBandung",
		KepalaSekolah: "H. Ahmad Fauzi, M.Pd.",
		Akreditasi:    "A",
	}
	hasil, err := l.UbahPengaturan(ctx, adminID, masuk)
	if err != nil {
		t.Fatalf("UbahPengaturan profil: %v", err)
	}
	if hasil.NPSN != "20212345" || hasil.Alamat != "Jl. Merdeka No. 10\nBandung" || hasil.KepalaSekolah != "H. Ahmad Fauzi, M.Pd." || hasil.Akreditasi != "A" {
		t.Fatalf("hasil profil salah: %+v", hasil)
	}
	baca, err := l.AmbilPengaturan(ctx)
	if err != nil || baca != hasil {
		t.Fatalf("AmbilPengaturan = %+v, %v; harap %+v", baca, err, hasil)
	}
	// Kosongkan profil opsional -> baris terhapus bersih.
	if _, err := l.UbahPengaturan(ctx, adminID, master.Pengaturan{NamaSekolah: "MTs Nusantara", WarnaDasar: "biru"}); err != nil {
		t.Fatalf("kosongkan profil: %v", err)
	}
	baca2, err := l.AmbilPengaturan(ctx)
	if err != nil || baca2.NPSN != "" || baca2.Alamat != "" || baca2.KepalaSekolah != "" || baca2.Akreditasi != "" {
		t.Fatalf("profil belum kosong: %+v, err=%v", baca2, err)
	}

	// Tolak bila melampaui batas rune.
	for _, p := range []master.Pengaturan{
		{NamaSekolah: "Ok", NPSN: strings.Repeat("1", 31)},
		{NamaSekolah: "Ok", Akreditasi: strings.Repeat("A", 31)},
		{NamaSekolah: "Ok", KepalaSekolah: strings.Repeat("a", 151)},
		{NamaSekolah: "Ok", Alamat: strings.Repeat("a", 301)},
	} {
		if _, err := l.UbahPengaturan(ctx, adminID, p); !errors.Is(err, master.ErrInputPengawas) && !errors.Is(err, master.ErrInputPengaturan) {
			t.Fatalf("input panjang harus ditolak: %+v err=%v", p, err)
		}
	}
}
