package halaman_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/master"
	"cbt-go/internal/tampilan"
	"cbt-go/internal/ujian"
	"cbt-go/web"
)

type kelolaUjianPalsu struct {
	daftar     []ujian.Ujian
	errDaftar  error
	peta       map[uint64][]uint64
	ambil      map[uint64]ujian.Ujian
	kelasUjian map[uint64][]uint64
	errBuat    error
	errUbah    error
	errHapus   error
	errKelas   error
	errToken   error
	errAmbil   error

	pelaku                                 auth.Pelaku
	masukan                                ujian.Masukan
	panggilBuat, panggilUbah, panggilHapus int
	idKelas                                []uint64
	tokenAktif                             *bool
}

func (k *kelolaUjianPalsu) Daftar(_ context.Context, p auth.Pelaku) ([]ujian.Ujian, error) {
	k.pelaku = p
	return k.daftar, k.errDaftar
}
func (k *kelolaUjianPalsu) DaftarKelasUjian(_ context.Context, _ auth.Pelaku) (map[uint64][]uint64, error) {
	return k.peta, nil
}
func (k *kelolaUjianPalsu) Ambil(_ context.Context, _ auth.Pelaku, id uint64) (ujian.Ujian, error) {
	if k.errAmbil != nil {
		return ujian.Ujian{}, k.errAmbil
	}
	if u, ok := k.ambil[id]; ok {
		return u, nil
	}
	return ujian.Ujian{}, ujian.ErrUjianTidakAda
}
func (k *kelolaUjianPalsu) Buat(_ context.Context, p auth.Pelaku, m ujian.Masukan) (ujian.Ujian, error) {
	k.panggilBuat++
	k.pelaku, k.masukan = p, m
	return ujian.Ujian{ID: 1}, k.errBuat
}
func (k *kelolaUjianPalsu) Ubah(_ context.Context, p auth.Pelaku, id uint64, m ujian.Masukan) (ujian.Ujian, error) {
	k.panggilUbah++
	k.pelaku, k.masukan = p, m
	return ujian.Ujian{ID: id}, k.errUbah
}
func (k *kelolaUjianPalsu) Hapus(_ context.Context, _ auth.Pelaku, _ uint64) error {
	k.panggilHapus++
	return k.errHapus
}
func (k *kelolaUjianPalsu) AturToken(_ context.Context, _ auth.Pelaku, _ uint64, aktif bool) (string, error) {
	k.tokenAktif = &aktif
	return "ABC234", k.errToken
}
func (k *kelolaUjianPalsu) AturKelas(_ context.Context, _ auth.Pelaku, _ uint64, ids []uint64) error {
	k.idKelas = ids
	return k.errKelas
}
func (k *kelolaUjianPalsu) KelasUjian(_ context.Context, _ auth.Pelaku, id uint64) ([]uint64, error) {
	return k.kelasUjian[id], nil
}

func routerUjian(t *testing.T, ku *kelolaUjianPalsu, jam time.Time) http.Handler {
	t.Helper()
	r, err := tampilan.Baru(web.Templates(), false, "test")
	if err != nil {
		t.Fatal(err)
	}
	return siapkanRouter(t, halaman.Deps{
		Renderer: r,
		Jam:      func() time.Time { return jam },
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 77, Nama: "Admin Uji", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 88, Nama: "Guru Uji", Peran: auth.PeranGuru},
			"tok-siswa": {ID: 99, Nama: "Siswa Uji", Peran: auth.PeranSiswa},
		}},
		KelolaUjian: ku,
		Mapel: &mapelPalsu{
			daftar:    []master.Mapel{{ID: 1, Kode: "MTK", Nama: "Matematika"}, {ID: 2, Kode: "BIN", Nama: "Bahasa Indonesia"}},
			mapelGuru: map[uint64][]uint64{88: {1}},
		},
		Kelas: &kelasPalsu{daftar: []master.Kelas{{ID: 5, Nama: "7A", Tingkat: 7}, {ID: 6, Nama: "7B", Tingkat: 7}}},
	})
}

func reqToken(metode, target, body, tok string) *http.Request {
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(metode, target, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req = httptest.NewRequest(metode, target, nil)
	}
	if tok != "" {
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: tok})
	}
	return req
}

func wib(th, bl, tg, jm, mn int) time.Time {
	return time.Date(th, time.Month(bl), tg, jm, mn, 0, 0, time.FixedZone("WIB", 7*3600))
}

