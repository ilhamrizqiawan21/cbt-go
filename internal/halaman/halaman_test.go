package halaman_test

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/httpx"
	"cbt-go/internal/master"
	"cbt-go/internal/tampilan"
	"cbt-go/internal/ujian"
	"cbt-go/web"
)

type penyimpanPalsu struct {
	sesiByToken map[string]auth.Pelaku
	dihapus     []string
}

func (p *penyimpanPalsu) Buat(_ context.Context, _ auth.SesiBaru) (auth.SesiTerbit, error) {
	return auth.SesiTerbit{}, nil
}

func (p *penyimpanPalsu) Cari(_ context.Context, token string) (auth.Pelaku, error) {
	if p.sesiByToken == nil {
		return auth.Pelaku{}, auth.ErrSesiKedaluwarsa
	}
	v, ok := p.sesiByToken[token]
	if !ok {
		return auth.Pelaku{}, auth.ErrSesiKedaluwarsa
	}
	return v, nil
}

func (p *penyimpanPalsu) Hapus(_ context.Context, token string) error {
	p.dihapus = append(p.dihapus, token)
	return nil
}

type ujianPalsu struct {
	daftar []ujian.Ujian
	err    error
}

func (u *ujianPalsu) Daftar(_ context.Context, _ auth.Pelaku) ([]ujian.Ujian, error) {
	return u.daftar, u.err
}

func siapkanRouter(t *testing.T, d halaman.Deps) http.Handler {
	t.Helper()
	if d.Renderer == nil {
		r, err := tampilan.Baru(web.Templates(), false, "test")
		if err != nil {
			t.Fatalf("tampilan.Baru: %v", err)
		}
		d.Renderer = r
	}
	if d.Penyimpan == nil {
		d.Penyimpan = &penyimpanPalsu{}
	}
	if d.Jam == nil {
		d.Jam = func() time.Time {
			return time.Date(2026, 12, 8, 9, 0, 0, 0, time.FixedZone("WIB", 7*3600))
		}
	}
	return httpx.NewRouter(httpx.Deps{
		Renderer: d.Renderer,
		Rute: func(mux *http.ServeMux) {
			halaman.Pasang(mux, d)
		},
		Sesi: auth.Sesi(d.Penyimpan, d.CookieAman, nil),
	})
}

