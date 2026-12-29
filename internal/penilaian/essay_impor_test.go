package penilaian_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"cbt-go/internal/galat"
	"cbt-go/internal/penilaian"
)

func TestBacaImporEssay_CSVKomaTitikKomaDanKosong(t *testing.T) {
	t.Parallel()
	csv := "nomor_peserta; Nama ;soal 1;Soal2\n1001;Ani;2,5;\n;;;\n1002;Budi;3.00;4\n"
	baris, err := penilaian.BacaImporEssay(strings.NewReader(csv), penilaian.FormatImporCSV)
	if err != nil {
		t.Fatal(err)
	}
	if len(baris) != 2 {
		t.Fatalf("baris kosong harus dilewati, dapat %d", len(baris))
	}
	if baris[0].Baris != 2 || baris[0].NIS != "1001" || baris[0].Skor[1] != "2,5" || baris[0].Skor[2] != "" {
		t.Fatalf("baris pertama salah: %+v", baris[0])
	}
	if baris[1].Baris != 4 || baris[1].Skor[2] != "4" {
		t.Fatalf("baris kedua salah: %+v", baris[1])
	}
}

func TestBacaImporEssay_HeaderTidakSah(t *testing.T) {
	t.Parallel()
	kasus := map[string]string{
		"tanpa nomor_peserta": "nama;soal 1\nAni;1\n",
		"tanpa soal":          "nomor_peserta;nama\n1001;Ani\n",
		"kolom asing":         "nomor_peserta;soal 1;catatan\n1001;1;x\n",
		"kolom ganda":         "nomor_peserta;soal 1;soal 1\n1001;1;1\n",
		"nomor soal nol":      "nomor_peserta;soal 0\n1001;1\n",
		"kosong":              "",
	}
	for nama, isi := range kasus {
		if _, err := penilaian.BacaImporEssay(strings.NewReader(isi), penilaian.FormatImporCSV); !errors.Is(err, penilaian.ErrFileImporEssay) {
			t.Errorf("%s: harus ErrFileImporEssay, dapat %v", nama, err)
		}
	}
}

func TestBacaImporEssay_BatasUkuranDanBaris(t *testing.T) {
	t.Parallel()
	besar := "nomor_peserta;soal 1\n" + strings.Repeat("1;1\n", penilaian.MaksBarisImporEssay+1)
	if _, err := penilaian.BacaImporEssay(strings.NewReader(besar), penilaian.FormatImporCSV); !errors.Is(err, penilaian.ErrFileImporEssay) {
		t.Fatalf("melebihi batas baris harus ditolak, dapat %v", err)
	}
	raksasa := "nomor_peserta;soal 1\n" + strings.Repeat("x", penilaian.MaksUkuranImporEssay+1)
	if _, err := penilaian.BacaImporEssay(strings.NewReader(raksasa), penilaian.FormatImporCSV); !errors.Is(err, penilaian.ErrFileImporEssay) {
		t.Fatalf("melebihi ukuran harus ditolak, dapat %v", err)
	}
	if _, err := penilaian.BacaImporEssay(strings.NewReader("bukan xlsx"), penilaian.FormatImporXLSX); !errors.Is(err, penilaian.ErrFileImporEssay) {
		t.Fatalf("xlsx rusak harus ditolak, dapat %v", err)
	}
}

func TestTemplateEssay_DapatDibacaBalikXLSXDanCSV(t *testing.T) {
	t.Parallel()
	dua := 250
	papan := penilaian.PapanEssay{
		Soal: []penilaian.SoalEssay{{ID: 11, Urutan: 3, BobotSeratus: 400}, {ID: 12, Urutan: 5, BobotSeratus: 300}},
		Baris: []penilaian.BarisEssay{
			{SesiID: 1, NomorPeserta: "0012", Nama: "Ani", Kelas: "8A", Skor: map[uint64]*int{11: &dua}},
			{SesiID: 2, NomorPeserta: "0013", Nama: "Budi", Kelas: "8A", Skor: map[uint64]*int{}},
		},
	}
	for _, f := range []penilaian.FormatImporEssay{penilaian.FormatImporCSV, penilaian.FormatImporXLSX} {
		var buf bytes.Buffer
		if err := penilaian.TulisTemplateEssay(&buf, f, papan); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		baris, err := penilaian.BacaImporEssay(&buf, f)
		if err != nil {
			t.Fatalf("%s: template tidak terbaca balik: %v", f, err)
		}
		if len(baris) != 2 || baris[0].NIS != "0012" || baris[0].Skor[3] != "2.50" || baris[0].Skor[5] != "" || baris[1].NIS != "0013" {
			t.Fatalf("%s: isi template salah: %+v", f, baris)
		}
	}
}

func TestBacaImporEssay_XLSXRumusTidakDievaluasi(t *testing.T) {
	t.Parallel()
	xf := excelize.NewFile()
	s := xf.GetSheetName(0)
	_ = xf.SetCellStr(s, "A1", "nomor_peserta")
	_ = xf.SetCellStr(s, "B1", "soal 1")
	_ = xf.SetCellStr(s, "A2", "1001")
	_ = xf.SetCellStr(s, "B2", "=1+1")
	var buf bytes.Buffer
	if err := xf.Write(&buf); err != nil {
		t.Fatal(err)
	}
	baris, err := penilaian.BacaImporEssay(&buf, penilaian.FormatImporXLSX)
	if err != nil || len(baris) != 1 || baris[0].Skor[1] != "=1+1" {
		t.Fatalf("rumus harus tetap teks mentah: %+v %v", baris, err)
	}
}

