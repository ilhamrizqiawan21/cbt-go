package laporan

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// FormatEkspor adalah format berkas ekspor rekap (LP-02).
type FormatEkspor string

const (
	FormatCSV  FormatEkspor = "csv"
	FormatXLSX FormatEkspor = "xlsx"
)

const lembarEkspor = "Nilai"

var headerEkspor = []string{"No", "NIS", "Nama", "Kelas", "Skor PG", "Skor essay", "Nilai akhir", "Status", "Cara selesai", "Pelanggaran"}

// kolom skor (indeks 0) yang ditulis sebagai angka di XLSX.
const (
	kolSkorPG    = 4
	kolSkorEssay = 5
	kolAkhir     = 6
	kolPelanggar = 9
)

var zonaWIB = func() *time.Location {
	if wib, err := time.LoadLocation("Asia/Jakarta"); err == nil {
		return wib
	}
	return time.FixedZone("WIB", 7*3600)
}()

// TulisEkspor menulis rekap sebagai CSV atau XLSX dengan kolom sama dengan layar
// rekap (FR-18, G-090). Nilai kosong ditulis sebagai sel kosong.
func TulisEkspor(w io.Writer, f FormatEkspor, r Rekap) error {
	switch f {
	case FormatCSV:
		return tulisCSV(w, r)
	case FormatXLSX:
		return tulisXLSX(w, r)
	default:
		return fmt.Errorf("laporan: format ekspor %q tidak dikenal", f)
	}
}

func skorDesimal(p *int) string {
	if p == nil {
		return ""
	}
	return fmt.Sprintf("%d.%02d", *p/100, *p%100)
}

func tulisCSV(w io.Writer, r Rekap) error {
	if _, err := io.WriteString(w, "\xEF\xBB\xBF"); err != nil {
		return fmt.Errorf("laporan: tulis CSV: %w", err)
	}
	cw := csv.NewWriter(w)
	cw.UseCRLF = true
	_ = cw.Write(headerEkspor)
	for i, b := range r.Baris {
		akhir := ""
		if b.NilaiAkhir != nil {
			akhir = strconv.Itoa(*b.NilaiAkhir)
		}
		_ = cw.Write([]string{
			strconv.Itoa(i + 1), amanCSV(b.NIS), amanCSV(b.Nama), amanCSV(b.Kelas),
			skorDesimal(b.SkorPGSeratus), skorDesimal(b.SkorEssaySeratus), akhir,
			LabelStatus(b), LabelCaraSelesai(b.CaraSelesai), strconv.Itoa(b.Pelanggaran),
		})
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		return fmt.Errorf("laporan: tulis CSV: %w", err)
	}
	return nil
}

// amanCSV mencegah sel teks dibaca sebagai rumus saat CSV dibuka di spreadsheet.
func amanCSV(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}

