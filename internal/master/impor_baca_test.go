package master_test

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"cbt-go/internal/master"
	"github.com/xuri/excelize/v2"
)

func buatXLSX(t *testing.T, sheets map[string][][]string, teksKolom ...string) []byte {
	t.Helper()
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	pertama := true
	for nama, rows := range sheets {
		if pertama {
			defaultSheet := f.GetSheetName(0)
			if err := f.SetSheetName(defaultSheet, nama); err != nil {
				t.Fatal(err)
			}
			pertama = false
		} else {
			if _, err := f.NewSheet(nama); err != nil {
				t.Fatal(err)
			}
		}
		if len(teksKolom) > 0 {
			styleID, err := f.NewStyle(&excelize.Style{NumFmt: 49})
			if err != nil {
				t.Fatal(err)
			}
			for _, col := range teksKolom {
				if err := f.SetColStyle(nama, col, styleID); err != nil {
					t.Fatal(err)
				}
			}
		}
		for rIdx, row := range rows {
			for cIdx, val := range row {
				cell, err := excelize.CoordinatesToCellName(cIdx+1, rIdx+1)
				if err != nil {
					t.Fatal(err)
				}
				if err := f.SetCellStr(nama, cell, val); err != nil {
					t.Fatal(err)
				}
			}
		}
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestBacaImpor_CSV(t *testing.T) {
	t.Run("koma standar", func(t *testing.T) {
		csv := "nomor_peserta,nama,kelas,pin\n2026001,Budi Santoso,7A,123456\n2026002,Siti Aminah,7B,\n"
		baris, err := master.BacaImpor(strings.NewReader(csv), master.FormatCSV)
		if err != nil {
			t.Fatalf("BacaImpor: %v", err)
		}
		if len(baris) != 2 {
			t.Fatalf("len = %d, harap 2", len(baris))
		}
		if baris[0] != (master.BarisImpor{Baris: 2, NIS: "2026001", Nama: "Budi Santoso", Kelas: "7A"}) {
			t.Fatalf("baris[0] = %+v", baris[0])
		}
		if baris[1] != (master.BarisImpor{Baris: 3, NIS: "2026002", Nama: "Siti Aminah", Kelas: "7B"}) {
			t.Fatalf("baris[1] = %+v", baris[1])
		}
	})

	t.Run("titik koma", func(t *testing.T) {
		csv := "nomor_peserta;nama;kelas;pin\n2026001;Budi;7A;654321\n"
		baris, err := master.BacaImpor(strings.NewReader(csv), master.FormatCSV)
		if err != nil || len(baris) != 1 || baris[0].NIS != "2026001" {
			t.Fatalf("got baris=%+v err=%v", baris, err)
		}
	})

	t.Run("BOM UTF-8", func(t *testing.T) {
		csv := "\xef\xbb\xbfnomor_peserta,nama,kelas,pin\n2026001,Budi,7A,123456\n"
		baris, err := master.BacaImpor(strings.NewReader(csv), master.FormatCSV)
		if err != nil || len(baris) != 1 || baris[0].NIS != "2026001" {
			t.Fatalf("got baris=%+v err=%v", baris, err)
		}
	})

	t.Run("header beda huruf dan urutan, kolom pin lama diabaikan", func(t *testing.T) {
		csv := " Kelas , Nama , nomor_peserta , PIN \n7A,Budi,2026001,111222\n"
		baris, err := master.BacaImpor(strings.NewReader(csv), master.FormatCSV)
		if err != nil || len(baris) != 1 {
			t.Fatalf("got baris=%+v err=%v", baris, err)
		}
		if baris[0].NIS != "2026001" || baris[0].Nama != "Budi" || baris[0].Kelas != "7A" {
			t.Fatalf("baris[0] = %+v", baris[0])
		}
	})

	t.Run("tanpa kolom pin (template baru)", func(t *testing.T) {
		csv := "nomor_peserta,nama,kelas\n2026001,Budi,7A\n"
		baris, err := master.BacaImpor(strings.NewReader(csv), master.FormatCSV)
		if err != nil || len(baris) != 1 {
			t.Fatalf("got baris=%+v err=%v", baris, err)
		}
	})

	t.Run("baris kosong dilewati", func(t *testing.T) {
		csv := "nomor_peserta,nama,kelas,pin\n , , , \n2026001,Budi,7A,\n\t,\t,,\n2026002,Siti,7B,123456\n"
		baris, err := master.BacaImpor(strings.NewReader(csv), master.FormatCSV)
		if err != nil || len(baris) != 2 {
			t.Fatalf("got len=%d err=%v", len(baris), err)
		}
		if baris[0].Baris != 3 || baris[1].Baris != 5 {
			t.Fatalf("nomor baris salah: %d, %d", baris[0].Baris, baris[1].Baris)
		}
	})

	t.Run("baris kosong asli", func(t *testing.T) {
		csv := "nomor_peserta,nama,kelas\n001,A,7A\n\n\n002,B,7B\n"
		baris, err := master.BacaImpor(strings.NewReader(csv), master.FormatCSV)
		if err != nil || len(baris) != 2 {
			t.Fatalf("got len=%d err=%v", len(baris), err)
		}
		if baris[0].Baris != 2 || baris[1].Baris != 5 {
			t.Fatalf("nomor baris salah: dapat %d dan %d, harap 2 dan 5", baris[0].Baris, baris[1].Baris)
		}
	})

	t.Run("sel berkutip multi-baris", func(t *testing.T) {
		csv := "nomor_peserta,nama,kelas\n001,\"Budi\nSantoso\",7A\n002,Siti,7B\n"
		baris, err := master.BacaImpor(strings.NewReader(csv), master.FormatCSV)
		if err != nil || len(baris) != 2 {
			t.Fatalf("got len=%d err=%v", len(baris), err)
		}
		if baris[0].Baris != 2 || baris[1].Baris != 4 {
			t.Fatalf("nomor baris salah: dapat %d dan %d, harap 2 dan 4", baris[0].Baris, baris[1].Baris)
		}
	})
}

func TestBacaImpor_GalatHeaderDanBatas(t *testing.T) {
	t.Run("kolom asing", func(t *testing.T) {
		csv := "nomor_peserta,nama,kelas,alamat\n2026001,Budi,7A,Jl. Mawar\n"
		if _, err := master.BacaImpor(strings.NewReader(csv), master.FormatCSV); !errors.Is(err, master.ErrFileImpor) {
			t.Fatalf("got %v, harap ErrFileImpor", err)
		}
	})

	t.Run("kolom wajib hilang", func(t *testing.T) {
		csv := "nomor_peserta,nama,pin\n2026001,Budi,123456\n"
		if _, err := master.BacaImpor(strings.NewReader(csv), master.FormatCSV); !errors.Is(err, master.ErrFileImpor) {
			t.Fatalf("got %v, harap ErrFileImpor", err)
		}
	})

	t.Run("2000 baris lolos dan 2001 ditolak", func(t *testing.T) {
		var sb strings.Builder
		sb.WriteString("nomor_peserta,nama,kelas\n")
		for i := 1; i <= master.MaksBarisImpor; i++ {
			fmt.Fprintf(&sb, "N%04d,Siswa %d,7A\n", i, i)
		}
		baris, err := master.BacaImpor(strings.NewReader(sb.String()), master.FormatCSV)
		if err != nil || len(baris) != master.MaksBarisImpor {
			t.Fatalf("2000 baris gagal: len=%d err=%v", len(baris), err)
		}

		fmt.Fprintf(&sb, "N2001,Siswa 2001,7A\n")
		if _, err := master.BacaImpor(strings.NewReader(sb.String()), master.FormatCSV); !errors.Is(err, master.ErrFileImpor) {
			t.Fatalf("2001 baris got %v, harap ErrFileImpor", err)
		}
	})

	t.Run("lebih dari 5 MB ditolak", func(t *testing.T) {
		besar := bytes.Repeat([]byte("a"), master.MaksUkuranImpor+1)
		if _, err := master.BacaImpor(bytes.NewReader(besar), master.FormatCSV); !errors.Is(err, master.ErrFileImpor) {
			t.Fatalf("got %v, harap ErrFileImpor", err)
		}
	})

	t.Run("format tidak dikenal", func(t *testing.T) {
		if _, err := master.BacaImpor(strings.NewReader("nomor_peserta,nama,kelas\n"), master.FormatImpor("json")); !errors.Is(err, master.ErrFileImpor) {
			t.Fatalf("got %v, harap ErrFileImpor", err)
		}
	})
}

func TestBacaImpor_CSVRusak(t *testing.T) {
	kasusBaris2 := []struct {
		nama string
		csv  string
	}{
		{
			nama: "kutip liar di sel pertama",
			csv:  "nomor_peserta,nama,kelas\na\"b,A,7A\n",
		},
		{
			nama: "kutip tak tertutup",
			csv:  "nomor_peserta,nama,kelas\n\"001,A,7A\n",
		},
		{
			nama: "teks sesudah kutip",
			csv:  "nomor_peserta,nama,kelas\n\"001\"x,A,7A\n",
		},
	}
	for _, tc := range kasusBaris2 {
		t.Run(tc.nama, func(t *testing.T) {
			_, err := master.BacaImpor(strings.NewReader(tc.csv), master.FormatCSV)
			if !errors.Is(err, master.ErrFileImpor) {
				t.Fatalf("got %v, harap ErrFileImpor", err)
			}
			if !strings.Contains(err.Error(), "baris 2") {
				t.Fatalf("pesan galat = %q, harap memuat %q", err.Error(), "baris 2")
			}
		})
	}

	t.Run("header rusak", func(t *testing.T) {
		_, err := master.BacaImpor(strings.NewReader("\"a\"x,b\n"), master.FormatCSV)
		if !errors.Is(err, master.ErrFileImpor) {
			t.Fatalf("got %v, harap ErrFileImpor", err)
		}
	})
}

func TestBacaImpor_XLSX(t *testing.T) {
	t.Run("NIS teks 00123 utuh", func(t *testing.T) {
		data := buatXLSX(t, map[string][][]string{
			"Siswa": {
				{"nomor_peserta", "nama", "kelas", "pin"},
				{"00123", "Ani", "7A", "000123"},
			},
		}, "A", "D")
		baris, err := master.BacaImpor(bytes.NewReader(data), master.FormatXLSX)
		if err != nil {
			t.Fatalf("BacaImpor XLSX: %v", err)
		}
		if len(baris) != 1 {
			t.Fatalf("len = %d, harap 1", len(baris))
		}
		if baris[0].NIS != "00123" || baris[0].Baris != 2 {
			t.Fatalf("baris[0] = %+v", baris[0])
		}
	})

	t.Run("XLSX rusak", func(t *testing.T) {
		if _, err := master.BacaImpor(bytes.NewReader([]byte("bukan-zip-xlsx-acak")), master.FormatXLSX); !errors.Is(err, master.ErrFileImpor) {
			t.Fatalf("got %v, harap ErrFileImpor", err)
		}
	})

	t.Run("baris kosong di tengah lembar", func(t *testing.T) {
		data := buatXLSX(t, map[string][][]string{
			"Siswa": {
				{"nomor_peserta", "nama", "kelas"},
				{"001", "Ani", "7A"},
				{"", "", ""},
				{},
				{"002", "Budi", "7B"},
			},
		}, "A")
		baris, err := master.BacaImpor(bytes.NewReader(data), master.FormatXLSX)
		if err != nil || len(baris) != 2 {
			t.Fatalf("got len=%d err=%v", len(baris), err)
		}
		if baris[0].Baris != 2 || baris[1].Baris != 5 {
			t.Fatalf("nomor baris XLSX salah: dapat %d dan %d, harap 2 dan 5", baris[0].Baris, baris[1].Baris)
		}
	})
}

func TestTulisTemplateImpor(t *testing.T) {
	for _, f := range []master.FormatImpor{master.FormatCSV, master.FormatXLSX} {
		t.Run(string(f), func(t *testing.T) {
			var buf bytes.Buffer
			if err := master.TulisTemplateImpor(&buf, f); err != nil {
				t.Fatalf("TulisTemplateImpor(%s): %v", f, err)
			}
			baris, err := master.BacaImpor(&buf, f)
			if err != nil {
				t.Fatalf("BacaImpor template %s: %v", f, err)
			}
			if len(baris) != 0 {
				t.Fatalf("template seharusnya 0 baris data, got %d", len(baris))
			}
		})
	}
}

func TestTulisTemplateImpor_XLSXAdaPetunjukSetelahLembarData(t *testing.T) {
	var buf bytes.Buffer
	if err := master.TulisTemplateImpor(&buf, master.FormatXLSX); err != nil {
		t.Fatal(err)
	}
	xf, err := excelize.OpenReader(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	defer xf.Close()
	if got := xf.GetSheetList(); len(got) != 2 || got[0] != "Siswa" || got[1] != "Petunjuk" {
		t.Fatalf("lembar = %v, harap [Siswa Petunjuk] (data harus pertama agar terbaca)", got)
	}
	if v, _ := xf.GetCellValue("Petunjuk", "A2"); v != "nomor_peserta" {
		t.Fatalf("Petunjuk!A2 = %q", v)
	}
}

func TestBacaImpor_JenisKelamin(t *testing.T) {
	csv := "nomor_peserta,nama,kelas,jenis_kelamin\n2026001,Budi,7A,L\n2026002,Siti,7B,Perempuan\n"
	baris, err := master.BacaImpor(strings.NewReader(csv), master.FormatCSV)
	if err != nil {
		t.Fatalf("BacaImpor: %v", err)
	}
	if len(baris) != 2 || baris[0].JenisKelamin != "L" || baris[1].JenisKelamin != "Perempuan" {
		t.Fatalf("baris = %+v", baris)
	}
}