func TestMenuUntuk(t *testing.T) {
	kasus := []struct {
		nama      string
		peran     auth.Peran
		path      string
		jumlah    int
		hrefAktif string
	}{
		{"admin beranda pas", auth.PeranAdmin, "/admin", 19, "/admin"},
		{"admin kelas pas", auth.PeranAdmin, "/admin/kelas", 19, "/admin/kelas"},
		{"admin kelas subrute", auth.PeranAdmin, "/admin/kelas/5", 19, "/admin/kelas"},
		{"admin kelasx tidak aktif", auth.PeranAdmin, "/admin/kelasx", 19, "/admin"},
		{"admin siswa pas", auth.PeranAdmin, "/admin/siswa", 19, "/admin/siswa"},
		{"admin siswa subrute", auth.PeranAdmin, "/admin/siswa/x", 19, "/admin/siswa"},
		{"admin impor siswa lebih spesifik", auth.PeranAdmin, "/admin/siswa/impor", 19, "/admin/siswa"},
		{"admin guru pas", auth.PeranAdmin, "/admin/guru", 19, "/admin/guru"},
		{"admin guru subrute", auth.PeranAdmin, "/admin/guru/5", 19, "/admin/guru"},
		{"admin mapel pas", auth.PeranAdmin, "/admin/mapel", 19, "/admin/mapel"},
		{"admin mapel subrute", auth.PeranAdmin, "/admin/mapel/5", 19, "/admin/mapel"},
		{"admin pengaturan pas", auth.PeranAdmin, "/admin/pengaturan", 19, "/admin/pengaturan"},
		{"admin ujian pas", auth.PeranAdmin, "/admin/ujian", 19, "/admin/ujian"},
		{"admin ujian monitor subrute", auth.PeranAdmin, "/admin/ujian/4/monitor", 19, "/admin/ujian"},
		{"guru ujian subrute", auth.PeranGuru, "/guru/ujian/4/monitor", 7, "/guru/ujian"},
		{"admin prefiks bukan segmen", auth.PeranAdmin, "/adminx", 19, ""},
		{"guru beranda pas", auth.PeranGuru, "/guru", 7, "/guru"},
		{"guru prefiks bukan segmen", auth.PeranGuru, "/gurux", 7, ""},
		{"admin laporan", auth.PeranAdmin, "/admin/laporan", 19, "/admin/laporan"},
		{"guru pelanggaran", auth.PeranGuru, "/guru/pelanggaran", 7, "/guru/pemantauan"},
		{"guru analisis", auth.PeranGuru, "/guru/analisis", 7, "/guru/laporan"},
		{"guru laporan", auth.PeranGuru, "/guru/laporan", 7, "/guru/laporan"},
		{"guru pratinjau soal", auth.PeranGuru, "/guru/pratinjau-soal", 7, "/guru/pratinjau-soal"},
		{"admin pratinjau soal", auth.PeranAdmin, "/admin/pratinjau-soal", 19, "/admin/pratinjau-soal"},
		{"guru profil", auth.PeranGuru, "/guru/profil", 7, ""},
		{"admin bank soal", auth.PeranAdmin, "/admin/bank-soal", 19, "/admin/bank-soal"},
		{"admin denah ruang", auth.PeranAdmin, "/admin/ruang/3", 19, "/admin/ruang"},
		{"guru bank soal", auth.PeranGuru, "/guru/bank-soal", 7, "/guru/bank-soal"},
		{"siswa kosong", auth.PeranSiswa, "/ujian", 0, ""},
		{"kosong", auth.Peran(""), "/", 0, ""},
	}

	for _, tc := range kasus {
		t.Run(tc.nama, func(t *testing.T) {
			got := halaman.MenuUntuk(tc.peran, tc.path)
			if len(got) != tc.jumlah {
				t.Fatalf("len(MenuUntuk) = %d, harap %d", len(got), tc.jumlah)
			}
			var aktifHref string
			for _, item := range got {
				if item.Aktif {
					if aktifHref != "" {
						t.Fatalf("lebih dari satu item aktif: %q dan %q", aktifHref, item.Href)
					}
					aktifHref = item.Href
				}
			}
			if aktifHref != tc.hrefAktif {
				t.Fatalf("aktif = %q, harap %q", aktifHref, tc.hrefAktif)
			}
		})
	}

	t.Run("grup berurutan tanpa pecah", func(t *testing.T) {
		for _, peran := range []auth.Peran{auth.PeranAdmin, auth.PeranGuru} {
			terlihat := map[string]bool{}
			sebelum := "\x00"
			for _, item := range halaman.MenuUntuk(peran, "/") {
				if item.Grup != sebelum {
					if terlihat[item.Grup] {
						t.Fatalf("%s: grup %q terpecah", peran, item.Grup)
					}
					terlihat[item.Grup] = true
					sebelum = item.Grup
				}
			}
		}
	})

	t.Run("cocok terpanjang tanpa pengecualian", func(t *testing.T) {
		menu := []halaman.ItemMenu{
			{Label: "A", Href: "/a"},
			{Label: "AB", Href: "/a/b"},
		}
		got := halaman.PilihMenuUntuk(menu, "/a/b/c")
		if got[0].Aktif || !got[1].Aktif {
			t.Fatalf("harap hanya /a/b aktif, dapat %+v", got)
		}
	})
}

