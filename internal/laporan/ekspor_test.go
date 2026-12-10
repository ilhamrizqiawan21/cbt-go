package laporan_test

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	"cbt-go/internal/laporan"
)

func rekapEkspor() laporan.Rekap {
	sesi := uint64(21)
	pg, essay, akhir := 1250, 400, 83
	return laporan.Rekap{
		UjianID: 7, Judul: "PTS Matematika", Mapel: "Matematika",
		Kelas: []laporan.KelasOpsi{{ID: 3, Nama: "X-A"}, {ID: 4, Nama: "X IPA 2"}},
		Baris: []laporan.BarisRekap{
			{SesiID: &sesi, NIS: "0012", Nama: "عبد الله", Kelas: "X-A", Status: laporan.StatusSelesai, SkorPGSeratus: &pg, SkorEssaySeratus: &essay, NilaiAkhir: &akhir, StatusKoreksi: "final", CaraSelesai: "waktu_habis", Pelanggaran: 2},
			{NIS: "1002", Nama: "=1+1", Kelas: "+62", Status: laporan.StatusBelumIkut},
			{SesiID: &sesi, NIS: "-5", Nama: "@x", Kelas: "X-A", Status: laporan.StatusKeluarPaksa, Pelanggaran: 3},
		},
	}
}

var headerEkspor = []string{"No", "NIS", "Nama", "Kelas", "Skor PG", "Skor essay", "Nilai akhir", "Status", "Cara selesai", "Pelanggaran"}

func TestTulisEkspor_CSV(t *testing.T) {
	var buf bytes.Buffer
	if err := laporan.TulisEkspor(&buf, laporan.FormatCSV, rekapEkspor()); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	if !bytes.HasPrefix(data, []byte("\xEF\xBB\xBF")) {
		t.Fatal("CSV tanpa BOM UTF-8")
	}
	if !bytes.Contains(data, []byte("\r\n")) {
		t.Error("akhir baris bukan CRLF")
	}
	rows, err := csv.NewReader(bytes.NewReader(data[3:])).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(rows[0], "|") != strings.Join(headerEkspor, "|") {
		t.Fatalf("header %q", rows[0])
	}
	mau := [][]string{
		{"1", "0012", "عبد الله", "X-A", "12.50", "4.00", "83", "Final", "Waktu habis", "2"},
		{"2", "1002", "'=1+1", "'+62", "", "", "", "Belum ikut", "", "0"},
		{"3", "'-5", "'@x", "X-A", "", "", "", "Terkunci", "", "3"},
	}
	for i, m := range mau {
		if strings.Join(rows[i+1], "|") != strings.Join(m, "|") {
			t.Errorf("baris %d: dapat %q, harap %q", i+1, rows[i+1], m)
		}
	}
}

