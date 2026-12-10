package main

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbt-go/internal/apisiswa"
	"cbt-go/internal/apistaf"
	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/httpx"
	"cbt-go/internal/tampilan"
	"cbt-go/web"
)

func TestTulisVersi(t *testing.T) {
	var got bytes.Buffer
	if err := tulisVersi(&got); err != nil {
		t.Fatalf("tulisVersi: %v", err)
	}
	if got.String() != versi+"\n" {
		t.Fatalf("keluaran versi = %q, mau %q", got.String(), versi+"\n")
	}
}

func TestPasangRute_Lengkap(t *testing.T) {
	rend, err := tampilan.Baru(web.Templates(), false, "uji")
	if err != nil {
		t.Fatalf("tampilan.Baru: %v", err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	hDeps := halaman.Deps{
		Log:      logger,
		Renderer: rend,
	}
	aDeps := apisiswa.Deps{
		Log: logger,
	}
	sDeps := apistaf.Deps{
		Log: logger,
	}

	router := httpx.NewRouter(httpx.Deps{
		Log:      logger,
		Renderer: rend,
		Rute: func(mux *http.ServeMux) {
			pasangRute(mux, hDeps, aDeps, sDeps)
		},
		Sesi: auth.Sesi(nil, false, logger),
	})

	for _, path := range []string{"/akun/sandi", "/admin/reset-sandi"} {
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			t.Run(method+" "+path+" tanpa login", func(t *testing.T) {
				w := httptest.NewRecorder()
				router.ServeHTTP(w, httptest.NewRequest(method, path, nil))
				if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/login" {
					t.Fatalf("status=%d location=%q", w.Code, w.Header().Get("Location"))
				}
			})
		}
	}
	t.Run("GET api soal tanpa login -> 401 JSON no-store", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/sesi/1/soal", nil))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, harap 401; body=%s", rec.Code, rec.Body.String())
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
			t.Fatalf("Content-Type = %q, harap application/json", ct)
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Fatalf("Cache-Control = %q, harap no-store", cc)
		}
	})

	t.Run("GET /siswa tanpa login -> 303 /siswa/login", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/siswa", nil))
		if rec.Code != http.StatusSeeOther {
			t.Fatalf("status = %d, harap 303", rec.Code)
		}
		if loc := rec.Header().Get("Location"); loc != "/siswa/login" {
			t.Fatalf("Location = %q, harap /siswa/login", loc)
		}
	})

	t.Run("DELETE /api/sesi/1/soal -> 405", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/sesi/1/soal", nil))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("status = %d, harap 405", rec.Code)
		}
	})

	t.Run("GET api monitor tanpa login -> 401 JSON", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/ujian/1/monitor", nil))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, harap 401", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
			t.Fatalf("Content-Type = %q, harap application/json", ct)
		}
	})

	t.Run("GET /admin/ujian/1/monitor tanpa login -> 303 /login", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/ujian/1/monitor", nil))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
			t.Fatalf("status = %d loc = %q, harap 303 /login", rec.Code, rec.Header().Get("Location"))
		}
	})

	t.Run("GET /admin/guru tanpa login -> 303 /login", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/guru", nil))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
			t.Fatalf("status = %d loc = %q, harap 303 /login", rec.Code, rec.Header().Get("Location"))
		}
	})

	t.Run("GET /admin/mapel tanpa login -> 303 /login", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/mapel", nil))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
			t.Fatalf("status = %d loc = %q, harap 303 /login", rec.Code, rec.Header().Get("Location"))
		}
	})

	t.Run("GET /admin/pengaturan tanpa login -> 303 /login", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/pengaturan", nil))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
			t.Fatalf("status = %d loc = %q, harap 303 /login", rec.Code, rec.Header().Get("Location"))
		}
	})

	for _, path := range []string{"/admin/ujian", "/guru/ujian"} {
		t.Run("GET "+path+" tanpa login -> 303 /login", func(t *testing.T) {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
				t.Fatalf("status = %d loc = %q, harap 303 /login", rec.Code, rec.Header().Get("Location"))
			}
		})
	}

	t.Run("GET /admin/siswa/impor tanpa login -> 303 /login", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/siswa/impor", nil))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
			t.Fatalf("status = %d loc = %q, harap 303 /login", rec.Code, rec.Header().Get("Location"))
		}
	})

	t.Run("POST /api/staf/sesi/1/buka-kunci tanpa login -> 401 dan cross-site -> 403", func(t *testing.T) {
		rec401 := httptest.NewRecorder()
		req401 := httptest.NewRequest(http.MethodPost, "/api/staf/sesi/1/buka-kunci", strings.NewReader(`{}`))
		req401.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec401, req401)
		if rec401.Code != http.StatusUnauthorized {
			t.Fatalf("tanpa login status = %d, harap 401", rec401.Code)
		}

		rec403 := httptest.NewRecorder()
		req403 := httptest.NewRequest(http.MethodPost, "/api/staf/sesi/1/buka-kunci", strings.NewReader(`{}`))
		req403.Header.Set("Content-Type", "application/json")
		req403.Header.Set("Sec-Fetch-Site", "cross-site")
		router.ServeHTTP(rec403, req403)
		if rec403.Code != http.StatusForbidden {
			t.Fatalf("cross-site status = %d, harap 403", rec403.Code)
		}
	})
}
