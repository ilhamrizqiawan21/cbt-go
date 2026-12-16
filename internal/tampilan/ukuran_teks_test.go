package tampilan

import (
	"io/fs"
	"strings"
	"testing"

	"cbt-go/web"
)

func TestTemplateSiswaSesi_MemuatKontrolUkuranTeks(t *testing.T) {
	isi, err := fs.ReadFile(web.Templates(), "halaman/siswa-sesi.html")
	if err != nil {
		t.Fatalf("baca template siswa sesi: %v", err)
	}

	template := string(isi)
	wants := []string{
		`id="tombol-ukuran-kurang"`,
		`aria-label="Perkecil ukuran teks soal"`,
		`id="tombol-ukuran-tambah"`,
		`aria-label="Perbesar ukuran teks soal"`,
	}
	for _, want := range wants {
		if !strings.Contains(template, want) {
			t.Errorf("template siswa sesi tidak memuat %q", want)
		}
	}
}
