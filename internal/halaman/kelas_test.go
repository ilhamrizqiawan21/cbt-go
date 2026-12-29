package halaman_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/master"
)

type kelasPalsu struct {
	daftar    []master.Kelas
	errDaftar error
	ambil     map[uint64]master.Kelas
	errAmbil  error
	errBuat   error
	errUbah   error
	errHapus  error

	panggilBuat    bool
	panggilUbah    bool
	panggilHapus   bool
	lastPelakuID   uint64
	lastID         uint64
	lastNama       string
	lastTingkat    int
	lastKonfirmasi string
}

func (k *kelasPalsu) DaftarKelas(_ context.Context) ([]master.Kelas, error) {
	return k.daftar, k.errDaftar
}

func (k *kelasPalsu) AmbilKelas(_ context.Context, id uint64) (master.Kelas, error) {
	if k.errAmbil != nil {
		return master.Kelas{}, k.errAmbil
	}
	if v, ok := k.ambil[id]; ok {
		return v, nil
	}
	return master.Kelas{}, master.ErrKelasTidakAda
}

func (k *kelasPalsu) BuatKelas(_ context.Context, pelakuID uint64, nama string, tingkat int) (master.Kelas, error) {
	k.panggilBuat = true
	k.lastPelakuID = pelakuID
	k.lastNama = nama
	k.lastTingkat = tingkat
	if k.errBuat != nil {
		return master.Kelas{}, k.errBuat
	}
	return master.Kelas{ID: 10, Nama: nama, Tingkat: tingkat}, nil
}

func (k *kelasPalsu) UbahKelas(_ context.Context, pelakuID, id uint64, nama string, tingkat int) (master.Kelas, error) {
	k.panggilUbah = true
	k.lastPelakuID = pelakuID
	k.lastID = id
	k.lastNama = nama
	k.lastTingkat = tingkat
	if k.errUbah != nil {
		return master.Kelas{}, k.errUbah
	}
	return master.Kelas{ID: id, Nama: nama, Tingkat: tingkat}, nil
}

func (k *kelasPalsu) HapusKelas(_ context.Context, pelakuID, id uint64) error {
	k.panggilHapus = true
	k.lastPelakuID = pelakuID
	k.lastID = id
	return k.errHapus
}

func (k *kelasPalsu) HapusKelasBesertaSiswa(_ context.Context, pelakuID, id uint64, konfirmasiNama string) error {
	k.panggilHapus = true
	k.lastPelakuID = pelakuID
	k.lastID = id
	k.lastKonfirmasi = konfirmasiNama
	return k.errHapus
}

func siapkanRouterKelas(t *testing.T, kp halaman.PengelolaKelas) http.Handler {
	t.Helper()
	penyimpan := &penyimpanPalsu{
		sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 77, Nama: "Admin Uji", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 88, Nama: "Guru Uji", Peran: auth.PeranGuru},
		},
	}
	return siapkanRouter(t, halaman.Deps{
		Penyimpan: penyimpan,
		Kelas:     kp,
	})
}

func reqAdmin(method, target string, body string) *http.Request {
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, target, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req = httptest.NewRequest(method, target, nil)
	}
	req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-admin"})
	return req
}

func TestKelas_AksesDanEscape(t *testing.T) {
	kp := &kelasPalsu{
		daftar: []master.Kelas{
			{ID: 1, Nama: "<b>8A</b>", Tingkat: 8, JumlahSiswa: 30},
		},
	}
	h := siapkanRouterKelas(t, kp)

	t.Run("tanpa login redirect /login", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/kelas", nil))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
			t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
		}
	})

	t.Run("guru ditolak 403 HTML", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/admin/kelas", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-guru"})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status=%d, harap 403", rec.Code)
		}
		if !strings.Contains(rec.Header().Get("Content-Type"), "text/html") || !strings.Contains(rec.Body.String(), "Akses ditolak") {
			t.Fatalf("bukan 403 HTML: %s", rec.Body.String())
		}
	})

	t.Run("admin 200 dengan nama kelas ter-escape", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/kelas", ""))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
		body := rec.Body.String()
		if strings.Contains(body, "<b>8A</b>") {
			t.Fatalf("nama kelas tidak di-escape: %s", body)
		}
		if !strings.Contains(body, "&lt;b&gt;8A&lt;/b&gt;") {
			t.Fatalf("nama kelas ter-escape tidak ditemukan")
		}
	})
}