func formUjian(v map[string]string) string {
	f := url.Values{
		"judul": {"UTS Matematika"}, "mapel_id": {"1"}, "mulai": {"2026-12-15T09:00"}, "selesai": {"2026-12-15T11:00"},
		"durasi": {"90"}, "batas": {"3"},
	}
	for k, x := range v {
		f.Set(k, x)
	}
	return f.Encode()
}

func TestUjian_Akses(t *testing.T) {
	ku := &kelolaUjianPalsu{}
	h := routerUjian(t, ku, wib(2026, 12, 10, 8, 0))
	for _, awal := range []string{"/admin", "/guru"} {
		for _, m := range []string{http.MethodGet, http.MethodPost} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, reqToken(m, awal+"/ujian", "", ""))
			if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
				t.Fatalf("%s %s tanpa login: %d", m, awal, rec.Code)
			}
		}
	}
	for _, c := range []struct{ tok, awal string }{
		{"tok-siswa", "/admin"}, {"tok-siswa", "/guru"}, {"tok-guru", "/admin"}, {"tok-admin", "/guru"},
	} {
		for _, m := range []string{http.MethodGet, http.MethodPost} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, reqToken(m, c.awal+"/ujian", formUjian(nil), c.tok))
			if rec.Code != http.StatusForbidden {
				t.Fatalf("%s %s %s: %d, harap 403", m, c.tok, c.awal, rec.Code)
			}
		}
	}
	if ku.panggilBuat != 0 {
		t.Fatal("domain dipanggil oleh peran salah")
	}
}

func TestUjian_Daftar(t *testing.T) {
	data := []ujian.Ujian{
		{ID: 1, Judul: "Belum <b>", MapelID: 1, DurasiMenit: 60, Mulai: wib(2026, 12, 11, 8, 0), Selesai: wib(2026, 12, 11, 10, 0), Token: "ABC234"},
		{ID: 2, Judul: "Sedang", MapelID: 2, DurasiMenit: 60, Mulai: wib(2026, 12, 10, 7, 0), Selesai: wib(2026, 12, 10, 9, 0)},
		{ID: 3, Judul: "Lewat", MapelID: 1, DurasiMenit: 60, Mulai: wib(2026, 12, 9, 7, 0), Selesai: wib(2026, 12, 9, 9, 0)},
	}
	ku := &kelolaUjianPalsu{daftar: data, peta: map[uint64][]uint64{1: {5, 6}}}
	h := routerUjian(t, ku, wib(2026, 12, 10, 8, 0))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/ujian", "", "tok-admin"))
	b := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	for _, w := range []string{"Belum &lt;b&gt;", "Matematika", "7A, 7B", "Belum ada", "ABC234", "Belum mulai", "Berlangsung", "Selesai", "/admin/ujian/1"} {
		if !strings.Contains(b, w) {
			t.Fatalf("daftar tidak memuat %q", w)
		}
	}
	if strings.Contains(b, "<b>") {
		t.Fatal("judul tidak di-escape")
	}

	ku = &kelolaUjianPalsu{}
	h = routerUjian(t, ku, wib(2026, 12, 10, 8, 0))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/guru/ujian", "", "tok-guru"))
	if !strings.Contains(rec.Body.String(), "Belum ada ujian") || ku.pelaku.ID != 88 {
		t.Fatalf("kosong: %d pelaku=%d", rec.Code, ku.pelaku.ID)
	}

	ku = &kelolaUjianPalsu{errDaftar: errors.New("db mati")}
	h = routerUjian(t, ku, wib(2026, 12, 10, 8, 0))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/ujian", "", "tok-admin"))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("galat daftar: %d", rec.Code)
	}
}

