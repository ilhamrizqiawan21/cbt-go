package halaman_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/master"
	"cbt-go/internal/ujian"
)

// remahDari mengambil isi nav breadcrumb dari HTML halaman.
func remahDari(t *testing.T, body string) string {
	t.Helper()
	awal := strings.Index(body, `<nav aria-label="Breadcrumb">`)
	if awal < 0 {
		t.Fatal("nav breadcrumb tidak ditemukan")
	}
	akhir := strings.Index(body[awal:], `</nav>`)
	return body[awal : awal+akhir]
}

// Aturan breadcrumb (mengikuti grup sidebar): "Grup / Halaman"; grup berupa teks tanpa tautan,
// halaman terakhir aria-current. Beranda berdiri sendiri tanpa nama sekolah.
func TestRemah_PolaKonsisten(t *testing.T) {
	t.Run("ujian admin dan guru: Ujian / Daftar ujian", func(t *testing.T) {
		h := routerUjian(t, &kelolaUjianPalsu{}, wib(2026, 12, 10, 8, 0))
		for _, c := range []struct{ path, tok string }{{"/admin/ujian", "tok-admin"}, {"/guru/ujian", "tok-guru"}} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, reqToken(http.MethodGet, c.path, "", c.tok))
			r := remahDari(t, rec.Body.String())
			if !strings.Contains(r, `<li><span>Ujian</span></li>`) || !strings.Contains(r, `<span aria-current="page">Daftar ujian</span>`) {
				t.Errorf("%s: remah harus 'Ujian / Daftar ujian':\n%s", c.path, r)
			}
		}
	})

	t.Run("pengaturan: Sistem / Pengaturan", func(t *testing.T) {
		rec := httptest.NewRecorder()
		siapkanRouterPengaturan(t, &pengaturanPalsu{}, halaman.BaruSumberSekolah(master.Pengaturan{NamaSekolah: "Sekolah Uji"})).
			ServeHTTP(rec, reqToken(http.MethodGet, "/admin/pengaturan", "", "tok-admin"))
		r := remahDari(t, rec.Body.String())
		if !strings.Contains(r, `<li><span>Sistem</span></li>`) || !strings.Contains(r, `<span aria-current="page">Pengaturan</span>`) {
			t.Errorf("remah harus 'Sistem / Pengaturan':\n%s", r)
		}
	})

	t.Run("beranda: hanya Beranda, tanpa nama sekolah", func(t *testing.T) {
		deps := halaman.Deps{
			Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{"tok-admin": {ID: 1, Nama: "Admin Uji", Peran: auth.PeranAdmin}}},
			Ujian:     &ujianPalsu{daftar: []ujian.Ujian{}},
			Dasbor:    &dasborPalsu{},
			Jam:       func() time.Time { return wib(2026, 12, 8, 9, 0) },
		}
		req := httptest.NewRequest(http.MethodGet, "/admin", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-admin"})
		rec := httptest.NewRecorder()
		siapkanRouter(t, deps).ServeHTTP(rec, req)
		r := remahDari(t, rec.Body.String())
		if strings.Count(r, "<li>") != 1 || !strings.Contains(r, `<span aria-current="page">Beranda</span>`) {
			t.Errorf("remah beranda harus hanya 'Beranda':\n%s", r)
		}
	})
}
