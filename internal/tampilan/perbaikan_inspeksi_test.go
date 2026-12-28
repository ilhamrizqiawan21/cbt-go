package tampilan

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"cbt-go/web"
)

func bacaAsetUji(t *testing.T, sumber fs.FS, nama string) string {
	t.Helper()
	b, err := fs.ReadFile(sumber, nama)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Gaya dasar .angka-live pernah terhapus saat beranda dan monitor dirombak (G-136), padahal
// Rekap dan Analisis masih memakainya sehingga angkanya tampil sebagai <dl> polos.
func TestCSS_RingkasanRekapDanAnalisisPunyaGayaDasar(t *testing.T) {
	css := bacaAsetUji(t, web.Static(), "css/app.css")
	for _, nama := range []string{"halaman/rekap.html", "halaman/analisis.html"} {
		if !strings.Contains(bacaAsetUji(t, web.Templates(), nama), `class="angka-live`) {
			t.Errorf("%s tidak lagi memakai .angka-live; perbarui tes ini", nama)
		}
	}
	for _, pola := range []string{`(?m)^\.angka-live \{[^}]*display: grid`, `(?m)^\.angka-live dd \{[^}]*margin: 0`} {
		if !regexp.MustCompile(pola).MatchString(css) {
			t.Errorf("app.css tanpa aturan %s", pola)
		}
	}
}

// Tombol silang berada di awal dialog, jadi tidak boleh ikut dipilih sebagai fokus pertama.
func TestAdminDasarJS_FokusPertamaMelewatiTombolTutup(t *testing.T) {
	js := bacaAsetUji(t, web.Static(), "js/admin-dasar.js")
	awal := strings.Index(js, "function focusPertama(d)")
	if awal < 0 {
		t.Fatal("focusPertama tidak ditemukan")
	}
	isi, _, _ := strings.Cut(js[awal:], "\n  }\n")
	for _, s := range []string{`"[autofocus]"`, `closest(".kepala")`} {
		if !strings.Contains(isi, s) {
			t.Errorf("focusPertama kehilangan %s", s)
		}
	}
}

// Jarak tepi dialog berasal dari .isi; tanpa itu kolom menempel ke pinggir dialog.
func TestAkunAdmin_KolomDialogUbahDiDalamIsi(t *testing.T) {
	_, dialog, ada := strings.Cut(bacaAsetUji(t, web.Templates(), "halaman/akun-admin.html"), `id="dlg-admin-ubah-`)
	if !ada {
		t.Fatal("dialog ubah admin tidak ditemukan")
	}
	dialog, _, _ = strings.Cut(dialog, "</dialog>")
	isi, field := strings.Index(dialog, `<div class="isi">`), strings.Index(dialog, `<div class="field">`)
	if isi < 0 || isi > field {
		t.Errorf("kolom dialog di luar .isi: isi=%d field=%d", isi, field)
	}
}
