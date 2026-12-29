package bank_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
)

// G-144: guru tidak bisa mengubah soal yang diajukan/lolos atau lewat tenggat; admin selalu bisa.
func TestSoal_KunciVerifikasiPanitia(t *testing.T) {
	conn, ls, adminID, guruAID, _, ujianID := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	guru := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	admin := auth.Pelaku{ID: adminID, Peran: auth.PeranAdmin}
	essay := bank.MasukanSoal{Tipe: bank.TipeEssayKertas, Pertanyaan: "Jelaskan"}

	s, err := ls.Buat(ctx, guru, ujianID, essay)
	if err != nil {
		t.Fatalf("draf: guru boleh menambah soal: %v", err)
	}
	atur := func(q string, args ...any) {
		t.Helper()
		if _, err := conn.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	kasus := []struct {
		nama  string
		siap  func()
		harap error
	}{
		{"diajukan", func() { atur(`UPDATE ujian SET status_soal='diajukan' WHERE id=?`, ujianID) }, bank.ErrSoalDiajukan},
		{"lolos", func() { atur(`UPDATE ujian SET status_soal='lolos' WHERE id=?`, ujianID) }, bank.ErrSoalLolos},
		{"revisi lewat tenggat", func() {
			atur(`UPDATE ujian SET status_soal='revisi', tenggat_soal = NOW() - INTERVAL 1 MINUTE WHERE id=?`, ujianID)
		}, bank.ErrTenggatSoal},
	}
	for _, k := range kasus {
		k.siap()
		if _, err := ls.Buat(ctx, guru, ujianID, essay); !errors.Is(err, k.harap) || !errors.Is(err, bank.ErrSoalTerkunci) {
			t.Fatalf("%s: Buat guru = %v, harap %v", k.nama, err, k.harap)
		}
		if _, err := ls.Ubah(ctx, guru, s.ID, essay); !errors.Is(err, k.harap) {
			t.Fatalf("%s: Ubah guru = %v", k.nama, err)
		}
		if err := ls.Hapus(ctx, guru, s.ID); !errors.Is(err, k.harap) {
			t.Fatalf("%s: Hapus guru = %v", k.nama, err)
		}
		if err := ls.AturUrutan(ctx, guru, ujianID, []uint64{s.ID}); !errors.Is(err, k.harap) {
			t.Fatalf("%s: AturUrutan guru = %v", k.nama, err)
		}
		if _, err := ls.Ubah(ctx, admin, s.ID, essay); err != nil {
			t.Fatalf("%s: admin tetap boleh mengubah: %v", k.nama, err)
		}
		if bank.PesanTerkunci(err) == "" {
			t.Fatal("pesan kosong")
		}
	}

	atur(`UPDATE ujian SET status_soal='revisi', tenggat_soal = NOW() + INTERVAL 1 DAY WHERE id=?`, ujianID)
	if _, err := ls.Ubah(ctx, guru, s.ID, essay); err != nil {
		t.Fatalf("revisi sebelum tenggat: guru boleh mengubah: %v", err)
	}
}
