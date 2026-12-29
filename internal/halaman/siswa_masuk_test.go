package halaman_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
)

func TestSiswaLogin_Get(t *testing.T) {
	penyimpan := &penyimpanPalsu{
		sesiByToken: map[string]auth.Pelaku{
			"tok-siswa": {ID: 10, Nama: "Siswa Uji", Peran: auth.PeranSiswa},
			"tok-admin": {ID: 1, Nama: "Admin Uji", Peran: auth.PeranAdmin},
		},
	}
	h := siapkanRouter(t, halaman.Deps{Penyimpan: penyimpan})

	t.Run("belum login 200 dengan NIS dan PIN", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/siswa/login", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, `name="nis"`) || !strings.Contains(body, `name="pin"`) {
			t.Fatal("field nis/pin tidak ditemukan")
		}
	})

	t.Run("sudah login siswa 303 /siswa", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/siswa/login", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-siswa"})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/siswa" {
			t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
		}
	})

	t.Run("staf tetap melihat form login siswa", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/siswa/login", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-admin"})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
	})

	t.Run("APK: GET / dan /login diarahkan ke /siswa/login", func(t *testing.T) {
		uaAPK := "Mozilla/5.0 (Linux; Android 14) CBTGoUjian/1.2.0"
		for _, path := range []string{"/", "/login"} {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.Header.Set("User-Agent", uaAPK)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/siswa/login" {
				t.Fatalf("APK GET %s = %d loc=%q, harap 303 /siswa/login", path, rec.Code, rec.Header().Get("Location"))
			}
		}
	})

	t.Run("APK: /siswa/login menyembunyikan tautan guru dan halaman depan", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/siswa/login", nil)
		req.Header.Set("User-Agent", "Mozilla/5.0 (Linux; Android 14) CBTGoUjian/1.2.0")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
		body := rec.Body.String()
		if strings.Contains(body, `href="/login"`) {
			t.Fatal("APK tidak boleh menampilkan tautan login guru/admin")
		}
		if strings.Contains(body, `publik-kembali`) {
			t.Fatal("APK tidak boleh menampilkan tombol kembali ke halaman depan")
		}
		if strings.Contains(body, `href="/"`) || strings.Contains(body, "ke halaman depan") {
			t.Fatal("APK tidak boleh menampilkan tautan atau label ke halaman depan")
		}
	})

	t.Run("browser biasa tetap menampilkan tautan guru dan halaman depan", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/siswa/login", nil))
		body := rec.Body.String()
		if !strings.Contains(body, `href="/login"`) || !strings.Contains(body, `publik-kembali`) {
			t.Fatal("browser biasa harus tetap menampilkan tautan login guru dan halaman depan")
		}
	})
}

func TestSiswaLogin_PostDanLogout(t *testing.T) {
	t.Run("sukses 303 /siswa + cookie + IP + TokenLama", func(t *testing.T) {
		var gotIn auth.MasukSiswaInput
		h := siapkanRouter(t, halaman.Deps{
			MasukSiswa: func(_ context.Context, in auth.MasukSiswaInput) (auth.SesiTerbit, error) {
				gotIn = in
				return auth.SesiTerbit{Token: "sesi-siswa-1", Kedaluwarsa: time.Now().Add(time.Hour)}, nil
			},
		})
		form := url.Values{"nis": {"3026"}, "pin": {"123456"}}
		req := httptest.NewRequest(http.MethodPost, "/siswa/login", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.RemoteAddr = "192.168.1.10:54321"
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-lama"})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/siswa" {
			t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
		}
		if gotIn.IP != "192.168.1.10" || gotIn.TokenLama != "tok-lama" {
			t.Fatalf("IP/TokenLama salah: %+v", gotIn)
		}
		var ketemu bool
		for _, c := range rec.Result().Cookies() {
			if c.Name == auth.NamaCookie && c.Value == "sesi-siswa-1" && c.HttpOnly && c.SameSite == http.SameSiteLaxMode {
				ketemu = true
			}
		}
		if !ketemu {
			t.Fatal("cookie sesi siswa tidak valid")
		}
	})

	for _, tc := range []struct {
		nama string
		err  error
	}{
		{"kredensial salah", auth.ErrKredensialSalah},
		{"akun nonaktif", auth.ErrAkunNonaktif},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			h := siapkanRouter(t, halaman.Deps{
				MasukSiswa: func(_ context.Context, _ auth.MasukSiswaInput) (auth.SesiTerbit, error) {
					return auth.SesiTerbit{}, tc.err
				},
			})
			form := url.Values{"nis": {"3026"}, "pin": {"998877"}}
			req := httptest.NewRequest(http.MethodPost, "/siswa/login", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status=%d, harap 401", rec.Code)
			}
			body := rec.Body.String()
			if !strings.Contains(body, "Nomor peserta atau PIN salah.") || !strings.Contains(body, `value="3026"`) || strings.Contains(body, "998877") {
				t.Fatalf("respons gagal tidak sesuai: %s", body)
			}
		})
	}

	t.Run("GalatTunggu -> 429 + Retry-After", func(t *testing.T) {
		h := siapkanRouter(t, halaman.Deps{
			MasukSiswa: func(_ context.Context, _ auth.MasukSiswaInput) (auth.SesiTerbit, error) {
				return auth.SesiTerbit{}, &auth.GalatTunggu{Sisa: 14*time.Second + 100*time.Millisecond}
			},
		})
		form := url.Values{"nis": {"3026"}, "pin": {"123456"}}
		req := httptest.NewRequest(http.MethodPost, "/siswa/login", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") != "15" {
			t.Fatalf("status=%d retry=%q", rec.Code, rec.Header().Get("Retry-After"))
		}
		if !strings.Contains(rec.Body.String(), "Terlalu banyak percobaan. Coba lagi dalam 15 detik.") {
			t.Fatalf("pesan 429 salah")
		}
	})

	t.Run("logout siswa -> 303 /siswa/login", func(t *testing.T) {
		penyimpan := &penyimpanPalsu{
			sesiByToken: map[string]auth.Pelaku{
				"tok-siswa": {ID: 10, Nama: "Siswa Uji", Peran: auth.PeranSiswa},
			},
		}
		h := siapkanRouter(t, halaman.Deps{Penyimpan: penyimpan})
		req := httptest.NewRequest(http.MethodPost, "/logout", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-siswa"})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/siswa/login" {
			t.Fatalf("logout siswa status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
		}
	})

	t.Run("CSRF cross-site login siswa -> 403", func(t *testing.T) {
		h := siapkanRouter(t, halaman.Deps{})
		req := httptest.NewRequest(http.MethodPost, "/siswa/login", strings.NewReader("nis=1&pin=123456"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status=%d, harap 403", rec.Code)
		}
	})
}
