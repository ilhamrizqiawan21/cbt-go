package analisis_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"cbt-go/internal/analisis"
)

func butirABCD(kunci string) []analisis.Butir {
	out := make([]analisis.Butir, len(kunci))
	for i, k := range kunci {
		out[i] = analisis.Butir{
			SoalID: uint64(i + 1), Nomor: i + 1, Teks: "Soal", Kunci: string(k),
			Opsi: []analisis.Opsi{{ID: "A", Teks: "a"}, {ID: "B", Teks: "b"}, {ID: "C", Teks: "c"}, {ID: "D", Teks: "d"}},
		}
	}
	return out
}

// pesertaDari memecah tiap string menjadi jawaban; "." atau "-" berarti kosong.
func pesertaDari(baris ...string) []analisis.Peserta {
	out := make([]analisis.Peserta, len(baris))
	for i, b := range baris {
		j := make([]string, 0, len(b))
		for _, c := range b {
			if c == '.' || c == '-' {
				j = append(j, "")
			} else {
				j = append(j, string(c))
			}
		}
		out[i] = analisis.Peserta{Jawaban: j}
	}
	return out
}

func dekat(t *testing.T, nama string, got *float64, want float64) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s = nil, want %v", nama, want)
	}
	if math.Abs(*got-want) > 1e-9 {
		t.Errorf("%s = %v, want %v", nama, *got, want)
	}
}

// Nilai acuan dihitung dengan src/itemAnalysis.js (jurnal-harian-guru) pada data yang sama.
func TestHitungSamaDenganMesinAcuan(t *testing.T) {
	butir := butirABCD("ABCDAB")
	peserta := pesertaDari(
		"ABCDAB", "ABCDAA", "ABCCAB", "ABDDAB", "ACCDBB", "BBCDAB",
		"ABCDCC", "DBACAA", "CADBDC", "BCDACD", ".CDA-D", "ABCDAB",
	)
	h, err := analisis.Hitung(butir, peserta)
	if err != nil {
		t.Fatal(err)
	}
	r := h.Ringkasan
	if r.Peserta != 12 || r.JumlahButir != 6 || r.Tertinggi != 6 || r.Terendah != 0 {
		t.Fatalf("ringkasan dasar: %+v", r)
	}
	if r.RerataSkor != 3.5 || r.RerataPersen != 58.33 || !r.SampelKecil || r.VariansNol {
		t.Errorf("rerata/peringatan: %+v", r)
	}
	dekat(t, "sd", r.SimpanganBaku, 2.355)
	dekat(t, "kr20", r.KR20, 0.859)
	dekat(t, "sem", r.SEM, 0.884)
	if r.KategoriKR20 != analisis.RelBaik {
		t.Errorf("kategori KR-20 = %s", r.KategoriKR20)
	}
	if r.ButirPerhatian != 3 {
		t.Errorf("butir perhatian = %d, want 3 (butir 2, 3, 5)", r.ButirPerhatian)
	}

	tes := []struct {
		nomor, benar     int
		p, d, rpb        float64
		kp, kd, rek      string
		curiga           bool
		na, nb           int
		jumlahA, jumlahD int
	}{
		{1, 7, 0.5833, 0.8333, 0.6778, analisis.Sedang, analisis.DSangatBaik, analisis.Pertahankan, false, 6, 3, 7, 1},
		{2, 8, 0.6667, 1, 0.6796, analisis.Sedang, analisis.DSangatBaik, analisis.Revisi, false, 6, 3, 1, 0},
		{3, 7, 0.5833, 0.8333, 0.6778, analisis.Sedang, analisis.DSangatBaik, analisis.Revisi, false, 6, 3, 1, 4},
		{4, 7, 0.5833, 0.8333, 0.6778, analisis.Sedang, analisis.DSangatBaik, analisis.Pertahankan, false, 6, 3, 2, 7},
		{5, 7, 0.5833, 1, 0.5752, analisis.Sedang, analisis.DSangatBaik, analisis.Revisi, true, 6, 3, 7, 1},
		{6, 6, 0.5, 0.8333, 0.6093, analisis.Sedang, analisis.DSangatBaik, analisis.Pertahankan, false, 6, 3, 2, 2},
	}
	for _, c := range tes {
		b := h.Butir[c.nomor-1]
		if b.Nomor != c.nomor || b.Benar != c.benar || b.Peserta != 12 {
			t.Errorf("butir %d: benar/peserta = %d/%d", c.nomor, b.Benar, b.Peserta)
		}
		dekat(t, "P", &b.P, c.p)
		dekat(t, "D", b.D, c.d)
		dekat(t, "rpb", b.KorelasiTerkoreksi, c.rpb)
		if b.KategoriP != c.kp || b.KategoriD != c.kd || b.Rekomendasi != c.rek || b.KunciMencurigakan != c.curiga {
			t.Errorf("butir %d: kategori/rekomendasi = %s %s %s curiga=%v", c.nomor, b.KategoriP, b.KategoriD, b.Rekomendasi, b.KunciMencurigakan)
		}
		if b.NAtas != c.na || b.NBawah != c.nb {
			t.Errorf("butir %d: kelompok = %d/%d", c.nomor, b.NAtas, b.NBawah)
		}
		if b.Opsi[0].Jumlah != c.jumlahA || b.Opsi[3].Jumlah != c.jumlahD {
			t.Errorf("butir %d: jumlah A/D = %d/%d", c.nomor, b.Opsi[0].Jumlah, b.Opsi[3].Jumlah)
		}
	}

	// Butir 2: pengecoh D tidak dipilih siapa pun, rerata terkoreksi kosong. Butir 5: B (pengecoh) rerata 4 > kunci 3.86.
	d2 := h.Butir[1].Opsi[3]
	if !d2.PengecohMati || d2.RerataTerkoreksi != nil || d2.Jumlah != 0 {
		t.Errorf("butir 2 opsi D: %+v", d2)
	}
	dekat(t, "butir5 rerata kunci", h.Butir[4].Opsi[0].RerataTerkoreksi, 3.86)
	dekat(t, "butir5 rerata B", h.Butir[4].Opsi[1].RerataTerkoreksi, 4)
	dekat(t, "butir1 persen A", &h.Butir[0].Opsi[0].Persen, 58.33)
	if !h.Butir[0].Opsi[0].Kunci || h.Butir[0].Opsi[1].Kunci {
		t.Error("penanda kunci salah")
	}
}

