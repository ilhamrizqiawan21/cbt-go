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
	"cbt-go/internal/master"
)

type guruPalsu struct {
	daftar       []master.Guru
	errDaftar    error
	ambil        map[uint64]master.Guru
	errAmbil     error
	sandiBaru    string
	errBuat      error
	errUbah      error
	sandiReset   string
	errReset     error
	errHapus     error
	panggilBuat  bool
	panggilUbah  bool
	panggilReset bool
	panggilHapus bool
	lastPelakuID uint64
	lastID       uint64
	lastMasukan  master.MasukanGuru
	lastAktif    bool
}

func (g *guruPalsu) DaftarGuru(_ context.Context) ([]master.Guru, error) {
	return g.daftar, g.errDaftar
}

func (g *guruPalsu) AmbilGuru(_ context.Context, id uint64) (master.Guru, error) {
	if g.errAmbil != nil {
		return master.Guru{}, g.errAmbil
	}
	if v, ok := g.ambil[id]; ok {
		return v, nil
	}
	return master.Guru{}, master.ErrGuruTidakAda
}

func (g *guruPalsu) BuatGuru(_ context.Context, pelakuID uint64, m master.MasukanGuru) (master.Guru, string, error) {
	g.panggilBuat = true
	g.lastPelakuID = pelakuID
	g.lastMasukan = m
	if g.errBuat != nil {
		return master.Guru{}, "", g.errBuat
	}
	sandi := m.Sandi
	if sandi == "" {
		sandi = g.sandiBaru
		if sandi == "" {
			sandi = "abcd2345ef"
		}
	}
	return master.Guru{ID: 101, Username: strings.ToLower(strings.TrimSpace(m.Username)), Nama: strings.TrimSpace(m.Nama), Aktif: true}, sandi, nil
}

func (g *guruPalsu) UbahGuru(_ context.Context, pelakuID, id uint64, m master.MasukanGuru, aktif bool) (master.Guru, error) {
	g.panggilUbah = true
	g.lastPelakuID = pelakuID
	g.lastID = id
	g.lastMasukan = m
	g.lastAktif = aktif
	if g.errUbah != nil {
		return master.Guru{}, g.errUbah
	}
	return master.Guru{ID: id, Username: strings.ToLower(strings.TrimSpace(m.Username)), Nama: strings.TrimSpace(m.Nama), Aktif: aktif}, nil
}

func (g *guruPalsu) ResetSandiGuru(_ context.Context, pelakuID, id uint64) (master.Guru, string, error) {
	g.panggilReset = true
	g.lastPelakuID = pelakuID
	g.lastID = id
	if g.errReset != nil {
		return master.Guru{}, "", g.errReset
	}
	v, ok := g.ambil[id]
	if !ok {
		return master.Guru{}, "", master.ErrGuruTidakAda
	}
	sandi := g.sandiReset
	if sandi == "" {
		sandi = "reset23456"
	}
	return v, sandi, nil
}

func (g *guruPalsu) HapusGuru(_ context.Context, pelakuID, id uint64) error {
	g.panggilHapus = true
	g.lastPelakuID = pelakuID
	g.lastID = id
	return g.errHapus
}

func siapkanRouterGuru(t *testing.T, gp *guruPalsu, pembatas *auth.PembatasMasuk) http.Handler {
	t.Helper()
	return siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{
			sesiByToken: map[string]auth.Pelaku{
				"tok-admin": {ID: 77, Nama: "Admin Uji", Peran: auth.PeranAdmin},
				"tok-guru":  {ID: 88, Nama: "Guru Uji", Peran: auth.PeranGuru},
				"tok-siswa": {ID: 99, Nama: "Siswa Uji", Peran: auth.PeranSiswa},
			},
		},
		Pembatas: pembatas,
		Guru:     gp,
	})
}

