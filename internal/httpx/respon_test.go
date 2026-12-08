package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbt-go/internal/galat"
)

func TestTulisGalat_Bentuk(t *testing.T) {
	rec := httptest.NewRecorder()
	TulisGalat(rec, http.StatusNotFound, KodeTidakDitemukan, "Soal tidak ditemukan")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status harus 404, dapat %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type harus application/json, dapat %q", ct)
	}

	var body struct {
		Error struct {
			Kode  string `json:"kode"`
			Pesan string `json:"pesan"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body bukan JSON sah: %v (%s)", err, rec.Body.String())
	}
	if body.Error.Kode != KodeTidakDitemukan || body.Error.Pesan != "Soal tidak ditemukan" {
		t.Fatalf("bentuk galat tidak sesuai: %+v", body)
	}
}

func TestPetaGalat_Tabel(t *testing.T) {
	kasus := []struct {
		nama       string
		err        error
		wantStatus int
		wantKode   string
		wantPesan  string
		hindari    string
	}{
		{
			nama:       "tidak ditemukan",
			err:        galat.ErrTidakDitemukan,
			wantStatus: http.StatusNotFound,
			wantKode:   KodeTidakDitemukan,
		},
		{
			nama:       "terlarang",
			err:        galat.ErrTerlarang,
			wantStatus: http.StatusForbidden,
			wantKode:   KodeTerlarang,
		},
		{
			nama:       "tidak valid",
			err:        fmt.Errorf("kolom nama wajib diisi: %w", galat.ErrTidakValid),
			wantStatus: http.StatusBadRequest,
			wantKode:   KodeTidakValid,
			wantPesan:  "kolom nama wajib diisi: tidak valid",
		},
		{
			nama:       "konflik",
			err:        galat.ErrKonflik,
			wantStatus: http.StatusConflict,
			wantKode:   KodeKonflik,
		},
		{
			nama:       "sesi tidak aktif",
			err:        galat.ErrSesiTidakAktif,
			wantStatus: http.StatusForbidden,
			wantKode:   KodeSesiTidakAktif,
		},
		{
			nama:       "token lama",
			err:        galat.ErrTokenLama,
			wantStatus: http.StatusConflict,
			wantKode:   KodeTokenLama,
		},
		{
			nama:       "terlalu banyak percobaan",
			err:        fmt.Errorf("x: %w", galat.ErrTerlaluBanyak),
			wantStatus: http.StatusTooManyRequests,
			wantKode:   KodeTerlaluBanyak,
		},
		{
			nama:       "terbungkus",
			err:        fmt.Errorf("soal 42: %w", galat.ErrTidakDitemukan),
			wantStatus: http.StatusNotFound,
			wantKode:   KodeTidakDitemukan,
			hindari:    "soal 42",
		},
		{
			nama:       "error asing 500 tanpa detail",
			err:        errors.New("sql: rahasia koneksi db 10.0.0.5"),
			wantStatus: http.StatusInternalServerError,
			wantKode:   KodeInternal,
			hindari:    "rahasia koneksi db",
		},
	}

	for _, tc := range kasus {
		t.Run(tc.nama, func(t *testing.T) {
			var logBuf bytes.Buffer
			log := slog.New(slog.NewJSONHandler(&logBuf, nil))
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/api/test", nil)

			TulisGalatDomain(rec, req, log, tc.err)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status: mau %d, dapat %d", tc.wantStatus, rec.Code)
			}
			var body struct {
				Error struct {
					Kode  string `json:"kode"`
					Pesan string `json:"pesan"`
				} `json:"error"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if body.Error.Kode != tc.wantKode {
				t.Fatalf("kode: mau %q, dapat %q", tc.wantKode, body.Error.Kode)
			}
			if body.Error.Pesan == "" {
				t.Fatal("pesan tidak boleh kosong")
			}
			if tc.wantPesan != "" && body.Error.Pesan != tc.wantPesan {
				t.Fatalf("pesan: mau %q, dapat %q", tc.wantPesan, body.Error.Pesan)
			}
			if tc.hindari != "" && strings.Contains(rec.Body.String(), tc.hindari) {
				t.Fatalf("respons membocorkan detail %q: %s", tc.hindari, rec.Body.String())
			}
			if tc.wantStatus == http.StatusInternalServerError && !strings.Contains(logBuf.String(), "rahasia koneksi db") {
				t.Fatalf("error 500 harus dicatat ke log, log=%s", logBuf.String())
			}
		})
	}
}

