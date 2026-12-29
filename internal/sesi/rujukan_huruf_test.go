package sesi

import (
	"encoding/json"
	"testing"

	"cbt-go/internal/bank"
)

func TestOpsiMerujukHuruf(t *testing.T) {
	for _, tc := range []struct {
		teks string
		mau  bool
	}{
		{"A dan B benar", true},
		{"Jawaban A, B, dan C benar", true},
		{"a dan c benar", true},
		{"Pilihan B salah", true},
		{"jawaban (a) dan (b)", true},
		{"A & D", true},
		{"Bukan A maupun B", true},
		{"Vitamin A", false},
		{"Golongan darah B", false},
		{"Air dan batu", false},
		{"Jawaban benar", false},
		{"Pilihan e-commerce", false},
		{"القلم", false},
	} {
		opsi := []bank.OpsiPG{{ID: "A", Teks: "Satu"}, {ID: "B", Teks: tc.teks}}
		if got := opsiMerujukHuruf(opsi); got != tc.mau {
			t.Errorf("%q: got %v, mau %v", tc.teks, got, tc.mau)
		}
	}
}

// Layar siswa memberi huruf menurut posisi, jadi "A dan B benar" hanya tepat bila urutannya asli.
func TestAcakOpsiSoalSiswa_RujukanHurufTidakDiacak(t *testing.T) {
	urutan := func(seed uint64, opsi []bank.OpsiPG) string {
		raw, err := json.Marshal(opsi)
		if err != nil {
			t.Fatal(err)
		}
		hasil, err := acakOpsiSoalSiswa(seed, bank.TipePG, 7, raw, true)
		if err != nil {
			t.Fatal(err)
		}
		var out []bank.OpsiPG
		if err := json.Unmarshal(hasil, &out); err != nil {
			t.Fatal(err)
		}
		var s string
		for _, o := range out {
			s += o.ID
		}
		return s
	}
	biasa := []bank.OpsiPG{{ID: "A", Teks: "Satu"}, {ID: "B", Teks: "Dua"}, {ID: "C", Teks: "Tiga"}, {ID: "D", Teks: "Empat"}}
	merujuk := []bank.OpsiPG{{ID: "A", Teks: "Satu"}, {ID: "B", Teks: "Dua"}, {ID: "C", Teks: "Tiga"}, {ID: "D", Teks: "A dan B benar"}}
	teracak := false
	for seed := uint64(1); seed <= 20; seed++ {
		teracak = teracak || urutan(seed, biasa) != "ABCD"
		if got := urutan(seed, merujuk); got != "ABCD" {
			t.Fatalf("seed %d: pilihan yang merujuk huruf ikut diacak: %s", seed, got)
		}
	}
	if !teracak {
		t.Fatal("pilihan biasa tidak pernah diacak")
	}
}