func TestUjian_Buat(t *testing.T) {
	ku := &kelolaUjianPalsu{}
	h := routerUjian(t, ku, wib(2026, 12, 10, 8, 0))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/guru/ujian", formUjian(map[string]string{"acak_soal": "1", "huruf_opsi": "1"}), "tok-guru"))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/guru/ujian?pesan=ujian-dibuat" {
		t.Fatalf("status %d loc %q", rec.Code, rec.Header().Get("Location"))
	}
	m := ku.masukan
	if ku.pelaku.ID != 88 || !m.Mulai.Equal(wib(2026, 12, 15, 9, 0)) || !m.Selesai.Equal(wib(2026, 12, 15, 11, 0)) {
		t.Fatalf("pelaku %d mulai %v: jadwal tidak dibaca sebagai WIB", ku.pelaku.ID, m.Mulai)
	}
	if m.Judul != "UTS Matematika" || m.MapelID != 1 || m.DurasiMenit != 90 || m.BatasPelanggaran != 3 || !m.AcakSoal || m.AcakOpsi || !m.HurufOpsi {
		t.Fatalf("masukan: %+v", m)
	}

	for nama, v := range map[string]map[string]string{
		"judul kosong":      {"judul": " "},
		"selesai<=mulai":    {"selesai": "2026-12-15T09:00"},
		"durasi 0":          {"durasi": "0"},
		"durasi 481":        {"durasi": "481"},
		"batas 0 tak sah":   {"batas": "21"},
		"jadwal tak sah":    {"mulai": "kemarin"},
		"mapel bukan angka": {"mapel_id": "x"},
	} {
		ku := &kelolaUjianPalsu{}
		h := routerUjian(t, ku, wib(2026, 12, 10, 8, 0))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian", formUjian(v), "tok-admin"))
		if rec.Code != http.StatusBadRequest || ku.panggilBuat != 0 {
			t.Fatalf("%s: status %d panggil %d", nama, rec.Code, ku.panggilBuat)
		}
		if nama == "durasi 0" && !strings.Contains(rec.Body.String(), "UTS Matematika") {
			t.Fatal("isian tidak dipertahankan")
		}
	}

	ku = &kelolaUjianPalsu{errBuat: akses.ErrTidakBerwenang}
	h = routerUjian(t, ku, wib(2026, 12, 10, 8, 0))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/guru/ujian", formUjian(map[string]string{"mapel_id": "2"}), "tok-guru"))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("mapel milik guru lain: %d, harap 403", rec.Code)
	}
}

func TestUjian_UbahDanGalatDomain(t *testing.T) {
	cek := func(err error, status int, pesan string) {
		t.Helper()
		ku := &kelolaUjianPalsu{errUbah: err}
		h := routerUjian(t, ku, wib(2026, 12, 10, 8, 0))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/4", formUjian(nil), "tok-admin"))
		if rec.Code != status {
			t.Fatalf("%v: status %d, harap %d", err, rec.Code, status)
		}
		if pesan != "" && !strings.Contains(rec.Body.String(), pesan) {
			t.Fatalf("%v: pesan %q tidak ada", err, pesan)
		}
	}
	cek(nil, http.StatusSeeOther, "")
	cek(ujian.ErrUjianBerjalan, http.StatusConflict, "Ada siswa yang sedang mengerjakan")
	cek(ujian.ErrUjianTidakAda, http.StatusNotFound, "")
	cek(ujian.ErrInputUjian, http.StatusBadRequest, "Periksa kembali")
	cek(akses.ErrTidakBerwenang, http.StatusForbidden, "")
	cek(errors.New("db mati"), http.StatusInternalServerError, "")
}

func TestUjian_Kelas(t *testing.T) {
	ku := &kelolaUjianPalsu{ambil: map[uint64]ujian.Ujian{4: {ID: 4, Judul: "U"}}, kelasUjian: map[uint64][]uint64{4: {5}}}
	h := routerUjian(t, ku, wib(2026, 12, 10, 8, 0))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/ujian?kelas=4", "", "tok-admin"))
	if !strings.Contains(rec.Body.String(), `value="5" checked`) {
		t.Fatal("kelas terpilih tidak dicentang di dialog")
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/4/kelas", "kelas_id=5&kelas_id=6&kelas_id=5", "tok-admin"))
	if rec.Code != http.StatusSeeOther || !slices.Equal(ku.idKelas, []uint64{5, 6, 5}) {
		t.Fatalf("status %d ids %v", rec.Code, ku.idKelas)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/4/kelas", "kelas_id=abc", "tok-admin"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("id bukan angka: %d", rec.Code)
	}
	ku.errKelas = ujian.ErrUjianDipakai
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/4/kelas", "kelas_id=6", "tok-admin"))
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "sudah punya sesi") {
		t.Fatalf("konflik: %d", rec.Code)
	}
}

func TestUjian_TokenDanHapus(t *testing.T) {
	ku := &kelolaUjianPalsu{}
	h := routerUjian(t, ku, wib(2026, 12, 10, 8, 0))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/4/token", "aksi=terbit", "tok-admin"))
	if rec.Code != http.StatusSeeOther || ku.tokenAktif == nil || !*ku.tokenAktif {
		t.Fatalf("terbit: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/4/token", "aksi=matikan", "tok-admin"))
	if rec.Code != http.StatusSeeOther || *ku.tokenAktif {
		t.Fatalf("matikan: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/4/token", "aksi=hapus", "tok-admin"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("aksi tak dikenal: %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/4/hapus", "", "tok-admin"))
	if rec.Code != http.StatusSeeOther || ku.panggilHapus != 1 {
		t.Fatalf("hapus: %d", rec.Code)
	}
	ku.errHapus = ujian.ErrUjianDipakai
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/4/hapus", "", "tok-admin"))
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "sudah punya sesi siswa") {
		t.Fatalf("hapus dipakai: %d", rec.Code)
	}
}