func TestBacaJSON_TerlaluBesar413(t *testing.T) {
	body := `{"nama":"` + strings.Repeat("a", 64) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/test", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	var dst struct {
		Nama string `json:"nama"`
	}
	err := BacaJSON(rec, req, &dst, 32)
	var gb *GalatBaca
	if !errors.As(err, &gb) {
		t.Fatalf("harus *GalatBaca, dapat %T (%v)", err, err)
	}
	if gb.Status != http.StatusRequestEntityTooLarge || gb.Kode != KodeTerlaluBesar {
		t.Fatalf("mau 413/%s, dapat %+v", KodeTerlaluBesar, gb)
	}
}

func TestBacaJSON_FieldAsing400(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/test", strings.NewReader(`{"nama":"budi","asing":1}`))
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	rec := httptest.NewRecorder()

	var dst struct {
		Nama string `json:"nama"`
	}
	err := BacaJSON(rec, req, &dst, 1024)
	var gb *GalatBaca
	if !errors.As(err, &gb) {
		t.Fatalf("harus *GalatBaca, dapat %T (%v)", err, err)
	}
	if gb.Status != http.StatusBadRequest || gb.Kode != KodeTidakValid {
		t.Fatalf("mau 400/%s, dapat %+v", KodeTidakValid, gb)
	}
}

func TestBacaJSON_JenisKonten415(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/test", strings.NewReader(`{"nama":"budi"}`))
	req.Header.Set("Content-Type", "text/plain")
	rec := httptest.NewRecorder()

	var dst struct {
		Nama string `json:"nama"`
	}
	err := BacaJSON(rec, req, &dst, 1024)
	var gb *GalatBaca
	if !errors.As(err, &gb) {
		t.Fatalf("harus *GalatBaca, dapat %T (%v)", err, err)
	}
	if gb.Status != http.StatusUnsupportedMediaType || gb.Kode != KodeJenisKonten {
		t.Fatalf("mau 415/%s, dapat %+v", KodeJenisKonten, gb)
	}
}

func TestBacaJSON_DuaNilai400(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/test", strings.NewReader(`{"nama":"a"}{"nama":"b"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	var dst struct {
		Nama string `json:"nama"`
	}
	err := BacaJSON(rec, req, &dst, 1024)
	var gb *GalatBaca
	if !errors.As(err, &gb) {
		t.Fatalf("harus *GalatBaca, dapat %T (%v)", err, err)
	}
	if gb.Status != http.StatusBadRequest || gb.Kode != KodeTidakValid {
		t.Fatalf("mau 400/%s, dapat %+v", KodeTidakValid, gb)
	}
}

func TestBacaJSON_Sukses(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/test", io.NopCloser(strings.NewReader(`{"nama":"budi"}`)))
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	rec := httptest.NewRecorder()

	var dst struct {
		Nama string `json:"nama"`
	}
	if err := BacaJSON(rec, req, &dst, 1024); err != nil {
		t.Fatalf("tidak boleh error: %v", err)
	}
	if dst.Nama != "budi" {
		t.Fatalf("mau budi, dapat %q", dst.Nama)
	}
}

func TestTulisGalatDomain_KodeUjian(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		nama        string
		err         error
		status      int
		kode, pesan string
	}{
		{"waktu", fmt.Errorf("lapis: %w", galat.ErrWaktuHabis), 403, "waktu_habis", "Waktu ujian sudah habis"},
		{"selesai", fmt.Errorf("lapis: %w", galat.ErrSudahSelesai), 409, "sudah_selesai", "Ujian ini sudah selesai"},
		{"tidak_aktif", galat.ErrSesiTidakAktif, 403, "sesi_tidak_aktif", "Sesi ujian tidak aktif"},
		{"token", galat.ErrTokenLama, 409, "token_lama", "Sesi telah berpindah ke perangkat lain"},
		{"konflik", galat.ErrKonflik, 409, "konflik", "Terjadi konflik data"},
		{"terlarang", galat.ErrTerlarang, 403, "terlarang", "Akses ditolak"},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			w := httptest.NewRecorder()
			TulisGalatDomain(w, httptest.NewRequest("GET", "/api/sesi/1/soal", nil), nil, tc.err)
			var v responGalat
			if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
				t.Fatal(err)
			}
			if w.Code != tc.status || v.Error.Kode != tc.kode || v.Error.Pesan != tc.pesan {
				t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
			}
		})
	}
}
