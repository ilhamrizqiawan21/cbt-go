package halaman_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/master"
	"cbt-go/internal/tampilan"
	"cbt-go/web"
)

type pengaturanPalsu struct {
	mu           sync.Mutex
	ambilPanggil int
	ubahPanggil  int
	pelakuID     uint64
	diterima     master.Pengaturan
	errUbah      error
}

func (p *pengaturanPalsu) AmbilPengaturan(_ context.Context) (master.Pengaturan, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.ambilPanggil++
	return master.Pengaturan{NamaSekolah: "dari-db"}, nil
}

func (p *pengaturanPalsu) UbahPengaturan(_ context.Context, pelakuID uint64, in master.Pengaturan) (master.Pengaturan, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.ubahPanggil++
	p.pelakuID = pelakuID
	p.diterima = in
	if p.errUbah != nil {
		return master.Pengaturan{}, p.errUbah
	}
	return master.NormalisasiPengaturan(in)
}

func siapkanRouterPengaturan(t *testing.T, pp *pengaturanPalsu, sek *halaman.SumberSekolah) http.Handler {
	t.Helper()
	r, err := tampilan.Baru(web.Templates(), false, "test")
	if err != nil {
		t.Fatal(err)
	}
	r.AturSumberNamaSekolah(sek.Nama)
	return siapkanRouter(t, halaman.Deps{
		Renderer: r,
		Penyimpan: &penyimpanPalsu{
			sesiByToken: map[string]auth.Pelaku{
				"tok-admin": {ID: 77, Nama: "Admin Uji", Peran: auth.PeranAdmin},
				"tok-guru":  {ID: 88, Nama: "Guru Uji", Peran: auth.PeranGuru},
				"tok-siswa": {ID: 99, Nama: "Siswa Uji", Peran: auth.PeranSiswa},
			},
		},
		Pengaturan: pp,
		Sekolah:    sek,
		Ujian:      &ujianPalsu{},
	})
}

func formPengaturan(nama, kop string) string {
	return url.Values{"nama_sekolah": {nama}, "kop_laporan": {kop}}.Encode()
}

func TestSumberSekolah(t *testing.T) {
	s := halaman.BaruSumberSekolah(master.Pengaturan{NamaSekolah: "A", KopLaporan: "k"})
	if s.Nama() != "A" || s.Ambil().KopLaporan != "k" {
		t.Fatalf("awal salah: %+v", s.Ambil())
	}
	salinan := s.Ambil()
	salinan.NamaSekolah = "diubah"
	if s.Nama() != "A" {
		t.Fatal("mengubah hasil Ambil mengubah sumber")
	}
	s.Simpan(master.Pengaturan{NamaSekolah: "B"})
	if s.Nama() != "B" {
		t.Fatalf("Simpan tidak berlaku: %q", s.Nama())
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if i%2 == 0 {
				s.Simpan(master.Pengaturan{NamaSekolah: "C"})
			} else {
				_ = s.Nama()
				_ = s.Ambil()
			}
		}()
	}
	wg.Wait()
}

func TestPengaturan_Akses(t *testing.T) {
	pp := &pengaturanPalsu{}
	h := siapkanRouterPengaturan(t, pp, halaman.BaruSumberSekolah(master.Pengaturan{NamaSekolah: "SMP Uji"}))
	for _, metode := range []string{http.MethodGet, http.MethodPost} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(metode, "/admin/pengaturan", nil))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
			t.Fatalf("%s tanpa login: %d %q", metode, rec.Code, rec.Header().Get("Location"))
		}
		for _, tok := range []string{"tok-guru", "tok-siswa"} {
			req := httptest.NewRequest(metode, "/admin/pengaturan", strings.NewReader(formPengaturan("X", "")))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: tok})
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("%s %s: %d, harap 403", metode, tok, rec.Code)
			}
		}
	}
	if pp.ubahPanggil != 0 {
		t.Fatal("domain dipanggil oleh non-admin")
	}
}

func TestPengaturan_GetForm(t *testing.T) {
	pp := &pengaturanPalsu{}
	sek := halaman.BaruSumberSekolah(master.Pengaturan{NamaSekolah: "SMP <Uji>", KopLaporan: "baris1\nbaris2"})
	h := siapkanRouterPengaturan(t, pp, sek)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/pengaturan", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	b := rec.Body.String()
	for _, wajib := range []string{
		`maxlength="150"`, `maxlength="500"`,
		"Tampil di judul halaman, layar login, dan kartu login siswa.",
		"Opsional. Baris teks di atas laporan nilai, misalnya nama yayasan dan alamat.",
		"SMP &lt;Uji&gt;", "baris1\nbaris2",
		`href="/admin/pengaturan" aria-current="page"`,
	} {
		if !strings.Contains(b, wajib) {
			t.Fatalf("GET tidak memuat %q", wajib)
		}
	}
	if pp.ambilPanggil != 0 {
		t.Fatal("GET memanggil AmbilPengaturan")
	}
}

