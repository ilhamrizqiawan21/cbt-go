package penilaian

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"

	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
)

// Batas impor nilai essay (NL-04c). Satu ujian paling banyak ratusan siswa, jadi lebih
// ketat dari impor siswa.
const (
	MaksBarisImporEssay  = 2000
	MaksUkuranImporEssay = 2 << 20
	MaksUnzipImporEssay  = 32 << 20
)

// ErrFileImporEssay: file tidak bisa dibaca sebagai tabel nilai essay. 400.
var ErrFileImporEssay = fmt.Errorf("penilaian: file impor nilai essay tidak sah: %w", galat.ErrTidakValid)

// FormatImporEssay adalah jenis file impor nilai essay.
type FormatImporEssay string

const (
	FormatImporCSV  FormatImporEssay = "csv"
	FormatImporXLSX FormatImporEssay = "xlsx"
)

var polaKolomSoal = regexp.MustCompile(`^soal\s*([0-9]{1,4})$`)

// BarisImporEssay adalah satu baris data file, belum divalidasi. Baris = nomor baris
// di file (header = 1). Skor berkunci nomor soal (urutan soal pada ujian), nilai teks
// mentah; kosong = tidak diubah.
type BarisImporEssay struct {
	Baris int
	NIS   string
	Skor  map[int]string
}

// GalatImporEssay adalah satu masalah pada satu sel atau baris. Pesan siap tampil.
type GalatImporEssay struct {
	Baris int
	Kolom string // "nomor_peserta" | "soal N"
	Pesan string
}

// PerubahanEssay adalah satu sel yang akan berubah bila impor disimpan.
type PerubahanEssay struct {
	SesiID      uint64
	SoalID      uint64
	NIS         string
	Nama        string
	Kelas       string
	Urutan      int
	Awal        string // skor tersimpan "2.50", kosong bila belum dinilai
	Baru        string // skor dari file "3.00"
	SkorSeratus int
}

// HasilImporEssay adalah keluaran pratinjau. Perubahan hanya terisi bila Galat kosong.
type HasilImporEssay struct {
	Perubahan      []PerubahanEssay
	Galat          []GalatImporEssay
	TanpaPerubahan int // sel berisi skor yang sama dengan yang tersimpan
}

// ParseSkor menerima "" (nil, sah), angka dengan koma atau titik, 0..100,00 dengan
// paling banyak dua desimal. Hasil dalam satuan seratusan. Batas per soal diperiksa pemanggil.
func ParseSkor(raw string) (*int, bool) {
	raw = strings.TrimSpace(strings.ReplaceAll(raw, ",", "."))
	if raw == "" {
		return nil, true
	}
	bagian := strings.Split(raw, ".")
	if len(bagian) > 2 || bagian[0] == "" || len(bagian[0]) > 3 || len(bagian) == 2 && (len(bagian[1]) == 0 || len(bagian[1]) > 2) {
		return nil, false
	}
	angka := func(s string) (int, bool) {
		for _, r := range s {
			if r < '0' || r > '9' {
				return 0, false
			}
		}
		v, err := strconv.Atoi(s)
		return v, err == nil
	}
	bulat, ok := angka(bagian[0])
	if !ok {
		return nil, false
	}
	pecah := 0
	if len(bagian) == 2 {
		if pecah, ok = angka(bagian[1]); !ok {
			return nil, false
		}
		if len(bagian[1]) == 1 {
			pecah *= 10
		}
	}
	v := bulat*100 + pecah
	if v > 10000 {
		return nil, false
	}
	return &v, true
}

