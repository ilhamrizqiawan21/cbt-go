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

// BacaImpor membaca berkas CSV atau XLSX menjadi daftar BarisImpor tanpa menyentuh DB.
func BacaImpor(r io.Reader, f FormatImpor) ([]BarisImpor, error) {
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
		return bacaImporCSV(data)
	}
	return bacaImporXLSX(data)
}

func bacaImporCSV(data []byte) ([]BarisImpor, error) {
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

	peta, err := petakanHeaderImpor(header)
	if err != nil {
		return nil, err
	}

	var hasil []BarisImpor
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
		if len(hasil) >= MaksBarisImpor {
			return nil, fmt.Errorf("%w: jumlah baris melebihi batas %d", ErrFileImpor, MaksBarisImpor)
		}
		hasil = append(hasil, item)
	}
	return hasil, nil
}

func bacaImporXLSX(data []byte) ([]BarisImpor, error) {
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
	peta, err := petakanHeaderImpor(header)
	if err != nil {
		return nil, err
	}

	var hasil []BarisImpor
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
		if len(hasil) >= MaksBarisImpor {
			return nil, fmt.Errorf("%w: jumlah baris melebihi batas %d", ErrFileImpor, MaksBarisImpor)
		}
		hasil = append(hasil, item)
	}
	if err := rows.Error(); err != nil {
		return nil, fmt.Errorf("%w: gagal membaca baris XLSX: %v", ErrFileImpor, err)
	}
	return hasil, nil
}

func petakanHeaderImpor(header []string) (map[string]int, error) {
	diizinkan := make(map[string]bool, len(KolomImpor))
	for _, k := range KolomImpor {
		diizinkan[k] = true
	}

	peta := make(map[string]int, len(KolomImpor))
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

	for _, wajib := range []string{"nis", "nama", "kelas"} {
		if _, ada := peta[wajib]; !ada {
			return nil, fmt.Errorf("%w: kolom wajib %q tidak ada", ErrFileImpor, wajib)
		}
	}
	return peta, nil
}

func susunBarisImpor(barisKe int, cols []string, peta map[string]int) (BarisImpor, bool) {
	kosong := true
	for _, c := range cols {
		if strings.TrimSpace(c) != "" {
			kosong = false
			break
		}
	}
	if kosong {
		return BarisImpor{}, true
	}

	ambil := func(kolom string) string {
		idx, ok := peta[kolom]
		if !ok || idx >= len(cols) {
			return ""
		}
		return strings.TrimSpace(cols[idx])
	}

	return BarisImpor{
		Baris: barisKe,
		NIS:   ambil("nis"),
		Nama:  ambil("nama"),
		Kelas: ambil("kelas"),
		PIN:   ambil("pin"),
	}, false
}

// TulisTemplateImpor menulis template header impor CSV atau XLSX tanpa baris contoh.
func TulisTemplateImpor(w io.Writer, f FormatImpor) error {
	switch f {
	case FormatCSV:
		cw := csv.NewWriter(w)
		if err := cw.Write(KolomImpor); err != nil {
			return fmt.Errorf("master: tulis template CSV: %w", err)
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
		const namaSheet = "Siswa"
		if err := xf.SetSheetName(sheetAwal, namaSheet); err != nil {
			return fmt.Errorf("master: tulis template XLSX: %w", err)
		}
		styleTeks, err := xf.NewStyle(&excelize.Style{NumFmt: 49})
		if err != nil {
			return fmt.Errorf("master: buat style template XLSX: %w", err)
		}
		for _, col := range []string{"A", "D"} {
			if err := xf.SetColStyle(namaSheet, col, styleTeks); err != nil {
				return fmt.Errorf("master: atur format teks template XLSX: %w", err)
			}
		}
		for i, k := range KolomImpor {
			cell, err := excelize.CoordinatesToCellName(i+1, 1)
			if err != nil {
				return fmt.Errorf("master: koordinat header template XLSX: %w", err)
			}
			if err := xf.SetCellStr(namaSheet, cell, k); err != nil {
				return fmt.Errorf("master: isi header template XLSX: %w", err)
			}
		}
		if err := xf.Write(w); err != nil {
			return fmt.Errorf("master: tulis template XLSX: %w", err)
		}
		return nil

	default:
		return fmt.Errorf("%w: format template tidak dikenal", ErrFileImpor)
	}
}
