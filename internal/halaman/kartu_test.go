package halaman_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/master"
	"cbt-go/internal/tampilan"
	"cbt-go/web"
)

type pencetakPalsu struct {
	hasil    []master.SiswaTerimpor
	err      error
	panggil  int
	pelakuID uint64
	kelasID  uint64
}

func (p *pencetakPalsu) BangkitkanPINKelas(_ context.Context, pelakuID, kelasID uint64) ([]master.SiswaTerimpor, error) {
	p.panggil++
	p.pelakuID, p.kelasID = pelakuID, kelasID
	return p.hasil, p.err
}

func siswaKartu(n int) []master.SiswaTerimpor {
	out := make([]master.SiswaTerimpor, n)
	for i := range out {
		out[i] = master.SiswaTerimpor{ID: uint64(i + 1), NIS: fmt.Sprintf("NIS-%02d", i+1), Nama: fmt.Sprintf("Siswa %02d <b>", i+1), NamaKelas: "7A", PIN: fmt.Sprintf("%06d", 100000+i)}
	}
	return out
}

func routerKartu(t *testing.T, pc *pencetakPalsu) http.Handler {
	t.Helper()
	r, err := tampilan.Baru(web.Templates(), false, "test")
	if err != nil {
		t.Fatal(err)
	}
	sek := halaman.BaruSumberSekolah(master.Pengaturan{NamaSekolah: "SMP Uji Nusantara"})
	r.AturSumberNamaSekolah(sek.Nama)
	return siapkanRouter(t, halaman.Deps{
		Renderer: r,
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 77, Nama: "Admin Uji", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 88, Nama: "Guru Uji", Peran: auth.PeranGuru},
			"tok-siswa": {ID: 99, Nama: "Siswa Uji", Peran: auth.PeranSiswa},
		}},
		Kelas:      &kelasPalsu{ambil: map[uint64]master.Kelas{5: {ID: 5, Nama: "7A", Tingkat: 7}}},
		Siswa:      &siswaPalsu{},
		Kartu:      pc,
		Sekolah:    sek,
		Pengaturan: &pengaturanPalsu{},
	})
}

func formKartu(kelas string) string { return url.Values{"kelas_id": {kelas}}.Encode() }

func TestKartu_Akses(t *testing.T) {
	pc := &pencetakPalsu{hasil: siswaKartu(2)}
	h := routerKartu(t, pc)
	for _, m := range []string{http.MethodGet, http.MethodPost} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(m, "/admin/siswa/kartu?kelas=5", nil))
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
			t.Fatalf("%s tanpa login: %d", m, rec.Code)
		}
		for _, tok := range []string{"tok-guru", "tok-siswa"} {
			req := httptest.NewRequest(m, "/admin/siswa/kartu?kelas=5", strings.NewReader(formKartu("5")))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: tok})
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("%s %s: %d", m, tok, rec.Code)
			}
		}
	}
	if pc.panggil != 0 {
		t.Fatal("domain dipanggil oleh non-admin")
	}
}

func TestKartu_Konfirmasi(t *testing.T) {
	pc := &pencetakPalsu{hasil: siswaKartu(2)}
	h := routerKartu(t, pc)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa/kartu?kelas=5", ""))
	b := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(b, "PIN lama siswa kelas ini tidak berlaku") || !strings.Contains(b, "7A") {
		t.Fatalf("konfirmasi: %d", rec.Code)
	}
	if pc.panggil != 0 || strings.Contains(b, `class="lembar"`) {
		t.Fatal("GET konfirmasi menulis atau memuat kartu")
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa/kartu?kelas=999", ""))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("kelas asing: %d", rec.Code)
	}
}

func TestKartu_PilihKelas(t *testing.T) {
	pc := &pencetakPalsu{}
	sek := halaman.BaruSumberSekolah(master.Pengaturan{NamaSekolah: "SMP Uji Nusantara"})
	r, err := tampilan.Baru(web.Templates(), false, "test")
	if err != nil {
		t.Fatal(err)
	}
	r.AturSumberNamaSekolah(sek.Nama)
	kp := &kelasPalsu{daftar: []master.Kelas{{ID: 5, Nama: "VII-A", Tingkat: 7, JumlahSiswa: 32}}}
	h := siapkanRouter(t, halaman.Deps{
		Renderer: r,
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 77, Nama: "Admin Uji", Peran: auth.PeranAdmin},
		}},
		Kelas: kp, Siswa: &siswaPalsu{}, Kartu: pc, Sekolah: sek,
		Pengaturan: &pengaturanPalsu{},
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa/kartu", ""))
	b := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(b, `href="/admin/siswa/kartu?kelas=5"`) || !strings.Contains(b, "VII-A") || !strings.Contains(b, "Tingkat 7") || !strings.Contains(b, `class="angka">32</span> siswa terdaftar`) {
		t.Fatalf("pilih kelas: status=%d body=%s", rec.Code, b)
	}

	kp.daftar = []master.Kelas{{ID: 6, Nama: "VII-B", Tingkat: 7}}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa/kartu", ""))
	b = rec.Body.String()
	if !strings.Contains(b, "belum ada siswa") || strings.Contains(b, "kartu?kelas=6") {
		t.Fatalf("kelas tanpa siswa harus nonaktif: %s", b)
	}

	kp.daftar = nil
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa/kartu", ""))
	b = rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(b, "Belum ada kelas") || !strings.Contains(b, "/admin/kelas") {
		t.Fatalf("kelas kosong: status=%d body=%s", rec.Code, b)
	}

	for _, kelas := range []string{"abc", "999"} {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/siswa/kartu?kelas="+kelas, ""))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("kelas %s: status=%d, harap 404", kelas, rec.Code)
		}
	}
}