// BacaImporEssay membaca CSV atau XLSX tanpa menyentuh DB. Header: "nomor_peserta" wajib; "nama"
// dan "kelas" boleh ada dan diabaikan; satu atau lebih "soal N". Sel diperlakukan
// teks polos (rumus tidak dievaluasi). Baris kosong dilewati.
func BacaImporEssay(r io.Reader, f FormatImporEssay) ([]BarisImporEssay, error) {
	if f != FormatImporCSV && f != FormatImporXLSX {
		return nil, fmt.Errorf("%w: format tidak dikenal", ErrFileImporEssay)
	}
	data, err := io.ReadAll(io.LimitReader(r, MaksUkuranImporEssay+1))
	if err != nil {
		return nil, fmt.Errorf("%w: gagal membaca file: %v", ErrFileImporEssay, err)
	}
	if len(data) > MaksUkuranImporEssay {
		return nil, fmt.Errorf("%w: ukuran file melebihi %d MB", ErrFileImporEssay, MaksUkuranImporEssay>>20)
	}
	var header []string
	var isi [][]string
	if f == FormatImporCSV {
		header, isi, err = bacaTabelCSV(data)
	} else {
		header, isi, err = bacaTabelXLSX(data)
	}
	if err != nil {
		return nil, err
	}
	nisKol, soalKol, err := petakanHeaderEssay(header)
	if err != nil {
		return nil, err
	}
	var hasil []BarisImporEssay
	for i, cols := range isi {
		kosong := true
		for _, c := range cols {
			if strings.TrimSpace(c) != "" {
				kosong = false
				break
			}
		}
		if kosong {
			continue
		}
		if len(hasil) >= MaksBarisImporEssay {
			return nil, fmt.Errorf("%w: jumlah baris melebihi batas %d", ErrFileImporEssay, MaksBarisImporEssay)
		}
		ambil := func(idx int) string {
			if idx >= len(cols) {
				return ""
			}
			return strings.TrimSpace(cols[idx])
		}
		b := BarisImporEssay{Baris: i + 2, NIS: ambil(nisKol), Skor: make(map[int]string, len(soalKol))}
		for nomor, idx := range soalKol {
			b.Skor[nomor] = ambil(idx)
		}
		hasil = append(hasil, b)
	}
	return hasil, nil
}

func bacaTabelCSV(data []byte) ([]string, [][]string, error) {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	baru := func(koma rune) *csv.Reader {
		cr := csv.NewReader(bytes.NewReader(data))
		cr.Comma = koma
		cr.FieldsPerRecord = -1
		return cr
	}
	cr := baru(',')
	header, err := cr.Read()
	if err == io.EOF {
		return nil, nil, fmt.Errorf("%w: file CSV kosong", ErrFileImporEssay)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("%w: header CSV tidak sah: %v", ErrFileImporEssay, err)
	}
	if len(header) == 1 {
		if cr2 := baru(';'); true {
			if h2, err2 := cr2.Read(); err2 == nil && len(h2) > 1 {
				cr, header = cr2, h2
			}
		}
	}
	var isi [][]string
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, fmt.Errorf("%w: baris CSV tidak sah: %v", ErrFileImporEssay, err)
		}
		isi = append(isi, rec)
		if len(isi) > MaksBarisImporEssay*2 {
			return nil, nil, fmt.Errorf("%w: jumlah baris melebihi batas %d", ErrFileImporEssay, MaksBarisImporEssay)
		}
	}
	return header, isi, nil
}

