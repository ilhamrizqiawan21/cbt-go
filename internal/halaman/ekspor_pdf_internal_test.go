package halaman

import (
	"testing"

	"cbt-go/internal/bank"
	"cbt-go/internal/laporan"
)

func TestIsiSoalPDF_KunciTiapTipe(t *testing.T) {
	t.Parallel()
	kasus := []struct {
		nama       string
		soal       bank.Soal
		br         barisSoal
		tanya      string
		harapKunci string
	}{
		{"pg", bank.Soal{Tipe: bank.TipePG, Pertanyaan: "Ibu kota?"},
			barisSoal{Opsi: []bank.OpsiPG{{ID: "A", Teks: "Jakarta"}, {ID: "B", Teks: "Bandung"}}, KunciPG: "A"},
			"Ibu kota?\nA. Jakarta\nB. Bandung", "A"},
		{"menjodohkan", bank.Soal{Tipe: bank.TipeMenjodohkan, Pertanyaan: "Pasangkan"},
			barisSoal{Pasangan: []pasanganRingkas{{Kiri: "1+1", Kanan: "2"}, {Kiri: "2+2", Kanan: "4"}}},
			"Pasangkan", "1+1 => 2\n2+2 => 4"},
		{"benar", bank.Soal{Tipe: bank.TipeBenarSalah, Pertanyaan: "Bumi bulat", Kunci: []byte(`"benar"`)}, barisSoal{}, "Bumi bulat", "Benar"},
		{"salah", bank.Soal{Tipe: bank.TipeBenarSalah, Pertanyaan: "Bumi datar", Kunci: []byte(`"salah"`)}, barisSoal{}, "Bumi datar", "Salah"},
		{"benar salah rusak", bank.Soal{Tipe: bank.TipeBenarSalah, Pertanyaan: "x", Kunci: []byte(`null`)}, barisSoal{}, "x", "–"},
		{"essay kertas", bank.Soal{Tipe: bank.TipeEssayKertas, Pertanyaan: "Jelaskan"}, barisSoal{}, "Jelaskan", "Manual"},
		{"essay ketik", bank.Soal{Tipe: bank.TipeEssayKetik, Pertanyaan: "Uraikan"}, barisSoal{}, "Uraikan", "Manual"},
	}
	for _, k := range kasus {
		tanya, kunci := isiSoalPDF(k.soal, k.br)
		if tanya != k.tanya || kunci != k.harapKunci {
			t.Errorf("%s: tanya=%q kunci=%q, harap %q %q", k.nama, tanya, kunci, k.tanya, k.harapKunci)
		}
	}
}

func TestBatasiLogEkspor(t *testing.T) {
	t.Parallel()
	kasus := []struct {
		nama           string
		jumlah, total  int
		harapJumlah    int
		harapTerpotong bool
	}{
		{"kosong", 0, 0, 0, false},
		{"di bawah batas", 10, 10, 10, false},
		{"tepat batas", maksBarisEksporLog, maksBarisEksporLog, maksBarisEksporLog, false},
		{"halaman terakhir melewati batas", maksBarisEksporLog + 40, maksBarisEksporLog + 40, maksBarisEksporLog, true},
		{"berhenti di batas, sisa di DB", maksBarisEksporLog, maksBarisEksporLog + 900, maksBarisEksporLog, true},
	}
	for _, k := range kasus {
		baris, terpotong := batasiLogEkspor(make([]laporan.BarisLog, k.jumlah), k.total)
		if len(baris) != k.harapJumlah || terpotong != k.harapTerpotong {
			t.Errorf("%s: jumlah=%d terpotong=%v, harap %d %v", k.nama, len(baris), terpotong, k.harapJumlah, k.harapTerpotong)
		}
	}
}
