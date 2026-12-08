package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"cbt-go/internal/httpx"
)

func TestWajibPeran(t *testing.T) {
	handlerOK := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	kasus := []struct {
		nama       string
		daftar     []Peran
		pelaku     *Pelaku
		path       string
		status     int
		lokasi     string
		kodeGalat  string
		teruskanOK bool
	}{
		{
			nama:   "tanpa pelaku HTML ke rute admin redirect ke /login",
			daftar: []Peran{PeranAdmin},
			path:   "/admin/kelas",
			status: http.StatusSeeOther,
			lokasi: "/login",
		},
		{
			nama:   "tanpa pelaku HTML ke rute siswa redirect ke /siswa/login",
			daftar: []Peran{PeranSiswa},
			path:   "/siswa/ujian",
			status: http.StatusSeeOther,
			lokasi: "/siswa/login",
		},
		{
			nama:   "tanpa pelaku HTML ke rute campuran redirect ke /login",
			daftar: []Peran{PeranAdmin, PeranSiswa},
			path:   "/bersama",
			status: http.StatusSeeOther,
			lokasi: "/login",
		},
		{
			nama:      "tanpa pelaku API mengembalikan 401 JSON",
			daftar:    []Peran{PeranAdmin},
			path:      "/api/x",
			status:    http.StatusUnauthorized,
			kodeGalat: httpx.KodeBelumMasuk,
		},
		{
			nama:      "tanpa pelaku API siswa tetap 401 JSON",
			daftar:    []Peran{PeranSiswa},
			path:      "/api/siswa/ujian",
			status:    http.StatusUnauthorized,
			kodeGalat: httpx.KodeBelumMasuk,
		},
		{
			nama:      "siswa ke rute admin ditolak 403",
			daftar:    []Peran{PeranAdmin},
			pelaku:    &Pelaku{ID: 1, Peran: PeranSiswa},
			path:      "/admin/kelas",
			status:    http.StatusForbidden,
			kodeGalat: httpx.KodeTerlarang,
		},
		{
			nama:      "guru ke rute admin ditolak 403",
			daftar:    []Peran{PeranAdmin},
			pelaku:    &Pelaku{ID: 2, Peran: PeranGuru},
			path:      "/api/admin/mapel",
			status:    http.StatusForbidden,
			kodeGalat: httpx.KodeTerlarang,
		},
		{
			nama:      "admin ke rute guru ditolak 403",
			daftar:    []Peran{PeranGuru},
			pelaku:    &Pelaku{ID: 3, Peran: PeranAdmin},
			path:      "/guru/ujian",
			status:    http.StatusForbidden,
			kodeGalat: httpx.KodeTerlarang,
		},
		{
			nama:       "guru ke rute admin atau guru diizinkan 200",
			daftar:     []Peran{PeranAdmin, PeranGuru},
			pelaku:     &Pelaku{ID: 2, Peran: PeranGuru},
			path:       "/api/soal",
			status:     http.StatusOK,
			teruskanOK: true,
		},
		{
			nama:       "admin ke rute admin atau guru diizinkan 200",
			daftar:     []Peran{PeranAdmin, PeranGuru},
			pelaku:     &Pelaku{ID: 3, Peran: PeranAdmin},
			path:       "/api/soal",
			status:     http.StatusOK,
			teruskanOK: true,
		},
		{
			nama:       "siswa ke rute siswa diizinkan 200",
			daftar:     []Peran{PeranSiswa},
			pelaku:     &Pelaku{ID: 10, Peran: PeranSiswa},
			path:       "/siswa/ujian",
			status:     http.StatusOK,
			teruskanOK: true,
		},
	}

	for _, tc := range kasus {
		t.Run(tc.nama, func(t *testing.T) {
			diteruskan := false
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				diteruskan = true
				handlerOK.ServeHTTP(w, r)
			})
			h := WajibPeran(tc.daftar...)(next)

			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			if tc.pelaku != nil {
				req = req.WithContext(DenganPelaku(req.Context(), *tc.pelaku))
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != tc.status {
				t.Fatalf("status = %d, harap %d (body=%s)", rec.Code, tc.status, rec.Body.String())
			}
			if diteruskan != tc.teruskanOK {
				t.Fatalf("diteruskan = %v, harap %v", diteruskan, tc.teruskanOK)
			}
			if tc.lokasi != "" {
				if got := rec.Header().Get("Location"); got != tc.lokasi {
					t.Fatalf("Location = %q, harap %q", got, tc.lokasi)
				}
			}
			if tc.kodeGalat != "" {
				var body struct {
					Error struct {
						Kode  string `json:"kode"`
						Pesan string `json:"pesan"`
					} `json:"error"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					t.Fatalf("unmarshal JSON galat: %v (body=%s)", err, rec.Body.String())
				}
				if body.Error.Kode != tc.kodeGalat {
					t.Fatalf("error.kode = %q, harap %q", body.Error.Kode, tc.kodeGalat)
				}
			}
		})
	}

	t.Run("daftar peran kosong panic saat dirakit", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("harap panic saat WajibPeran() dipanggil tanpa peran")
			}
		}()
		_ = WajibPeran()
	})
}

func TestWajibPeranHalaman(t *testing.T) {
	handlerOK := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler403 := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte("<h1>Akses ditolak</h1>"))
	})

	t.Run("terlarang nil panic", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("terlarang nil harus panic")
			}
		}()
		WajibPeranHalaman(nil, PeranAdmin)
	})

	t.Run("belum masuk halaman redirect /login", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/admin", nil)
		WajibPeranHalaman(handler403, PeranAdmin)(handlerOK).ServeHTTP(rec, req)
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
			t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
		}
	})

	t.Run("belum masuk /api/x mengembalikan 401 JSON", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/x", nil)
		WajibPeranHalaman(handler403, PeranAdmin)(handlerOK).ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status=%d, harap 401", rec.Code)
		}
	})

	t.Run("peran salah di path halaman memanggil terlarang", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/admin", nil)
		req = req.WithContext(DenganPelaku(req.Context(), Pelaku{ID: 2, Peran: PeranGuru}))
		calledNext := false
		WajibPeranHalaman(handler403, PeranAdmin)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calledNext = true
		})).ServeHTTP(rec, req)
		if calledNext {
			t.Fatal("next tidak boleh dipanggil")
		}
		if rec.Code != http.StatusForbidden || rec.Body.String() != "<h1>Akses ditolak</h1>" {
			t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
		}
	})

	t.Run("peran salah di /api/x mengembalikan 403 JSON", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/x", nil)
		req = req.WithContext(DenganPelaku(req.Context(), Pelaku{ID: 2, Peran: PeranGuru}))
		WajibPeranHalaman(handler403, PeranAdmin)(handlerOK).ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status=%d, harap 403", rec.Code)
		}
		var body struct {
			Error struct {
				Kode string `json:"kode"`
			} `json:"error"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Error.Kode != httpx.KodeTerlarang {
			t.Fatalf("bukan 403 JSON: %q err=%v", rec.Body.String(), err)
		}
	})

	t.Run("peran benar meneruskan ke next", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/admin", nil)
		req = req.WithContext(DenganPelaku(req.Context(), Pelaku{ID: 1, Peran: PeranAdmin}))
		WajibPeranHalaman(handler403, PeranAdmin)(handlerOK).ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
	})
}
