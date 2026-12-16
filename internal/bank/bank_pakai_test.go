package bank_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
)

// BS-12: ambil butir bank ke ujian (salinan beku) dan simpan soal ujian ke bank.

func TestBankPakai_AmbilDariBankSalinanBeku(t *testing.T) {
	conn, ls, _, guruAID, _, ujianID := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	lb := ls.Bank()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	mapel := mapelBank(t, conn)

	m1 := butirPG(mapel, "Butir satu")
	m1.BobotSeratus = 350
	b1, err := lb.Buat(ctx, guruA, m1)
	if err != nil {
		t.Fatalf("Buat b1: %v", err)
	}
	b2, err := lb.Buat(ctx, guruA, butirPG(mapel, "Butir dua"))
	if err != nil {
		t.Fatalf("Buat b2: %v", err)
	}
	if _, err := ls.Buat(ctx, guruA, ujianID, bank.MasukanSoal{Tipe: bank.TipePG, Pertanyaan: "Sudah ada", Opsi: opsiPGSah, Kunci: kunciPGSah}); err != nil {
		t.Fatalf("Buat soal awal: %v", err)
	}

	got, err := lb.AmbilKeUjian(ctx, guruA, ujianID, []uint64{b2.ID, b1.ID})
	if err != nil {
		t.Fatalf("AmbilKeUjian: %v", err)
	}
	if len(got) != 2 || got[0].Pertanyaan != "Butir dua" || got[1].Pertanyaan != "Butir satu" || got[0].Urutan != 2 || got[1].Urutan != 3 || got[1].BobotSeratus != 350 {
		t.Fatalf("salinan tidak sesuai urutan pilihan: %+v", got)
	}
	var asal uint64
	if err := conn.QueryRow(`SELECT bank_soal_id FROM soal WHERE id = ?`, got[1].ID).Scan(&asal); err != nil || asal != b1.ID {
		t.Fatalf("bank_soal_id = %d err=%v, harap %d", asal, err, b1.ID)
	}

	// Mengubah bank tidak mengubah soal ujian (salinan beku).
	m1.Pertanyaan = "Butir satu DIUBAH"
	if _, err := lb.Ubah(ctx, guruA, b1.ID, m1); err != nil {
		t.Fatalf("Ubah b1: %v", err)
	}
	var teks string
	if err := conn.QueryRow(`SELECT pertanyaan FROM soal WHERE id = ?`, got[1].ID).Scan(&teks); err != nil || teks != "Butir satu" {
		t.Fatalf("soal ujian ikut berubah: %q err=%v", teks, err)
	}
	var n int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas WHERE aksi = ?`, string(audit.AksiBankSoalAmbil)).Scan(&n); err != nil || n != 1 {
		t.Fatalf("audit ambil = %d err=%v, harap 1", n, err)
	}
}

func TestBankPakai_AmbilDariBankPenolakan(t *testing.T) {
	conn, ls, adminID, guruAID, guruBID, ujianID := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	lb := ls.Bank()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	guruB := auth.Pelaku{ID: guruBID, Peran: auth.PeranGuru}
	admin := auth.Pelaku{ID: adminID, Peran: auth.PeranAdmin}
	mapel := mapelBank(t, conn)

	b, err := lb.Buat(ctx, guruA, butirPG(mapel, "Milik A"))
	if err != nil {
		t.Fatalf("Buat: %v", err)
	}
	if _, err := lb.AmbilKeUjian(ctx, guruA, ujianID, nil); !errors.Is(err, bank.ErrInputSoal) {
		t.Fatalf("daftar kosong: %v, harap ErrInputSoal", err)
	}
	if _, err := lb.AmbilKeUjian(ctx, guruA, ujianID, []uint64{b.ID, b.ID}); !errors.Is(err, bank.ErrInputSoal) {
		t.Fatalf("duplikat: %v, harap ErrInputSoal", err)
	}
	if _, err := lb.AmbilKeUjian(ctx, guruB, ujianID, []uint64{b.ID}); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru B atas ujian A: %v, harap ErrTidakBerwenang", err)
	}
	if _, err := lb.AmbilKeUjian(ctx, guruA, ujianID, []uint64{b.ID + 999}); !errors.Is(err, bank.ErrButirTidakAda) {
		t.Fatalf("butir tidak ada: %v", err)
	}

	// Butir mapel lain ditolak.
	res, err := conn.Exec(`INSERT INTO mapel (kode, nama) VALUES ('IPA-BS', 'IPA')`)
	if err != nil {
		t.Fatalf("seed mapel: %v", err)
	}
	mapel2, _ := res.LastInsertId()
	bAdmin, err := lb.Buat(ctx, admin, butirPG(uint64(mapel2), "Mapel lain"))
	if err != nil {
		t.Fatalf("Buat admin: %v", err)
	}
	if _, err := lb.AmbilKeUjian(ctx, admin, ujianID, []uint64{bAdmin.ID}); !errors.Is(err, bank.ErrInputSoal) {
		t.Fatalf("beda mapel: %v, harap ErrInputSoal", err)
	}

	// Ujian berjalan terkunci (BS-07).
	seedSesiBank(t, conn, ujianID, "9001", "sedang_ujian")
	if _, err := lb.AmbilKeUjian(ctx, guruA, ujianID, []uint64{b.ID}); !errors.Is(err, bank.ErrSoalTerkunci) {
		t.Fatalf("ujian berjalan: %v, harap ErrSoalTerkunci", err)
	}
}

func TestBankPakai_SimpanKeBank(t *testing.T) {
	conn, ls, _, guruAID, guruBID, ujianID := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	lb := ls.Bank()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	guruB := auth.Pelaku{ID: guruBID, Peran: auth.PeranGuru}

	s1, err := ls.Buat(ctx, guruA, ujianID, bank.MasukanSoal{Tipe: bank.TipePG, Pertanyaan: "Soal ujian 1", Opsi: opsiPGSah, Kunci: kunciPGSah, BobotSeratus: 300})
	if err != nil {
		t.Fatalf("Buat s1: %v", err)
	}
	s2, err := ls.Buat(ctx, guruA, ujianID, bank.MasukanSoal{Tipe: bank.TipePG, Pertanyaan: "Soal ujian 2", Opsi: opsiPGSah, Kunci: kunciPGSah})
	if err != nil {
		t.Fatalf("Buat s2: %v", err)
	}

	if _, err := lb.SimpanDariUjian(ctx, guruB, ujianID, []uint64{s1.ID}); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru B: %v, harap ErrTidakBerwenang", err)
	}
	if _, err := lb.SimpanDariUjian(ctx, guruA, ujianID, []uint64{s1.ID, s2.ID + 999}); !errors.Is(err, bank.ErrInputSoal) {
		t.Fatalf("soal bukan milik ujian: %v, harap ErrInputSoal", err)
	}

	butir, err := lb.SimpanDariUjian(ctx, guruA, ujianID, []uint64{s2.ID, s1.ID})
	if err != nil {
		t.Fatalf("SimpanDariUjian: %v", err)
	}
	if len(butir) != 2 || butir[0].Pertanyaan != "Soal ujian 2" || butir[1].Pertanyaan != "Soal ujian 1" || butir[1].BobotSeratus != 300 ||
		butir[0].PemilikID != guruAID || butir[0].NamaMapel != "Matematika" {
		t.Fatalf("butir tidak sesuai: %+v", butir)
	}
	var asal uint64
	if err := conn.QueryRow(`SELECT bank_soal_id FROM soal WHERE id = ?`, s1.ID).Scan(&asal); err == nil && asal != 0 {
		t.Fatalf("soal ujian asal tidak boleh berubah penandanya: %d", asal)
	}
	var n int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas WHERE aksi = ?`, string(audit.AksiBankSoalSimpan)).Scan(&n); err != nil || n != 1 {
		t.Fatalf("audit simpan = %d err=%v, harap 1", n, err)
	}
	// Boleh disimpan dari ujian yang sedang berjalan (hanya dibaca).
	seedSesiBank(t, conn, ujianID, "9002", "sedang_ujian")
	if _, err := lb.SimpanDariUjian(ctx, guruA, ujianID, []uint64{s1.ID}); err != nil {
		t.Fatalf("simpan dari ujian berjalan: %v", err)
	}
}

