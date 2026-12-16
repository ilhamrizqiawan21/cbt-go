package httpx

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"cbt-go/internal/tampilan"
	"cbt-go/web"
)

func TestHealthz_TanpaDB(t *testing.T) {
	h := NewRouter(Deps{})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("tanpa DB harus 503, dapat %d", rec.Code)
	}
	if rec.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatal("header keamanan hilang")
	}
}

func TestRuteDanSesi(t *testing.T) {
	t.Run("tanpa Rute dan Sesi tetap jalan", func(t *testing.T) {
		rec := httptest.NewRecorder()
		NewRouter(Deps{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("tanpa Rute/Renderer harus 404, dapat %d", rec.Code)
		}
	})

	t.Run("Rute dipanggil dan dibungkus Sesi", func(t *testing.T) {
		h := NewRouter(Deps{
			Rute: func(mux *http.ServeMux) {
				mux.HandleFunc("GET /uji-rute", func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("X-Dari-Sesi", r.Header.Get("X-Sesi-Terpasang"))
					w.WriteHeader(http.StatusOK)
				})
			},
			Sesi: func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					r2 := r.Clone(r.Context())
					r2.Header.Set("X-Sesi-Terpasang", "ya")
					next.ServeHTTP(w, r2)
				})
			},
		})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/uji-rute", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, harap 200", rec.Code)
		}
		if rec.Header().Get("X-Dari-Sesi") != "ya" {
			t.Fatalf("middleware Sesi tidak membungkus Rute")
		}
	})
}

func TestCrossOriginDitolak(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/healthz", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	NewRouter(Deps{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST lintas origin harus 403, dapat %d", rec.Code)
	}
}

func TestHeader_CSP(t *testing.T) {
	rec := httptest.NewRecorder()
	NewRouter(Deps{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	want := "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'"
	if got := rec.Header().Get("Content-Security-Policy"); got != want {
		t.Fatalf("CSP tidak persis:\nmau:  %s\ndapat: %s", want, got)
	}
}

func TestRouter_StatisTanpaSesi(t *testing.T) {
	var hitSesi int
	h := NewRouter(Deps{
		Rute: func(mux *http.ServeMux) {
			mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})
		},
		Sesi: func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hitSesi++
				next.ServeHTTP(w, r)
			})
		},
	})

	for _, path := range []string{"/static/css/app.css", "/healthz"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.AddCookie(&http.Cookie{Name: "cbt_sesi", Value: "tok-uji"})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if path == "/static/css/app.css" && rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, harap 200", path, rec.Code)
		}
		if rec.Header().Get("Content-Security-Policy") == "" {
			t.Fatalf("%s kehilangan header CSP", path)
		}
	}
	if hitSesi != 0 {
		t.Fatalf("Sesi terpanggil %d kali untuk aset statis/healthz, harap 0", hitSesi)
	}

	for _, path := range []string{"/login", "/tidak-dikenal"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.AddCookie(&http.Cookie{Name: "cbt_sesi", Value: "tok-uji"})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
	}
	if hitSesi != 2 {
		t.Fatalf("Sesi terpanggil %d kali untuk halaman/404, harap 2", hitSesi)
	}
}

func TestRouter_StatisCacheGzipDanFavicon(t *testing.T) {
	renderer, err := tampilan.Baru(web.Templates(), false, "versi-uji")
	if err != nil {
		t.Fatal(err)
	}
	h := NewRouter(Deps{Renderer: renderer})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/static/css/app.css?v=versi-uji", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" {
		t.Fatalf("aset berversi: status=%d cache=%q", rec.Code, rec.Header().Get("Cache-Control"))
	}
	if rec.Header().Get("Content-Encoding") != "gzip" || rec.Header().Get("Vary") != "Accept-Encoding" {
		t.Fatalf("aset gzip: encoding=%q vary=%q", rec.Header().Get("Content-Encoding"), rec.Header().Get("Vary"))
	}
	zr, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	isiGzip, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	_ = zr.Close()

	recMentah := httptest.NewRecorder()
	h.ServeHTTP(recMentah, httptest.NewRequest(http.MethodGet, "/static/css/app.css?v=lain", nil))
	if recMentah.Code != http.StatusOK || recMentah.Header().Get("Content-Encoding") != "" {
		t.Fatalf("aset mentah: status=%d encoding=%q", recMentah.Code, recMentah.Header().Get("Content-Encoding"))
	}
	if string(isiGzip) != recMentah.Body.String() {
		t.Fatal("hasil dekompresi gzip berbeda dari isi aset mentah")
	}
	if recMentah.Header().Get("Cache-Control") != "no-cache" || recMentah.Header().Get("ETag") == "" {
		t.Fatalf("cache aset biasa: cache=%q etag=%q", recMentah.Header().Get("Cache-Control"), recMentah.Header().Get("ETag"))
	}
	req304 := httptest.NewRequest(http.MethodGet, "/static/css/app.css", nil)
	req304.Header.Set("If-None-Match", recMentah.Header().Get("ETag"))
	rec304 := httptest.NewRecorder()
	h.ServeHTTP(rec304, req304)
	if rec304.Code != http.StatusNotModified {
		t.Fatalf("etag: status=%d, harap 304", rec304.Code)
	}

	recFont := httptest.NewRecorder()
	h.ServeHTTP(recFont, httptest.NewRequest(http.MethodGet, "/static/fonts/plus-jakarta-sans-latin-wght-normal.woff2", nil))
	if recFont.Code != http.StatusOK || recFont.Header().Get("Cache-Control") != "public, max-age=2592000" || recFont.Header().Get("Content-Encoding") != "" {
		t.Fatalf("font: status=%d cache=%q encoding=%q", recFont.Code, recFont.Header().Get("Cache-Control"), recFont.Header().Get("Content-Encoding"))
	}

	recFavicon := httptest.NewRecorder()
	h.ServeHTTP(recFavicon, httptest.NewRequest(http.MethodGet, "/favicon.ico", nil))
	if recFavicon.Code != http.StatusMovedPermanently || recFavicon.Header().Get("Location") != "/static/favicon.svg?v=versi-uji" {
		t.Fatalf("favicon: status=%d location=%q", recFavicon.Code, recFavicon.Header().Get("Location"))
	}

	recMissing := httptest.NewRecorder()
	h.ServeHTTP(recMissing, httptest.NewRequest(http.MethodGet, "/static/tidak-ada.css", nil))
	if recMissing.Code != http.StatusNotFound {
		t.Fatalf("aset hilang: status=%d", recMissing.Code)
	}
}
