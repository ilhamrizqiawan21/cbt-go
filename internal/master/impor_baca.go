package master

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/xuri/excelize/v2"
)

// spesImpor menentukan kolom dan batas baris satu jenis impor.
type spesImpor struct {
	wajib []string
	boleh []string // diterima tetapi tidak wajib
	maks  int
}

// barisMentah adalah satu baris data yang sudah dipetakan ke nama kolom.
type barisMentah struct {
	nomor int
	nilai map[string]string
}

// "pin" berasal dari template lama; nilainya diabaikan.
var spesImporSiswa = spesImpor{wajib: KolomImpor, boleh: []string{"pin", "jenis_kelamin"}, maks: MaksBarisImpor}

// BacaImpor membaca berkas CSV atau XLSX menjadi daftar BarisImpor tanpa menyentuh DB.
func BacaImpor(r io.Reader, f FormatImpor) ([]BarisImpor, error) {
	mentah, err := bacaTabelImpor(r, f, spesImporSiswa)
	if err != nil {
		return nil, err
	}
	var hasil []BarisImpor
	for _, b := range mentah {
		hasil = append(hasil, BarisImpor{
			Baris:        b.nomor,
			NIS:          b.nilai["nomor_peserta"],
			Nama:         b.nilai["nama"],
			Kelas:        b.nilai["kelas"],
			JenisKelamin: b.nilai["jenis_kelamin"],
		})
	}
	return hasil, nil
}

// bacaTabelImpor membaca CSV atau XLSX (lembar pertama) menurut spes; baris kosong dilewati.
func bacaTabelImpor(r io.Reader, f FormatImpor, spes spesImpor) ([]barisMentah, error) {
	if f != FormatCSV && f != FormatXLSX {
		return nil, fmt.Errorf("%w: format impor tidak dikenal", ErrFileImpor)
	}
	data, err := io.ReadAll(io.LimitReader(r, MaksUkuranImpor+1))
	if err != nil {
		return nil, fmt.Errorf("%w: gagal membaca file: %v", ErrFileImpor, err)
	}
	if len(data) > MaksUkuranImpor {
		return nil, fmt.Errorf("%w: ukuran file melebihi %d MB", ErrFileImpor, MaksUkuranImpor>>20)
	}

	if f == FormatCSV {
		return bacaImporCSV(data, spes)
	}
	return bacaImporXLSX(data, spes)
}

func bacaImporCSV(data []byte, spes spesImpor) ([]barisMentah, error) {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})

	cr := csv.NewReader(bytes.NewReader(data))
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = false

	header, err := cr.Read()
	if err == io.EOF {
		return nil, fmt.Errorf("%w: file CSV kosong", ErrFileImpor)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: header CSV tidak sah: %v", ErrFileImpor, err)
	}

	if len(header) == 1 {
		cr2 := csv.NewReader(bytes.NewReader(data))
		cr2.Comma = ';'
		cr2.FieldsPerRecord = -1
		cr2.LazyQuotes = false
		if h2, err2 := cr2.Read(); err2 == nil && len(h2) > 1 {
			cr = cr2
			header = h2
		}
	}

	peta, err := petakanHeaderImpor(header, spes)
	if err != nil {
		return nil, err
	}

	var hasil []barisMentah
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			barisErr := 0
			var pe *csv.ParseError
			if errors.As(err, &pe) {
				barisErr = pe.StartLine
				if barisErr == 0 {
					barisErr = pe.Line
				}
			}
			return nil, fmt.Errorf("%w: baris %d CSV tidak sah: %v", ErrFileImpor, barisErr, err)
		}
		barisKe, _ := cr.FieldPos(0)
		item, kosong := susunBarisImpor(barisKe, rec, peta)
		if kosong {
			continue
		}
		if len(hasil) >= spes.maks {
			return nil, fmt.Errorf("%w: jumlah baris melebihi batas %d", ErrFileImpor, spes.maks)
		}
		hasil = append(hasil, item)
	}
	return hasil, nil
}