// BS-13: aksi massal.

func TestBankMassal_UbahDanHapus(t *testing.T) {
	conn, ls, _, guruAID, guruBID, _ := setupBank(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	lb := ls.Bank()
	guruA := auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}
	guruB := auth.Pelaku{ID: guruBID, Peran: auth.PeranGuru}
	mapel := mapelBank(t, conn)

	var ids []uint64
	for _, q := range []string{"a", "b", "c"} {
		m := butirPG(mapel, "Butir "+q)
		m.Tag = []string{"lama", "tetap"}
		b, err := lb.Buat(ctx, guruA, m)
		if err != nil {
			t.Fatalf("Buat: %v", err)
		}
		ids = append(ids, b.ID)
	}
	tingkat, level := 8, "C3"
	n, err := lb.UbahMassal(ctx, guruA, ids[:2], UbahMassalCocok(&tingkat, &level, []string{" Baru "}, []string{"lama"}))
	if err != nil || n != 2 {
		t.Fatalf("UbahMassal = %d err=%v", n, err)
	}
	b0, _ := lb.Ambil(ctx, guruA, ids[0])
	b2, _ := lb.Ambil(ctx, guruA, ids[2])
	if b0.Tingkat != 8 || b0.Level != "C3" || len(b0.Tag) != 2 || b0.Tag[0] != "baru" || b0.Tag[1] != "tetap" {
		t.Fatalf("butir 0 tidak sesuai: %+v", b0)
	}
	if b2.Tingkat != 0 || b2.Level != "" || len(b2.Tag) != 2 || b2.Tag[0] != "lama" {
		t.Fatalf("butir 2 tidak boleh berubah: %+v", b2)
	}
	// Tingkat 0 = semua tingkat; level "" = kosongkan.
	nol, kosong := 0, ""
	if _, err := lb.UbahMassal(ctx, guruA, ids[:1], UbahMassalCocok(&nol, &kosong, nil, nil)); err != nil {
		t.Fatalf("kosongkan: %v", err)
	}
	b0, _ = lb.Ambil(ctx, guruA, ids[0])
	if b0.Tingkat != 0 || b0.Level != "" {
		t.Fatalf("seharusnya dikosongkan: %+v", b0)
	}
	// Validasi dan kepemilikan: semua-atau-tidak-sama-sekali.
	salah := "C9"
	if _, err := lb.UbahMassal(ctx, guruA, ids, UbahMassalCocok(nil, &salah, nil, nil)); !errors.Is(err, bank.ErrInputSoal) {
		t.Fatalf("level salah: %v", err)
	}
	if _, err := lb.UbahMassal(ctx, guruB, ids, UbahMassalCocok(&tingkat, nil, nil, nil)); !errors.Is(err, bank.ErrButirTidakAda) {
		t.Fatalf("guru B: %v, harap ErrButirTidakAda", err)
	}
	b1, _ := lb.Ambil(ctx, guruA, ids[1])
	if b1.Tingkat != 8 {
		t.Fatalf("penolakan tidak boleh mengubah apa pun: %+v", b1)
	}
	if _, err := lb.UbahMassal(ctx, guruA, nil, UbahMassalCocok(&tingkat, nil, nil, nil)); !errors.Is(err, bank.ErrInputSoal) {
		t.Fatalf("daftar kosong: %v", err)
	}

	// Tag melebihi batas 10 per butir ditolak seluruhnya.
	banyak := []string{"t1", "t2", "t3", "t4", "t5", "t6", "t7", "t8", "t9"}
	if _, err := lb.UbahMassal(ctx, guruA, ids[2:], UbahMassalCocok(nil, nil, banyak, nil)); !errors.Is(err, bank.ErrInputSoal) {
		t.Fatalf("tag > 10: %v", err)
	}

	got, err := lb.AmbilBanyak(ctx, guruA, []uint64{ids[2], ids[0]})
	if err != nil || len(got) != 2 || got[0].ID != ids[2] || got[1].ID != ids[0] || len(got[1].Tag) == 0 {
		t.Fatalf("AmbilBanyak = %+v err=%v", got, err)
	}
	if _, err := lb.AmbilBanyak(ctx, guruB, ids[:1]); !errors.Is(err, bank.ErrButirTidakAda) {
		t.Fatalf("AmbilBanyak guru B: %v", err)
	}
	if _, err := lb.HapusMassal(ctx, guruB, ids); !errors.Is(err, bank.ErrButirTidakAda) {
		t.Fatalf("hapus guru B: %v", err)
	}
	n, err = lb.HapusMassal(ctx, guruA, ids[:2])
	if err != nil || n != 2 {
		t.Fatalf("HapusMassal = %d err=%v", n, err)
	}
	var sisa int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM bank_soal WHERE pemilik_id = ?`, guruAID).Scan(&sisa); err != nil || sisa != 1 {
		t.Fatalf("sisa = %d err=%v", sisa, err)
	}
	var audN int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM log_aktivitas WHERE aksi = ?`, string(audit.AksiBankSoalMassal)).Scan(&audN); err != nil || audN != 3 {
		t.Fatalf("audit massal = %d err=%v, harap 3 (2 ubah sukses + 1 hapus; ubah gagal tidak dicatat)", audN, err)
	}
}

// UbahMassalCocok membangun bank.UbahMassal dari argumen ringkas.
func UbahMassalCocok(tingkat *int, level *string, tambah, hapus []string) bank.UbahMassal {
	return bank.UbahMassal{Tingkat: tingkat, Level: level, TambahTag: tambah, HapusTag: hapus}
}