func TestHitungHistogram(t *testing.T) {
	h, err := analisis.Hitung(butirABCD("ABCD"), pesertaDari("ABCD", "ABCD", "ABCC", "ABDD", "DAAA"))
	if err != nil {
		t.Fatal(err)
	}
	var total int
	for _, k := range h.Ringkasan.Histogram {
		total += k.Jumlah
	}
	if len(h.Ringkasan.Histogram) != 10 || total != 5 {
		t.Fatalf("histogram: %+v", h.Ringkasan.Histogram)
	}
	if h.Ringkasan.Histogram[9].Jumlah != 2 || h.Ringkasan.Histogram[9].Sampai != 100 {
		t.Errorf("kelompok 90-100: %+v", h.Ringkasan.Histogram[9])
	}
	if h.Ringkasan.Histogram[7].Jumlah != 2 { // 75% -> kelompok 70-79
		t.Errorf("kelompok 70-79: %+v", h.Ringkasan.Histogram[7])
	}
	if h.Ringkasan.Histogram[0].Jumlah != 1 {
		t.Errorf("kelompok 0-9: %+v", h.Ringkasan.Histogram[0])
	}
}

func TestHitungButirKunciSalahDirekomendasikanBuang(t *testing.T) {
	// Peserta berskor tinggi justru memilih B, sedangkan kunci butir 1 = A.
	butir := butirABCD("ABBB")
	butir[0].Kunci = "A"
	peserta := pesertaDari("BBBB", "BBBB", "BBBB", "BBBA", "BBBA", "BBBA", "BBBA", "AAAA", "AAAA", "AAAA")
	h, err := analisis.Hitung(butir, peserta)
	if err != nil {
		t.Fatal(err)
	}
	b := h.Butir[0]
	if b.D == nil || *b.D >= 0 || b.KorelasiTerkoreksi == nil || *b.KorelasiTerkoreksi >= 0 {
		t.Fatalf("butir 1 seharusnya D dan korelasi negatif: D=%v r=%v", b.D, b.KorelasiTerkoreksi)
	}
	if b.KategoriD != analisis.DNegatif || b.Rekomendasi != analisis.Buang || !b.KunciMencurigakan {
		t.Errorf("rekomendasi = %s kategoriD = %s curiga = %v", b.Rekomendasi, b.KategoriD, b.KunciMencurigakan)
	}
	if len(b.Alasan) != 1 || !strings.Contains(b.Alasan[0], "negatif") {
		t.Errorf("alasan = %v", b.Alasan)
	}
}

