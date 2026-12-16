package bank_test

import (
	"encoding/csv"
	"strings"
	"testing"

	"cbt-go/internal/bank"
)

func TestCSVTitikKomaDenganKutip(t *testing.T) {
	var b strings.Builder
	w := csv.NewWriter(&b)
	w.Comma = ';'
	if err := w.Write([]string{"tipe", "pertanyaan"}); err != nil {
		t.Fatal(err)
	}
	if err := w.Write([]string{"essay_kertas", "Jelaskan pernyataan berikut; berikan contoh."}); err != nil {
		t.Fatal(err)
	}
	w.Flush()
	if err := w.Error(); err != nil {
		t.Fatal(err)
	}
	got, err := bank.BacaButir(strings.NewReader(b.String()), bank.FormatCSV)
	if err != nil || len(got) != 1 || got[0].Galat != "" || got[0].Masukan.Pertanyaan != "Jelaskan pernyataan berikut; berikan contoh." {
		t.Fatalf("baris=%+v, hasil=%v", got, err)
	}
}

func TestCSVBobotDiLuarJangkauan(t *testing.T) {
	for _, bobot := range []string{"100.01", "4611686018427387904", "1.-1"} {
		data := "tipe,pertanyaan,bobot\nessay_kertas,Soal," + bobot + "\n"
		got, err := bank.BacaButir(strings.NewReader(data), bank.FormatCSV)
		if err != nil || len(got) != 1 {
			t.Fatalf("hasil=%+v err=%v", got, err)
		}
		if got[0].Kolom != "bobot" || got[0].Galat == "" {
			t.Errorf("bobot=%s parsed=%d galat=%q", bobot, got[0].Masukan.BobotSeratus, got[0].Galat)
		}
	}
}
