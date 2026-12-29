package laporan_test

import (
	"bytes"
	"fmt"
	osexec "os/exec"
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

func teksPDF(t *testing.T, pdf []byte) string {
	t.Helper()
	jalur, err := osexec.LookPath("pdftotext")
	if err != nil {
		t.Skip("pdftotext tidak tersedia")
	}
	cmd := osexec.Command(jalur, "-layout", "-", "-")
	cmd.Stdin = bytes.NewReader(pdf)
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// HO-359 #9: huruf Arab tertulis dengan font Amiri, bukan diganti titik.
func TestTulisPDFTabel_HurufArab(t *testing.T) {
	tb := laporan.Tabel{Judul: "Bank soal", Kolom: []string{"No", "Tipe", "Pertanyaan", "Kunci", "Bobot", "Arah"},
		Baris: [][]string{{"1", "Essay", "Tuliskan الكتاب dalam bahasa Indonesia.", "-", "2", "ltr"}, {"2", "PG", "ما هذا؟", "A", "2", "rtl"}}}
	var buf bytes.Buffer
	if err := laporan.TulisPDFTabel(&buf, tb, laporan.OpsiPDF{}); err != nil {
		t.Fatal(err)
	}
	teks := teksPDF(t, buf.Bytes())
	if strings.Contains(teks, "Tuliskan ......") || !strings.Contains(teks, "Tuliskan") || !strings.Contains(teks, "Indonesia.") || !strings.ContainsFunc(teks, func(r rune) bool { return r >= 0x0600 && r <= 0x06FF || r >= 0xFE70 && r <= 0xFEFF }) {
		t.Fatalf("teks Arab hilang:\n%s", teks)
	}
}

// HO-359 #10: sel yang lebih tinggi dari satu halaman diteruskan ke halaman berikutnya.
func TestTulisPDFTabel_SelPanjangDiteruskan(t *testing.T) {
	isi := "AWAL " + strings.Repeat("kalimat uji ", 600) + "AKHIR"
	tb := laporan.Tabel{Judul: "Bank soal", Kolom: []string{"No", "Pertanyaan", "Kunci"}, Baris: [][]string{{"1", isi, "A"}, {"2", "Soal berikut", "B"}}}
	var buf bytes.Buffer
	if err := laporan.TulisPDFTabel(&buf, tb, laporan.OpsiPDF{}); err != nil {
		t.Fatal(err)
	}
	teks := teksPDF(t, buf.Bytes())
	if n := strings.Count(teks, "kalimat"); n != 600 || !strings.Contains(teks, "AKHIR") || !strings.Contains(teks, "Soal berikut") {
		t.Fatalf("isi terpotong: %d kata kalimat, AKHIR ada=%v", n, strings.Contains(teks, "AKHIR"))
	}
}

func TestTulisPDFTabel_TandaTanganKananSaja(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	opsi := laporan.OpsiPDF{
		Tanggal:              "Bandung Barat, 29 Desember 2026",
		TandaTangan:          true,
		TandaTanganKananSaja: true,
		LabelPenandaTangan:   "Guru Mapel",
		NamaPenandaTangan:    "Ibu Siti Rahayu, S.Pd.",
	}
	if err := laporan.TulisPDFTabel(&buf, tabelPDFUji(4, 3), opsi); err != nil {
		t.Fatalf("gagal menulis pdf leger: %v", err)
	}
	teks := teksPDF(t, buf.Bytes())
	if strings.Contains(teks, "Kepala Sekolah") || strings.Contains(teks, "Mengetahui") {
		t.Fatalf("blok kepala sekolah tidak boleh tampil:\n%s", teks)
	}
	for _, wajib := range []string{"Bandung Barat, 29 Desember 2026", "Guru Mapel", "Ibu Siti Rahayu, S.Pd."} {
		if !strings.Contains(teks, wajib) {
			t.Fatalf("teks tanda tangan kurang %q:\n%s", wajib, teks)
		}
	}
}