func TestKelas_DaftarKosong(t *testing.T) {
	h := siapkanRouterKelas(t, &kelasPalsu{})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/kelas", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d, harap 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Belum ada kelas. Tambahkan kelas sebelum menambah siswa.") {
		t.Fatalf("teks state kosong tidak ditemukan")
	}
	if !strings.Contains(body, `data-buka-dialog="dlg-kelas-form"`) || !strings.Contains(body, `data-mode="tambah"`) {
		t.Fatalf("pemicu tambah kelas tidak ditemukan")
	}
}

func TestKelas_DialogQuery(t *testing.T) {
	kp := &kelasPalsu{
		ambil: map[uint64]master.Kelas{
			5: {ID: 5, Nama: "8B", Tingkat: 8},
		},
	}
	h := siapkanRouterKelas(t, kp)

	t.Run("tambah=1", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/kelas?tambah=1", ""))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, `open data-buka-otomatis`) {
			t.Fatalf("dialog form tidak punya atribut open dan data-buka-otomatis")
		}
		if !strings.Contains(body, `href="/admin"`) || !strings.Contains(body, `<span aria-current="page">Kelas</span>`) {
			t.Fatalf("remah harus memuat Beranda bertaut dan Kelas aktif")
		}
	})

	t.Run("ubah=5 terisi nilai", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/kelas?ubah=5", ""))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "data-buka-otomatis") || !strings.Contains(body, `value="8B"`) {
			t.Fatalf("dialog ubah tidak terisi nilai kelas")
		}
	})

	for _, target := range []string{"/admin/kelas?ubah=999", "/admin/kelas?hapus=999", "/admin/kelas?ubah=abc"} {
		t.Run("404 "+target, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, reqAdmin(http.MethodGet, target, ""))
			if rec.Code != http.StatusNotFound {
				t.Fatalf("%s status=%d, harap 404", target, rec.Code)
			}
		})
	}
}

func TestKelas_BuatSuksesDanToast(t *testing.T) {
	kp := &kelasPalsu{}
	h := siapkanRouterKelas(t, kp)

	form := url.Values{"nama": {"  8A  "}, "tingkat": {"8"}}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/kelas", form.Encode()))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/kelas?pesan=kelas-dibuat" {
		t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
	}
	if !kp.panggilBuat || kp.lastPelakuID != 77 || kp.lastNama != "8A" || kp.lastTingkat != 8 {
		t.Fatalf("argumen BuatKelas tidak sesuai: panggil=%v pelaku=%d nama=%q tingkat=%d", kp.panggilBuat, kp.lastPelakuID, kp.lastNama, kp.lastTingkat)
	}

	t.Run("toast kode sah", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/kelas?pesan=kelas-dibuat", ""))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Kelas ditambahkan") {
			t.Fatalf("toast tidak muncul: status=%d", rec.Code)
		}
	})

	t.Run("toast kode liar diabaikan", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/kelas?pesan=%3Cscript%3Ealert(1)%3C/script%3E", ""))
		body := rec.Body.String()
		if strings.Contains(body, "alert(1)") || strings.Contains(body, `role="status"`) {
			t.Fatalf("kode pesan liar bocor atau merender toast: %s", body)
		}
	})
}

func TestKelas_ValidasiBentuk(t *testing.T) {
	t.Run("kasus ditolak tanpa memanggil master", func(t *testing.T) {
		for _, tc := range []struct {
			nama, isianNama, isianTingkat, wantErr string
		}{
			{"kosong", "   ", "8", "Nama kelas wajib diisi, maksimal 50 karakter."},
			{"51 rune multibita", strings.Repeat("é", 51), "8", "Nama kelas wajib diisi, maksimal 50 karakter."},
			{"tingkat 6", "8A", "6", "Pilih tingkat 7, 8, atau 9."},
			{"tingkat x", "8A", "x", "Pilih tingkat 7, 8, atau 9."},
		} {
			t.Run(tc.nama, func(t *testing.T) {
				kp := &kelasPalsu{}
				h := siapkanRouterKelas(t, kp)
				form := url.Values{"nama": {tc.isianNama}, "tingkat": {tc.isianTingkat}}
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/kelas", form.Encode()))
				if rec.Code != http.StatusBadRequest {
					t.Fatalf("status=%d, harap 400", rec.Code)
				}
				if kp.panggilBuat {
					t.Fatal("master tidak boleh dipanggil saat validasi bentuk gagal")
				}
				body := rec.Body.String()
				if !strings.Contains(body, "data-buka-otomatis") || !strings.Contains(body, tc.wantErr) {
					t.Fatalf("galat inline %q tidak ditemukan di HTML", tc.wantErr)
				}
				if tc.isianNama != "   " && !strings.Contains(body, tc.isianNama) {
					t.Fatalf("nilai isian %q tidak dipertahankan", tc.isianNama)
				}
			})
		}
	})

	t.Run("50 rune multibita diteruskan", func(t *testing.T) {
		kp := &kelasPalsu{}
		h := siapkanRouterKelas(t, kp)
		nama50 := strings.Repeat("é", 50)
		form := url.Values{"nama": {nama50}, "tingkat": {"7"}}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/kelas", form.Encode()))
		if rec.Code != http.StatusSeeOther || !kp.panggilBuat {
			t.Fatalf("status=%d panggilBuat=%v", rec.Code, kp.panggilBuat)
		}
	})
}

