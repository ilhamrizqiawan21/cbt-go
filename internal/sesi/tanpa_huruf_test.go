package sesi_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"cbt-go/internal/bank"
	"cbt-go/internal/sesi"
)

func TestTanpaHurufPG(t *testing.T) {
	biasa := []bank.OpsiPG{{ID: "A", Teks: "Merah"}, {ID: "B", Teks: "Biru"}}
	rujuk := []bank.OpsiPG{{ID: "A", Teks: "Merah"}, {ID: "B", Teks: "A dan C benar"}}
	for _, tc := range []struct {
		nama       string
		huruf      bool
		pertanyaan string
		opsi       []bank.OpsiPG
		mau        bool
	}{
		{"ujian memakai huruf", true, "Warna langit?", biasa, false},
		{"tanpa huruf", false, "Warna langit?", biasa, true},
		{"opsi menyebut huruf", false, "Warna langit?", rujuk, false},
		{"pertanyaan menyebut pilihan", false, "Mengapa pilihan B salah?", biasa, false},
	} {
		if got := sesi.TanpaHurufPG(tc.huruf, tc.pertanyaan, tc.opsi); got != tc.mau {
			t.Errorf("%s: TanpaHurufPG = %v, harap %v", tc.nama, got, tc.mau)
		}
	}
}

func TestMuat_TanpaHuruf(t *testing.T) {
	f := mulaiBaru(t)
	ctx := context.Background()

	pgBiasa := seedSoalMuat(t, f, 1, "pg", "Warna langit?", opsiPGMuat, `"A"`, "2.00")
	pgRujuk := mulaiExec(t, f.c,
		`INSERT INTO soal (ujian_id, urutan, tipe, pertanyaan, arah_teks, opsi, kunci, bobot) VALUES (?, 2, 'pg', 'Pilih', 'ltr', ?, '"A"', 2.00)`,
		f.u, `[{"id":"A","teks":"Satu"},{"id":"B","teks":"A dan C benar"},{"id":"C","teks":"Tiga"}]`)
	jodoh := mulaiExec(t, f.c,
		`INSERT INTO soal (ujian_id, urutan, tipe, pertanyaan, arah_teks, opsi, kunci, bobot) VALUES (?, 3, 'menjodohkan', 'Pasangkan', 'ltr', ?, '{"k1":"n1"}', 2.00)`,
		f.u, opsiJodohMuat)
	info := f.mulai(t)

	muat := func() map[uint64]sesi.SoalSesi {
		t.Helper()
		m, err := f.l.Muat(ctx, f.p, info.SesiID)
		if err != nil {
			t.Fatalf("Muat: %v", err)
		}
		peta := map[uint64]sesi.SoalSesi{}
		for _, s := range m.Soal {
			peta[s.ID] = s
		}
		return peta
	}

	// Ujian lama: kolom bawaan TRUE, huruf tetap tampil dan JSON tidak memuat tanpa_huruf.
	for id, s := range muat() {
		if s.TanpaHuruf {
			t.Fatalf("soal %d tanpa huruf padahal huruf_opsi bawaan TRUE", id)
		}
		raw, _ := json.Marshal(s)
		if strings.Contains(string(raw), "tanpa_huruf") {
			t.Fatalf("JSON memuat tanpa_huruf saat false: %s", raw)
		}
	}

	mulaiExec(t, f.c, `UPDATE ujian SET huruf_opsi = FALSE WHERE id = ?`, f.u)
	peta := muat()
	if !peta[pgBiasa].TanpaHuruf {
		t.Fatalf("PG biasa harus tanpa huruf")
	}
	if peta[pgRujuk].TanpaHuruf {
		t.Fatalf("PG yang menyebut huruf harus tetap berhuruf")
	}
	if peta[jodoh].TanpaHuruf {
		t.Fatalf("menjodohkan tidak memakai huruf")
	}
}