func TestHitungSemuaPesertaSamaTidakMenghitungKR20(t *testing.T) {
	h, err := analisis.Hitung(butirABCD("ABCD"), pesertaDari("ABCD", "ABCD", "ABCD", "ABCD", "ABCD"))
	if err != nil {
		t.Fatal(err)
	}
	r := h.Ringkasan
	if !r.VariansNol || r.KR20 != nil || r.SEM != nil || r.KategoriKR20 != analisis.RelTakTerhitung {
		t.Errorf("varians nol: %+v", r)
	}
	for _, b := range h.Butir {
		if b.D != nil || b.KategoriD != analisis.DTakTerhitung {
			t.Errorf("butir %d: D seharusnya tidak dapat dihitung (kelompok atas dan bawah bertumpuk), D=%v", b.Nomor, b.D)
		}
		if b.KorelasiTerkoreksi != nil {
			t.Errorf("butir %d: korelasi konstan seharusnya nil", b.Nomor)
		}
	}
}

func TestHitungJawabanKosongDihitungSalah(t *testing.T) {
	h, err := analisis.Hitung(butirABCD("AB"), pesertaDari("AB", "A.", "..", "AB", "A."))
	if err != nil {
		t.Fatal(err)
	}
	if h.Butir[0].Benar != 4 || h.Butir[1].Benar != 2 {
		t.Errorf("benar = %d, %d", h.Butir[0].Benar, h.Butir[1].Benar)
	}
	var jumlah int
	for _, o := range h.Butir[1].Opsi {
		jumlah += o.Jumlah
	}
	if jumlah != 2 {
		t.Errorf("jawaban kosong tidak boleh dihitung sebagai opsi manapun, jumlah opsi = %d", jumlah)
	}
}

func TestHitungMasukanTidakSah(t *testing.T) {
	ok := pesertaDari("AB", "AB", "AB")
	kasus := map[string]struct {
		butir   []analisis.Butir
		peserta []analisis.Peserta
	}{
		"tanpa butir":    {nil, ok},
		"tanpa peserta":  {butirABCD("AB"), nil},
		"jawaban kurang": {butirABCD("AB"), pesertaDari("AB", "A", "AB")},
		"kunci di luar":  {[]analisis.Butir{{Nomor: 1, Kunci: "Z", Opsi: []analisis.Opsi{{ID: "A"}, {ID: "B"}}}}, pesertaDari("A")},
		"satu opsi saja": {[]analisis.Butir{{Nomor: 1, Kunci: "A", Opsi: []analisis.Opsi{{ID: "A"}}}}, pesertaDari("A")},
	}
	for nama, c := range kasus {
		if _, err := analisis.Hitung(c.butir, c.peserta); !errors.Is(err, analisis.ErrMasukan) {
			t.Errorf("%s: err = %v, want ErrMasukan", nama, err)
		}
	}
}