func TestLogin_Get(t *testing.T) {
	penyimpan := &penyimpanPalsu{
		sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 1, Nama: "Admin", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 2, Nama: "Guru", Peran: auth.PeranGuru},
			"tok-siswa": {ID: 3, Nama: "Siswa", Peran: auth.PeranSiswa},
		},
	}
	h := siapkanRouter(t, halaman.Deps{Penyimpan: penyimpan})

	t.Run("root menampilkan portal", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET / = %d, harap 200", rec.Code)
		}
		for _, href := range []string{`href="/siswa/login"`, `href="/login"`} {
			if !strings.Contains(rec.Body.String(), href) {
				t.Fatalf("jalur masuk tidak ada: %s", href)
			}
		}
	})

	t.Run("belum login 200 dengan field", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/login", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /login = %d, harap 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, `name="username"`) || !strings.Contains(body, `name="sandi"`) {
			t.Fatalf("form login tidak memiliki field username/sandi")
		}
	})

	for _, tc := range []struct {
		nama   string
		token  string
		status int
		tujuan string
	}{
		{"sudah login admin", "tok-admin", http.StatusSeeOther, "/admin"},
		{"sudah login guru", "tok-guru", http.StatusSeeOther, "/guru"},
		{"sudah login siswa tetap tampilkan form", "tok-siswa", http.StatusOK, ""},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/login", nil)
			req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: tc.token})
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("status = %d, harap %d", rec.Code, tc.status)
			}
			if tc.tujuan != "" && rec.Header().Get("Location") != tc.tujuan {
				t.Fatalf("Location = %q, harap %q", rec.Header().Get("Location"), tc.tujuan)
			}
		})
	}
}

func TestLogin_PostSukses(t *testing.T) {
	h := siapkanRouter(t, halaman.Deps{
		Masuk: func(_ context.Context, in auth.MasukStafInput) (auth.SesiTerbit, auth.Peran, error) {
			if in.Username == "guru1" {
				return auth.SesiTerbit{Token: "sesi-guru", Kedaluwarsa: time.Now().Add(time.Hour)}, auth.PeranGuru, nil
			}
			return auth.SesiTerbit{Token: "sesi-admin", Kedaluwarsa: time.Now().Add(time.Hour)}, auth.PeranAdmin, nil
		},
	})

	for _, tc := range []struct {
		user, token, tujuan string
	}{
		{"admin1", "sesi-admin", "/admin"},
		{"guru1", "sesi-guru", "/guru"},
	} {
		form := url.Values{"username": {tc.user}, "sandi": {"rahasia"}}
		req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != tc.tujuan {
			t.Fatalf("%s: status=%d loc=%q", tc.user, rec.Code, rec.Header().Get("Location"))
		}
		var ketemu bool
		for _, c := range rec.Result().Cookies() {
			if c.Name == auth.NamaCookie {
				ketemu = true
				if c.Value != tc.token || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode {
					t.Fatalf("cookie tidak sesuai: %+v", c)
				}
			}
		}
		if !ketemu {
			t.Fatalf("cookie %s tidak diterbitkan", auth.NamaCookie)
		}
	}
}

func TestLogin_PostGagalDanNonaktif(t *testing.T) {
	for _, tc := range []struct {
		nama string
		err  error
	}{
		{"kredensial salah", auth.ErrKredensialSalah},
		{"akun nonaktif", auth.ErrAkunNonaktif},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			h := siapkanRouter(t, halaman.Deps{
				Masuk: func(_ context.Context, _ auth.MasukStafInput) (auth.SesiTerbit, auth.Peran, error) {
					return auth.SesiTerbit{}, "", tc.err
				},
			})
			form := url.Values{"username": {"budi.staf"}, "sandi": {"SandiRahasia99"}}
			req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, harap 401", rec.Code)
			}
			body := rec.Body.String()
			if !strings.Contains(body, "Username atau kata sandi salah") {
				t.Fatalf("pesan galat tunggal tidak ditemukan di body")
			}
			if !strings.Contains(body, "budi.staf") {
				t.Fatalf("username tidak diisi ulang")
			}
			if strings.Contains(body, "SandiRahasia99") {
				t.Fatalf("sandi bocor ke HTML respons")
			}
		})
	}
}

