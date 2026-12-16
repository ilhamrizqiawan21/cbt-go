package halaman_test

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"cbt-go/internal/auth"
	"cbt-go/internal/gambar"
	"cbt-go/internal/halaman"
	"cbt-go/internal/master"
	"cbt-go/internal/tampilan"
	"cbt-go/web"
)

type latarPalsu struct {
	pengaturanPalsu
	mu2   sync.Mutex
	nama  string
	reset int
}

func (l *latarPalsu) AmbilLatar(context.Context) (string, error) { return l.nama, nil }
func (l *latarPalsu) UbahLatar(_ context.Context, _ uint64, nama string) (string, error) {
	l.mu2.Lock()
	defer l.mu2.Unlock()
	lama := l.nama
	l.nama = nama
	return lama, nil
}
func (l *latarPalsu) ResetLatar(context.Context, uint64) (string, error) {
	l.mu2.Lock()
	defer l.mu2.Unlock()
	lama := l.nama
	l.nama, l.reset = "", l.reset+1
	return lama, nil
}

func routerLatar(t *testing.T, lp *latarPalsu) (http.Handler, *gambar.Penyimpan) {
	t.Helper()
	rend, err := tampilan.Baru(web.Templates(), false, "test")
	if err != nil {
		t.Fatal(err)
	}
	pen := gambar.Baru(t.TempDir())
	sek := halaman.BaruSumberSekolah(master.Pengaturan{NamaSekolah: "MTs Uji"})
	rend.AturSumberNamaSekolah(sek.Nama)
	return siapkanRouter(t, halaman.Deps{
		Renderer: rend, GambarSoal: pen, Pengaturan: lp, Sekolah: sek, Ujian: &ujianPalsu{},
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 77, Nama: "Admin Uji", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 88, Nama: "Guru Uji", Peran: auth.PeranGuru},
		}},
	}), pen
}

func jpegUji(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 256), G: uint8(y % 256), B: 90, A: 255})
		}
	}
	var b bytes.Buffer
	_ = jpeg.Encode(&b, img, nil)
	return b.Bytes()
}

func reqLatar(tok, field string, isi []byte) *http.Request {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile(field, "foto.jpg")
	_, _ = fw.Write(isi)
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/admin/pengaturan/latar", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: tok})
	return req
}

func TestLatar_UnggahTampilDiLandingLaluGanti(t *testing.T) {
	lp := &latarPalsu{}
	h, pen := routerLatar(t, lp)

	if b := jalankanEssay(h, reqToken("GET", "/", "", "")).Body.String(); strings.Contains(b, "landing-latar") || !strings.Contains(b, "MTs Uji") {
		t.Fatal("tanpa foto: landing tidak boleh memuat gambar latar")
	}
	if rec := jalankanEssay(h, reqLatar("tok-guru", "latar", jpegUji(800, 450))); rec.Code != http.StatusForbidden {
		t.Fatalf("guru harus 403, dapat %d", rec.Code)
	}
	rec := jalankanEssay(h, reqLatar("tok-admin", "latar", jpegUji(800, 450)))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/pengaturan?pesan=latar-disimpan" {
		t.Fatalf("unggah: kode %d lokasi %q", rec.Code, rec.Header().Get("Location"))
	}
	if !gambar.NamaSah(lp.nama) {
		t.Fatalf("nama tersimpan %q", lp.nama)
	}
	pertama := lp.nama

	for _, path := range []string{"/", "/login", "/siswa/login"} {
		body := jalankanEssay(h, reqToken("GET", path, "", "")).Body.String()
		if !strings.Contains(body, `class="landing-latar" src="/media/latar/`+pertama) || !strings.Contains(body, "landing-foto") {
			t.Errorf("%s tidak memuat foto latar", path)
		}
	}
	media := jalankanEssay(h, reqToken("GET", "/media/latar/"+pertama, "", ""))
	if media.Code != http.StatusOK || media.Header().Get("Content-Type") != "image/jpeg" || !strings.Contains(media.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("media publik: kode %d type %q cc %q", media.Code, media.Header().Get("Content-Type"), media.Header().Get("Cache-Control"))
	}

	// Direktori sama dengan gambar soal: rute latar publik tidak boleh membuka berkas selain latar aktif.
	soalNama, err := pen.Simpan(context.Background(), bytes.NewReader(jpegUji(300, 200)))
	if err != nil {
		t.Fatal(err)
	}
	if rec := jalankanEssay(h, reqToken("GET", "/media/latar/"+soalNama, "", "")); rec.Code != http.StatusNotFound {
		t.Fatalf("gambar soal lewat rute latar publik harus 404, dapat %d", rec.Code)
	}

	jalankanEssay(h, reqLatar("tok-admin", "latar", jpegUji(900, 500)))
	if lp.nama == pertama {
		t.Fatal("nama harus berganti")
	}
	if _, err := pen.Buka(pertama); err == nil {
		t.Error("berkas lama harus dihapus setelah diganti")
	}
}

func TestLatar_UnggahTidakSahDanReset(t *testing.T) {
	lp := &latarPalsu{}
	h, pen := routerLatar(t, lp)
	for nama, req := range map[string]*http.Request{
		"bukan gambar":  reqLatar("tok-admin", "latar", []byte("teks biasa")),
		"terlalu kecil": reqLatar("tok-admin", "latar", jpegUji(200, 100)),
		"field salah":   reqLatar("tok-admin", "logo", jpegUji(800, 450)),
	} {
		rec := jalankanEssay(h, req)
		if rec.Code != http.StatusBadRequest || lp.nama != "" {
			t.Errorf("%s: kode %d nama %q", nama, rec.Code, lp.nama)
		}
	}
	if b := jalankanEssay(h, reqLatar("tok-admin", "latar", []byte("x"))).Body.String(); !strings.Contains(b, "peringatan-galat") {
		t.Error("pesan galat tidak tampil di pengaturan")
	}

	jalankanEssay(h, reqLatar("tok-admin", "latar", jpegUji(800, 450)))
	nama := lp.nama
	rec := jalankanEssay(h, reqToken("POST", "/admin/pengaturan/latar/reset", "x=1", "tok-admin"))
	if rec.Code != http.StatusSeeOther || lp.nama != "" || lp.reset != 1 {
		t.Fatalf("reset: kode %d nama %q", rec.Code, lp.nama)
	}
	if _, err := pen.Buka(nama); err == nil {
		t.Error("berkas harus terhapus setelah reset")
	}
	if b := jalankanEssay(h, reqToken("GET", "/", "", "")).Body.String(); strings.Contains(b, "landing-latar") {
		t.Error("landing masih memuat latar setelah reset")
	}
	if rec := jalankanEssay(h, reqToken("GET", "/media/latar/"+nama, "", "")); rec.Code != http.StatusNotFound {
		t.Errorf("media setelah reset harus 404, dapat %d", rec.Code)
	}
	if rec := jalankanEssay(h, reqToken("GET", "/media/latar/..%2Fsecret.jpg", "", "")); rec.Code != http.StatusNotFound {
		t.Errorf("nama tidak sah harus 404, dapat %d", rec.Code)
	}
}