func TestTulisEkspor_XLSX(t *testing.T) {
	var buf bytes.Buffer
	if err := laporan.TulisEkspor(&buf, laporan.FormatXLSX, rekapEkspor()); err != nil {
		t.Fatal(err)
	}
	xf, err := excelize.OpenReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = xf.Close() }()
	if xf.GetSheetName(0) != "Nilai" {
		t.Fatalf("lembar %q", xf.GetSheetName(0))
	}
	rows, err := xf.GetRows("Nilai")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(rows[0], "|") != strings.Join(headerEkspor, "|") {
		t.Fatalf("header %q", rows[0])
	}
	sel := func(c string) string {
		v, err := xf.GetCellValue("Nilai", c)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	if sel("C2") != "عبد الله" || sel("B2") != "0012" || sel("C3") != "=1+1" || sel("D3") != "+62" || sel("B4") != "-5" {
		t.Errorf("teks tidak utuh: %q %q %q %q %q", sel("C2"), sel("B2"), sel("C3"), sel("D3"), sel("B4"))
	}
	if f, _ := xf.GetCellFormula("Nilai", "C3"); f != "" {
		t.Errorf("sel menjadi rumus %q", f)
	}
	for c, tipe := range map[string]excelize.CellType{"B2": excelize.CellTypeSharedString, "C3": excelize.CellTypeSharedString, "E2": excelize.CellTypeUnset, "G2": excelize.CellTypeUnset} {
		got, err := xf.GetCellType("Nilai", c)
		if err != nil {
			t.Fatal(err)
		}
		// excelize melaporkan sel angka tanpa atribut t sebagai Unset.
		if tipe == excelize.CellTypeSharedString && got != excelize.CellTypeSharedString && got != excelize.CellTypeInlineString {
			t.Errorf("%s harus teks, dapat %v", c, got)
		}
		if tipe == excelize.CellTypeUnset && got != excelize.CellTypeUnset && got != excelize.CellTypeNumber {
			t.Errorf("%s harus angka, dapat %v", c, got)
		}
	}
	raw, _ := xf.GetCellValue("Nilai", "E2", excelize.Options{RawCellValue: true})
	if raw != "12.5" || sel("E2") != "12.50" || sel("G2") != "83" || sel("J4") != "3" {
		t.Errorf("angka: raw E2 %q, E2 %q, G2 %q, J4 %q", raw, sel("E2"), sel("G2"), sel("J4"))
	}
	if sel("E3") != "" || sel("G3") != "" {
		t.Errorf("nil harus kosong: %q %q", sel("E3"), sel("G3"))
	}
	panes, err := xf.GetPanes("Nilai")
	if err != nil || !panes.Freeze || panes.YSplit != 1 {
		t.Errorf("header tidak dibekukan: %+v %v", panes, err)
	}
}

func TestNamaBerkas(t *testing.T) {
	siang := time.Date(2026, 12, 10, 3, 0, 0, 0, time.UTC)
	malam := time.Date(2026, 12, 10, 23, 30, 0, 0, time.UTC) // 06.30 WIB tanggal 11
	r := rekapEkspor()
	if got := laporan.NamaBerkas(r, laporan.FormatXLSX, siang); got != "nilai-pts-matematika-semua-2026-12-10.xlsx" {
		t.Errorf("semua kelas: %q", got)
	}
	r.KelasID = 4
	if got := laporan.NamaBerkas(r, laporan.FormatCSV, malam); got != "nilai-pts-matematika-x-ipa-2-2026-12-11.csv" {
		t.Errorf("filter kelas + WIB: %q", got)
	}
	r.Judul = "اختبار"
	r.KelasID = 0
	if got := laporan.NamaBerkas(r, laporan.FormatXLSX, siang); got != "nilai-ujian-7-semua-2026-12-10.xlsx" {
		t.Errorf("judul Arab: %q", got)
	}
	r.Judul = strings.Repeat("Ab ", 30) + "\"\r\nX"
	got := laporan.NamaBerkas(r, laporan.FormatXLSX, siang)
	if strings.ContainsAny(got, "\"\r\n ") || len(got) > len("nilai--semua-2026-12-10.xlsx")+40 {
		t.Errorf("slug tidak aman/terlalu panjang: %q", got)
	}
}

func TestLabel(t *testing.T) {
	kasus := map[string]laporan.BarisRekap{
		"Final":          {Status: laporan.StatusSelesai, StatusKoreksi: "final"},
		"Menunggu essay": {Status: laporan.StatusSelesai, StatusKoreksi: "menunggu_essay"},
		"Belum":          {Status: laporan.StatusSelesai, StatusKoreksi: "belum"},
		"Sedang ujian":   {Status: laporan.StatusSedangUjian},
		"Terkunci":       {Status: laporan.StatusKeluarPaksa},
		"Belum mulai":    {Status: laporan.StatusBelumMulai},
		"Belum ikut":     {Status: laporan.StatusBelumIkut},
	}
	for mau, b := range kasus {
		if got := laporan.LabelStatus(b); got != mau {
			t.Errorf("%+v: %q, harap %q", b, got, mau)
		}
	}
	if laporan.LabelCaraSelesai("paksa_pengawas") != "Dihentikan pengawas" || laporan.LabelCaraSelesai("") != "" {
		t.Error("label cara selesai")
	}
}
