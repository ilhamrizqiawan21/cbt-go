package apisiswa_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/apisiswa"
	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/httpx"
	"cbt-go/internal/sesi"
	"cbt-go/internal/tampilan"
	"cbt-go/web"
)

var _ apisiswa.LayananSesi = (*sesi.LayananDB)(nil)

type layananTiruan struct {
	err    error
	calls  int
	p      sesi.Perangkat
	id     uint64
	item   []sesi.ItemJawaban
	jenis  string
	method string
}

func infoUji() sesi.Info {
	return sesi.Info{SesiID: 5, UjianID: 9, Status: sesi.StatusSedangUjian, BatasWaktu: time.Date(2026, 12, 8, 10, 0, 0, 0, time.FixedZone("WIB", 7*3600)), SisaDetik: 120, Pelanggaran: 1, BatasPelanggaran: 3}
}
func (l *layananTiruan) catat(method string, p sesi.Perangkat, id uint64) {
	l.calls++
	l.p = p
	l.id = id
	l.method = method
}
func (l *layananTiruan) Muat(_ context.Context, p sesi.Perangkat, id uint64) (sesi.Muatan, error) {
	l.catat("muat", p, id)
	var soal sesi.SoalSesi
	soal.ID = 81
	soal.Pertanyaan = "Pertanyaan"
	soal.Versi = 4
	soal.Jawaban = json.RawMessage(`"A"`)
	return sesi.Muatan{Info: infoUji(), Soal: []sesi.SoalSesi{soal}}, l.err
}
func (l *layananTiruan) Sinkron(_ context.Context, p sesi.Perangkat, id uint64, item []sesi.ItemJawaban) (sesi.HasilSinkron, error) {
	l.catat("sinkron", p, id)
	l.item = item
	return sesi.HasilSinkron{Ack: []sesi.Ack{}, Sesi: infoUji()}, l.err
}
func (l *layananTiruan) Selesai(_ context.Context, p sesi.Perangkat, id uint64) (sesi.Info, error) {
	l.catat("selesai", p, id)
	info := infoUji()
	info.Status = sesi.StatusSelesai
	return info, l.err
}
func (l *layananTiruan) SelesaiOtomatis(_ context.Context, p sesi.Perangkat, id uint64) (sesi.Info, error) {
	l.catat("selesai_otomatis", p, id)
	return infoUji(), l.err
}
func (l *layananTiruan) Detak(_ context.Context, p sesi.Perangkat, id uint64) error {
	l.catat("detak", p, id)
	return l.err
}
func (l *layananTiruan) Catat(_ context.Context, p sesi.Perangkat, id uint64, jenis string) (sesi.HasilPelanggaran, error) {
	l.catat("catat", p, id)
	l.jenis = jenis
	return sesi.HasilPelanggaran{Diabaikan: true, Info: infoUji()}, l.err
}

type ruteUji struct {
	nama, method, akhir, body string
	status                    int
}

var ruteSemua = []ruteUji{{"muat", "GET", "soal", "", 200}, {"sinkron", "POST", "jawaban", `{"item":[]}`, 200}, {"selesai", "POST", "selesai", "body diabaikan", 200}, {"detak", "POST", "detak", "body diabaikan", 204}, {"catat", "POST", "pelanggaran", `{"jenis":"pindah_tab"}`, 200}}
var siswa = auth.Pelaku{ID: 71, Peran: auth.PeranSiswa, DeviceHash: "hash-dari-login", Jenis: "hp"}