func bacaImporXLSX(data []byte, spes spesImpor) ([]barisMentah, error) {
	xf, err := excelize.OpenReader(bytes.NewReader(data), excelize.Options{
		UnzipSizeLimit:    MaksUnzipImpor,
		UnzipXMLSizeLimit: MaksUnzipImpor,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: file XLSX tidak dapat dibuka: %v", ErrFileImpor, err)
	}
	defer func() { _ = xf.Close() }()

	sheets := xf.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("%w: file XLSX tidak memiliki lembar", ErrFileImpor)
	}
	rows, err := xf.Rows(sheets[0])
	if err != nil {
		return nil, fmt.Errorf("%w: gagal membaca lembar XLSX: %v", ErrFileImpor, err)
	}
	defer func() { _ = rows.Close() }()

	if !rows.Next() {
		if err := rows.Error(); err != nil {
			return nil, fmt.Errorf("%w: gagal membaca header XLSX: %v", ErrFileImpor, err)
		}
		return nil, fmt.Errorf("%w: lembar XLSX kosong", ErrFileImpor)
	}
	header, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("%w: gagal membaca kolom header XLSX: %v", ErrFileImpor, err)
	}
	peta, err := petakanHeaderImpor(header, spes)
	if err != nil {
		return nil, err
	}

	var hasil []barisMentah
	barisKe := 1
	for rows.Next() {
		barisKe++
		cols, err := rows.Columns()
		if err != nil {
			return nil, fmt.Errorf("%w: baris %d XLSX tidak sah: %v", ErrFileImpor, barisKe, err)
		}
		item, kosong := susunBarisImpor(barisKe, cols, peta)
		if kosong {
			continue
		}
		if len(hasil) >= spes.maks {
			return nil, fmt.Errorf("%w: jumlah baris melebihi batas %d", ErrFileImpor, spes.maks)
		}
		hasil = append(hasil, item)
	}
	if err := rows.Error(); err != nil {
		return nil, fmt.Errorf("%w: gagal membaca baris XLSX: %v", ErrFileImpor, err)
	}
	return hasil, nil
}

func petakanHeaderImpor(header []string, spes spesImpor) (map[string]int, error) {
	diizinkan := make(map[string]bool, len(spes.wajib)+len(spes.boleh))
	for _, k := range spes.wajib {
		diizinkan[k] = true
	}
	for _, k := range spes.boleh {
		diizinkan[k] = true
	}

	peta := make(map[string]int, len(header))
	for i, h := range header {
		nama := strings.ToLower(strings.TrimSpace(h))
		if nama == "" {
			return nil, fmt.Errorf("%w: kolom header ke-%d kosong", ErrFileImpor, i+1)
		}
		if !diizinkan[nama] {
			return nil, fmt.Errorf("%w: kolom tidak dikenal %q", ErrFileImpor, nama)
		}
		if _, ada := peta[nama]; ada {
			return nil, fmt.Errorf("%w: kolom duplikat %q", ErrFileImpor, nama)
		}
		peta[nama] = i
	}

	for _, wajib := range spes.wajib {
		if _, ada := peta[wajib]; !ada {
			return nil, fmt.Errorf("%w: kolom wajib %q tidak ada", ErrFileImpor, wajib)
		}
	}
	return peta, nil
}

func susunBarisImpor(barisKe int, cols []string, peta map[string]int) (barisMentah, bool) {
	kosong := true
	for _, c := range cols {
		if strings.TrimSpace(c) != "" {
			kosong = false
			break
		}
	}
	if kosong {
		return barisMentah{}, true
	}
	nilai := make(map[string]string, len(peta))
	for kolom, i := range peta {
		if i < len(cols) {
			nilai[kolom] = strings.TrimSpace(cols[i])
		}
	}
	return barisMentah{nomor: barisKe, nilai: nilai}, false
}

