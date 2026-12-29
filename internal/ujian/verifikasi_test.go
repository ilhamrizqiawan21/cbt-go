package ujian_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/ujian"
)

func TestVerifikasiSoal_Alur(t *testing.T) {
	conn, ul, _, adminID, guruAID, guruBID, mapelAID, _ := setupLayanan(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	admin := auth.Pelaku{ID: adminID, Peran: auth.PeranAdmin}
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	guruB := auth.Pelaku{ID: guruBID, Peran: auth.PeranGuru}

	var besok time.Time
	if err := conn.QueryRow(`SELECT TIMESTAMP(CURDATE() + INTERVAL 1 DAY, '08:00:00')`).Scan(&besok); err != nil {
		t.Fatal(err)
	}
	u, err := ul.Buat(ctx, admin, ujian.Masukan{Judul: "PAS", MapelID: mapelAID, DurasiMenit: 60, Mulai: besok, Selesai: besok.Add(2 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if u.StatusSoal != ujian.StatusSoalDraf {
		t.Fatalf("ujian baru harus draf: %q", u.StatusSoal)
	}
	status := func() ujian.Ujian {
		t.Helper()
		x, err := ul.Ambil(ctx, admin, u.ID)
		if err != nil {
			t.Fatal(err)
		}
		return x
	}

	if err := ul.AjukanSoal(ctx, guruA, u.ID); !errors.Is(err, ujian.ErrSoalKosong) {
		t.Fatalf("ajukan tanpa soal: %v", err)
	}
	seedSoal(t, conn, u.ID)
	if err := ul.AjukanSoal(ctx, guruB, u.ID); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru bukan pengampu: %v", err)
	}
	if err := ul.AjukanSoal(ctx, guruA, u.ID); err != nil {
		t.Fatal(err)
	}
	if err := ul.AjukanSoal(ctx, guruA, u.ID); !errors.Is(err, ujian.ErrStatusSoal) {
		t.Fatalf("ajukan dua kali: %v", err)
	}
	if err := ul.TarikPengajuan(ctx, guruA, u.ID); err != nil || status().StatusSoal != ujian.StatusSoalDraf {
		t.Fatalf("tarik: %v %q", err, status().StatusSoal)
	}
	if err := ul.AjukanSoal(ctx, guruA, u.ID); err != nil {
		t.Fatal(err)
	}

	if err := ul.MintaRevisi(ctx, admin, u.ID, "  "); !errors.Is(err, ujian.ErrCatatanSoal) {
		t.Fatalf("revisi tanpa catatan: %v", err)
	}
	if err := ul.MintaRevisi(ctx, guruA, u.ID, "x"); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru minta revisi: %v", err)
	}
	if err := ul.MintaRevisi(ctx, admin, u.ID, "Soal 3 kuncinya salah"); err != nil {
		t.Fatal(err)
	}
	if x := status(); x.StatusSoal != ujian.StatusSoalRevisi || x.CatatanSoal != "Soal 3 kuncinya salah" {
		t.Fatalf("sesudah revisi: %+v", x)
	}
	if err := ul.MintaRevisi(ctx, admin, u.ID, "lagi"); !errors.Is(err, ujian.ErrStatusSoal) {
		t.Fatalf("revisi dari revisi: %v", err)
	}
	if err := ul.LoloskanSoal(ctx, guruA, u.ID); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru meloloskan: %v", err)
	}
	if err := ul.LoloskanSoal(ctx, admin, u.ID); err != nil {
		t.Fatal(err)
	}
	if x := status(); x.StatusSoal != ujian.StatusSoalLolos || x.CatatanSoal != "" {
		t.Fatalf("sesudah lolos: %+v", x)
	}
	if err := ul.TarikPengajuan(ctx, guruA, u.ID); !errors.Is(err, ujian.ErrStatusSoal) {
		t.Fatalf("tarik sesudah lolos: %v", err)
	}
	if err := ul.MintaRevisi(ctx, admin, u.ID, "Buka lagi"); err != nil {
		t.Fatalf("revisi dari lolos: %v", err)
	}

	// Tenggat lewat: guru tidak bisa mengajukan, admin bisa.
	lalu := time.Now().Add(-time.Hour)
	if n, err := ul.AturSoalMassal(ctx, admin, []uint64{u.ID, u.ID}, ujian.AturanSoal{UbahTenggat: true, Tenggat: &lalu,
		UbahTarget: true, Target: ujian.TargetSoal{PG: 30, Jodoh: 10, Essay: 5}}); err != nil || n != 1 {
		t.Fatalf("atur massal: n=%d err=%v", n, err)
	}
	if err := ul.AjukanSoal(ctx, guruA, u.ID); !errors.Is(err, ujian.ErrTenggatSoal) {
		t.Fatalf("ajukan lewat tenggat: %v", err)
	}
	if err := ul.AjukanSoal(ctx, admin, u.ID); err != nil {
		t.Fatalf("admin mengajukan lewat tenggat: %v", err)
	}
	x := status()
	if x.TenggatSoal == nil || x.Target != (ujian.TargetSoal{PG: 30, Jodoh: 10, Essay: 5}) {
		t.Fatalf("tenggat/target tidak tersimpan: %+v", x)
	}
	if _, err := ul.AturSoalMassal(ctx, admin, []uint64{u.ID}, ujian.AturanSoal{UbahTenggat: true}); err != nil || status().TenggatSoal != nil {
		t.Fatalf("hapus tenggat: %v", err)
	}
	if _, err := ul.AturSoalMassal(ctx, guruA, []uint64{u.ID}, ujian.AturanSoal{UbahTenggat: true}); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru atur massal: %v", err)
	}
	if _, err := ul.AturSoalMassal(ctx, admin, nil, ujian.AturanSoal{UbahTenggat: true}); !errors.Is(err, ujian.ErrInputAturan) {
		t.Fatalf("tanpa ujian: %v", err)
	}
	if _, err := ul.AturSoalMassal(ctx, admin, []uint64{u.ID, 999999}, ujian.AturanSoal{UbahTarget: true}); !errors.Is(err, ujian.ErrUjianTidakAda) {
		t.Fatalf("id tak ada membatalkan semua: %v", err)
	}
	if status().Target.PG != 30 {
		t.Fatal("perubahan harus batal seluruhnya")
	}

	daftar, err := ul.DaftarVerifikasi(ctx, admin, "")
	if err != nil || len(daftar) != 1 {
		t.Fatalf("daftar verifikasi: %v %+v", err, daftar)
	}
	b := daftar[0]
	if b.NamaMapel != "Matematika" || b.Jumlah.PG != 1 || b.Jumlah.Total != 1 || b.Lengkap() || b.Pengampu != "guru_a_uj" {
		t.Fatalf("baris verifikasi: %+v", b)
	}
	if d, _ := ul.DaftarVerifikasi(ctx, admin, ujian.StatusSoalLolos); len(d) != 0 {
		t.Fatalf("saring lolos: %+v", d)
	}
	if _, err := ul.DaftarVerifikasi(ctx, guruA, ""); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru membaca papan: %v", err)
	}
	if j, err := ul.HitungSoal(ctx, guruA, u.ID); err != nil || j.PG != 1 {
		t.Fatalf("hitung soal: %+v %v", j, err)
	}

	var audit int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas WHERE objek = 'ujian' AND objek_id = ? AND aksi LIKE 'ujian.%_soal'`, u.ID).Scan(&audit); err != nil || audit < 8 {
		t.Fatalf("audit verifikasi: %d %v", audit, err)
	}
}