func essayImporFixture(t *testing.T) (*nilaiFixture, uint64, uint64, uint64, uint64) {
	t.Helper()
	f := nilaiBaru(t)
	f.pengampu(t)
	s1 := f.sesi(t, "selesai") // nis nilai-1
	s2 := f.sesi(t, "selesai") // nis nilai-2
	e1 := f.soal(t, "essay_kertas", "4.00", nil)
	f.c.Exec("UPDATE soal SET urutan=3 WHERE id=?", e1)
	e2 := f.soal(t, "essay_kertas", "3.00", nil)
	f.c.Exec("UPDATE soal SET urutan=4 WHERE id=?", e2)
	f.essay(t, s1, e1, "2.50")
	return f, s1, s2, e1, e2
}

func TestPratinjauImporEssay_PerubahanTanpaPerubahanDanKosong(t *testing.T) {
	t.Parallel()
	f, s1, s2, e1, e2 := essayImporFixture(t)
	guru := f.guruPengampu()
	baris := []penilaian.BarisImporEssay{
		{Baris: 2, NIS: "nilai-1", Skor: map[int]string{3: "2,5", 4: "3"}}, // soal 3 sama -> tanpa perubahan; soal 4 baru
		{Baris: 3, NIS: "nilai-2", Skor: map[int]string{3: "", 4: "1.5"}},  // kosong dilewati
	}
	h, err := essayLayanan(f).PratinjauImpor(context.Background(), guru, f.ujian, baris)
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Galat) != 0 || h.TanpaPerubahan != 1 || len(h.Perubahan) != 2 {
		t.Fatalf("hasil salah: %+v", h)
	}
	got := map[[2]uint64]penilaian.PerubahanEssay{}
	for _, p := range h.Perubahan {
		got[[2]uint64{p.SesiID, p.SoalID}] = p
	}
	if p := got[[2]uint64{s1, e2}]; p.SkorSeratus != 300 || p.Awal != "" || p.Baru != "3.00" || p.Urutan != 4 {
		t.Fatalf("perubahan s1/e2 salah: %+v", p)
	}
	if p := got[[2]uint64{s2, e2}]; p.SkorSeratus != 150 {
		t.Fatalf("perubahan s2/e2 salah: %+v", p)
	}
	var n int
	if err := f.c.QueryRow("SELECT COUNT(*) FROM nilai_essay").Scan(&n); err != nil || n != 1 {
		t.Fatalf("pratinjau tidak boleh menulis: baris=%d err=%v", n, err)
	}
	_ = e1
}

func TestPratinjauImporEssay_GalatPerBaris(t *testing.T) {
	t.Parallel()
	f, _, _, _, _ := essayImporFixture(t)
	guru := f.guruPengampu()
	baris := []penilaian.BarisImporEssay{
		{Baris: 2, NIS: "nilai-1", Skor: map[int]string{3: "4.01"}}, // > bobot
		{Baris: 3, NIS: "nilai-2", Skor: map[int]string{3: "abc"}},  // bukan angka
		{Baris: 4, NIS: "tidak-ada", Skor: map[int]string{3: "1"}},  // NIS asing
		{Baris: 5, NIS: "nilai-2", Skor: map[int]string{4: "1"}},    // NIS ganda dengan baris 3
		{Baris: 6, NIS: "", Skor: map[int]string{3: "1"}},           // NIS kosong
		{Baris: 7, NIS: "nilai-1", Skor: map[int]string{9: "1"}},    // soal tidak ada
	}
	h, err := essayLayanan(f).PratinjauImpor(context.Background(), guru, f.ujian, baris)
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Galat) != 6 {
		t.Fatalf("harap 6 galat, dapat %d: %+v", len(h.Galat), h.Galat)
	}
	if !strings.Contains(h.Galat[0].Pesan, "0 sampai 4,00") || h.Galat[0].Baris != 2 || h.Galat[0].Kolom != "soal 3" {
		t.Fatalf("galat bobot salah: %+v", h.Galat[0])
	}
	if len(h.Perubahan) != 0 {
		t.Fatalf("saat ada galat tidak boleh ada perubahan siap simpan: %+v", h.Perubahan)
	}
}

func TestPratinjauImporEssay_GuruLainTerlarang(t *testing.T) {
	t.Parallel()
	f, _, _, _, _ := essayImporFixture(t)
	lain := f.guruLain(t)
	_, err := essayLayanan(f).PratinjauImpor(context.Background(), lain, f.ujian, []penilaian.BarisImporEssay{{Baris: 2, NIS: "nilai-1", Skor: map[int]string{3: "1"}}})
	if !errors.Is(err, galat.ErrTerlarang) {
		t.Fatalf("harus ErrTerlarang, dapat %v", err)
	}
}

func TestParseSkor(t *testing.T) {
	t.Parallel()
	ok := map[string]int{"0": 0, "2,5": 250, "2.50": 250, " 7 ": 700, "100": 10000, "0.05": 5}
	for raw, want := range ok {
		if v, sah := penilaian.ParseSkor(raw); !sah || v == nil || *v != want {
			t.Errorf("%q harus %d", raw, want)
		}
	}
	if v, sah := penilaian.ParseSkor("  "); !sah || v != nil {
		t.Error("kosong harus sah dan nil")
	}
	for _, raw := range []string{"abc", "-1", "+1", "1.234", "100.01", "1.", ".5", "1,2,3", "1e2"} {
		if _, sah := penilaian.ParseSkor(raw); sah {
			t.Errorf("%q harus tidak sah", raw)
		}
	}
}