// templateImpor menentukan isi template unduhan satu jenis impor.
type templateImpor struct {
	lembar   string
	kolom    []string
	teks     []string // huruf kolom XLSX yang diformat teks agar angka tidak berubah
	lebar    map[string]float64
	petunjuk [][]string
	isi      [][]string // baris data sesudah header (MS-10); kosong = template tanpa contoh
	// buka adalah huruf kolom yang boleh diubah; bila terisi, lembar data dikunci
	// (tanpa sandi) agar kolom kunci seperti nis tidak tertimpa (MS-10).
	buka []string
}

var templateImporSiswa = templateImpor{
	lembar: "Siswa", kolom: []string{"nomor_peserta", "nama", "kelas", "jenis_kelamin"}, teks: []string{"A", "D"},
	lebar:    map[string]float64{"A": 16, "B": 32, "C": 12, "D": 15},
	petunjuk: petunjukTemplate,
}

// TulisTemplateImpor menulis template header impor CSV atau XLSX tanpa baris contoh.
func TulisTemplateImpor(w io.Writer, f FormatImpor) error {
	return tulisTemplate(w, f, templateImporSiswa)
}

func tulisTemplate(w io.Writer, f FormatImpor, t templateImpor) error {
	switch f {
	case FormatCSV:
		cw := csv.NewWriter(w)
		if err := cw.Write(t.kolom); err != nil {
			return fmt.Errorf("master: tulis template CSV: %w", err)
		}
		if err := cw.WriteAll(t.isi); err != nil {
			return fmt.Errorf("master: tulis isi template CSV: %w", err)
		}
		cw.Flush()
		if err := cw.Error(); err != nil {
			return fmt.Errorf("master: tulis template CSV: %w", err)
		}
		return nil

	case FormatXLSX:
		xf := excelize.NewFile()
		defer func() { _ = xf.Close() }()

		sheetAwal := xf.GetSheetName(0)
		namaSheet := t.lembar
		if err := xf.SetSheetName(sheetAwal, namaSheet); err != nil {
			return fmt.Errorf("master: tulis template XLSX: %w", err)
		}
		styleTeks, err := xf.NewStyle(&excelize.Style{NumFmt: 49})
		if err != nil {
			return fmt.Errorf("master: buat style template XLSX: %w", err)
		}
		for _, col := range t.teks {
			if err := xf.SetColStyle(namaSheet, col, styleTeks); err != nil {
				return fmt.Errorf("master: atur format teks template XLSX: %w", err)
			}
		}
		for i, k := range t.kolom {
			cell, err := excelize.CoordinatesToCellName(i+1, 1)
			if err != nil {
				return fmt.Errorf("master: koordinat header template XLSX: %w", err)
			}
			if err := xf.SetCellStr(namaSheet, cell, k); err != nil {
				return fmt.Errorf("master: isi header template XLSX: %w", err)
			}
		}
		if err := isiTemplateXLSX(xf, t); err != nil {
			return err
		}
		if err := hiasTemplateXLSX(xf, t); err != nil {
			return err
		}
		if err := xf.Write(w); err != nil {
			return fmt.Errorf("master: tulis template XLSX: %w", err)
		}
		return nil

	default:
		return fmt.Errorf("%w: format template tidak dikenal", ErrFileImpor)
	}
}

// petunjukTemplate adalah isi lembar "Petunjuk" di template XLSX. Lembar ini sengaja
// setelah lembar data karena BacaImpor hanya membaca lembar pertama.
var petunjukTemplate = [][]string{
	{"Kolom", "Wajib", "Keterangan", "Contoh"},
	{"nomor_peserta", "Ya", "Nomor peserta ujian, unik. Dibaca sebagai teks sehingga angka 0 di depan tetap ada.", "0012345"},
	{"nama", "Ya", "Nama lengkap siswa.", "Ahmad Fauzi"},
	{"kelas", "Ya", "Nama kelas persis seperti di menu Kelas.", "7A"},
	{"jenis_kelamin", "Tidak", "Isi L (Laki-laki) atau P (Perempuan).", "L"},
	{},
	{"Isi data siswa di lembar \"Siswa\", satu siswa per baris, mulai baris 2. Jangan ubah baris judul."},
}