func TestLogin_Terbatas(t *testing.T) {
	h := siapkanRouter(t, halaman.Deps{
		Masuk: func(_ context.Context, _ auth.MasukStafInput) (auth.SesiTerbit, auth.Peran, error) {
			return auth.SesiTerbit{}, "", &auth.GalatTunggu{Sisa: 61*time.Second + 200*time.Millisecond}
		},
	})
	form := url.Values{"username": {"admin"}, "sandi": {"x"}}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, harap 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") != "62" {
		t.Fatalf("Retry-After = %q, harap 62", rec.Header().Get("Retry-After"))
	}
	if !strings.Contains(rec.Body.String(), "Terlalu banyak percobaan. Coba lagi dalam 62 detik.") {
		t.Fatalf("pesan 429 tidak sesuai: %s", rec.Body.String())
	}
}

func TestLogout(t *testing.T) {
	penyimpan := &penyimpanPalsu{}
	h := siapkanRouter(t, halaman.Deps{Penyimpan: penyimpan})

	t.Run("dengan cookie", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/logout", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-hapus"})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
			t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
		}
		if len(penyimpan.dihapus) != 1 || penyimpan.dihapus[0] != "tok-hapus" {
			t.Fatalf("Penyimpan.Hapus dipanggil dengan %v", penyimpan.dihapus)
		}
		var dihapus bool
		for _, c := range rec.Result().Cookies() {
			if c.Name == auth.NamaCookie && c.MaxAge < 0 {
				dihapus = true
			}
		}
		if !dihapus {
			t.Fatal("cookie tidak dihapus")
		}
	})

	t.Run("tanpa cookie tetap 303", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/logout", nil))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
			t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
		}
	})
}

func TestBeranda_Peran(t *testing.T) {
	kini := time.Date(2026, 12, 8, 9, 0, 0, 0, time.FixedZone("WIB", 7*3600))
	penyimpan := &penyimpanPalsu{
		sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 1, Nama: "Admin Uji", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 2, Nama: "Guru Uji", Peran: auth.PeranGuru},
		},
	}

	daftarUjian := []ujian.Ujian{
		{ID: 1, Judul: "Ujian Sedang Jalan", Mulai: kini.Add(-30 * time.Minute), Selesai: kini.Add(30 * time.Minute)},
		{ID: 2, Judul: "Ujian Belum Mulai", Mulai: kini.Add(1 * time.Hour), Selesai: kini.Add(2 * time.Hour)},
		{ID: 3, Judul: "Ujian Sudah Selesai", Mulai: kini.Add(-2 * time.Hour), Selesai: kini.Add(-1 * time.Hour)},
	}

	h := siapkanRouter(t, halaman.Deps{
		Penyimpan: penyimpan,
		Ujian:     &ujianPalsu{daftar: daftarUjian},
		Jam:       func() time.Time { return kini },
	})

	t.Run("tanpa login redirect /login", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin", nil))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
			t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
		}
	})

	t.Run("guru ke /admin 403 HTML", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/admin", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-guru"})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status=%d, harap 403", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
			t.Fatalf("Content-Type=%q, harap text/html", ct)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Akses ditolak") || !strings.Contains(body, `href="/"`) {
			t.Fatalf("isi halaman 403 tidak sesuai: %s", body)
		}
	})

	t.Run("admin ke /guru 403 HTML", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/guru", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-admin"})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status=%d, harap 403", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
			t.Fatalf("Content-Type=%q, harap text/html", ct)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Akses ditolak") || !strings.Contains(body, `href="/"`) {
			t.Fatalf("isi halaman 403 tidak sesuai: %s", body)
		}
	})

	t.Run("admin melihat ujian berlangsung saja", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/admin", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-admin"})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Ujian Sedang Jalan") {
			t.Fatalf("ujian berlangsung tidak tampil")
		}
		if !strings.Contains(body, `/admin/ujian/1/monitor`) || !strings.Contains(body, "Monitor") {
			t.Fatalf("tautan Monitor admin tidak ditemukan")
		}
		bagian := potongBagian(t, body, `id="judul-berlangsung"`)
		if strings.Contains(bagian, "Ujian Belum Mulai") || strings.Contains(bagian, "Ujian Sudah Selesai") {
			t.Fatalf("ujian tidak berlangsung ikut tampil di tabel berlangsung")
		}
	})

	t.Run("guru melihat beranda guru dengan tautan Monitor dan state kosong", func(t *testing.T) {
		reqAda := httptest.NewRequest(http.MethodGet, "/guru", nil)
		reqAda.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-guru"})
		recAda := httptest.NewRecorder()
		h.ServeHTTP(recAda, reqAda)
		if recAda.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", recAda.Code)
		}
		if !strings.Contains(recAda.Body.String(), `/guru/ujian/1/monitor`) || !strings.Contains(recAda.Body.String(), "Monitor") {
			t.Fatalf("tautan Monitor guru tidak ditemukan")
		}

		hKosong := siapkanRouter(t, halaman.Deps{
			Penyimpan: penyimpan,
			Ujian:     &ujianPalsu{daftar: nil},
			Jam:       func() time.Time { return kini },
		})
		req := httptest.NewRequest(http.MethodGet, "/guru", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-guru"})
		rec := httptest.NewRecorder()
		hKosong.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "Belum ada ujian yang berlangsung.") {
			t.Fatalf("state kosong tidak ditemukan")
		}
	})

	t.Run("galat daftar ujian tetap ditangani", func(t *testing.T) {
		hGalat := siapkanRouter(t, halaman.Deps{
			Penyimpan: penyimpan,
			Ujian:     &ujianPalsu{err: errors.New("db putus")},
			Jam:       func() time.Time { return kini },
		})
		req := httptest.NewRequest(http.MethodGet, "/admin", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-admin"})
		rec := httptest.NewRecorder()
		hGalat.ServeHTTP(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status=%d, harap 500", rec.Code)
		}
	})
}

