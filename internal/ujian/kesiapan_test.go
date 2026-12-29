package ujian_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/ujian"
)

func kodeMasalah(k ujian.Kesiapan) map[string]bool {
	out := map[string]bool{}
	for _, m := range k.Masalah {
		out[m.Kode] = true
	}
	return out
}

// UJ-08 (G-122): cek kesiapan menandai ujian tanpa soal, tanpa rombel, PIN mapel belum
// ada untuk jenjang peserta, jadwal bentrok pada rombel yang sama, dan mapel tanpa pengampu.
func TestKesiapan(t *testing.T) {
	conn, ul, ml, adminID, guruAID, _, mapelAID, mapelBID := setupLayanan(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	admin := auth.Pelaku{ID: adminID, Peran: auth.PeranAdmin}

	var besok time.Time
	if err := conn.QueryRow(`SELECT TIMESTAMP(CURDATE() + INTERVAL 1 DAY, '08:00:00')`).Scan(&besok); err != nil {
		t.Fatal(err)
	}
	buat := func(judul string, mapel uint64, mulai time.Time, jam int) ujian.Ujian {
		u, err := ul.Buat(ctx, admin, ujian.Masukan{Judul: judul, MapelID: mapel, DurasiMenit: 60, Mulai: mulai, Selesai: mulai.Add(time.Duration(jam) * time.Hour)})
		if err != nil {
			t.Fatal(err)
		}
		return u
	}
	k7 := seedKelas(t, conn, "7A", 7)
	k8 := seedKelas(t, conn, "8A", 8)

	siap := buat("PAS Matematika", mapelAID, besok, 2)
	seedSoal(t, conn, siap.ID)
	if err := ul.LoloskanSoal(ctx, admin, siap.ID); err != nil {
		t.Fatal(err)
	}
	if err := ul.AturKelas(ctx, admin, siap.ID, []uint64{k7}); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO pin_mapel (mapel_id, tingkat, pin) VALUES (?, 7, '135790')`, mapelAID); err != nil {
		t.Fatal(err)
	}

	kosong := buat("PAS Bahasa", mapelBID, besok.Add(24*time.Hour), 2)
	if err := ml.AturGuru(ctx, adminID, mapelBID, nil); err != nil {
		t.Fatal(err)
	}

	bentrok := buat("Remedial Matematika", mapelAID, besok.Add(time.Hour), 2)
	seedSoal(t, conn, bentrok.ID)
	if err := ul.AturKelas(ctx, admin, bentrok.ID, []uint64{k7, k8}); err != nil {
		t.Fatal(err)
	}

	lewat := buat("PTS Lama", mapelAID, besok.Add(-72*time.Hour), 1)
	_ = lewat

	daftar, err := ul.Kesiapan(ctx, admin)
	if err != nil {
		t.Fatal(err)
	}
	if len(daftar) != 3 {
		t.Fatalf("ujian belum selesai %d, harap 3 (yang sudah lewat tidak dicek): %+v", len(daftar), daftar)
	}
	per := map[uint64]ujian.Kesiapan{}
	for _, k := range daftar {
		per[k.UjianID] = k
	}
	if k := per[siap.ID]; !k.Siap() || len(k.Masalah) != 1 || !kodeMasalah(k)["bentrok"] {
		t.Fatalf("PAS Matematika hanya bentrok jadwal: %+v", k)
	}
	if m := kodeMasalah(per[kosong.ID]); m["belum_lolos"] || !m["tanpa_soal"] || !m["tanpa_rombel"] || !m["tanpa_pengampu"] || per[kosong.ID].Siap() {
		t.Fatalf("ujian kosong: %+v", per[kosong.ID])
	}
	if m := kodeMasalah(per[bentrok.ID]); !m["pin"] || !m["bentrok"] || !m["belum_lolos"] || m["tanpa_soal"] || per[bentrok.ID].Siap() {
		t.Fatalf("ujian bentrok tanpa PIN kelas 8: %+v", per[bentrok.ID])
	}
	if per[bentrok.ID].Peserta != 0 || per[siap.ID].JumlahSoal != 1 {
		t.Fatalf("hitungan: %+v %+v", per[bentrok.ID], per[siap.ID])
	}

	if _, err := ul.Kesiapan(ctx, auth.Pelaku{ID: guruAID, Peran: auth.PeranGuru}); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru membaca kesiapan: %v", err)
	}
}

// MS-10 (K1): peserta aktif tanpa nomor peserta tidak bisa login, jadi kesiapan menandai
// ujiannya Bahaya dengan jumlahnya. Siswa nonaktif dan rombel lain tidak dihitung.
func TestKesiapan_TanpaNomor(t *testing.T) {
	conn, ul, _, adminID, _, _, mapelAID, _ := setupLayanan(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	admin := auth.Pelaku{ID: adminID, Peran: auth.PeranAdmin}

	var besok time.Time
	if err := conn.QueryRow(`SELECT TIMESTAMP(CURDATE() + INTERVAL 1 DAY, '08:00:00')`).Scan(&besok); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO pin_mapel (mapel_id, tingkat, pin) VALUES (?, 7, '135790')`, mapelAID); err != nil {
		t.Fatal(err)
	}
	siswa := func(nis, nomor string, kelas uint64, aktif bool) {
		if _, err := conn.Exec(`INSERT INTO siswa (nis, nomor_peserta, nama, kelas_id, aktif) VALUES (?, ?, 'S', ?, ?)`, nis, nomor, kelas, aktif); err != nil {
			t.Fatal(err)
		}
	}
	kLengkap := seedKelas(t, conn, "7A", 7)
	siswa("N-A1", "P-A1", kLengkap, true)
	siswa("N-A2", "P-A2", kLengkap, true)
	siswa("N-A3", "", kLengkap, false) // nonaktif: tidak dihitung
	kSebagian := seedKelas(t, conn, "7B", 7)
	siswa("N-B1", "P-B1", kSebagian, true)
	siswa("N-B2", "", kSebagian, true)
	kKosong := seedKelas(t, conn, "7C", 7)
	siswa("N-C1", "", kKosong, true)
	siswa("N-C2", "", kKosong, true)

	buat := func(judul string, jam int, kelas uint64) uint64 {
		mulai := besok.Add(time.Duration(jam*3) * time.Hour)
		u, err := ul.Buat(ctx, admin, ujian.Masukan{Judul: judul, MapelID: mapelAID, DurasiMenit: 60, Mulai: mulai, Selesai: mulai.Add(time.Hour)})
		if err != nil {
			t.Fatal(err)
		}
		seedSoal(t, conn, u.ID)
		if err := ul.LoloskanSoal(ctx, admin, u.ID); err != nil {
			t.Fatal(err)
		}
		if err := ul.AturKelas(ctx, admin, u.ID, []uint64{kelas}); err != nil {
			t.Fatal(err)
		}
		return u.ID
	}
	lengkap := buat("Lengkap", 0, kLengkap)
	sebagian := buat("Sebagian", 1, kSebagian)
	kosong := buat("Kosong", 2, kKosong)

	daftar, err := ul.Kesiapan(ctx, admin)
	if err != nil {
		t.Fatal(err)
	}
	per := map[uint64]ujian.Kesiapan{}
	for _, k := range daftar {
		per[k.UjianID] = k
	}
	if k := per[lengkap]; !k.Siap() || kodeMasalah(k)["tanpa_nomor"] || k.Peserta != 2 || k.TanpaNomor != 0 {
		t.Fatalf("semua bernomor harus siap: %+v", k)
	}
	cek := func(id uint64, tanpa, peserta int, teks string) {
		t.Helper()
		k := per[id]
		if k.Siap() || k.TanpaNomor != tanpa || k.Peserta != peserta {
			t.Fatalf("ujian %d: harap tanpa nomor %d dari %d dan tidak siap: %+v", id, tanpa, peserta, k)
		}
		for _, m := range k.Masalah {
			if m.Kode == "tanpa_nomor" {
				if m.Tingkat != ujian.MasalahBahaya || !strings.Contains(m.Teks, teks) {
					t.Fatalf("masalah tanpa_nomor: %+v", m)
				}
				return
			}
		}
		t.Fatalf("ujian %d tanpa masalah tanpa_nomor: %+v", id, k)
	}
	cek(sebagian, 1, 2, "1 dari 2 peserta")
	cek(kosong, 2, 2, "2 dari 2 peserta")
}
