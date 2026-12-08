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

type sesiTiruan struct {
	infoOut      sesi.Info
	tambahOut    []sesi.Info
	err          error
	calls        int
	lastOleh     auth.Pelaku
	lastID       uint64
	lastAlasan   string
	lastTambahan sesi.Tambahan
}

func (s *sesiTiruan) BukaKunci(_ context.Context, oleh auth.Pelaku, sesiID uint64, alasan string) (sesi.Info, error) {
	s.calls++
	s.lastOleh = oleh
	s.lastID = sesiID
	s.lastAlasan = alasan
	return s.infoOut, s.err
}

func (s *sesiTiruan) PaksaSelesai(_ context.Context, oleh auth.Pelaku, sesiID uint64) (sesi.Info, error) {
	s.calls++
	s.lastOleh = oleh
	s.lastID = sesiID
	return s.infoOut, s.err
}

func (s *sesiTiruan) TambahWaktu(_ context.Context, oleh auth.Pelaku, t sesi.Tambahan) ([]sesi.Info, error) {
	s.calls++
	s.lastOleh = oleh
	s.lastTambahan = t
	return s.tambahOut, s.err
}

func siapkanRouter(m apistaf.PembacaMonitor, pelaku *auth.Pelaku) http.Handler {
	return siapkanRouterSesi(m, nil, pelaku)
}

