package tampilan

import (
	"io/fs"
	"strings"
	"testing"

	"cbt-go/web"
)

// AC-03 (G-086): modul lapor pelanggaran dimuat ber-defer sebelum ujian.js,
// karena ujian.js merangkai window.CBT_PELANGGARAN saat dieksekusi.
func TestTemplateSiswaSesi_MemuatPelaporPelanggaran(t *testing.T) {
	isi, err := fs.ReadFile(web.Templates(), "halaman/siswa-sesi.html")
	if err != nil {
		t.Fatalf("baca template siswa sesi: %v", err)
	}
	template := string(isi)

	tagPelanggaran := `<script src="{{aset "js/pelanggaran.js"}}" defer></script>`
	tagUjian := `<script src="{{aset "js/ujian.js"}}" defer></script>`
	iPel := strings.Index(template, tagPelanggaran)
	iUjian := strings.Index(template, tagUjian)
	if iPel < 0 {
		t.Fatalf("template siswa sesi tidak memuat %q", tagPelanggaran)
	}
	if iUjian < 0 {
		t.Fatalf("template siswa sesi tidak memuat %q", tagUjian)
	}
	if iPel > iUjian {
		t.Fatalf("pelanggaran.js harus dimuat sebelum ujian.js")
	}
}

// Modul tidak boleh menyediakan fungsi lapor global yang bisa dipanggil atau
// ditimpa dari konsol (G-086 butir 1); hanya pabrik CBT_PELANGGARAN.
func TestPelanggaranJS_TanpaFungsiGlobal(t *testing.T) {
	isi, err := fs.ReadFile(web.Static(), "js/pelanggaran.js")
	if err != nil {
		t.Fatalf("baca pelanggaran.js: %v", err)
	}
	js := string(isi)
	if !strings.Contains(js, "window.CBT_PELANGGARAN =") {
		t.Errorf("pelanggaran.js tidak mendaftarkan window.CBT_PELANGGARAN")
	}
	for _, larang := range []string{"window.laporkanPelanggaran"} {
		if strings.Contains(js, larang) {
			t.Errorf("pelanggaran.js memuat %q", larang)
		}
	}
	for _, jenis := range []string{`"pindah_tab"`, `"blur"`, `"keluar_fullscreen"`, `"copy_paste"`} {
		if !strings.Contains(js, jenis) {
			t.Errorf("pelanggaran.js tidak memuat jenis %s", jenis)
		}
	}
}

// AC-06 (G-088): gerbang layar penuh ada di halaman, tersembunyi sampai
// ujian.js memutuskan perlu (semua perangkat dengan Fullscreen API), dengan tombol masuk.
func TestTemplateSiswaSesi_GerbangLayarPenuh(t *testing.T) {
	isi, err := fs.ReadFile(web.Templates(), "halaman/siswa-sesi.html")
	if err != nil {
		t.Fatalf("baca template siswa sesi: %v", err)
	}
	template := string(isi)
	for _, wajib := range []string{
		`<section id="layar-penuh" class="layar-blokir" aria-labelledby="judul-layar-penuh" hidden>`,
		`id="teks-layar-penuh" aria-live="polite"`,
		`id="tombol-layar-penuh"`,
		`data-perangkat="{{.Perangkat}}"`,
	} {
		if !strings.Contains(template, wajib) {
			t.Errorf("template siswa sesi tidak memuat %q", wajib)
		}
	}
}