func TestGuru_AksesDanDaftar(t *testing.T) {
	gp := &guruPalsu{}
	h := siapkanRouterGuru(t, gp, nil)

	t.Run("tanpa login 303 /login", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/guru", nil))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
			t.Fatalf("status=%d loc=%q, harap 303 /login", rec.Code, rec.Header().Get("Location"))
		}
	})

	for _, tc := range []struct {
		nama  string
		token string
	}{
		{"guru 403", "tok-guru"},
		{"siswa 403", "tok-siswa"},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/admin/guru", nil)
			req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: tc.token})
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("status=%d, harap 403", rec.Code)
			}
		})
	}

	t.Run("GET daftar kosong 200", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/guru", ""))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
		body := rec.Body.String()
		for _, wajib := range []string{"Belum ada guru", "Tambah guru"} {
			if !strings.Contains(body, wajib) {
				t.Fatalf("body tidak memuat %q", wajib)
			}
		}
	})

	t.Run("GET daftar berisi kolom dan mapel", func(t *testing.T) {
		gp.daftar = []master.Guru{
			{ID: 1, Username: "bu.sari", Nama: "Sari", Aktif: true, Mapel: []string{"Fisika", "Matematika"}},
			{ID: 2, Username: "pak.budi", Nama: "Budi", Aktif: false, Mapel: []string{}},
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/guru", ""))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
		body := rec.Body.String()
		for _, wajib := range []string{"Data master", "Nama guru", "Username", "Mapel", "Status", "Aksi", "Fisika, Matematika", "Aktif", "Nonaktif", ">-<"} {
			if !strings.Contains(body, wajib) {
				t.Fatalf("body tidak memuat %q", wajib)
			}
		}
	})
}

func TestGuru_BuatDanValidasi(t *testing.T) {
	t.Run("POST buat sukses 200 no-store sandi sekali", func(t *testing.T) {
		gp := &guruPalsu{sandiBaru: "rahasia234"}
		h := siapkanRouterGuru(t, gp, nil)

		form := url.Values{}
		form.Set("nama", "Ibu Sari")
		form.Set("username", "bu.sari")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/guru", form.Encode()))

		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200; body=%s", rec.Code, rec.Body.String())
		}
		if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "no-store") {
			t.Fatalf("Cache-Control=%q, harus no-store", cc)
		}
		if rec.Header().Get("Location") != "" {
			t.Fatalf("tidak boleh redirect dengan sandi: Location=%q", rec.Header().Get("Location"))
		}
		body := rec.Body.String()
		for _, wajib := range []string{"Akun guru", "Ibu Sari", "bu.sari", "rahasia234", "Catat kata sandi ini sekarang", `class="pin-tampil sandi-tampil"`} {
			if !strings.Contains(body, wajib) {
				t.Fatalf("body tidak memuat %q", wajib)
			}
		}
	})

	t.Run("halaman siswa tidak memakai sandi-tampil", func(t *testing.T) {
		hs := siapkanRouterSiswa(t, &siswaPalsu{}, nil)
		rec := httptest.NewRecorder()
		hs.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa", ""))
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d, harap 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, `class="pin-tampil"`) || strings.Contains(body, "sandi-tampil") {
			t.Fatalf("halaman siswa harus memakai pin-tampil tanpa sandi-tampil")
		}
	})

	t.Run("galat inline per field, sandi tidak dikirim ulang", func(t *testing.T) {
		gp := &guruPalsu{}
		h := siapkanRouterGuru(t, gp, nil)

		kasus := []struct {
			nama, un, sandi, harap string
		}{
			{"", "bu.sari", "sandi1234", "Nama wajib diisi, maksimal 150 karakter."},
			{"Ibu Sari", "ab", "sandi1234", "Username 3-64 karakter: huruf kecil, angka, titik, garis bawah, atau tanda hubung."},
			{"Ibu Sari", "bu.sari", "pendek", "Kata sandi minimal 8 karakter."},
		}
		for _, tc := range kasus {
			form := url.Values{}
			form.Set("nama", tc.nama)
			form.Set("username", tc.un)
			form.Set("sandi", tc.sandi)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/guru", form.Encode()))
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("kasus %q status=%d, harap 422", tc.harap, rec.Code)
			}
			body := rec.Body.String()
			if !strings.Contains(body, tc.harap) {
				t.Fatalf("body tidak memuat galat %q", tc.harap)
			}
			if tc.sandi != "" && strings.Contains(body, tc.sandi) {
				t.Fatalf("sandi %q tidak boleh dikirim ulang di HTML", tc.sandi)
			}
			if tc.un != "" && !strings.Contains(body, tc.un) {
				t.Fatalf("username %q harus dipertahankan", tc.un)
			}
		}

		gp.errBuat = master.ErrUsernameDipakai
		form := url.Values{}
		form.Set("nama", "Ibu Sari")
		form.Set("username", "bu.sari")
		form.Set("sandi", "Rahasia123")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/guru", form.Encode()))
		if rec.Code != http.StatusConflict {
			t.Fatalf("duplikat status=%d, harap 409", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Username sudah dipakai.") || strings.Contains(body, "Rahasia123") {
			t.Fatalf("konflik body tidak sesuai")
		}
	})
}