// potongBagian mengembalikan isi body dari penanda sampai </section> berikutnya.
func potongBagian(t *testing.T, body, penanda string) string {
	t.Helper()
	i := strings.Index(body, penanda)
	if i < 0 {
		t.Fatalf("penanda %q tidak ditemukan", penanda)
	}
	sisa := body[i:]
	if j := strings.Index(sisa, "</section>"); j >= 0 {
		return sisa[:j]
	}
	return sisa
}

func TestBeranda_Lengkap(t *testing.T) {
	kini := time.Date(2026, 12, 8, 9, 0, 0, 0, time.FixedZone("WIB", 7*3600))
	penyimpan := &penyimpanPalsu{
		sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 1, Nama: "Admin Uji", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 2, Nama: "Guru Uji", Peran: auth.PeranGuru},
		},
	}
	daftar := []ujian.Ujian{
		{ID: 1, Judul: "Ujian Sedang Jalan", MapelID: 7, Mulai: kini.Add(-30 * time.Minute), Selesai: kini.Add(30 * time.Minute)},
		{ID: 2, Judul: "Ujian Besok", MapelID: 7, Mulai: kini.Add(24 * time.Hour), Selesai: kini.Add(26 * time.Hour)},
		{ID: 3, Judul: "Ujian Kemarin", MapelID: 7, Mulai: kini.Add(-26 * time.Hour), Selesai: kini.Add(-24 * time.Hour)},
		{ID: 4, Judul: "Ujian Bulan Depan", MapelID: 7, Mulai: kini.Add(30 * 24 * time.Hour), Selesai: kini.Add(30*24*time.Hour + time.Hour)},
		{ID: 5, Judul: "Ujian Nanti Siang", MapelID: 7, Mulai: kini.Add(3 * time.Hour), Selesai: kini.Add(4 * time.Hour)},
	}
	deps := halaman.Deps{
		Penyimpan: penyimpan,
		Ujian:     &ujianPalsu{daftar: daftar},
		Jam:       func() time.Time { return kini },
		Mapel:     &mapelPalsu{daftar: []master.Mapel{{ID: 7, Kode: "MTK", Nama: "Matematika Wajib"}}},
		Kelas:     &kelasPalsu{daftar: []master.Kelas{{ID: 1, Nama: "X-1"}, {ID: 2, Nama: "X-2"}, {ID: 3, Nama: "X-3"}}},
		Guru:      &guruPalsu{daftar: []master.Guru{{ID: 2, Nama: "Guru Uji"}, {ID: 9, Nama: "Guru Lain"}}},
		Siswa:     &siswaPalsu{halaman: master.HalamanSiswa{Total: 345}},
	}
	h := siapkanRouter(t, deps)

	ambil := func(t *testing.T, path, tok string) string {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: tok})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200: %s", rec.Code, rec.Body.String())
		}
		return rec.Body.String()
	}

	t.Run("admin: jadwal mendatang urut dan baru selesai", func(t *testing.T) {
		body := ambil(t, "/admin", "tok-admin")
		mendatang := potongBagian(t, body, `id="judul-mendatang"`)
		iSiang, iBesok := strings.Index(mendatang, "Ujian Nanti Siang"), strings.Index(mendatang, "Ujian Besok")
		if iSiang < 0 || iBesok < 0 || iSiang > iBesok {
			t.Fatalf("jadwal mendatang tidak urut naik: %s", mendatang)
		}
		if !strings.Contains(mendatang, "Ujian Bulan Depan") {
			t.Fatalf("ujian mendatang di luar 7 hari tetap tampil di daftar jadwal")
		}
		if strings.Contains(mendatang, "Ujian Kemarin") || strings.Contains(mendatang, "Ujian Sedang Jalan") {
			t.Fatalf("jadwal mendatang memuat ujian yang bukan mendatang")
		}
		if !strings.Contains(mendatang, `/admin/ujian/2/soal`) {
			t.Fatalf("tautan soal ujian mendatang tidak ada")
		}
		selesai := potongBagian(t, body, `id="judul-selesai"`)
		if !strings.Contains(selesai, "Ujian Kemarin") || !strings.Contains(selesai, `/admin/ujian/3/rekap`) {
			t.Fatalf("ujian baru selesai atau tautan rekap tidak tampil: %s", selesai)
		}
		if strings.Contains(selesai, "Ujian Besok") {
			t.Fatalf("ujian mendatang masuk daftar selesai")
		}
		if !strings.Contains(body, "Matematika Wajib") {
			t.Fatalf("nama mapel tidak tampil")
		}
	})

	t.Run("admin: ringkasan angka dan data master", func(t *testing.T) {
		body := ambil(t, "/admin", "tok-admin")
		ringkas := potongBagian(t, body, `aria-label="Ringkasan"`)
		// berlangsung 1, hari ini 2 (jalan + nanti siang); 7 hari ke depan 2 (nanti siang + besok).
		for _, harap := range []string{`data-angka="berlangsung">1<`, `data-angka="hari-ini">2<`, `href="/admin/pemantauan"`, `href="/admin/pelanggaran"`} {
			if !strings.Contains(ringkas, harap) {
				t.Fatalf("ringkasan tidak memuat %s: %s", harap, ringkas)
			}
		}
		bagMaster := potongBagian(t, body, `aria-label="Data master"`)
		for _, harap := range []string{`data-angka="siswa">345<`, `data-angka="kelas">3<`, `href="/admin/guru"`, `href="/admin/mapel"`} {
			if !strings.Contains(bagMaster, harap) {
				t.Fatalf("ubin data master tidak memuat %s: %s", harap, bagMaster)
			}
		}
		if !strings.Contains(body, `data-angka="pekan-grafik">2<`) {
			t.Fatalf("jumlah ujian 7 hari ke depan pada grafik tidak 2")
		}
		for _, harap := range []string{`data-angka="guru">2<`, `data-angka="mapel">1<`, `href="/admin/siswa"`, `href="/admin/ujian?tambah=1"`} {
			if !strings.Contains(bagMaster, harap) && !strings.Contains(body, harap) {
				t.Fatalf("data master/aksi tidak memuat %s", harap)
			}
		}
	})

	t.Run("admin: grafik siswa per kelas dan jadwal 7 hari", func(t *testing.T) {
		d := deps
		d.Kelas = &kelasPalsu{daftar: []master.Kelas{{ID: 1, Nama: "X-1", JumlahSiswa: 40}, {ID: 2, Nama: "X-2", JumlahSiswa: 10}, {ID: 3, Nama: "X-3"}}}
		hK := siapkanRouter(t, d)
		req := httptest.NewRequest(http.MethodGet, "/admin", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-admin"})
		rec := httptest.NewRecorder()
		hK.ServeHTTP(rec, req)
		grafik := potongBagian(t, rec.Body.String(), `id="judul-grafik-kelas"`)
		for _, harap := range []string{`title="X-1: 40 siswa"`, `width="100%"`, `width="25%"`, `title="X-3: 0 siswa"`, `width="0%"`} {
			if !strings.Contains(grafik, harap) {
				t.Fatalf("grafik kelas tidak memuat %s: %s", harap, grafik)
			}
		}
		jadwal := potongBagian(t, rec.Body.String(), `id="judul-grafik-jadwal"`)
		// Hari ini 2 ujian (maks -> 100%), besok 1 (50%), sisanya 0.
		for _, harap := range []string{`title="Hari ini, 8 Des: 2 ujian"`, `y="0%" height="100%"`, `title="Rab, 9 Des: 1 ujian"`, `y="50%" height="50%"`} {
			if !strings.Contains(jadwal, harap) {
				t.Fatalf("grafik jadwal tidak memuat %s: %s", harap, jadwal)
			}
		}
		if strings.Count(jadwal, "<li") != 7 {
			t.Fatalf("grafik jadwal harus 7 kolom")
		}
	})

	t.Run("guru: tanpa data master, tautan memakai awalan /guru", func(t *testing.T) {
		body := ambil(t, "/guru", "tok-guru")
		if strings.Contains(body, `aria-label="Data master"`) || strings.Contains(body, `id="judul-grafik-kelas"`) || strings.Contains(body, `data-angka="siswa"`) {
			t.Fatalf("guru tidak boleh melihat data master atau grafik kelas")
		}
		if !strings.Contains(body, `data-angka="pekan-grafik">2<`) {
			t.Fatalf("beranda guru tidak memuat 7 hari ke depan = 2")
		}
		if strings.Contains(body, `/admin/pemantauan`) || strings.Contains(body, `/admin/pelanggaran`) || strings.Contains(body, `/admin/log`) {
			t.Fatalf("beranda guru memuat tautan pemantauan admin")
		}
		if !strings.Contains(body, `/guru/ujian/3/rekap`) || !strings.Contains(body, `/guru/ujian/2/soal`) {
			t.Fatalf("tautan guru tidak memakai awalan /guru")
		}
		if strings.Contains(body, `/admin/ujian`) {
			t.Fatalf("beranda guru memuat tautan admin")
		}
	})

	t.Run("galat data master tidak menjatuhkan beranda", func(t *testing.T) {
		d := deps
		d.Siswa = &siswaPalsu{errDaftar: errors.New("db putus")}
		d.Mapel = &mapelPalsu{errDaftar: errors.New("db putus")}
		hG := siapkanRouter(t, d)
		req := httptest.NewRequest(http.MethodGet, "/admin", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-admin"})
		rec := httptest.NewRecorder()
		hG.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), `data-angka="siswa">–<`) {
			t.Fatalf("angka siswa yang gagal dimuat harus tampil sebagai tanda pisah")
		}
	})
}

