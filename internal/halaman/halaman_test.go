package halaman_test

import (
	"context"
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
		{"admin beranda pas", auth.PeranAdmin, "/admin", 7, "/admin"},
		{"admin kelas pas", auth.PeranAdmin, "/admin/kelas", 7, "/admin/kelas"},
		{"admin kelas subrute", auth.PeranAdmin, "/admin/kelas/5", 7, "/admin/kelas"},
		{"admin kelasx tidak aktif", auth.PeranAdmin, "/admin/kelasx", 7, "/admin"},
		{"admin siswa pas", auth.PeranAdmin, "/admin/siswa", 7, "/admin/siswa"},
		{"admin siswa subrute", auth.PeranAdmin, "/admin/siswa/x", 7, "/admin/siswa"},
		{"admin guru pas", auth.PeranAdmin, "/admin/guru", 7, "/admin/guru"},
		{"admin guru subrute", auth.PeranAdmin, "/admin/guru/5", 7, "/admin/guru"},
		{"admin mapel pas", auth.PeranAdmin, "/admin/mapel", 7, "/admin/mapel"},
		{"admin mapel subrute", auth.PeranAdmin, "/admin/mapel/5", 7, "/admin/mapel"},
		{"admin pengaturan pas", auth.PeranAdmin, "/admin/pengaturan", 7, "/admin/pengaturan"},
		{"admin ujian pas", auth.PeranAdmin, "/admin/ujian", 7, "/admin/ujian"},
		{"admin ujian monitor subrute", auth.PeranAdmin, "/admin/ujian/4/monitor", 7, "/admin/ujian"},
		{"guru ujian subrute", auth.PeranGuru, "/guru/ujian/4/monitor", 2, "/guru/ujian"},
		{"admin prefiks bukan segmen", auth.PeranAdmin, "/adminx", 7, ""},
		{"guru beranda pas", auth.PeranGuru, "/guru", 2, "/guru"},
		{"guru prefiks bukan segmen", auth.PeranGuru, "/gurux", 2, ""},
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

	t.Run("root redirect ke /login", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
			t.Fatalf("GET / = %d loc=%q", rec.Code, rec.Header().Get("Location"))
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
		if !strings.Contains(body, `/admin/ujian/1/monitor`) || !strings.Contains(body, "Pantau") {
			t.Fatalf("tautan Pantau admin tidak ditemukan")
		}
		if strings.Contains(body, "Ujian Belum Mulai") || strings.Contains(body, "Ujian Sudah Selesai") {
			t.Fatalf("ujian tidak berlangsung ikut tampil di tabel berlangsung")
		}
	})

	t.Run("guru melihat beranda guru dengan tautan Pantau dan state kosong", func(t *testing.T) {
		reqAda := httptest.NewRequest(http.MethodGet, "/guru", nil)
		reqAda.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-guru"})
		recAda := httptest.NewRecorder()
		h.ServeHTTP(recAda, reqAda)
		if recAda.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", recAda.Code)
		}
		if !strings.Contains(recAda.Body.String(), `/guru/ujian/1/monitor`) || !strings.Contains(recAda.Body.String(), "Pantau") {
			t.Fatalf("tautan Pantau guru tidak ditemukan")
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
		{"tanpa pelaku", "", "/login"},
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
