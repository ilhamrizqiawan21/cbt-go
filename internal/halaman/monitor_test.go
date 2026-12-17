package halaman_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/sesi"
)

type monitorHalamanPalsu struct {
	out   sesi.Monitor
	err   error
	calls int
}

func (m *monitorHalamanPalsu) Monitor(_ context.Context, _ auth.Pelaku, _ uint64) (sesi.Monitor, error) {
	m.calls++
	return m.out, m.err
}

func siapkanRouterMonitor(t *testing.T, m halaman.PembacaMonitor) http.Handler {
	t.Helper()
	return siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{
			sesiByToken: map[string]auth.Pelaku{
				"tok-admin": {ID: 1, Nama: "Admin", Peran: auth.PeranAdmin},
				"tok-guru":  {ID: 2, Nama: "Guru", Peran: auth.PeranGuru},
				"tok-siswa": {ID: 3, Nama: "Siswa", Peran: auth.PeranSiswa},
			},
		},
		Monitor: m,
	})
}

func TestMonitorHalaman(t *testing.T) {
	wib := time.FixedZone("WIB", 7*3600)
	snap := sesi.Monitor{
		UjianID:          5,
		Judul:            "Bahasa Arab · PAS Ganjil",
		TokenUjian:       "KX7Q2",
		JumlahSoal:       40,
		BatasPelanggaran: 3,
		Kini:             time.Date(2026, 12, 8, 9, 0, 0, 0, wib),
		Selesai:          time.Date(2026, 12, 8, 10, 30, 0, 0, wib),
		Baris: []sesi.BarisMonitor{
			{SiswaID: 1, NIS: "1001", Nama: "</script><img src=x onerror=alert(1)>", Kelas: "VIII-B", Status: sesi.StatusSedangUjian, Online: true},
			{SiswaID: 2, NIS: "1002", Nama: "Budi", Kelas: "VIII-A", Status: sesi.StatusBelumMulai},
			{SiswaID: 3, NIS: "1003", Nama: "Citra", Kelas: "VIII-A", Status: sesi.StatusSelesai},
		},
	}

	t.Run("tanpa login -> 303 /login", func(t *testing.T) {
		m := &monitorHalamanPalsu{out: snap}
		h := siapkanRouterMonitor(t, m)
		for _, path := range []string{"/admin/ujian/5/monitor", "/guru/ujian/5/monitor"} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
				t.Fatalf("%s status=%d loc=%q, harap 303 /login", path, rec.Code, rec.Header().Get("Location"))
			}
		}
	})

	t.Run("siswa 403, guru di rute admin 403, admin di rute guru 403", func(t *testing.T) {
		m := &monitorHalamanPalsu{out: snap}
		h := siapkanRouterMonitor(t, m)
		kasus := []struct {
			tok  string
			path string
		}{
			{"tok-siswa", "/admin/ujian/5/monitor"},
			{"tok-siswa", "/guru/ujian/5/monitor"},
			{"tok-guru", "/admin/ujian/5/monitor"},
			{"tok-admin", "/guru/ujian/5/monitor"},
		}
		for _, tc := range kasus {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: tc.tok})
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("%s %s status=%d, harap 403", tc.tok, tc.path, rec.Code)
			}
		}
		if m.calls != 0 {
			t.Fatalf("domain Monitor tidak boleh dipanggil saat peran salah, calls=%d", m.calls)
		}
	})

	t.Run("id 0/abc -> 404 tanpa memanggil domain", func(t *testing.T) {
		m := &monitorHalamanPalsu{out: snap}
		h := siapkanRouterMonitor(t, m)
		for _, path := range []string{"/admin/ujian/0/monitor", "/admin/ujian/abc/monitor"} {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-admin"})
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusNotFound {
				t.Fatalf("%s status=%d, harap 404", path, rec.Code)
			}
		}
		if m.calls != 0 {
			t.Fatalf("calls=%d, harap 0", m.calls)
		}
	})

	t.Run("pemetaan galat domain", func(t *testing.T) {
		for _, tc := range []struct {
			nama   string
			err    error
			status int
		}{
			{"ErrUjianTidakAda -> 404", sesi.ErrUjianTidakAda, http.StatusNotFound},
			{"ErrTidakBerwenang -> 403", akses.ErrTidakBerwenang, http.StatusForbidden},
			{"galat lain -> 500 tanpa teks internal", errors.New("rahasia_sql_monitor"), http.StatusInternalServerError},
		} {
			t.Run(tc.nama, func(t *testing.T) {
				h := siapkanRouterMonitor(t, &monitorHalamanPalsu{err: tc.err})
				req := httptest.NewRequest(http.MethodGet, "/admin/ujian/5/monitor", nil)
				req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-admin"})
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				if rec.Code != tc.status {
					t.Fatalf("status=%d, harap %d", rec.Code, tc.status)
				}
				if strings.Contains(rec.Body.String(), "rahasia_sql_monitor") {
					t.Fatalf("pesan internal bocor ke HTML")
				}
			})
		}
	})

	t.Run("200 isi lengkap, no-store, kelas urut, snapshot ter-escape", func(t *testing.T) {
		h := siapkanRouterMonitor(t, &monitorHalamanPalsu{out: snap})
		req := httptest.NewRequest(http.MethodGet, "/admin/ujian/5/monitor", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-admin"})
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
			"Bahasa Arab · PAS Ganjil",
			"Kelas VIII-A, VIII-B",
			"KX7Q2",
			`data-ujian-id="5"`,
			`data-jeda-monitor="2"`,
			`id="data-monitor"`,
			`monitor.js`,
		} {
			if !strings.Contains(body, wajib) {
				t.Fatalf("HTML tidak memuat %q", wajib)
			}
		}
		if strings.Contains(body, "<img src=x") || strings.Contains(body, "</script><img") {
			t.Fatalf("XSS pada snapshot tidak ter-escape")
		}
		navStart := strings.Index(body, `<nav aria-label="Breadcrumb">`)
		if navStart == -1 {
			t.Fatalf("elemen nav remah tidak ditemukan")
		}
		navEnd := strings.Index(body[navStart:], `</nav>`)
		remahHTML := body[navStart : navStart+navEnd]
		if got := strings.Count(remahHTML, `href="/admin"`); got != 1 {
			t.Fatalf("remah memuat href=\"/admin\" sebanyak %d kali, harap tepat 1; remah=%s", got, remahHTML)
		}
	})

	t.Run("tanpa token tidak menampilkan label token ujian", func(t *testing.T) {
		tanpaToken := snap
		tanpaToken.TokenUjian = ""
		h := siapkanRouterMonitor(t, &monitorHalamanPalsu{out: tanpaToken})
		req := httptest.NewRequest(http.MethodGet, "/guru/ujian/5/monitor", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-guru"})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
		if strings.Contains(rec.Body.String(), "token ujian:") {
			t.Fatalf("label token ujian tidak boleh tampil saat token kosong")
		}
	})
}