func muxUji(l *layananTiruan) *http.ServeMux {
	m := http.NewServeMux()
	apisiswa.Pasang(m, apisiswa.Deps{Sesi: l, Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	return m
}
func minta(m http.Handler, method, path, body, ct string, p *auth.Pelaku) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if ct != "" {
		r.Header.Set("Content-Type", ct)
	}
	if p != nil {
		r = r.WithContext(auth.DenganPelaku(r.Context(), *p))
	}
	w := httptest.NewRecorder()
	m.ServeHTTP(w, r)
	return w
}
func galatUji(t *testing.T, w *httptest.ResponseRecorder, status int, kode string) {
	t.Helper()
	var v struct{ Error struct{ Kode, Pesan string } }
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatalf("status=%d JSON: %v: %s", w.Code, err, w.Body.String())
	}
	if w.Code != status || v.Error.Kode != kode {
		t.Fatalf("status=%d body=%s ingin %d %s", w.Code, w.Body.String(), status, kode)
	}
	if !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		t.Fatal(w.Header())
	}
}
func cacheUji(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("Cache-Control=%q status=%d", w.Header().Get("Cache-Control"), w.Code)
	}
}
func TestAPI_Akses(t *testing.T) {
	t.Parallel()
	for _, rt := range ruteSemua {
		t.Run(rt.nama, func(t *testing.T) {
			for _, p := range []*auth.Pelaku{nil, {ID: 1, Peran: auth.PeranAdmin}, &siswa} {
				l := &layananTiruan{}
				w := minta(muxUji(l), rt.method, "/api/sesi/5/"+rt.akhir, rt.body, "application/json", p)
				cacheUji(t, w)
				if p == nil {
					galatUji(t, w, 401, "belum_masuk")
				} else if p.Peran == auth.PeranAdmin {
					galatUji(t, w, 403, "terlarang")
				} else if w.Code != rt.status || l.calls != 1 {
					t.Fatalf("status=%d calls=%d", w.Code, l.calls)
				}
				if (p == nil || p.Peran != auth.PeranSiswa) && l.calls != 0 {
					t.Fatal("tiruan dipanggil tanpa akses")
				}
			}
		})
	}
}
func TestAPI_Perangkat(t *testing.T) {
	t.Parallel()
	for _, rt := range ruteSemua {
		t.Run(rt.nama, func(t *testing.T) {
			l := &layananTiruan{}
			w := minta(muxUji(l), rt.method, "/api/sesi/5/"+rt.akhir+"?siswa_id=999&device_token=liar&jenis=laptop", rt.body, "application/json", &siswa)
			if w.Code != rt.status || l.p != (sesi.Perangkat{SiswaID: 71, DeviceHash: siswa.DeviceHash, Jenis: siswa.Jenis}) || l.id != 5 || l.method != rt.nama {
				t.Fatalf("status=%d p=%+v id=%d method=%s", w.Code, l.p, l.id, l.method)
			}
			if rt.nama == "catat" && l.jenis != "pindah_tab" {
				t.Fatal(l.jenis)
			}
		})
	}
	for _, akhir := range []string{"jawaban", "pelanggaran"} {
		for _, field := range []string{`"siswa_id":999`, `"device_token":"liar"`} {
			body := `{"jenis":"pindah_tab",` + field + `}`
			if akhir == "jawaban" {
				body = `{"item":[],` + field + `}`
			}
			l := &layananTiruan{}
			w := minta(muxUji(l), "POST", "/api/sesi/5/"+akhir, body, "application/json", &siswa)
			galatUji(t, w, 400, "tidak_valid")
			cacheUji(t, w)
			if l.calls != 0 {
				t.Fatal("field asing diteruskan")
			}
		}
	}
}
func TestAPI_IDSesi(t *testing.T) {
	t.Parallel()
	for _, rt := range ruteSemua {
		for _, id := range []string{"0", "abc", "-1", "18446744073709551616"} {
			t.Run(rt.nama+"_"+id, func(t *testing.T) {
				l := &layananTiruan{}
				w := minta(muxUji(l), rt.method, "/api/sesi/"+id+"/"+rt.akhir, rt.body, "application/json", &siswa)
				galatUji(t, w, 404, "tidak_ditemukan")
				cacheUji(t, w)
				if l.calls != 0 {
					t.Fatal("id tidak sah diteruskan")
				}
			})
		}
	}
}
func TestAPI_ResponsSukses(t *testing.T) {
	t.Parallel()
	for _, rt := range ruteSemua {
		t.Run(rt.nama, func(t *testing.T) {
			l := &layananTiruan{}
			w := minta(muxUji(l), rt.method, "/api/sesi/5/"+rt.akhir, rt.body, "application/json", &siswa)
			if w.Code != rt.status || l.calls != 1 {
				t.Fatalf("%d %s", w.Code, w.Body.String())
			}
			cacheUji(t, w)
			if rt.nama == "detak" {
				if w.Body.Len() != 0 {
					t.Fatal(w.Body.String())
				}
				return
			}
			var body map[string]json.RawMessage
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			switch rt.nama {
			case "muat":
				var got sesi.Muatan
				if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if got.SesiID != 5 || len(got.Soal) != 1 || got.Soal[0].ID != 81 || got.Soal[0].Versi != 4 || string(got.Soal[0].Jawaban) != `"A"` {
					t.Fatal(got)
				}
			case "selesai":
				var got sesi.Info
				if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if got.SesiID != 5 || got.Status != sesi.StatusSelesai {
					t.Fatal(got)
				}
			case "sinkron":
				if string(body["ack"]) != "[]" || body["sesi"] == nil || l.item == nil {
					t.Fatal(w.Body.String())
				}
			case "catat":
				if string(body["diabaikan"]) != "true" || string(body["sesi_id"]) != "5" || string(body["pelanggaran"]) != "1" || body["sesi"] != nil || body["Info"] != nil {
					t.Fatal(w.Body.String())
				}
			}
		})
	}
}
func TestAPI_JawabanBody(t *testing.T) {
	t.Parallel()
	sah := `{"item":[]}`
	for _, tc := range []struct {
		nama, body, ct string
		status         int
		kode           string
		calls          int
	}{{"tepat_batas", sah + strings.Repeat(" ", apisiswa.BatasBodyJawaban-len(sah)), "application/json", 200, "", 1}, {"lebih_satu", sah + strings.Repeat(" ", apisiswa.BatasBodyJawaban+1-len(sah)), "application/json", 413, "terlalu_besar", 0}, {"tanpa_jenis", sah, "", 415, "jenis_konten", 0}, {"tiada_item", `{}`, "application/json", 400, "tidak_valid", 0}, {"null", `{"item":null}`, "application/json", 400, "tidak_valid", 0}, {"kosong", sah, "application/json", 200, "", 1}} {
		t.Run(tc.nama, func(t *testing.T) {
			l := &layananTiruan{}
			w := minta(muxUji(l), "POST", "/api/sesi/5/jawaban", tc.body, tc.ct, &siswa)
			if tc.kode != "" {
				galatUji(t, w, tc.status, tc.kode)
			} else if w.Code != tc.status {
				t.Fatalf("%d %s", w.Code, w.Body.String())
			}
			if l.calls != tc.calls {
				t.Fatal(l.calls)
			}
			cacheUji(t, w)
		})
	}
}
func TestAPI_PelanggaranBody(t *testing.T) {
	t.Parallel()
	body := `{"jenis":"pindah_tab"}`
	l := &layananTiruan{}
	w := minta(muxUji(l), "POST", "/api/sesi/5/pelanggaran", body+strings.Repeat(" ", apisiswa.BatasBodyPelanggaran+1-len(body)), "application/json", &siswa)
	galatUji(t, w, 413, "terlalu_besar")
	cacheUji(t, w)
	if l.calls != 0 {
		t.Fatal(l.calls)
	}
	l = &layananTiruan{err: sesi.ErrJenisTidakSah}
	w = minta(muxUji(l), "POST", "/api/sesi/5/pelanggaran", `{"jenis":"contextmenu"}`, "application/json", &siswa)
	galatUji(t, w, 400, "tidak_valid")
	cacheUji(t, w)
	if l.calls != 1 || l.jenis != "contextmenu" {
		t.Fatal(l)
	}
}
func TestAPI_GalatPerRute(t *testing.T) {
	t.Parallel()
	for _, rt := range ruteSemua {
		for _, tc := range []struct {
			err    error
			status int
			kode   string
		}{{sesi.ErrSesiTidakAda, 404, "tidak_ditemukan"}, {sesi.ErrTokenLama, 409, "token_lama"}, {sesi.ErrSesiTidakAktif, 403, "sesi_tidak_aktif"}, {sesi.ErrWaktuHabis, 403, "waktu_habis"}, {sesi.ErrSudahSelesai, 409, "sudah_selesai"}, {errors.New("SQL_RAHASIA_ujian"), 500, "internal"}} {
			t.Run(rt.nama+"_"+tc.kode, func(t *testing.T) {
				l := &layananTiruan{err: fmt.Errorf("konteks: %w", tc.err)}
				w := minta(muxUji(l), rt.method, "/api/sesi/5/"+rt.akhir, rt.body, "application/json", &siswa)
				galatUji(t, w, tc.status, tc.kode)
				cacheUji(t, w)
				if strings.Contains(w.Body.String(), "SQL_RAHASIA") {
					t.Fatal("galat DB bocor")
				}
				if l.calls != 1 {
					t.Fatal(l.calls)
				}
			})
		}
	}
}
func TestAPI_NoStore(t *testing.T) {
	t.Parallel()
	for _, rt := range ruteSemua {
		for _, mode := range []string{"sukses", "galat", "401", "403"} {
			t.Run(rt.nama+"_"+mode, func(t *testing.T) {
				l := &layananTiruan{}
				p := &siswa
				if mode == "galat" {
					l.err = sesi.ErrTokenLama
				}
				if mode == "401" {
					p = nil
				}
				admin := auth.Pelaku{ID: 1, Peran: auth.PeranAdmin}
				if mode == "403" {
					p = &admin
				}
				w := minta(muxUji(l), rt.method, "/api/sesi/5/"+rt.akhir, rt.body, "application/json", p)
				cacheUji(t, w)
			})
		}
	}
}
func TestAPI_MetodeSalah(t *testing.T) {
	t.Parallel()
	l := &layananTiruan{}
	w := minta(muxUji(l), "GET", "/api/sesi/5/jawaban", "", "", &siswa)
	if w.Code != 405 || l.calls != 0 {
		t.Fatalf("%d %d", w.Code, l.calls)
	}
}
func TestAPI_CSRF(t *testing.T) {
	t.Parallel()
	l := &layananTiruan{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := httpx.NewRouter(httpx.Deps{Log: logger, Rute: func(m *http.ServeMux) { apisiswa.Pasang(m, apisiswa.Deps{Sesi: l, Log: logger}) }})
	for _, rt := range ruteSemua {
		if rt.method != "POST" {
			continue
		}
		r := httptest.NewRequest(rt.method, "http://sekolah.test/api/sesi/5/"+rt.akhir, strings.NewReader(rt.body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Sec-Fetch-Site", "cross-site")
		r.Header.Set("Origin", "https://asing.test")
		r = r.WithContext(auth.DenganPelaku(r.Context(), siswa))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 403 || l.calls != 0 {
			t.Fatalf("%s %d calls=%d", rt.nama, w.Code, l.calls)
		}
	}
}

func TestPasang_BersamaRouterLengkap(t *testing.T) {
	t.Parallel()
	renderer, err := tampilan.Baru(web.Templates(), false, "uji-au12a")
	if err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	l := &layananTiruan{}
	h := httpx.NewRouter(httpx.Deps{
		Renderer: renderer,
		Log:      logger,
		Rute: func(m *http.ServeMux) {
			halaman.Pasang(m, halaman.Deps{Renderer: renderer, Log: logger})
			apisiswa.Pasang(m, apisiswa.Deps{Sesi: l, Log: logger})
		},
	})
	w := minta(h, "GET", "/api/sesi/1/soal", "", "", &siswa)
	if w.Code != 200 || l.calls != 1 || l.id != 1 || l.method != "muat" {
		t.Fatalf("GET status=%d calls=%d id=%d method=%s body=%s", w.Code, l.calls, l.id, l.method, w.Body.String())
	}
	cacheUji(t, w)
	w = minta(h, "POST", "/api/sesi/1/soal", "", "", &siswa)
	if w.Code != 405 || l.calls != 1 {
		t.Fatalf("POST status=%d calls=%d", w.Code, l.calls)
	}
	w = minta(h, "GET", "/api/tidak-ada", "", "", &siswa)
	if w.Code != 404 || l.calls != 1 {
		t.Fatalf("fallback status=%d calls=%d", w.Code, l.calls)
	}
}

func TestAPI_BatasLaju(t *testing.T) {
	t.Parallel()
	a := auth.Pelaku{ID: 101, Peran: auth.PeranSiswa, DeviceHash: "da", Jenis: "laptop"}
	b := auth.Pelaku{ID: 102, Peran: auth.PeranSiswa, DeviceHash: "db", Jenis: "laptop"}
	m := muxUji(&layananTiruan{})
	tulis := func(p *auth.Pelaku) *httptest.ResponseRecorder {
		return minta(m, "POST", "/api/sesi/5/detak", "", "", p)
	}
	for i := 0; i < apisiswa.BatasTulisPerMenit; i++ {
		if w := tulis(&a); w.Code != 204 {
			t.Fatalf("permintaan sah ke-%d ditolak: %d", i+1, w.Code)
		}
	}
	w := tulis(&a)
	galatUji(t, w, 429, httpx.KodeTerlaluBanyak)
	if ra := w.Header().Get("Retry-After"); ra == "" || ra == "0" {
		t.Fatalf("Retry-After=%q", ra)
	}
	// Endpoint tulis berbagi satu ember per siswa.
	galatUji(t, minta(m, "POST", "/api/sesi/5/pelanggaran", `{"jenis":"pindah_tab"}`, "application/json", &a), 429, httpx.KodeTerlaluBanyak)
	galatUji(t, minta(m, "POST", "/api/sesi/5/jawaban", `{"item":[]}`, "application/json", &a), 429, httpx.KodeTerlaluBanyak)
	// Baca punya ember sendiri; siswa lain tidak terpengaruh.
	if w := minta(m, "GET", "/api/sesi/5/soal", "", "", &a); w.Code != 200 {
		t.Fatalf("baca ikut terblokir: %d", w.Code)
	}
	if w := tulis(&b); w.Code != 204 {
		t.Fatalf("siswa B terkena batas siswa A: %d", w.Code)
	}
}

// HO-359 #1: ?otomatis=1 memanggil SelesaiOtomatis, tanpa itu Selesai biasa.
func TestAPI_SelesaiOtomatis(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ path, method string }{{"/api/sesi/5/selesai?otomatis=1", "selesai_otomatis"}, {"/api/sesi/5/selesai", "selesai"}, {"/api/sesi/5/selesai?otomatis=0", "selesai"}} {
		l := &layananTiruan{}
		w := minta(muxUji(l), "POST", c.path, "", "", &siswa)
		if w.Code != 200 || l.method != c.method || l.id != 5 {
			t.Fatalf("%s: status=%d method=%s", c.path, w.Code, l.method)
		}
	}
}
