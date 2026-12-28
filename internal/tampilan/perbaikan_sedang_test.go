package tampilan

import (
	"regexp"
	"strings"
	"testing"

	"cbt-go/web"
)

// Warna utama palet cerah terlalu terang untuk teks kecil, jadi tautan memakai token teksnya sendiri.
func TestCSS_TautanMemakaiWarnaTeksUtama(t *testing.T) {
	token := bacaAsetUji(t, web.Static(), "css/token.css")
	if strings.Count(token, "--primary-text:") != 2 {
		t.Error("token --primary-text harus ada untuk tema terang dan gelap")
	}
	css := bacaAsetUji(t, web.Static(), "css/app.css")
	for _, pola := range []string{
		`(?m)^a \{ color: var\(--primary-text\)`,
		`(?m)^\.tautan-kecil \{[^}]*color: var\(--primary-text\)`,
		`(?m)^\.tautan-panel \{[^}]*color: var\(--primary-text\)`,
		`(?m)^\.masuk-silang a \{ color: var\(--primary-text\)`,
		`\.st-berlangsung \{ --st-teks: var\(--primary-text\)`,
	} {
		if !regexp.MustCompile(pola).MatchString(css) {
			t.Errorf("app.css tanpa aturan %s", pola)
		}
	}
}

func TestAkunAdmin_KonfirmasiMenjelaskanAkibat(t *testing.T) {
	isi := bacaAsetUji(t, web.Templates(), "halaman/akun-admin.html")
	for id, teks := range map[string]string{
		"dlg-admin-status-": "langsung keluar dari semua perangkat dan tidak bisa masuk sampai diaktifkan lagi",
		"dlg-admin-reset-":  "sandi baru hanya ditampilkan sekali",
	} {
		_, dialog, ada := strings.Cut(isi, `<dialog class="dialog" id="`+id)
		if !ada {
			t.Fatalf("dialog %s tidak ditemukan", id)
		}
		dialog, _, _ = strings.Cut(dialog, "</dialog>")
		for _, mau := range []string{teks, "tombol-bahaya", "data-tutup-dialog autofocus"} {
			if !strings.Contains(dialog, mau) {
				t.Errorf("dialog %s tanpa %q", id, mau)
			}
		}
	}
}

// Merah pekat hanya untuk tombol di dialog konfirmasi; pembuka dialog di halaman memakai garis.
func TestTombolPembukaHapusTidakMerahPekat(t *testing.T) {
	pola := regexp.MustCompile(`<button class="tombol tombol-bahaya"[^>]*data-buka-dialog=`)
	for _, nama := range []string{"ruang", "ujian-hub", "susulan"} {
		isi := bacaAsetUji(t, web.Templates(), "halaman/"+nama+".html")
		if pola.MatchString(isi) {
			t.Errorf("%s: tombol pembuka dialog masih merah pekat", nama)
		}
		if !strings.Contains(isi, "tombol-garis-bahaya") {
			t.Errorf("%s: tombol-garis-bahaya tidak dipakai", nama)
		}
	}
}

func TestKunciJodohPunyaLabel(t *testing.T) {
	if !strings.Contains(bacaAsetUji(t, web.Templates(), "partial/editor-soal.html"), `data-kunci-jodoh-select aria-label="Pasangan untuk `) {
		t.Error("pilihan kunci di templat tanpa label")
	}
	if !strings.Contains(bacaAsetUji(t, web.Static(), "js/soal.js"), `select.setAttribute("aria-label", "Pasangan untuk "`) {
		t.Error("pilihan kunci yang dibuat soal.js tanpa label")
	}
}