func TestKelas_KonflikDanGalatDomain(t *testing.T) {
	t.Run("ErrNamaKelasDipakai -> 409 galat inline nama", func(t *testing.T) {
		kp := &kelasPalsu{errBuat: master.ErrNamaKelasDipakai}
		h := siapkanRouterKelas(t, kp)
		form := url.Values{"nama": {"8A"}, "tingkat": {"8"}}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/kelas", form.Encode()))
		if rec.Code != http.StatusConflict {
			t.Fatalf("status=%d, harap 409", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "Nama kelas ini sudah dipakai.") {
			t.Fatalf("pesan konflik tidak ditemukan")
		}
	})

	t.Run("ErrInputKelas dari master -> 400 galat umum", func(t *testing.T) {
		kp := &kelasPalsu{errBuat: master.ErrInputKelas}
		h := siapkanRouterKelas(t, kp)
		form := url.Values{"nama": {"8A"}, "tingkat": {"8"}}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/kelas", form.Encode()))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status=%d, harap 400", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "data-buka-otomatis") {
			t.Fatalf("dialog tidak terbuka saat ErrInputKelas")
		}
	})
}

func TestKelas_Ubah(t *testing.T) {
	kp := &kelasPalsu{}
	h := siapkanRouterKelas(t, kp)

	form := url.Values{"nama": {"8B"}, "tingkat": {"8"}}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/kelas/12", form.Encode()))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/kelas?pesan=kelas-diubah" {
		t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
	}
	if !kp.panggilUbah || kp.lastID != 12 || kp.lastNama != "8B" {
		t.Fatalf("argumen UbahKelas tidak sesuai: id=%d nama=%q", kp.lastID, kp.lastNama)
	}

	t.Run("id tidak ada -> 404", func(t *testing.T) {
		kp404 := &kelasPalsu{errUbah: master.ErrKelasTidakAda}
		h404 := siapkanRouterKelas(t, kp404)
		rec := httptest.NewRecorder()
		h404.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/kelas/999", form.Encode()))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("status=%d, harap 404", rec.Code)
		}
	})
}

func TestKelas_Hapus(t *testing.T) {
	t.Run("hapus sukses", func(t *testing.T) {
		kp := &kelasPalsu{}
		h := siapkanRouterKelas(t, kp)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/kelas/5/hapus", ""))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/kelas?pesan=kelas-dihapus" {
			t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
		}
	})

	t.Run("ErrKelasDipakai -> 409 dialog hapus terbuka", func(t *testing.T) {
		kp := &kelasPalsu{
			ambil:    map[uint64]master.Kelas{5: {ID: 5, Nama: "8A", Tingkat: 8}},
			errHapus: master.ErrKelasPunyaSiswa,
		}
		h := siapkanRouterKelas(t, kp)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/kelas/5/hapus", ""))
		if rec.Code != http.StatusConflict {
			t.Fatalf("status=%d, harap 409", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "data-buka-otomatis") || !strings.Contains(body, "Kelas ini masih punya siswa.") {
			t.Fatalf("dialog hapus 409 tidak terbuka atau pesan tidak ada")
		}
	})
}

func TestKelas_CSRF(t *testing.T) {
	h := siapkanRouterKelas(t, &kelasPalsu{})
	req := reqAdmin(http.MethodPost, "/admin/kelas", "nama=8A&tingkat=8")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("CSRF cross-site status=%d, harap 403", rec.Code)
	}
}

func TestKelas_GalatInternal500(t *testing.T) {
	kp := &kelasPalsu{errDaftar: errors.New("rahasia_sql_internal_bocoran")}
	h := siapkanRouterKelas(t, kp)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/kelas", ""))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status=%d, harap 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "rahasia_sql_internal_bocoran") {
		t.Fatal("pesan internal bocor ke HTML 500")
	}
}
