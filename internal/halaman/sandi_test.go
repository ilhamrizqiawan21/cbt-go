package halaman_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/halaman"
	"cbt-go/internal/tampilan"
	"cbt-go/web"
)

type sandiPalsu struct {
	ganti, reset         int
	p                    auth.Pelaku
	lama, baru, username string
	err                  error
}

func (s *sandiPalsu) GantiSandi(_ context.Context, p auth.Pelaku, lama, baru string) error {
	s.ganti++
	s.p = p
	s.lama = lama
	s.baru = baru
	return s.err
}
func (s *sandiPalsu) ResetSandiAdmin(_ context.Context, p auth.Pelaku, u string) (auth.SandiAdmin, error) {
	s.reset++
	s.p = p
	s.username = u
	return auth.SandiAdmin{Username: "admin-target", Sandi: "rahasia-sekali"}, s.err
}
func routerSandi(t *testing.T, s *sandiPalsu, pembatas ...*auth.PembatasMasuk) http.Handler {
	t.Helper()
	r, err := tampilan.Baru(web.Templates(), false, "test")
	if err != nil {
		t.Fatal(err)
	}
	b := auth.BaruPembatasMasuk(time.Now)
	if len(pembatas) > 0 {
		b = pembatas[0]
	}
	return siapkanRouter(t, halaman.Deps{Renderer: r, Sandi: s, Ujian: &ujianPalsu{}, Pembatas: b, Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
		"a": {ID: 77, Peran: auth.PeranAdmin, SesiID: 101}, "g": {ID: 88, Peran: auth.PeranGuru, SesiID: 102}, "s": {ID: 99, Peran: auth.PeranSiswa, SesiID: 103},
	}}})
}
func reqSandi(h http.Handler, method, path, tok string, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if tok != "" {
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: tok})
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}
func TestSandi_AksesHalaman(t *testing.T) {
	s := &sandiPalsu{}
	h := routerSandi(t, s)
	for _, path := range []string{"/akun/sandi", "/admin/reset-sandi"} {
		for _, method := range []string{"GET", "POST"} {
			for _, tok := range []string{"", "a", "g", "s"} {
				w := reqSandi(h, method, path, tok, nil)
				want := 200
				if tok == "" {
					want = 303
				} else if tok == "s" || path == "/admin/reset-sandi" && tok == "g" {
					want = 403
				} else if method == "POST" {
					want = 400
				}
				if w.Code != want {
					t.Fatalf("%s %s %s=%d want %d", method, path, tok, w.Code, want)
				}
			}
		}
	}
	if s.ganti+s.reset != 0 {
		t.Fatal("domain dipanggil tanpa input valid")
	}
}
func TestSandi_GantiHTTP(t *testing.T) {
	s := &sandiPalsu{}
	h := routerSandi(t, s)
	f := url.Values{"lama": {"lama-rahasia"}, "baru": {"baru-rahasia"}, "konfirmasi": {"baru-rahasia"}}
	w := reqSandi(h, "POST", "/akun/sandi", "g", f)
	if w.Code != 303 || w.Header().Get("Location") != "/akun/sandi?pesan=disimpan" || s.p.ID != 88 || s.p.SesiID != 102 || s.lama != "lama-rahasia" || s.baru != "baru-rahasia" {
		t.Fatalf("%d %+v", w.Code, s)
	}
	f.Set("konfirmasi", "beda")
	w = reqSandi(h, "POST", "/akun/sandi", "g", f)
	if w.Code != 400 || s.ganti != 1 || strings.Contains(w.Body.String(), "value=\"lama-rahasia") || strings.Contains(w.Body.String(), "value=\"baru-rahasia") {
		t.Fatal("validasi atau rahasia salah")
	}
	f.Set("konfirmasi", "baru-rahasia")
	for _, tc := range []struct {
		err   error
		code  int
		pesan string
	}{{auth.ErrKredensialSalah, 400, "Kata sandi lama salah"}, {auth.ErrSandiBerubah, 409, "berubah"}, {auth.ErrSesiKedaluwarsa, 303, ""}, {galat.ErrTerlarang, 403, "Akses ditolak"}, {errors.New("internal-rahasia"), 500, ""}} {
		s.err = tc.err
		w = reqSandi(h, "POST", "/akun/sandi", "g", f)
		if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.pesan) || strings.Contains(w.Body.String(), "internal-rahasia") {
			t.Fatalf("%v: %d", tc.err, w.Code)
		}
	}
}
func TestSandi_ResetHTTP(t *testing.T) {
	s := &sandiPalsu{}
	h := routerSandi(t, s)
	w := reqSandi(h, "POST", "/admin/reset-sandi", "a", url.Values{"username": {"<script>x</script>"}})
	if w.Code != 200 || s.reset != 0 || !strings.Contains(w.Body.String(), "&lt;script&gt;") || !strings.Contains(w.Body.String(), "data-buka-otomatis") {
		t.Fatal("konfirmasi/escape salah")
	}
	w = reqSandi(h, "POST", "/admin/reset-sandi", "a", url.Values{"username": {"admin-target"}, "konfirmasi": {"1"}})
	if w.Code != 200 || s.reset != 1 || s.p.ID != 77 || s.username != "admin-target" || w.Header().Get("Cache-Control") != "no-store" || !strings.Contains(w.Body.String(), "rahasia-sekali") || w.Header().Get("Location") != "" {
		t.Fatalf("%d %+v", w.Code, s)
	}
	for _, tc := range []struct {
		err  error
		code int
	}{{auth.ErrAdminTidakAda, 404}, {auth.ErrSesiKedaluwarsa, 303}, {galat.ErrTerlarang, 403}, {errors.New("rahasia-db"), 500}} {
		s.err = tc.err
		w = reqSandi(h, "POST", "/admin/reset-sandi", "a", url.Values{"username": {"admin-target"}, "konfirmasi": {"1"}})
		if w.Code != tc.code || strings.Contains(w.Body.String(), "rahasia-sekali") || strings.Contains(w.Body.String(), "rahasia-db") {
			t.Fatalf("%v: %d", tc.err, w.Code)
		}
	}
}
func TestSandi_HeaderDanForm(t *testing.T) {
	h := routerSandi(t, &sandiPalsu{})
	for _, tok := range []string{"a", "g"} {
		w := reqSandi(h, "GET", "/akun/sandi", tok, nil)
		body := w.Body.String()
		if w.Header().Get("Cache-Control") != "no-store" || strings.Count(body, "data-lihat-sandi=") != 3 || !strings.Contains(body, "href=\"/akun/sandi\"") {
			t.Fatal("form atau tautan header tidak lengkap")
		}
		if strings.Contains(body, "href=\"/admin/reset-sandi\"") != (tok == "a") {
			t.Fatal("tautan reset peran salah")
		}
	}
}