func TestLogin_CSRF(t *testing.T) {
	h := siapkanRouter(t, halaman.Deps{})
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader("username=a&sandi=b"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("CSRF cross-site status=%d, harap 403", rec.Code)
	}
}

func TestRoot_Peran(t *testing.T) {
	penyimpan := &penyimpanPalsu{
		sesiByToken: map[string]auth.Pelaku{
			"tok-admin":   {ID: 1, Nama: "Admin", Peran: auth.PeranAdmin},
			"tok-guru":    {ID: 2, Nama: "Guru", Peran: auth.PeranGuru},
			"tok-siswa":   {ID: 3, Nama: "Siswa", Peran: auth.PeranSiswa},
			"tok-lainnya": {ID: 4, Nama: "Lain", Peran: auth.Peran("tamu")},
		},
	}
	h := siapkanRouter(t, halaman.Deps{Penyimpan: penyimpan})

	kasus := []struct {
		nama   string
		token  string
		tujuan string
	}{

		{"admin", "tok-admin", "/admin"},
		{"guru", "tok-guru", "/guru"},
		{"siswa", "tok-siswa", "/siswa"},
		{"peran tak dikenal", "tok-lainnya", "/login"},
	}

	for _, tc := range kasus {
		t.Run(tc.nama, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.token != "" {
				req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: tc.token})
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusSeeOther {
				t.Fatalf("status = %d, harap 303", rec.Code)
			}
			if loc := rec.Header().Get("Location"); loc != tc.tujuan {
				t.Fatalf("Location = %q, harap %q", loc, tc.tujuan)
			}
		})
	}

	t.Run("siswa buka /admin 403 lalu GET / ke /siswa", func(t *testing.T) {
		reqAdmin := httptest.NewRequest(http.MethodGet, "/admin", nil)
		reqAdmin.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-siswa"})
		recAdmin := httptest.NewRecorder()
		h.ServeHTTP(recAdmin, reqAdmin)
		if recAdmin.Code != http.StatusForbidden {
			t.Fatalf("GET /admin status = %d, harap 403", recAdmin.Code)
		}

		reqRoot := httptest.NewRequest(http.MethodGet, "/", nil)
		reqRoot.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-siswa"})
		recRoot := httptest.NewRecorder()
		h.ServeHTTP(recRoot, reqRoot)
		if recRoot.Code != http.StatusSeeOther || recRoot.Header().Get("Location") != "/siswa" {
			t.Fatalf("GET / status = %d loc = %q, harap 303 /siswa", recRoot.Code, recRoot.Header().Get("Location"))
		}
	})
}

