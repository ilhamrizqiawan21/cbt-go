package tampilan

import (
	"regexp"
	"strings"
	"testing"

	"cbt-go/web"
)

// Huruf di layar menurut posisi (atau kosong bila soal.tanpa_huruf, UI-13); nilai yang dikirim tetap
// ID asli agar kunci dan penilaian tidak berubah.
func TestUjianJS_HurufPilihanMenurutPosisi(t *testing.T) {
	js := bacaAsetUji(t, web.Static(), "js/ujian.js")
	for _, mau := range []string{`spanKode.textContent = soal.tanpa_huruf || bs ? "" : HURUF_PILIHAN.charAt(i)`, `"penanda tanpa-huruf"`, "radio.value = o.id;", "radio.checked = nilai === o.id;", "})(soal.id, o.id));"} {
		if !strings.Contains(js, mau) {
			t.Errorf("ujian.js tanpa %q", mau)
		}
	}
}

func TestUjianJS_SoalTerakhirMenawarkanKumpulkan(t *testing.T) {
	js := bacaAsetUji(t, web.Static(), "js/ujian.js")
	if regexp.MustCompile(`elTombolBerikut(Lap)?\.disabled`).MatchString(js) {
		t.Error("tombol berikutnya masih dinonaktifkan di soal terakhir")
	}
	if !strings.Contains(js, `"Kumpulkan"`) {
		t.Error("soal terakhir tanpa tombol Kumpulkan")
	}
}

func TestCSS_PenandaPilihanUjianKotak(t *testing.T) {
	css := bacaAsetUji(t, web.Static(), "css/app.css")
	aturan := regexp.MustCompile(`(?m)^\.ujian \.kartu-soal \.penanda \{[^}]*\}`).FindString(css)
	if aturan == "" || strings.Contains(aturan, "border-radius: 50%") {
		t.Errorf("penanda pilihan harus kotak (DESIGN.md): %q", aturan)
	}
}

// G-139: halaman depan dan kedua halaman masuk memakai kerangka yang sama, foto di kiri dan isian di kanan.
func TestHalamanPublik_FotoKiriIsianKanan(t *testing.T) {
	for _, nama := range []string{"landing", "login", "siswa-login"} {
		isi := bacaAsetUji(t, web.Templates(), "halaman/"+nama+".html")
		for _, mau := range []string{`class="publik gerbang`, `{{template "sisi-sekolah"}}`, `class="gerbang-kotak"`, `id="isi"`} {
			if !strings.Contains(isi, mau) {
				t.Errorf("%s tanpa %q", nama, mau)
			}
		}
		if n := strings.Count(isi, "<h1"); n != 1 {
			t.Errorf("%s punya %d h1, harap 1", nama, n)
		}
		// G-141: label kecil di atas judul dan kaki panel bantuan di ketiga halaman.
		for _, mau := range []string{`class="masuk-sapa"`, `{{template "kaki-gerbang"}}`} {
			if !strings.Contains(isi, mau) {
				t.Errorf("%s tanpa %q", nama, mau)
			}
		}
	}
	if isi := bacaAsetUji(t, web.Templates(), "halaman/landing.html"); !strings.Contains(isi, `class="jalur-android"`) {
		t.Error("halaman depan tanpa kotak unduh aplikasi Android")
	}
	kaki := bacaAsetUji(t, web.Templates(), "partial/latar-sekolah.html")
	if !strings.Contains(kaki, `{{define "kaki-gerbang"}}`) || !strings.Contains(kaki, "{{namaSekolah}}") || !strings.Contains(kaki, "pengawas ruangan") {
		t.Error("partial kaki-gerbang harus memuat nama sekolah dan arahan ke pengawas ruangan")
	}
	css := bacaAsetUji(t, web.Static(), "css/app.css")
	for _, usang := range []string{".masuk-siswa", "motif-masuk", ".landing-tirai", ".beranda-publik"} {
		if strings.Contains(css, usang) {
			t.Errorf("app.css masih memuat gaya lama %q", usang)
		}
	}
	// Halaman unduh aplikasi memakai bilah ini tanpa foto, jadi gayanya tidak boleh bergantung pada foto.
	if !regexp.MustCompile(`(?m)^\.publik-bar \{ display: flex;`).MatchString(css) {
		t.Error("gaya dasar .publik-bar hilang")
	}
}

// G-140: tema dikunci terang; preferensi perangkat dan pilihan lama yang tersimpan diabaikan.
func TestTema_DikunciTerang(t *testing.T) {
	js := bacaAsetUji(t, web.Static(), "js/tema-awal.js")
	if !strings.Contains(js, `akar.dataset.tema = "terang";`) || strings.Contains(js, "prefers-color-scheme") {
		t.Error("tema-awal.js harus selalu memasang tema terang")
	}
	if css := bacaAsetUji(t, web.Static(), "css/app.css"); !strings.Contains(css, "button[data-ganti-tema] { display: none; }") {
		t.Error("tombol ganti tema harus disembunyikan")
	}
}