func bacaTabelXLSX(data []byte) ([]string, [][]string, error) {
	xf, err := excelize.OpenReader(bytes.NewReader(data), excelize.Options{UnzipSizeLimit: MaksUnzipImporEssay, UnzipXMLSizeLimit: MaksUnzipImporEssay})
	if err != nil {
		return nil, nil, fmt.Errorf("%w: file XLSX tidak dapat dibuka: %v", ErrFileImporEssay, err)
	}
	defer func() { _ = xf.Close() }()
	sheets := xf.GetSheetList()
	if len(sheets) == 0 {
		return nil, nil, fmt.Errorf("%w: file XLSX tidak memiliki lembar", ErrFileImporEssay)
	}
	rows, err := xf.Rows(sheets[0])
	if err != nil {
		return nil, nil, fmt.Errorf("%w: gagal membaca lembar XLSX: %v", ErrFileImporEssay, err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return nil, nil, fmt.Errorf("%w: lembar XLSX kosong", ErrFileImporEssay)
	}
	header, err := rows.Columns()
	if err != nil {
		return nil, nil, fmt.Errorf("%w: gagal membaca header XLSX: %v", ErrFileImporEssay, err)
	}
	var isi [][]string
	for rows.Next() {
		cols, err := rows.Columns()
		if err != nil {
			return nil, nil, fmt.Errorf("%w: baris XLSX tidak sah: %v", ErrFileImporEssay, err)
		}
		isi = append(isi, cols)
		if len(isi) > MaksBarisImporEssay*2 {
			return nil, nil, fmt.Errorf("%w: jumlah baris melebihi batas %d", ErrFileImporEssay, MaksBarisImporEssay)
		}
	}
	if err := rows.Error(); err != nil {
		return nil, nil, fmt.Errorf("%w: gagal membaca baris XLSX: %v", ErrFileImporEssay, err)
	}
	return header, isi, nil
}

func petakanHeaderEssay(header []string) (nisKol int, soalKol map[int]int, err error) {
	nisKol = -1
	soalKol = map[int]int{}
	for i, h := range header {
		nama := strings.ToLower(strings.TrimSpace(h))
		switch {
		case nama == "":
			return 0, nil, fmt.Errorf("%w: kolom header ke-%d kosong", ErrFileImporEssay, i+1)
		case nama == "nomor_peserta":
			if nisKol >= 0 {
				return 0, nil, fmt.Errorf("%w: kolom duplikat %q", ErrFileImporEssay, nama)
			}
			nisKol = i
		case nama == "nama" || nama == "kelas":
		case polaKolomSoal.MatchString(nama):
			n, _ := strconv.Atoi(polaKolomSoal.FindStringSubmatch(nama)[1])
			if n < 1 {
				return 0, nil, fmt.Errorf("%w: nomor soal harus 1 atau lebih: %q", ErrFileImporEssay, nama)
			}
			if _, ada := soalKol[n]; ada {
				return 0, nil, fmt.Errorf("%w: kolom duplikat %q", ErrFileImporEssay, nama)
			}
			soalKol[n] = i
		default:
			return 0, nil, fmt.Errorf("%w: kolom tidak dikenal %q", ErrFileImporEssay, nama)
		}
	}
	if nisKol < 0 {
		return 0, nil, fmt.Errorf("%w: kolom wajib \"nomor_peserta\" tidak ada", ErrFileImporEssay)
	}
	if len(soalKol) == 0 {
		return 0, nil, fmt.Errorf("%w: tidak ada kolom \"soal N\"", ErrFileImporEssay)
	}
	return nisKol, soalKol, nil
}

// TulisTemplateEssay menulis template berisi NIS dan nama setiap siswa selesai serta
// kolom "soal N" per essay, terisi skor yang tersimpan. Semua sel teks agar NIS berawalan
// nol tidak rusak.
func TulisTemplateEssay(w io.Writer, f FormatImporEssay, p PapanEssay) error {
	header := []string{"nomor_peserta", "nama"}
	for _, s := range p.Soal {
		header = append(header, fmt.Sprintf("soal %d", s.Urutan))
	}
	susun := func(b BarisEssay) []string {
		row := []string{b.NomorPeserta, amanSel(b.Nama)}
		for _, s := range p.Soal {
			v := ""
			if sk := b.Skor[s.ID]; sk != nil {
				v = desimalNilai(*sk)
			}
			row = append(row, v)
		}
		return row
	}
	switch f {
	case FormatImporCSV:
		cw := csv.NewWriter(w)
		_ = cw.Write(header)
		for _, b := range p.Baris {
			_ = cw.Write(susun(b))
		}
		cw.Flush()
		if err := cw.Error(); err != nil {
			return fmt.Errorf("penilaian: tulis template CSV: %w", err)
		}
		return nil
	case FormatImporXLSX:
		xf := excelize.NewFile()
		defer func() { _ = xf.Close() }()
		sheet := xf.GetSheetName(0)
		if err := xf.SetSheetName(sheet, "Nilai essay"); err != nil {
			return fmt.Errorf("penilaian: tulis template XLSX: %w", err)
		}
		sheet = "Nilai essay"
		teks, err := xf.NewStyle(&excelize.Style{NumFmt: 49})
		if err != nil {
			return fmt.Errorf("penilaian: gaya template XLSX: %w", err)
		}
		akhir, _ := excelize.ColumnNumberToName(len(header))
		if err := xf.SetColStyle(sheet, "A:"+akhir, teks); err != nil {
			return fmt.Errorf("penilaian: format teks template XLSX: %w", err)
		}
		tulis := func(r int, cols []string) error {
			for c, v := range cols {
				cell, err := excelize.CoordinatesToCellName(c+1, r)
				if err != nil {
					return err
				}
				if err := xf.SetCellStr(sheet, cell, v); err != nil {
					return err
				}
			}
			return nil
		}
		if err := tulis(1, header); err != nil {
			return fmt.Errorf("penilaian: isi header template XLSX: %w", err)
		}
		for i, b := range p.Baris {
			if err := tulis(i+2, susun(b)); err != nil {
				return fmt.Errorf("penilaian: isi template XLSX: %w", err)
			}
		}
		if err := xf.Write(w); err != nil {
			return fmt.Errorf("penilaian: tulis template XLSX: %w", err)
		}
		return nil
	default:
		return fmt.Errorf("%w: format template tidak dikenal", ErrFileImporEssay)
	}
}

// PratinjauImpor mencocokkan baris file dengan papan nilai ujian dan melaporkan
// perubahan serta galat per sel. Tidak menulis apa pun. Sel kosong dilewati (tidak
// mengosongkan skor tersimpan). Otorisasi lewat Papan (admin atau guru pengampu).
func (l *LayananEssay) PratinjauImpor(ctx context.Context, p auth.Pelaku, ujianID uint64, baris []BarisImporEssay) (HasilImporEssay, error) {
	papan, err := l.Papan(ctx, p, ujianID)
	if err != nil {
		return HasilImporEssay{}, err
	}
	soalPerNomor := make(map[int]SoalEssay, len(papan.Soal))
	for _, s := range papan.Soal {
		soalPerNomor[s.Urutan] = s
	}
	sesiPerNIS := make(map[string]BarisEssay, len(papan.Baris))
	for _, b := range papan.Baris {
		sesiPerNIS[b.NomorPeserta] = b
	}
	var hasil HasilImporEssay
	galatBaru := func(baris int, kolom, pesan string) {
		hasil.Galat = append(hasil.Galat, GalatImporEssay{Baris: baris, Kolom: kolom, Pesan: pesan})
	}
	terlihat := map[string]bool{}
	var perubahan []PerubahanEssay
	for _, b := range baris {
		if b.NIS == "" {
			galatBaru(b.Baris, "nomor_peserta", "Nomor peserta kosong.")
			continue
		}
		sesi, ada := sesiPerNIS[b.NIS]
		if !ada {
			galatBaru(b.Baris, "nomor_peserta", fmt.Sprintf("Nomor peserta %s tidak punya sesi selesai pada ujian ini.", b.NIS))
			continue
		}
		if terlihat[b.NIS] {
			galatBaru(b.Baris, "nomor_peserta", fmt.Sprintf("Nomor peserta %s muncul lebih dari sekali di file.", b.NIS))
			continue
		}
		terlihat[b.NIS] = true
		nomor := make([]int, 0, len(b.Skor))
		for n := range b.Skor {
			nomor = append(nomor, n)
		}
		sort.Ints(nomor)
		for _, n := range nomor {
			mentah := strings.TrimSpace(b.Skor[n])
			if mentah == "" {
				continue
			}
			kolom := fmt.Sprintf("soal %d", n)
			soal, ada := soalPerNomor[n]
			if !ada {
				galatBaru(b.Baris, kolom, fmt.Sprintf("Soal %d bukan soal essay kertas pada ujian ini.", n))
				continue
			}
			skor, sah := ParseSkor(mentah)
			if !sah || *skor > soal.BobotSeratus {
				galatBaru(b.Baris, kolom, fmt.Sprintf("Skor harus angka 0 sampai %s.", strings.Replace(desimalNilai(soal.BobotSeratus), ".", ",", 1)))
				continue
			}
			awal := sesi.Skor[soal.ID]
			if awal != nil && *awal == *skor {
				hasil.TanpaPerubahan++
				continue
			}
			ubah := PerubahanEssay{SesiID: sesi.SesiID, SoalID: soal.ID, NIS: sesi.NomorPeserta, Nama: sesi.Nama, Kelas: sesi.Kelas, Urutan: soal.Urutan, Baru: desimalNilai(*skor), SkorSeratus: *skor}
			if awal != nil {
				ubah.Awal = desimalNilai(*awal)
			}
			perubahan = append(perubahan, ubah)
		}
	}
	if len(hasil.Galat) == 0 {
		hasil.Perubahan = perubahan
	}
	return hasil, nil
}

// amanSel mencegah sel diperlakukan sebagai rumus saat template dibuka di aplikasi spreadsheet.
func amanSel(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}
