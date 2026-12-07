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