// monitorDenganPIN menambah PINKeluar (EB-02, G-124) pada pembaca monitor.
type monitorDenganPIN struct {
	monitorHalamanPalsu
	pin string
}

func (m *monitorDenganPIN) PINKeluar(context.Context) (string, error) { return m.pin, nil }

// EB-02: monitor menampilkan PIN keluar aplikasi untuk pengawas (admin dan guru).
func TestMonitorHalaman_PINKeluar(t *testing.T) {
	m := &monitorDenganPIN{monitorHalamanPalsu: monitorHalamanPalsu{out: sesi.Monitor{UjianID: 5, Judul: "PAS"}}, pin: "482913"}
	for _, tc := range []struct{ tok, url string }{{"tok-admin", "/admin/ujian/5/monitor"}, {"tok-guru", "/guru/ujian/5/monitor"}} {
		req := httptest.NewRequest(http.MethodGet, tc.url, nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: tc.tok})
		rec := httptest.NewRecorder()
		siapkanRouterMonitor(t, m).ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "PIN keluar aplikasi") || !strings.Contains(rec.Body.String(), "482913") {
			t.Fatalf("%s: status=%d, PIN keluar tidak tampil", tc.url, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin/ujian/5/monitor", nil)
	req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-admin"})
	siapkanRouterMonitor(t, &monitorHalamanPalsu{out: sesi.Monitor{UjianID: 5, Judul: "PAS"}}).ServeHTTP(rec, req)
	if strings.Contains(rec.Body.String(), "PIN keluar aplikasi") {
		t.Fatal("tanpa PINKeluar, baris PIN tidak boleh tampil")
	}
}