// isiTemplateXLSX menulis baris data sebagai teks lalu, bila t.buka terisi, mengunci
// lembar kecuali kolom t.buka.
func isiTemplateXLSX(xf *excelize.File, t templateImpor) error {
	for i, baris := range t.isi {
		for j, v := range baris {
			cell, err := excelize.CoordinatesToCellName(j+1, i+2)
			if err != nil {
				return fmt.Errorf("master: koordinat isi template XLSX: %w", err)
			}
			if err := xf.SetCellStr(t.lembar, cell, v); err != nil {
				return fmt.Errorf("master: isi template XLSX: %w", err)
			}
		}
	}
	if len(t.buka) == 0 {
		return nil
	}
	terbuka, err := xf.NewStyle(&excelize.Style{NumFmt: 49, Protection: &excelize.Protection{Locked: false}})
	if err != nil {
		return fmt.Errorf("master: gaya kolom terbuka XLSX: %w", err)
	}
	for _, kol := range t.buka {
		if err := xf.SetColStyle(t.lembar, kol, terbuka); err != nil {
			return fmt.Errorf("master: buka kolom XLSX: %w", err)
		}
	}
	if err := xf.ProtectSheet(t.lembar, &excelize.SheetProtectionOptions{
		SelectLockedCells: true, SelectUnlockedCells: true, FormatColumns: true, Sort: true, AutoFilter: true,
	}); err != nil {
		return fmt.Errorf("master: kunci lembar XLSX: %w", err)
	}
	return nil
}

// hiasTemplateXLSX menebalkan header, melebarkan kolom, dan menambah lembar Petunjuk.
func hiasTemplateXLSX(xf *excelize.File, t templateImpor) error {
	namaSheet := t.lembar
	tebal, err := xf.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#E8EAF6"}, Pattern: 1},
	})
	if err != nil {
		return fmt.Errorf("master: gaya header template XLSX: %w", err)
	}
	if err := xf.SetCellStyle(namaSheet, "A1", "D1", tebal); err != nil {
		return fmt.Errorf("master: gaya header template XLSX: %w", err)
	}
	for kol, lebar := range t.lebar {
		if err := xf.SetColWidth(namaSheet, kol, kol, lebar); err != nil {
			return fmt.Errorf("master: lebar kolom template XLSX: %w", err)
		}
	}
	const petunjuk = "Petunjuk"
	if _, err := xf.NewSheet(petunjuk); err != nil {
		return fmt.Errorf("master: lembar petunjuk template XLSX: %w", err)
	}
	for i, baris := range t.petunjuk {
		for j, teks := range baris {
			cell, err := excelize.CoordinatesToCellName(j+1, i+1)
			if err != nil {
				return fmt.Errorf("master: koordinat petunjuk template XLSX: %w", err)
			}
			if err := xf.SetCellStr(petunjuk, cell, teks); err != nil {
				return fmt.Errorf("master: isi petunjuk template XLSX: %w", err)
			}
		}
	}
	if err := xf.SetCellStyle(petunjuk, "A1", "D1", tebal); err != nil {
		return fmt.Errorf("master: gaya petunjuk template XLSX: %w", err)
	}
	for kol, lebar := range map[string]float64{"A": 10, "B": 8, "C": 70, "D": 14} {
		if err := xf.SetColWidth(petunjuk, kol, kol, lebar); err != nil {
			return fmt.Errorf("master: lebar petunjuk template XLSX: %w", err)
		}
	}
	xf.SetActiveSheet(0)
	return nil
}
