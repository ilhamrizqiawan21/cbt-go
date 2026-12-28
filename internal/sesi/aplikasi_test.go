package sesi_test

import (
	"context"
	"errors"
	"testing"

	"cbt-go/internal/sesi"
)

// EB-06 (G-124): melepas sematan layar di APK langsung mengunci ujian tanpa menunggu batas.
func TestPelanggaran_LepasSematanLangsungKunci(t *testing.T) {
	t.Parallel()
	if !sesi.JenisSah(sesi.JenisLepasSematan) {
		t.Fatal("lepas_sematan harus sah")
	}
	f := pelBaru(t)
	pelBatas(t, f, 5)
	out := pelCatat(t, f, sesi.JenisLepasSematan)
	if out.Diabaikan || out.Pelanggaran != 1 || out.Status != sesi.StatusKeluarPaksa {
		t.Fatalf("lepas_sematan: %+v, ingin langsung keluar_paksa", out)
	}
	pelJumlah(t, f, 1)
}

func TestPINKeluar_DibuatSekaliStabil(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	a, err := f.l.PINKeluar(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	b, err := f.l.PINKeluar(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if a != b || len(a) != 6 {
		t.Fatalf("PIN %q lalu %q, ingin 6 digit dan tetap", a, b)
	}
	for _, c := range a {
		if c < '0' || c > '9' {
			t.Fatalf("PIN %q bukan angka", a)
		}
	}
}

// EB-02 (G-124): PIN keluar benar = sesi dikunci (keluar_paksa) tanpa baris pelanggaran,
// dicatat di log_aktivitas; siswa lanjut hanya setelah pengawas membuka kunci.
func TestKeluarAplikasi(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := pelBaru(t)
	pin, err := f.l.PINKeluar(ctx)
	if err != nil {
		t.Fatal(err)
	}
	salah := "000000"
	if pin == salah {
		salah = "111111"
	}
	status := func() sesi.Status {
		var s sesi.Status
		if err := f.c.QueryRow("SELECT status FROM sesi_ujian WHERE id=?", f.id).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}

	for _, p := range []string{salah, "", "12345", "abcdef", pin + "0"} {
		if err := f.l.KeluarAplikasi(ctx, f.p, f.id, p); !errors.Is(err, sesi.ErrPINKeluarSalah) {
			t.Fatalf("PIN %q: err=%v, ingin ErrPINKeluarSalah", p, err)
		}
	}
	if s := status(); s != sesi.StatusSedangUjian {
		t.Fatalf("setelah PIN salah status=%s", s)
	}

	lain := f.p
	lain.SiswaID++
	if err := f.l.KeluarAplikasi(ctx, lain, f.id, pin); !errors.Is(err, sesi.ErrSesiTidakAda) {
		t.Fatalf("siswa lain: %v", err)
	}
	lama := f.p
	lama.DeviceHash = "perangkat-lama"
	if err := f.l.KeluarAplikasi(ctx, lama, f.id, pin); !errors.Is(err, sesi.ErrTokenLama) {
		t.Fatalf("perangkat lama: %v", err)
	}

	if err := f.l.KeluarAplikasi(ctx, f.p, f.id, pin); err != nil {
		t.Fatal(err)
	}
	if s := status(); s != sesi.StatusKeluarPaksa {
		t.Fatalf("setelah PIN benar status=%s, ingin keluar_paksa", s)
	}
	pelJumlah(t, f, 0)
	var log int
	if err := f.c.QueryRow("SELECT COUNT(*) FROM log_aktivitas WHERE aksi='sesi.keluar_aplikasi' AND objek='sesi' AND objek_id=?", f.id).Scan(&log); err != nil {
		t.Fatal(err)
	}
	if log != 1 {
		t.Fatalf("log keluar_aplikasi=%d ingin 1", log)
	}
	if err := f.l.KeluarAplikasi(ctx, f.p, f.id, pin); !errors.Is(err, sesi.ErrSesiTidakAktif) {
		t.Fatalf("keluar kedua: %v, ingin ErrSesiTidakAktif", err)
	}
	// Sesi sudah terkunci: PIN tetap diperiksa lebih dulu, supaya siswa terkunci tidak bisa
	// keluar dari APK tanpa PIN (klien mengizinkan keluar pada sesi_tidak_aktif).
	if err := f.l.KeluarAplikasi(ctx, f.p, f.id, salah); !errors.Is(err, sesi.ErrPINKeluarSalah) {
		t.Fatalf("PIN salah pada sesi terkunci: %v, ingin ErrPINKeluarSalah", err)
	}
}
