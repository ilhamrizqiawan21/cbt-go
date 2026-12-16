package halaman_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"cbt-go/internal/master"
	"cbt-go/internal/ujian"
)

// UI-10d: dialog ubah/hapus tidak boleh menghilangkan cari, urut, halaman, dan filter daftar.

// Kunci urut berbeda per halaman dan harus non-bawaan agar ikut tertulis di URL.
const (
	kueriGuru  = "cari=a&urut=username&arah=turun"
	kueriMapel = "cari=a&urut=nama&arah=turun"
	kueriKelas = "cari=a&urut=nama&arah=turun"
	kueriUjian = "cari=a&urut=judul&arah=turun"
)

func formDenganKueri(kueri string, tambahan url.Values) string {
	v := url.Values{"kueri": {kueri}}
	for k, s := range tambahan {
		v[k] = s
	}
	return v.Encode()
}

func lokasi(t *testing.T, rec *httptest.ResponseRecorder) *url.URL {
	t.Helper()
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status=%d, harap 303; body=%s", rec.Code, rec.Body.String())
	}
	u, err := url.Parse(rec.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func cekKueriDibawa(t *testing.T, u *url.URL, path, pesan, kueri string) {
	t.Helper()
	want, _ := url.ParseQuery(kueri)
	q := u.Query()
	if u.Path != path || q.Get("pesan") != pesan || q.Get("cari") != want.Get("cari") || q.Get("urut") != want.Get("urut") || q.Get("arah") != want.Get("arah") {
		t.Fatalf("Location = %q, harap %s dengan pesan=%s dan %s", u.String(), path, pesan, kueri)
	}
}

func cekDialogMembawa(t *testing.T, body, kunci, id string) {
	t.Helper()
	if !strings.Contains(body, `name="kueri"`) {
		t.Errorf("halaman tidak memuat field tersembunyi kueri")
	}
	if !strings.Contains(body, `data-aksi="/admin/`) || !strings.Contains(body, "/"+id) {
		t.Errorf("pemicu %s=%s tidak ditemukan", kunci, id)
	}
}

func TestGuru_DialogMembawaKueri(t *testing.T) {
	gp := &guruPalsu{daftar: guruContoh()}
	h := siapkanRouterGuru(t, gp, nil)

	t.Run("tautan baris membawa kueri", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/guru?"+kueriGuru, ""))
		if !strings.Contains(rec.Body.String(), `data-buka-dialog="dlg-guru-form"`) || !strings.Contains(rec.Body.String(), "cari=a") {
			t.Fatalf("pemicu ubah tanpa data baris")
		}
		cekDialogMembawa(t, rec.Body.String(), "hapus", "1")
	})
	t.Run("dialog hapus terbuka memuat field kueri", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/guru?hapus=2&"+kueriGuru, ""))
		b := rec.Body.String()
		if !strings.Contains(b, `name="kueri" value="`) || !strings.Contains(b, "cari=a") {
			t.Fatalf("dialog hapus tanpa field kueri")
		}
	})
	t.Run("ubah sukses kembali ke daftar tersaring", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/guru/2", formDenganKueri(kueriGuru, url.Values{"nama": {"Citra"}, "username": {"citra"}, "aktif": {"1"}})))
		cekKueriDibawa(t, lokasi(t, rec), "/admin/guru", "guru-diubah", kueriGuru)
	})
	t.Run("hapus sukses kembali ke daftar tersaring", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/guru/2/hapus", formDenganKueri(kueriGuru, nil)))
		cekKueriDibawa(t, lokasi(t, rec), "/admin/guru", "guru-dihapus", kueriGuru)
	})
	t.Run("hapus 409 tetap menampilkan daftar tersaring dan membawa kueri", func(t *testing.T) {
		gp.errHapus = master.ErrGuruDipakai
		defer func() { gp.errHapus = nil }()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/guru/2/hapus", formDenganKueri("cari=Budi", nil)))
		b := rec.Body.String()
		if rec.Code != http.StatusConflict || !strings.Contains(b, "Budi Santoso") || strings.Contains(b, "Citra Dewi</") {
			t.Fatalf("status=%d; daftar 409 harus tersaring cari=Budi", rec.Code)
		}
		if !strings.Contains(b, `name="kueri" value="cari=Budi"`) {
			t.Errorf("dialog 409 kehilangan kueri")
		}
	})
}

func TestMapel_DialogMembawaKueri(t *testing.T) {
	mp := &mapelPalsu{daftar: []master.Mapel{{ID: 1, Kode: "MTK", Nama: "Matematika"}, {ID: 2, Kode: "IPA", Nama: "Ilmu Alam"}}}
	h := siapkanRouterMapel(t, mp, nil)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/mapel?"+kueriMapel, ""))
	cekDialogMembawa(t, rec.Body.String(), "hapus", "1")

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/mapel/1/hapus", formDenganKueri(kueriMapel, nil)))
	cekKueriDibawa(t, lokasi(t, rec), "/admin/mapel", "mapel-dihapus", kueriMapel)

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/mapel/1", formDenganKueri(kueriMapel, url.Values{"kode": {"MTK"}, "nama": {"Matematika"}})))
	cekKueriDibawa(t, lokasi(t, rec), "/admin/mapel", "mapel-diubah", kueriMapel)
}

func TestKelas_DialogMembawaKueri(t *testing.T) {
	kp := &kelasPalsu{daftar: []master.Kelas{{ID: 1, Nama: "8A", Tingkat: 8}, {ID: 2, Nama: "9A", Tingkat: 9}}}
	h := siapkanRouterKelas(t, kp)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/kelas?"+kueriKelas, ""))
	cekDialogMembawa(t, rec.Body.String(), "hapus", "1")

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/kelas/1/hapus", formDenganKueri(kueriKelas, nil)))
	cekKueriDibawa(t, lokasi(t, rec), "/admin/kelas", "kelas-dihapus", kueriKelas)

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/kelas/1", formDenganKueri(kueriKelas, url.Values{"nama": {"8A"}, "tingkat": {"8"}})))
	cekKueriDibawa(t, lokasi(t, rec), "/admin/kelas", "kelas-diubah", kueriKelas)
}

func TestUjian_DialogMembawaKueri(t *testing.T) {
	ku := &kelolaUjianPalsu{daftar: ujianTabelContoh(), peta: map[uint64][]uint64{1: {5}, 2: {6}, 3: {5, 6}}}
	h := routerUjian(t, ku, wib(2026, 12, 10, 8, 0))
	_ = ujian.Ujian{}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/ujian?"+kueriUjian, "", "tok-admin"))
	cekDialogMembawa(t, rec.Body.String(), "hapus", "1")

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/1/hapus", formDenganKueri(kueriUjian, nil), "tok-admin"))
	cekKueriDibawa(t, lokasi(t, rec), "/admin/ujian", "ujian-dihapus", kueriUjian)
}