func tulisXLSX(w io.Writer, r Rekap) error {
	xf := excelize.NewFile()
	defer func() { _ = xf.Close() }()
	gagal := func(langkah string, e error) error { return fmt.Errorf("laporan: %s XLSX: %w", langkah, e) }
	if e := xf.SetSheetName(xf.GetSheetName(0), lembarEkspor); e != nil {
		return gagal("nama lembar", e)
	}
	teks, e := xf.NewStyle(&excelize.Style{NumFmt: 49})
	if e != nil {
		return gagal("gaya teks", e)
	}
	desimal, e := xf.NewStyle(&excelize.Style{NumFmt: 2}) // 0.00
	if e != nil {
		return gagal("gaya angka", e)
	}
	tebal, e := xf.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	if e != nil {
		return gagal("gaya header", e)
	}
	if e := xf.SetColStyle(lembarEkspor, "B:D", teks); e != nil {
		return gagal("format teks", e)
	}
	if e := xf.SetColStyle(lembarEkspor, "H:I", teks); e != nil {
		return gagal("format teks", e)
	}
	if e := xf.SetColStyle(lembarEkspor, "E:F", desimal); e != nil {
		return gagal("format angka", e)
	}
	sel := func(c, rr int) string { n, _ := excelize.CoordinatesToCellName(c+1, rr); return n }
	for c, h := range headerEkspor {
		if e := xf.SetCellStr(lembarEkspor, sel(c, 1), h); e != nil {
			return gagal("header", e)
		}
	}
	if e := xf.SetCellStyle(lembarEkspor, "A1", sel(len(headerEkspor)-1, 1), tebal); e != nil {
		return gagal("gaya header", e)
	}
	for i, b := range r.Baris {
		rr := i + 2
		str := map[int]string{1: b.NIS, 2: b.Nama, 3: b.Kelas, 7: LabelStatus(b), 8: LabelCaraSelesai(b.CaraSelesai)}
		for c, v := range str {
			if v == "" {
				continue
			}
			if e := xf.SetCellStr(lembarEkspor, sel(c, rr), v); e != nil {
				return gagal("isi", e)
			}
		}
		angka := map[int]any{0: i + 1, kolPelanggar: b.Pelanggaran}
		if b.SkorPGSeratus != nil {
			angka[kolSkorPG] = float64(*b.SkorPGSeratus) / 100
		}
		if b.SkorEssaySeratus != nil {
			angka[kolSkorEssay] = float64(*b.SkorEssaySeratus) / 100
		}
		if b.NilaiAkhir != nil {
			angka[kolAkhir] = *b.NilaiAkhir
		}
		for c, v := range angka {
			if e := xf.SetCellValue(lembarEkspor, sel(c, rr), v); e != nil {
				return gagal("isi", e)
			}
		}
	}
	if e := xf.SetPanes(lembarEkspor, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"}); e != nil {
		return gagal("bekukan header", e)
	}
	if e := xf.Write(w); e != nil {
		return gagal("tulis", e)
	}
	return nil
}

// NamaBerkas menyusun nama berkas ASCII nilai-<ujian>-<kelas>-<YYYY-MM-DD>.<ext>
// dengan tanggal WIB. Slug hanya a-z0-9 dan '-', aman untuk header.
func NamaBerkas(r Rekap, f FormatEkspor, tgl time.Time) string {
	ujian := slug(r.Judul)
	if ujian == "" {
		ujian = fmt.Sprintf("ujian-%d", r.UjianID)
	}
	kelas := "semua"
	if r.KelasID != 0 {
		kelas = fmt.Sprintf("kelas-%d", r.KelasID)
		for _, k := range r.Kelas {
			if k.ID == r.KelasID {
				if s := slug(k.Nama); s != "" {
					kelas = s
				}
				break
			}
		}
	}
	return fmt.Sprintf("nilai-%s-%s-%s.%s", ujian, kelas, tgl.In(zonaWIB).Format("2006-01-02"), f)
}

func slug(s string) string {
	var b strings.Builder
	strip := false
	for _, c := range strings.ToLower(s) {
		ok := (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')
		switch {
		case ok:
			if strip && b.Len() > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(c)
			strip = false
		default:
			strip = true
		}
		if b.Len() >= 40 {
			break
		}
	}
	return strings.TrimRight(b.String()[:min(b.Len(), 40)], "-")
}

func TulisTabelXLSX(w io.Writer, baris [][]string) error {
	buku := excelize.NewFile()
	defer buku.Close()
	lembar := buku.GetSheetName(0)
	for i, row := range baris {
		for j, isi := range row {
			sel, err := excelize.CoordinatesToCellName(j+1, i+1)
			if err != nil {
				return fmt.Errorf("laporan: koordinat ekspor: %w", err)
			}
			if err := buku.SetCellStr(lembar, sel, isi); err != nil {
				return fmt.Errorf("laporan: isi sel %s: %w", sel, err)
			}
		}
	}
	if err := buku.Write(w); err != nil {
		return fmt.Errorf("laporan: tulis tabel XLSX: %w", err)
	}
	return nil
}