func siapkanRouterSesi(m apistaf.PembacaMonitor, s apistaf.PengelolaSesi, pelaku *auth.Pelaku) http.Handler {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return httpx.NewRouter(httpx.Deps{
		Log: logger,
		Rute: func(mux *http.ServeMux) {
			apistaf.Pasang(mux, apistaf.Deps{Log: logger, Monitor: m, Sesi: s})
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

func postJSON(h http.Handler, path, body, ct string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	if ct != "" {
		req.Header.Set("Content-Type", ct)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestAPIStaf_Aksi(t *testing.T) {
	t.Parallel()
	admin := &auth.Pelaku{ID: 1, Peran: auth.PeranAdmin, Nama: "Admin"}
	guru := &auth.Pelaku{ID: 2, Peran: auth.PeranGuru, Nama: "Guru"}
	siswa := &auth.Pelaku{ID: 3, Peran: auth.PeranSiswa, Nama: "Siswa"}

	ruteAksi := []struct {
		nama string
		path string
		body string
	}{
		{"buka-kunci", "/api/staf/sesi/15/buka-kunci", `{"alasan":"HP tertutup"}`},
		{"paksa-selesai", "/api/staf/sesi/15/paksa-selesai", `{}`},
		{"tambah-waktu", "/api/ujian/2/tambah-waktu", `{"menit":10,"sesi_id":15}`},
	}

	t.Run("1. tanpa login 401, siswa 403, no-store pada 401/403, GET -> 405", func(t *testing.T) {
		for _, rt := range ruteAksi {
			s := &sesiTiruan{}
			hAnon := siapkanRouterSesi(nil, s, nil)
			rec401 := postJSON(hAnon, rt.path, rt.body, "application/json")
			if rec401.Code != http.StatusUnauthorized || rec401.Header().Get("Cache-Control") != "no-store" || !strings.Contains(rec401.Body.String(), "belum_masuk") {
				t.Fatalf("%s anon: status=%d cc=%q body=%s", rt.nama, rec401.Code, rec401.Header().Get("Cache-Control"), rec401.Body.String())
			}

			hSiswa := siapkanRouterSesi(nil, s, siswa)
			rec403 := postJSON(hSiswa, rt.path, rt.body, "application/json")
			if rec403.Code != http.StatusForbidden || rec403.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("%s siswa: status=%d cc=%q", rt.nama, rec403.Code, rec403.Header().Get("Cache-Control"))
			}

			hAdmin := siapkanRouterSesi(nil, s, admin)
			rec405 := httptest.NewRecorder()
			hAdmin.ServeHTTP(rec405, httptest.NewRequest(http.MethodGet, rt.path, nil))
			if rec405.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s GET: status=%d, harap 405", rt.nama, rec405.Code)
			}
			if s.calls != 0 {
				t.Fatalf("%s calls=%d, harap 0", rt.nama, s.calls)
			}
		}
	})

	t.Run("2. id 0/abc -> 404 tanpa memanggil domain", func(t *testing.T) {
		for _, path := range []string{
			"/api/staf/sesi/0/buka-kunci",
			"/api/staf/sesi/abc/buka-kunci",
			"/api/staf/sesi/0/paksa-selesai",
			"/api/staf/sesi/abc/paksa-selesai",
			"/api/ujian/0/tambah-waktu",
			"/api/ujian/abc/tambah-waktu",
		} {
			s := &sesiTiruan{}
			h := siapkanRouterSesi(nil, s, admin)
			rec := postJSON(h, path, `{}`, "application/json")
			if rec.Code != http.StatusNotFound || s.calls != 0 {
				t.Fatalf("%s status=%d calls=%d, harap 404 calls=0", path, rec.Code, s.calls)
			}
		}
	})

	t.Run("3. validasi body 415/400/413 tanpa memanggil domain", func(t *testing.T) {
		s := &sesiTiruan{}
		h := siapkanRouterSesi(nil, s, admin)

		if rec := postJSON(h, "/api/staf/sesi/15/buka-kunci", `{"alasan":"ok"}`, "text/plain"); rec.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("tanpa CT JSON status=%d, harap 415", rec.Code)
		}
		if rec := postJSON(h, "/api/staf/sesi/15/buka-kunci", `{"alasan":"ok","asing":1}`, "application/json"); rec.Code != http.StatusBadRequest {
			t.Fatalf("field asing status=%d, harap 400", rec.Code)
		}
		besar := `{"alasan":"` + strings.Repeat("a", apistaf.BatasBodyAksi+10) + `"}`
		if rec := postJSON(h, "/api/staf/sesi/15/buka-kunci", besar, "application/json"); rec.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("body > 2 KiB status=%d, harap 413", rec.Code)
		}
		if rec := postJSON(h, "/api/staf/sesi/15/paksa-selesai", "", ""); rec.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("paksa selesai tanpa body/CT status=%d, harap 415", rec.Code)
		}
		if rec := postJSON(h, "/api/staf/sesi/15/paksa-selesai", "", "application/json"); rec.Code != http.StatusBadRequest {
			t.Fatalf("paksa selesai body kosong status=%d, harap 400", rec.Code)
		}
		if s.calls != 0 {
			t.Fatalf("domain dipanggil %d kali pada body tidak sah", s.calls)
		}
	})

	t.Run("4. argumen sampai ke domain", func(t *testing.T) {
		s := &sesiTiruan{infoOut: sesi.Info{SesiID: 15, Status: sesi.StatusSedangUjian}}
		h := siapkanRouterSesi(nil, s, guru)

		rec1 := postJSON(h, "/api/staf/sesi/15/buka-kunci", `{"alasan":"  HP tertutup  "}`, "application/json")
		if rec1.Code != http.StatusOK || s.lastOleh.ID != guru.ID || s.lastID != 15 || s.lastAlasan != "  HP tertutup  " {
			t.Fatalf("buka-kunci status=%d oleh=%+v id=%d alasan=%q", rec1.Code, s.lastOleh, s.lastID, s.lastAlasan)
		}

		rec2 := postJSON(h, "/api/staf/sesi/15/paksa-selesai", `{}`, "application/json")
		if rec2.Code != http.StatusOK || s.lastID != 15 {
			t.Fatalf("paksa-selesai status=%d id=%d", rec2.Code, s.lastID)
		}

		s.tambahOut = []sesi.Info{{SesiID: 15}}
		rec3 := postJSON(h, "/api/ujian/2/tambah-waktu", `{"menit":10}`, "application/json")
		if rec3.Code != http.StatusOK || s.lastTambahan != (sesi.Tambahan{UjianID: 2, SesiID: 0, Menit: 10}) {
			t.Fatalf("tambah-waktu semua status=%d got=%+v", rec3.Code, s.lastTambahan)
		}

		rec4 := postJSON(h, "/api/ujian/2/tambah-waktu", `{"menit":5,"sesi_id":15}`, "application/json")
		if rec4.Code != http.StatusOK || s.lastTambahan != (sesi.Tambahan{UjianID: 2, SesiID: 15, Menit: 5}) {
			t.Fatalf("tambah-waktu satu status=%d got=%+v", rec4.Code, s.lastTambahan)
		}
	})

	t.Run("5. pemetaan galat domain", func(t *testing.T) {
		kasus := []struct {
			nama   string
			err    error
			status int
			kode   string
		}{
			{"ErrTidakTerkunci", sesi.ErrTidakTerkunci, 409, "konflik"},
			{"ErrSudahSelesai", sesi.ErrSudahSelesai, 409, "sudah_selesai"},
			{"ErrWaktuHabis", sesi.ErrWaktuHabis, 403, "waktu_habis"},
			{"ErrSesiTidakAktif", sesi.ErrSesiTidakAktif, 403, "sesi_tidak_aktif"},
			{"ErrSesiTidakAda", sesi.ErrSesiTidakAda, 404, "tidak_ditemukan"},
			{"ErrInputTidakSah", sesi.ErrInputTidakSah, 400, "tidak_valid"},
			{"ErrTidakBerwenang", akses.ErrTidakBerwenang, 403, "terlarang"},
			{"galat lain", errors.New("rahasia_db_pw02"), 500, "internal"},
		}
		for _, tc := range kasus {
			t.Run(tc.nama, func(t *testing.T) {
				h := siapkanRouterSesi(nil, &sesiTiruan{err: tc.err}, admin)
				rec := postJSON(h, "/api/staf/sesi/15/buka-kunci", `{"alasan":""}`, "application/json")
				if rec.Code != tc.status || !strings.Contains(rec.Body.String(), tc.kode) {
					t.Fatalf("status=%d (harap %d) body=%s (harap kode %s)", rec.Code, tc.status, rec.Body.String(), tc.kode)
				}
				if strings.Contains(rec.Body.String(), "rahasia_db_pw02") {
					t.Fatalf("body membocorkan detail internal")
				}
			})
		}
	})

	t.Run("6. tambah waktu hasil kosong -> sesi:[] bukan null", func(t *testing.T) {
		h := siapkanRouterSesi(nil, &sesiTiruan{tambahOut: nil}, admin)
		rec := postJSON(h, "/api/ujian/2/tambah-waktu", `{"menit":10}`, "application/json")
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"sesi":[]`) || !strings.Contains(rec.Body.String(), `"jumlah":0`) {
			t.Fatalf("status=%d body=%s, harap jumlah:0 dan sesi:[]", rec.Code, rec.Body.String())
		}
	})
}
