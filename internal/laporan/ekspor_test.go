package laporan_test

import (
	"bytes"
	"encoding/csv"
	"strconv"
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
			{SesiID: &sesi, NIS: "5001", NomorPeserta: "0012", Nama: "عبد الله", Kelas: "X-A", Status: laporan.StatusSelesai, SkorPGSeratus: &pg, SkorEssaySeratus: &essay, NilaiAkhir: &akhir, StatusKoreksi: "final", CaraSelesai: "waktu_habis", Pelanggaran: 2},
			{NIS: "5002", Nama: "=1+1", Kelas: "+62", Status: laporan.StatusBelumIkut},
			{SesiID: &sesi, NIS: "5003", NomorPeserta: "-5", Nama: "@x", Kelas: "X-A", Status: laporan.StatusKeluarPaksa, Pelanggaran: 3},
		},
	}
}

var headerEkspor = []string{"No", "Nomor peserta", "Nama", "Kelas", "Skor PG", "Skor essay", "Nilai akhir", "Status", "Cara selesai", "Pelanggaran"}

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
		{"2", "", "'=1+1", "'+62", "", "", "", "Belum ikut", "", "0"},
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
	kop := laporan.KopEkspor{Instansi: "SMP Uji Nusantara", Kop: []string{"Jl. Contoh No. 1"}}
	if err := laporan.TulisEksporBerkop(&buf, laporan.FormatXLSX, rekapEkspor(), kop); err != nil {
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
	h := 0 // nomor baris header (1-based)
	for i, r := range rows {
		if len(r) > 0 && r[0] == "No" {
			h = i + 1
			break
		}
	}
	if h == 0 || strings.Join(rows[h-1], "|") != strings.Join(headerEkspor, "|") {
		t.Fatalf("header tidak ditemukan: %q", rows)
	}
	if rows[0][0] != "SMP Uji Nusantara" || rows[1][0] != "Jl. Contoh No. 1" || rows[2][0] != "Rekap nilai PTS Matematika" {
		t.Errorf("blok judul: %q", rows[:3])
	}
	sel := func(kol string, baris int) string {
		v, err := xf.GetCellValue("Nilai", kol+strconv.Itoa(h+baris))
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	if sel("C", 1) != "عبد الله" || sel("B", 1) != "0012" || sel("C", 2) != "=1+1" || sel("D", 2) != "+62" || sel("B", 3) != "-5" {
		t.Errorf("teks tidak utuh: %q %q %q %q %q", sel("C", 1), sel("B", 1), sel("C", 2), sel("D", 2), sel("B", 3))
	}
	if f, _ := xf.GetCellFormula("Nilai", "C"+strconv.Itoa(h+2)); f != "" {
		t.Errorf("sel menjadi rumus %q", f)
	}
	for kol, teks := range map[string]bool{"B": true, "C": true, "E": false, "G": false} {
		got, err := xf.GetCellType("Nilai", kol+strconv.Itoa(h+1))
		if err != nil {
			t.Fatal(err)
		}
		isTeks := got == excelize.CellTypeSharedString || got == excelize.CellTypeInlineString
		if isTeks != teks {
			t.Errorf("%s: teks=%v, dapat %v", kol, teks, got)
		}
	}
	raw, _ := xf.GetCellValue("Nilai", "E"+strconv.Itoa(h+1), excelize.Options{RawCellValue: true})
	if raw != "12.5" || sel("E", 1) != "12.50" || sel("G", 1) != "83" || sel("J", 3) != "3" {
		t.Errorf("angka: raw E %q, E %q, G %q, J %q", raw, sel("E", 1), sel("G", 1), sel("J", 3))
	}
	if sel("E", 2) != "" || sel("G", 2) != "" {
		t.Errorf("nil harus kosong: %q %q", sel("E", 2), sel("G", 2))
	}
	panes, err := xf.GetPanes("Nilai")
	if err != nil || !panes.Freeze || panes.YSplit != h {
		t.Errorf("header tidak dibekukan: %+v %v (header baris %d)", panes, err, h)
	}
	tata, err := xf.GetPageLayout("Nilai")
	if err != nil || tata.Orientation == nil || *tata.Orientation != "landscape" || tata.FitToWidth == nil || *tata.FitToWidth != 1 {
		t.Errorf("tata letak cetak: %+v %v", tata, err)
	}
	if lebar, _ := xf.GetColWidth("Nilai", "C"); lebar < 10 {
		t.Errorf("lebar kolom Nama %v terlalu sempit", lebar)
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
