package laporan

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// FormatEkspor adalah format berkas ekspor rekap (LP-02).
type FormatEkspor string

const (
	FormatCSV  FormatEkspor = "csv"
	FormatXLSX FormatEkspor = "xlsx"
)

const lembarEkspor = "Nilai"

var headerEkspor = []string{"No", "Nomor peserta", "Nama", "Kelas", "Skor PG", "Skor essay", "Nilai akhir", "Status", "Cara selesai", "Pelanggaran"}

var zonaWIB = func() *time.Location {
	if wib, err := time.LoadLocation("Asia/Jakarta"); err == nil {
		return wib
	}
	return time.FixedZone("WIB", 7*3600)
}()

// TulisEkspor menulis rekap sebagai CSV atau XLSX dengan kolom sama dengan layar
// rekap (FR-18, G-090). Nilai kosong ditulis sebagai sel kosong.
func TulisEkspor(w io.Writer, f FormatEkspor, r Rekap) error {
	return TulisEksporBerkop(w, f, r, KopEkspor{})
}

// TulisEksporBerkop seperti TulisEkspor; XLSX diberi kop sekolah. CSV tetap polos.
func TulisEksporBerkop(w io.Writer, f FormatEkspor, r Rekap, kop KopEkspor) error {
	switch f {
	case FormatCSV:
		return tulisCSV(w, r)
	case FormatXLSX:
		return tulisXLSX(w, r, kop)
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
			strconv.Itoa(i + 1), amanCSV(b.NomorPeserta), amanCSV(b.Nama), amanCSV(b.Kelas),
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

// KopEkspor melengkapi blok judul XLSX rekap: nama sekolah dan baris kop laporan.
type KopEkspor struct {
	Instansi string
	Kop      []string
}

func barisEkspor(r Rekap) [][]string {
	baris := make([][]string, 0, len(r.Baris))
	for i, b := range r.Baris {
		akhir := ""
		if b.NilaiAkhir != nil {
			akhir = strconv.Itoa(*b.NilaiAkhir)
		}
		baris = append(baris, []string{
			strconv.Itoa(i + 1), b.NomorPeserta, b.Nama, b.Kelas,
			skorDesimal(b.SkorPGSeratus), skorDesimal(b.SkorEssaySeratus), akhir,
			LabelStatus(b), LabelCaraSelesai(b.CaraSelesai), strconv.Itoa(b.Pelanggaran),
		})
	}
	return baris
}

func tulisXLSX(w io.Writer, r Rekap, kop KopEkspor) error {
	kelas := "Semua kelas"
	for _, k := range r.Kelas {
		if k.ID == r.KelasID && r.KelasID != 0 {
			kelas = "Kelas " + k.Nama
		}
	}
	sub := kelas
	if r.Mapel != "" {
		sub = r.Mapel + " · " + kelas
	}
	var selesai, belum int
	for _, b := range r.Baris {
		if b.Status == StatusSelesai {
			selesai++
		}
		if b.Status == StatusBelumIkut {
			belum++
		}
	}
	return TulisLembarXLSX(w, Tabel{
		Lembar: lembarEkspor, Instansi: kop.Instansi, Kop: kop.Kop,
		Judul: "Rekap nilai " + r.Judul, Subjudul: sub,
		Ringkasan: []string{fmt.Sprintf("%d peserta · %d selesai · %d belum ikut", len(r.Baris), selesai, belum)},
		Kolom:     headerEkspor, Baris: barisEkspor(r),
	})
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
