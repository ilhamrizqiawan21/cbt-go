package apistaf_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/apistaf"
	"cbt-go/internal/auth"
	"cbt-go/internal/httpx"
	"cbt-go/internal/sesi"
)

type monitorTiruan struct {
	out    sesi.Monitor
	err    error
	calls  int
	lastID uint64
}

func (m *monitorTiruan) Monitor(_ context.Context, _ auth.Pelaku, ujianID uint64) (sesi.Monitor, error) {
	m.calls++
	m.lastID = ujianID
	return m.out, m.err
}

func siapkanRouter(m apistaf.PembacaMonitor, pelaku *auth.Pelaku) http.Handler {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return httpx.NewRouter(httpx.Deps{
		Log: logger,
		Rute: func(mux *http.ServeMux) {
			apistaf.Pasang(mux, apistaf.Deps{Log: logger, Monitor: m})
		},
		Sesi: func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if pelaku != nil {
					r = r.WithContext(auth.DenganPelaku(r.Context(), *pelaku))
				}
				next.ServeHTTP(w, r)
			})
		},
	})
}

func TestAPIStaf_Monitor(t *testing.T) {
	t.Parallel()
	admin := &auth.Pelaku{ID: 1, Peran: auth.PeranAdmin, Nama: "Admin"}
	guru := &auth.Pelaku{ID: 2, Peran: auth.PeranGuru, Nama: "Guru"}
	siswa := &auth.Pelaku{ID: 3, Peran: auth.PeranSiswa, Nama: "Siswa"}

	t.Run("200 JSON sesuai API.md dan no-store", func(t *testing.T) {
		m := &monitorTiruan{
			out: sesi.Monitor{
				UjianID:          2,
				Judul:            "Matematika PAS",
				TokenUjian:       "KX7P2",
				JumlahSoal:       40,
				BatasPelanggaran: 3,
				Kini:             time.Date(2026, 12, 8, 8, 15, 2, 0, time.FixedZone("WIB", 7*3600)),
				Baris: []sesi.BarisMonitor{
					{SiswaID: 7, NIS: "3029", Nama: "Siswa A", Kelas: "IX-A", SesiID: 15, Status: sesi.StatusSedangUjian, Perangkat: "laptop", Dijawab: 11, SisaDetik: 4360, Pelanggaran: 1, Online: true, DetikTakAktif: 4},
				},
			},
		}
		h := siapkanRouter(m, guru)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/ujian/2/monitor", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200; body=%s", rec.Code, rec.Body.String())
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Fatalf("Cache-Control=%q, harap no-store", cc)
		}
		var got sesi.Monitor
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decode JSON: %v", err)
		}
		if got.UjianID != 2 || got.TokenUjian != "KX7P2" || len(got.Baris) != 1 || got.Baris[0].NIS != "3029" {
			t.Fatalf("payload tidak sesuai: %+v", got)
		}
	})

	t.Run("tanpa login -> 401 JSON + no-store", func(t *testing.T) {
		m := &monitorTiruan{}
		h := siapkanRouter(m, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/ujian/2/monitor", nil))
		if rec.Code != http.StatusUnauthorized || m.calls != 0 {
			t.Fatalf("status=%d calls=%d, harap 401 calls=0", rec.Code, m.calls)
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Fatalf("Cache-Control=%q, harap no-store", cc)
		}
		if !strings.Contains(rec.Header().Get("Content-Type"), "application/json") {
			t.Fatalf("Content-Type=%q, harap application/json", rec.Header().Get("Content-Type"))
		}
	})

	t.Run("siswa -> 403", func(t *testing.T) {
		m := &monitorTiruan{}
		h := siapkanRouter(m, siswa)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/ujian/2/monitor", nil))
		if rec.Code != http.StatusForbidden || m.calls != 0 {
			t.Fatalf("status=%d calls=%d, harap 403 calls=0", rec.Code, m.calls)
		}
	})

	for _, id := range []string{"0", "abc"} {
		t.Run("id tidak sah -> 404 tanpa memanggil domain "+id, func(t *testing.T) {
			m := &monitorTiruan{}
			h := siapkanRouter(m, admin)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/ujian/"+id+"/monitor", nil))
			if rec.Code != http.StatusNotFound || m.calls != 0 {
				t.Fatalf("status=%d calls=%d, harap 404 calls=0", rec.Code, m.calls)
			}
		})
	}

	for _, tc := range []struct {
		nama    string
		err     error
		status  int
		rahasia string
	}{
		{"galat akses -> 403", akses.ErrTidakBerwenang, http.StatusForbidden, ""},
		{"ErrUjianTidakAda -> 404", sesi.ErrUjianTidakAda, http.StatusNotFound, ""},
		{"galat internal -> 500 tanpa detail SQL", errors.New("sql: rahasia tabel"), http.StatusInternalServerError, "rahasia"},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			m := &monitorTiruan{err: tc.err}
			h := siapkanRouter(m, admin)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/ujian/2/monitor", nil))
			if rec.Code != tc.status {
				t.Fatalf("status=%d, harap %d; body=%s", rec.Code, tc.status, rec.Body.String())
			}
			if tc.rahasia != "" && strings.Contains(rec.Body.String(), tc.rahasia) {
				t.Fatalf("body membocorkan detail internal: %s", rec.Body.String())
			}
		})
	}

	t.Run("POST -> 405", func(t *testing.T) {
		m := &monitorTiruan{}
		h := siapkanRouter(m, admin)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/ujian/2/monitor", nil))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("status=%d, harap 405", rec.Code)
		}
	})
}