type eksekutorPalsu struct {
	query []string
	args  [][]any
}

func (e *eksekutorPalsu) ExecContext(_ context.Context, q string, a ...any) (sql.Result, error) {
	e.query = append(e.query, q)
	e.args = append(e.args, a)
	return nil, nil
}

func TestLogout_MencatatAktivitas(t *testing.T) {
	ex := &eksekutorPalsu{}
	penyimpan := &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
		"tok-staf": {ID: 7, Peran: auth.PeranGuru, Nama: "Bu Guru", SesiID: 3},
	}}
	h := siapkanRouter(t, halaman.Deps{Penyimpan: penyimpan, Aktivitas: ex})

	req := httptest.NewRequest(http.MethodPost, "/logout", nil)
	req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-staf"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d", rec.Code)
	}
	if len(ex.args) != 1 || ex.args[0][1] != "logout" {
		t.Fatalf("log logout tidak tercatat: %v", ex.args)
	}

	// tanpa sesi login: tidak ada baris log
	ex2 := &eksekutorPalsu{}
	h2 := siapkanRouter(t, halaman.Deps{Aktivitas: ex2})
	h2.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/logout", nil))
	if len(ex2.args) != 0 {
		t.Fatalf("logout anonim tidak boleh mencatat: %v", ex2.args)
	}
}
