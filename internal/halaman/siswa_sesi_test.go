package halaman_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/sesi"
)

type sesiSiswaPalsu struct {
	ambil map[uint64]sesi.UjianSiswa
	err   error
}

func (s *sesiSiswaPalsu) AmbilSesiSiswa(_ context.Context, _, sesiID uint64) (sesi.UjianSiswa, error) {
	if s.err != nil {
		return sesi.UjianSiswa{}, s.err
	}
	if v, ok := s.ambil[sesiID]; ok {
		return v, nil
	}
	return sesi.UjianSiswa{}, sesi.ErrBukanPeserta
}

func siapkanRouterSiswaSesi(t *testing.T, ss halaman.PembacaSesiSiswa, jenis string) http.Handler {
	t.Helper()
	return siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{
			sesiByToken: map[string]auth.Pelaku{
				"tok-siswa": pelakuSiswaTes(jenis),
				"tok-admin": {ID: 1, Nama: "Admin", Peran: auth.PeranAdmin},
			},
		},
		SesiSiswa: ss,
	})
}

func TestSiswaSesi_AksesDanStatus(t *testing.T) {
	ss := &sesiSiswaPalsu{
		ambil: map[uint64]sesi.UjianSiswa{
			12: {
				UjianID:          7,
				Judul:            "PAS <script>alert(1)</script>",
				Mapel:            "Bahasa Arab",
				JumlahSoal:       40,
				DurasiMenit:      90,
				BatasPelanggaran: 3,
				SesiID:           12,
				StatusSesi:       sesi.StatusSedangUjian,
			},
			15: {
				UjianID:    9,
				Judul:      "Ujian Selesai",
				SesiID:     15,
				StatusSesi: sesi.StatusSelesai,
			},
		},
	}

	h := siapkanRouterSiswaSesi(t, ss, "hp")

	t.Run("tanpa login -> 303 /siswa/login", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/siswa/sesi/12", nil))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/siswa/login" {
			t.Fatalf("status=%d loc=%q, harap 303 /siswa/login", rec.Code, rec.Header().Get("Location"))
		}
	})

	t.Run("staf -> 403", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/siswa/sesi/12", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-admin"})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status=%d, harap 403", rec.Code)
		}
	})

	for _, path := range []string{"/siswa/sesi/abc", "/siswa/sesi/0", "/siswa/sesi/999"} {
		t.Run("id rusak atau bukan peserta -> 404 "+path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-siswa"})
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusNotFound {
				t.Fatalf("%s status=%d, harap 404", path, rec.Code)
			}
		})
	}

	t.Run("selesai -> 303 /siswa/ujian/{ujian}", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/siswa/sesi/15", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-siswa"})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/siswa/ujian/9" {
			t.Fatalf("status=%d loc=%q, harap 303 /siswa/ujian/9", rec.Code, rec.Header().Get("Location"))
		}
	})

	t.Run("200 kerangka hp dengan data atribut dan no-store", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/siswa/sesi/12", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-siswa"})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200; body=%s", rec.Code, rec.Body.String())
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Fatalf("Cache-Control=%q, harap no-store", cc)
		}
		body := rec.Body.String()
		for _, wajib := range []string{
			`data-sesi-id="12"`,
			`data-ujian-id="7"`,
			`data-perangkat="hp"`,
			`data-jeda-sinkron="5"`,
			`data-jeda-detak="15"`,
			`PAS &lt;script&gt;alert(1)&lt;/script&gt;`,
			`Bahasa Arab`,
			`Nabila`,
		} {
			if !strings.Contains(body, wajib) {
				t.Fatalf("HTML tidak memuat %q", wajib)
			}
		}
		if strings.Contains(body, "<script>alert(1)</script>") {
			t.Fatalf("judul tidak ter-escape")
		}
		if strings.Contains(body, `"kunci"`) || strings.Contains(body, `"pertanyaan"`) {
			t.Fatalf("HTML tidak boleh memuat payload soal/kunci")
		}
	})

	t.Run("jenis kosong diperlakukan laptop", func(t *testing.T) {
		hLaptop := siapkanRouterSiswaSesi(t, ss, "")
		req := httptest.NewRequest(http.MethodGet, "/siswa/sesi/12", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-siswa"})
		rec := httptest.NewRecorder()
		hLaptop.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), `data-perangkat="laptop"`) {
			t.Fatalf("jenis kosong harus diperlakukan laptop")
		}
	})
}

// EB-03 (G-123): halaman sesi menolak HP tanpa APK; HP lewat APK mendapat data-aplikasi.
func TestSiswaSesi_Aplikasi(t *testing.T) {
	ss := &sesiSiswaPalsu{ambil: map[uint64]sesi.UjianSiswa{
		12: {UjianID: 7, Judul: "PAS", SesiID: 12, StatusSesi: sesi.StatusSedangUjian, BatasPelanggaran: 3},
	}}
	get := func(jenis string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/siswa/sesi/12", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-siswa"})
		rec := httptest.NewRecorder()
		siapkanRouterSiswaSesi(t, ss, jenis).ServeHTTP(rec, req)
		return rec
	}

	if rec := get("hp-browser"); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "Gunakan aplikasi ujian sekolah") {
		t.Fatalf("HP browser: status=%d", rec.Code)
	}
	rec := get("hp")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `data-aplikasi="1"`) {
		t.Fatalf("HP aplikasi: status=%d, harap 200 + data-aplikasi", rec.Code)
	}
	rec = get("laptop")
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "data-aplikasi") {
		t.Fatalf("laptop: status=%d, harap 200 tanpa data-aplikasi", rec.Code)
	}
}
