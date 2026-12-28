package laporan_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	"cbt-go/internal/laporan"
)

func bukaXLSX(t *testing.T, tb laporan.Tabel) *excelize.File {
	t.Helper()
	var buf bytes.Buffer
	if err := laporan.TulisLembarXLSX(&buf, tb); err != nil {
		t.Fatal(err)
	}
	xf, err := excelize.OpenReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = xf.Close() })
	return xf
}

func TestTulisLembarXLSX_JenisKolomDanBlokJudul(t *testing.T) {
	xf := bukaXLSX(t, laporan.Tabel{
		Lembar: "Hasil: [ujian]/1", Instansi: "SMP Uji", Judul: "Hasil ujian", Subjudul: "PTS Matematika",
		Ringkasan: []string{"3 peserta"}, Waktu: time.Date(2026, 12, 11, 3, 0, 0, 0, time.UTC),
		Kolom: []string{"NIS", "Nama", "Nilai akhir", "Rata-rata", "Tanda tangan"},
		Baris: [][]string{
			{"0012", "Ani", "80", "80.5", ""},
			{"1002", "=SUM(A1)", "", "75", ""},
		},
	})
	lembar := xf.GetSheetName(0)
	if strings.ContainsAny(lembar, `:\/?*[]`) || len([]rune(lembar)) > 31 {
		t.Errorf("nama lembar tidak aman: %q", lembar)
	}
	rows, _ := xf.GetRows(lembar)
	if rows[0][0] != "SMP Uji" || rows[1][0] != "Hasil ujian" || rows[2][0] != "PTS Matematika" || rows[3][0] != "3 peserta" {
		t.Fatalf("blok judul: %q", rows[:4])
	}
	if !strings.Contains(rows[4][0], "Dicetak 11/12/2026 10.00 WIB") {
		t.Errorf("waktu cetak: %q", rows[4][0])
	}
	h := 7 // 5 baris judul + 1 kosong + header
	if rows[h-1][0] != "NIS" {
		t.Fatalf("header di baris %d: %q", h, rows[h-1])
	}
	tipe := func(c string) excelize.CellType {
		v, _ := xf.GetCellType(lembar, c)
		return v
	}
	if got := tipe("A8"); got != excelize.CellTypeSharedString && got != excelize.CellTypeInlineString {
		t.Errorf("NIS harus teks: %v", got)
	}
	if v, _ := xf.GetCellValue(lembar, "A8"); v != "0012" {
		t.Errorf("NIS kehilangan nol: %q", v)
	}
	if got := tipe("C8"); got != excelize.CellTypeUnset && got != excelize.CellTypeNumber {
		t.Errorf("Nilai akhir harus angka: %v", got)
	}
	if f, _ := xf.GetCellFormula(lembar, "B9"); f != "" {
		t.Errorf("teks menjadi rumus: %q", f)
	}
	if v, _ := xf.GetCellValue(lembar, "D9"); v != "75.00" {
		t.Errorf("kolom desimal harus 2 digit: %q", v)
	}
	if l, _ := xf.GetColWidth(lembar, "E"); l < 28 {
		t.Errorf("kolom Tanda tangan sempit: %v", l)
	}
}

func TestTulisLembarXLSX_TanpaBarisDanPolos(t *testing.T) {
	xf := bukaXLSX(t, laporan.Tabel{Kolom: []string{"A", "B"}})
	rows, _ := xf.GetRows(xf.GetSheetName(0))
	if len(rows) == 0 || rows[len(rows)-1][0] != "A" {
		t.Errorf("header tanpa data: %q", rows)
	}
	var buf bytes.Buffer
	if err := laporan.TulisTabelXLSX(&buf, nil); err != nil {
		t.Fatal(err)
	}
	if err := laporan.TulisTabelXLSX(&buf, [][]string{{"X"}, {"1"}}); err != nil {
		t.Fatal(err)
	}
}

func TestNamaBerkasTabel(t *testing.T) {
	tgl := time.Date(2026, 12, 10, 23, 30, 0, 0, time.UTC) // 11 Des WIB
	if got := laporan.NamaBerkasTabel("xlsx", tgl, "Leger nilai", "X IPA 2", "اختبار"); got != "leger-nilai-x-ipa-2-2026-12-11.xlsx" {
		t.Errorf("%q", got)
	}
	if got := laporan.NamaBerkasTabel("xlsx", tgl, "", "   "); got != "laporan-2026-12-11.xlsx" {
		t.Errorf("%q", got)
	}
}

func TestBarisTampil_KomaHanyaPadaKolomDesimal(t *testing.T) {
	kolom := []string{"NIS", "Catatan", "Rata-rata"}
	asal := [][]string{{"12.5", "pukul 07.30", "80.5"}, {"0012", "-", ""}, {"3", "x", "75"}}
	got := laporan.BarisTampil(kolom, asal)
	if got[0][0] != "12.5" || got[0][1] != "pukul 07.30" || got[0][2] != "80,5" || got[1][2] != "" || got[2][2] != "75" {
		t.Fatalf("hasil: %q", got)
	}
	if asal[0][2] != "80.5" {
		t.Fatalf("baris asal ikut berubah: %q", asal[0][2])
	}
}