func TestSandi_ResetMembukaPembatasHanyaSukses(t *testing.T) {
	b := auth.BaruPembatasMasuk(time.Now)
	in := auth.MasukStafInput{Username: "admin-target", IP: "127.0.0.1"}
	masuk := func() error { _, _, err := auth.MasukStafTerbatas(context.Background(), nil, nil, b, in); return err }
	for i := 0; i < auth.MaksGagalAkun; i++ {
		if err := masuk(); !errors.Is(err, auth.ErrKredensialSalah) {
			t.Fatal(err)
		}
	}
	if err := masuk(); !errors.Is(err, auth.ErrTerlaluBanyakPercobaan) {
		t.Fatal("belum terkunci", err)
	}
	s := &sandiPalsu{err: errors.New("gagal reset")}
	h := routerSandi(t, s, b)
	form := url.Values{"username": {"admin-target"}, "konfirmasi": {"1"}}
	if w := reqSandi(h, "POST", "/admin/reset-sandi", "a", form); w.Code != 500 {
		t.Fatal(w.Code)
	}
	if err := masuk(); !errors.Is(err, auth.ErrTerlaluBanyakPercobaan) {
		t.Fatal("gagal reset membuka kunci", err)
	}
	s.err = nil
	if w := reqSandi(h, "POST", "/admin/reset-sandi", "a", form); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if err := masuk(); !errors.Is(err, auth.ErrKredensialSalah) {
		t.Fatal("reset sukses tidak membuka kunci", err)
	}
}