func TestPengaturan_PostSah(t *testing.T) {
	pp := &pengaturanPalsu{}
	sek := halaman.BaruSumberSekolah(master.Pengaturan{NamaSekolah: "Lama"})
	h := siapkanRouterPengaturan(t, pp, sek)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/pengaturan", formPengaturan("SMP Uji Nusantara", "a\r\nb")))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/pengaturan?pesan=pengaturan-disimpan" {
		t.Fatalf("status %d loc %q", rec.Code, rec.Header().Get("Location"))
	}
	if pp.pelakuID != 77 || sek.Nama() != "SMP Uji Nusantara" || sek.Ambil().KopLaporan != "a\nb" {
		t.Fatalf("pelaku=%d sumber=%+v", pp.pelakuID, sek.Ambil())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/pengaturan?pesan=pengaturan-disimpan", ""))
	if !strings.Contains(rec.Body.String(), "Pengaturan disimpan") {
		t.Fatal("toast tidak tampil")
	}

	pp2 := &pengaturanPalsu{}
	h2 := siapkanRouterPengaturan(t, pp2, halaman.BaruSumberSekolah(master.Pengaturan{NamaSekolah: "x"}))
	rec = httptest.NewRecorder()
	h2.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/pengaturan", formPengaturan("Ok", strings.Repeat("語\r\n", 166)+"12")))
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("kop 500 rune ber-CRLF harus diterima: %d", rec.Code)
	}
}

func TestPengaturan_PostTidakSah(t *testing.T) {
	kasus := []struct {
		nama, kop, pesan string
	}{
		{"", "", "Nama sekolah wajib diisi, maksimal 150 karakter."},
		{strings.Repeat("a", 151), "", "Nama sekolah wajib diisi, maksimal 150 karakter."},
		{"Nama <ok>", strings.Repeat("k", 501), "Kop laporan maksimal 500 karakter."},
	}
	for _, k := range kasus {
		pp := &pengaturanPalsu{}
		sek := halaman.BaruSumberSekolah(master.Pengaturan{NamaSekolah: "Lama"})
		h := siapkanRouterPengaturan(t, pp, sek)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/pengaturan", formPengaturan(k.nama, k.kop)))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status %d, harap 400", rec.Code)
		}
		b := rec.Body.String()
		if !strings.Contains(b, k.pesan) {
			t.Fatalf("pesan %q tidak ada", k.pesan)
		}
		if k.nama == "Nama <ok>" && !strings.Contains(b, "Nama &lt;ok&gt;") {
			t.Fatal("nilai tidak dipertahankan/di-escape")
		}
		if pp.ubahPanggil != 0 || sek.Nama() != "Lama" {
			t.Fatal("domain dipanggil atau sumber berubah")
		}
	}
}

func TestPengaturan_GalatDomain(t *testing.T) {
	pp := &pengaturanPalsu{errUbah: errors.New("db mati")}
	sek := halaman.BaruSumberSekolah(master.Pengaturan{NamaSekolah: "Lama"})
	h := siapkanRouterPengaturan(t, pp, sek)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/pengaturan", formPengaturan("Baru", "")))
	if rec.Code != http.StatusInternalServerError || sek.Nama() != "Lama" {
		t.Fatalf("status %d nama %q", rec.Code, sek.Nama())
	}
}

func TestPengaturan_NamaTampilDiSemuaLayout(t *testing.T) {
	pp := &pengaturanPalsu{}
	sek := halaman.BaruSumberSekolah(master.Pengaturan{NamaSekolah: "Lama"})
	h := siapkanRouterPengaturan(t, pp, sek)
	h.ServeHTTP(httptest.NewRecorder(), reqAdmin(http.MethodPost, "/admin/pengaturan", formPengaturan("SMP Uji Nusantara", "")))

	for _, c := range []struct{ path, tok string }{
		{"/admin/pengaturan", "tok-admin"},
		{"/admin", "tok-admin"},
		{"/login", ""},
		{"/siswa/login", ""},
	} {
		req := httptest.NewRequest(http.MethodGet, c.path, nil)
		if c.tok != "" {
			req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: c.tok})
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		b := rec.Body.String()
		if rec.Code != http.StatusOK || !strings.Contains(b, "SMP Uji Nusantara") || strings.Contains(b, "CBT Sekolah") {
			t.Fatalf("%s: status %d, nama baru ada=%v, CBT Sekolah ada=%v", c.path, rec.Code,
				strings.Contains(b, "SMP Uji Nusantara"), strings.Contains(b, "CBT Sekolah"))
		}
	}
}

func TestPengaturan_ProfilSekolahBaru(t *testing.T) {
	pp := &pengaturanPalsu{}
	sek := halaman.BaruSumberSekolah(master.Pengaturan{NamaSekolah: "MTs Awal"})
	h := siapkanRouterPengaturan(t, pp, sek)

	form := url.Values{
		"nama_sekolah":   {"MTs Harapan"},
		"npsn":           {"20299881"},
		"akreditasi":     {"A"},
		"kepala_sekolah": {"Dra. Siti Aminah"},
		"alamat_sekolah": {"Jl. Pesantren No. 7"},
		"kop_laporan":    {"Yayasan Harapan"},
	}.Encode()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/pengaturan", form))
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status=%d, harap 303: %s", rec.Code, rec.Body.String())
	}
	tersimpan := sek.Ambil()
	if tersimpan.NPSN != "20299881" || tersimpan.Akreditasi != "A" || tersimpan.KepalaSekolah != "Dra. Siti Aminah" || tersimpan.Alamat != "Jl. Pesantren No. 7" {
		t.Fatalf("profil tidak tersimpan di SumberSekolah: %+v", tersimpan)
	}

	// Tolak NPSN terlalu panjang
	formSalah := url.Values{
		"nama_sekolah": {"MTs Harapan"},
		"npsn":         {strings.Repeat("9", 31)},
	}.Encode()
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, reqAdmin(http.MethodPost, "/admin/pengaturan", formSalah))
	if rec2.Code != http.StatusBadRequest || !strings.Contains(rec2.Body.String(), "NPSN maksimal 30 karakter.") {
		t.Fatalf("validasi NPSN tidak jalan: %d", rec2.Code)
	}
}