func TestUjian_Filter(t *testing.T) {
	data := []ujian.Ujian{
		{ID: 1, Judul: "UjianAlfa", MapelID: 1, DurasiMenit: 30, Mulai: wib(2026, 12, 11, 8, 0), Selesai: wib(2026, 12, 11, 10, 0)},
		{ID: 2, Judul: "UjianBeta", MapelID: 2, DurasiMenit: 90, Mulai: wib(2026, 12, 10, 7, 0), Selesai: wib(2026, 12, 10, 9, 0)},
		{ID: 3, Judul: "UjianGamma", MapelID: 1, DurasiMenit: 150, Mulai: wib(2026, 12, 9, 7, 0), Selesai: wib(2026, 12, 9, 9, 0)},
	}
	peta := map[uint64][]uint64{1: {5}, 2: {6}, 3: {5, 6}}
	cek := func(query string, harap ...string) {
		t.Helper()
		h := routerUjian(t, &kelolaUjianPalsu{daftar: data, peta: peta}, wib(2026, 12, 10, 8, 0))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/ujian?"+query, "", "tok-admin"))
		b := rec.Body.String()
		for _, n := range []string{"UjianAlfa", "UjianBeta", "UjianGamma"} {
			ada := strings.Contains(b, n)
			mau := false
			for _, hn := range harap {
				mau = mau || hn == n
			}
			if ada != mau {
				t.Fatalf("%q: %s tampil=%v, harap %v", query, n, ada, mau)
			}
		}
	}
	cek("", "UjianAlfa", "UjianBeta", "UjianGamma")
	cek("dari=2026-12-10&sampai=2026-12-11", "UjianAlfa", "UjianBeta")
	cek("sampai=2026-12-09", "UjianGamma")
	cek("kelas_filter=6", "UjianBeta", "UjianGamma")
	cek("durasi=pendek", "UjianAlfa")
	cek("durasi=sedang")
	cek("durasi=panjang", "UjianBeta")
	cek("durasi=sangat-panjang", "UjianGamma")
	cek("status=belum", "UjianAlfa")
	cek("status=berlangsung", "UjianBeta")
	cek("status=selesai", "UjianGamma")
	cek("kelas_filter=5&status=selesai", "UjianGamma")
	cek("dari=bukan-tanggal", "UjianAlfa", "UjianBeta", "UjianGamma")
	cek("dari=2026-12-11&sampai=2026-12-01", "UjianAlfa", "UjianBeta", "UjianGamma")
}

// UJ-07 (G-122): guru melihat ujian mapel yang diampu tanpa kontrol jadwal.
func TestUjian_GuruTanpaKontrolJadwal(t *testing.T) {
	data := []ujian.Ujian{{ID: 1, Judul: "PAS Matematika", MapelID: 1, DurasiMenit: 90, Mulai: wib(2026, 12, 11, 8, 0), Selesai: wib(2026, 12, 11, 10, 0)}}
	for _, path := range []string{"/guru/ujian", "/guru/ujian?ubah=1", "/guru/ujian?tambah=1", "/guru/ujian?kelas=1", "/guru/ujian?token=1", "/guru/ujian?hapus=1"} {
		ku := &kelolaUjianPalsu{daftar: data}
		h := routerUjian(t, ku, wib(2026, 12, 10, 8, 0))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqToken(http.MethodGet, path, "", "tok-guru"))
		b := rec.Body.String()
		if rec.Code != http.StatusOK || !strings.Contains(b, "PAS Matematika") || !strings.Contains(b, "/guru/ujian/1/soal") {
			t.Fatalf("%s: status %d", path, rec.Code)
		}
		for _, x := range []string{"Tambah ujian", `data-muat-dialog="/guru/ujian?ubah=1"`, `data-aksi="/guru/ujian/1/hapus"`, "data-buka-otomatis"} {
			if strings.Contains(b, x) {
				t.Errorf("%s: guru melihat kontrol jadwal %q", path, x)
			}
		}
		if !strings.Contains(b, "jadwal disusun admin") {
			t.Errorf("%s: keterangan peran guru tidak tampil", path)
		}
	}
	ku := &kelolaUjianPalsu{}
	h := routerUjian(t, ku, wib(2026, 12, 10, 8, 0))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/guru/ujian", "", "tok-guru"))
	if b := rec.Body.String(); strings.Contains(b, "Tambah ujian") {
		t.Fatal("guru tanpa ujian melihat tombol tambah")
	}
}
