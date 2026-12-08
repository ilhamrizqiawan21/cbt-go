package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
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