func TestKartu_PostLembar(t *testing.T) {
	for _, c := range []struct{ siswa, lembar int }{{1, 1}, {8, 1}, {9, 2}, {16, 2}, {17, 3}} {
		pc := &pencetakPalsu{hasil: siswaKartu(c.siswa)}
		h := routerKartu(t, pc)
		req := reqAdmin(http.MethodPost, "/admin/siswa/kartu", formKartu("5"))
		req.Host = "cbt.sekolah.lan:8080"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%d siswa: status %d", c.siswa, rec.Code)
		}
		b := rec.Body.String()
		if n := strings.Count(b, `class="lembar"`); n != c.lembar {
			t.Fatalf("%d siswa: %d lembar, harap %d", c.siswa, n, c.lembar)
		}
		if n := strings.Count(b, `class="kartu-login"`); n != c.siswa {
			t.Fatalf("%d siswa: %d kartu", c.siswa, n)
		}
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("Cache-Control = %q", rec.Header().Get("Cache-Control"))
		}
		if rec.Header().Get("Location") != "" || pc.pelakuID != 77 || pc.kelasID != 5 {
			t.Fatalf("pelaku=%d kelas=%d loc=%q", pc.pelakuID, pc.kelasID, rec.Header().Get("Location"))
		}
		for _, wajib := range []string{"SMP Uji Nusantara", "Siswa 01 &lt;b&gt;", "NIS-01", "100000", "cbt.sekolah.lan:8080/siswa/login"} {
			if !strings.Contains(b, wajib) {
				t.Fatalf("%d siswa: tidak memuat %q", c.siswa, wajib)
			}
		}
	}
}

func TestKartu_GalatDomain(t *testing.T) {
	kasus := []struct {
		err    error
		status int
		pesan  string
	}{
		{fmt.Errorf("%w (2 siswa)", master.ErrPINKelasSedangUjian), http.StatusConflict, "Ada siswa kelas ini yang sedang ujian"},
		{master.ErrKelasTanpaSiswa, http.StatusBadRequest, "Kelas ini belum punya siswa aktif"},
		{master.ErrKelasTidakAda, http.StatusNotFound, ""},
		{errors.New("db mati"), http.StatusInternalServerError, ""},
	}
	for _, k := range kasus {
		pc := &pencetakPalsu{err: k.err}
		h := routerKartu(t, pc)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/siswa/kartu", formKartu("5")))
		if rec.Code != k.status {
			t.Fatalf("%v: status %d, harap %d", k.err, rec.Code, k.status)
		}
		b := rec.Body.String()
		if k.pesan != "" && !strings.Contains(b, k.pesan) {
			t.Fatalf("pesan %q tidak ada", k.pesan)
		}
		if strings.Contains(b, `class="kartu-login"`) {
			t.Fatal("kartu tampil padahal galat")
		}
	}
	h := routerKartu(t, &pencetakPalsu{})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/siswa/kartu", formKartu("abc")))
	if rec.Code != http.StatusNotFound && rec.Code != http.StatusBadRequest {
		t.Fatalf("kelas_id tak sah: %d", rec.Code)
	}
}

func TestKartu_HasilImporMemuatLembar(t *testing.T) {
	jam := func() time.Time { return time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC) }
	pratinjau := halaman.BaruPratinjauMemori(halaman.UmurPratinjauImpor, halaman.MaksPratinjauImpor, jam)
	ip := &pengimporPalsu{hasilSimpan: siswaKartu(9)}
	h := siapkanRouterImpor(t, ip, pratinjau, []master.Kelas{{ID: 5, Nama: "7A", Tingkat: 7}}, nil)
	tok, _ := pratinjau.Taruh(77, master.FormatCSV, []master.BarisImpor{{Baris: 2, NIS: "1", Nama: "A", Kelas: "7A"}})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/siswa/impor/simpan", url.Values{"token": {tok}}.Encode()))
	b := rec.Body.String()
	if rec.Code != http.StatusOK || strings.Count(b, `class="lembar"`) != 2 || strings.Count(b, `class="kartu-login"`) != 9 {
		t.Fatalf("hasil impor: status %d lembar %d", rec.Code, strings.Count(b, `class="lembar"`))
	}
	if !strings.Contains(b, "Cetak kartu") || !strings.Contains(b, `js/kartu.js`) || !strings.Contains(b, "defer") {
		t.Fatal("tombol cetak atau kartu.js tidak ada")
	}
	if strings.Contains(b, "<script>") || strings.Contains(b, "onclick=") {
		t.Fatal("ada skrip inline")
	}
}
