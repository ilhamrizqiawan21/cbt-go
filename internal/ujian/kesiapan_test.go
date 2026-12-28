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
