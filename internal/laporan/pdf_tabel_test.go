package laporan_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"cbt-go/internal/laporan"
)

func tabelPDFUji(kolom, baris int) laporan.Tabel {
	t := laporan.Tabel{Lembar: "Uji", Instansi: "SMP Uji Nusantara", Kop: []string{"Jl. Contoh No. 1"}, Judul: "Leger nilai", Subjudul: "Kelas X-A",
		Ringkasan: []string{"30 peserta · 28 selesai"}}
	for c := 0; c < kolom; c++ {
		t.Kolom = append(t.Kolom, fmt.Sprintf("Kolom %d", c))
	}
	t.Kolom[1] = "Nama"
	for r := 0; r < baris; r++ {
		row := make([]string, kolom)
		for c := range row {
			row[c] = fmt.Sprintf("%d", r*c)
		}
		row[1] = "Siswa Contoh Dengan Nama Panjang Sekali ÀÉ – “uji”"
		t.Baris = append(t.Baris, row)
	}
	return t
}

func jumlahHalaman(pdf []byte) int {
	return strings.Count(string(pdf), "/Type /Page\n") + strings.Count(string(pdf), "/Type /Page/")
}

func TestTulisPDFTabel(t *testing.T) {
	t.Parallel()
	kasus := []struct {
		nama          string
		kolom, baris  int
		lanskap       bool
		banyakHalaman bool
	}{
		{"potret", 5, 10, false, false},
		{"potret tepat batas", 8, 10, false, false},
		{"lanskap 9 kolom", 9, 10, true, false},
		{"lanskap banyak kolom", 14, 10, true, false},
		{"banyak baris", 5, 150, false, true},
		{"kosong", 5, 0, false, false},
	}
	for _, k := range kasus {
		var buf bytes.Buffer
		if err := laporan.TulisPDFTabel(&buf, tabelPDFUji(k.kolom, k.baris), laporan.OpsiPDF{Tanggal: "11 Desember 2026", TandaTangan: true}); err != nil {
			t.Fatalf("%s: %v", k.nama, err)
		}
		b := buf.Bytes()
		if !bytes.HasPrefix(b, []byte("%PDF-")) || !bytes.Contains(b, []byte("%%EOF")) {
			t.Fatalf("%s: bukan PDF sah", k.nama)
		}
		potret := bytes.Contains(b, []byte("0 0 595.28 841.89"))
		lanskap := bytes.Contains(b, []byte("0 0 841.89 595.28"))
		if lanskap != k.lanskap || potret == k.lanskap {
			t.Errorf("%s: potret=%v lanskap=%v, harap lanskap=%v", k.nama, potret, lanskap, k.lanskap)
		}
		if k.banyakHalaman && jumlahHalaman(b) < 2 {
			t.Errorf("%s: harap lebih dari satu halaman", k.nama)
		}
	}
}

func TestTulisPDFTabel_LogoRusakDiabaikan(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	if err := laporan.TulisPDFTabel(&buf, tabelPDFUji(4, 3), laporan.OpsiPDF{Logo: []byte("bukan gambar")}); err != nil {
		t.Fatalf("logo rusak harus dilewati: %v", err)
	}
}
