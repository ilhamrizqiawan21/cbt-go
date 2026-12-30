package httpx

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbt-go/internal/config"
)

func TestBatasBody(t *testing.T) {
	h := NewRouter(Deps{Rute: func(mux *http.ServeMux) {
		mux.HandleFunc("POST /", func(w http.ResponseWriter, r *http.Request) {
			if _, err := io.Copy(io.Discard, r.Body); err != nil {
				w.WriteHeader(http.StatusRequestEntityTooLarge)
			}
		})
	}})
	const form, multi = "application/x-www-form-urlencoded", "multipart/form-data; boundary=x"
	for _, k := range []struct {
		path, jenis string
		ukuran, mau int
	}{
		{"/login", form, MaksBodyLogin, 200},
		{"/login", form, MaksBodyLogin + 1, 413},
		{"/login", multi, MaksBodyLogin + 1, 413},
		{"/siswa/login", form, MaksBodyLogin + 1, 413},
		{"/admin/siswa", form, MaksBodyForm, 200},
		{"/admin/siswa", form, MaksBodyForm + 1, 413},
		{"/admin/pengaturan/latar", multi, 8<<20 + 64<<10, 200},
		{"/admin/pengaturan/latar", multi, MaksBodyMultipart + 1, 413},
	} {
		r := httptest.NewRequest("POST", k.path, strings.NewReader(strings.Repeat("a", k.ukuran)))
		r.Header.Set("Content-Type", k.jenis)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != k.mau {
			t.Errorf("%s %s %d byte: %d, mau %d", k.path, k.jenis, k.ukuran, w.Code, k.mau)
		}
	}
}

func TestHeader_HSTSDanCacheStaf(t *testing.T) {
	for _, https := range []bool{true, false} {
		h := NewRouter(Deps{Cfg: config.Config{CookieSecure: https}})
		for path, noStore := range map[string]bool{"/admin": true, "/guru/laporan": true, "/administrasi": false, "/siswa": false} {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
			if got := w.Header().Get("Strict-Transport-Security") != ""; got != https {
				t.Errorf("%s HSTS=%v, mau %v", path, got, https)
			}
			if got := w.Header().Get("Cache-Control") == "no-store"; got != noStore {
				t.Errorf("%s no-store=%v, mau %v", path, got, noStore)
			}
		}
	}
}