func TestGuru_ResetSandiBukaStaf(t *testing.T) {
	jam := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	pembatas := auth.BaruPembatasMasuk(func() time.Time { return jam })

	kunci := func(username string) {
		t.Helper()
		for i := 0; i <= auth.MaksGagalAkun; i++ {
			_, _, _ = auth.MasukStafTerbatas(context.Background(), nil, nil, pembatas, auth.MasukStafInput{
				Username: username,
				Sandi:    "",
				IP:       "10.0.0.5",
			})
		}
		_, _, err := auth.MasukStafTerbatas(context.Background(), nil, nil, pembatas, auth.MasukStafInput{
			Username: username,
			Sandi:    "",
			IP:       "10.0.0.5",
		})
		var gt *auth.GalatTunggu
		if !errors.As(err, &gt) {
			t.Fatalf("username %s seharusnya terkunci, got %v", username, err)
		}
	}

	kunci("bu.sari")
	kunci("pak.budi")

	gp := &guruPalsu{
		ambil: map[uint64]master.Guru{
			5: {ID: 5, Username: "bu.sari", Nama: "Ibu Sari", Aktif: true},
			6: {ID: 6, Username: "pak.budi", Nama: "Pak Budi", Aktif: true},
		},
		sandiReset: "baru234567",
	}
	h := siapkanRouterGuru(t, gp, pembatas)

	// Reset gagal (domain error -> 500) tidak boleh memanggil BukaStaf.
	gp.errReset = errors.New("db gagal")
	rec500 := httptest.NewRecorder()
	h.ServeHTTP(rec500, reqAdmin(http.MethodPost, "/admin/guru/6/reset-sandi", ""))
	if rec500.Code != http.StatusInternalServerError {
		t.Fatalf("reset 6 status=%d, harap 500", rec500.Code)
	}
	gp.errReset = nil
	_, _, errBudi := auth.MasukStafTerbatas(context.Background(), nil, nil, pembatas, auth.MasukStafInput{
		Username: "pak.budi",
		Sandi:    "",
		IP:       "10.0.0.5",
	})
	var gt *auth.GalatTunggu
	if !errors.As(errBudi, &gt) {
		t.Fatalf("pak.budi seharusnya tetap terkunci setelah reset gagal")
	}

	// Reset sukses membuka kunci bu.sari.
	recOK := httptest.NewRecorder()
	h.ServeHTTP(recOK, reqAdmin(http.MethodPost, "/admin/guru/5/reset-sandi", ""))
	if recOK.Code != http.StatusOK {
		t.Fatalf("reset 5 status=%d, harap 200", recOK.Code)
	}
	if !strings.Contains(recOK.Body.String(), "Guru ini keluar dari semua perangkat yang sedang login.") {
		t.Fatalf("teks keluar semua perangkat tidak tampil")
	}
	_, _, errSari := auth.MasukStafTerbatas(context.Background(), nil, nil, pembatas, auth.MasukStafInput{
		Username: "bu.sari",
		Sandi:    "",
		IP:       "10.0.0.5",
	})
	if errors.As(errSari, &gt) {
		t.Fatalf("bu.sari seharusnya sudah terbuka setelah reset sandi")
	}
}

func TestGuru_UbahDanHapus(t *testing.T) {
	gp := &guruPalsu{
		ambil: map[uint64]master.Guru{
			5: {ID: 5, Username: "bu.sari", Nama: "Ibu Sari", Aktif: true},
		},
	}
	h := siapkanRouterGuru(t, gp, nil)

	t.Run("ubah sukses 303 pesan=guru-diubah", func(t *testing.T) {
		form := url.Values{}
		form.Set("nama", "Ibu Sari M.Pd")
		form.Set("username", "bu.sari")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/guru/5", form.Encode()))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/guru?pesan=guru-diubah" {
			t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
		}
		if gp.lastAktif {
			t.Fatalf("checkbox aktif tidak dikirim harus false")
		}
	})

	t.Run("hapus dipakai ujian -> 409", func(t *testing.T) {
		gp.errHapus = master.ErrGuruDipakai
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/guru/5/hapus", ""))
		if rec.Code != http.StatusConflict {
			t.Fatalf("status=%d, harap 409", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "Guru ini sudah dipakai di ujian atau penilaian") {
			t.Fatalf("pesan 409 tidak sesuai")
		}
	})

	t.Run("hapus sukses -> 303 pesan=guru-dihapus", func(t *testing.T) {
		gp.errHapus = nil
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/guru/5/hapus", ""))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/guru?pesan=guru-dihapus" {
			t.Fatalf("status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
		}
	})
}
