package halaman_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/halaman"
	"cbt-go/internal/ujian"
)

type soalHalamanPalsu struct {
	daftar       []bank.Soal
	errDaftar    error
	errBuat      error
	errUbah      error
	errHapus     error
	errUrutan    error
	pelaku       auth.Pelaku
	ujianID      uint64
	soalID       uint64
	masukan      bank.MasukanSoal
	urutan       []uint64
	panggilBuat  int
	panggilUbah  int
	panggilHapus int
}

func (s *soalHalamanPalsu) Daftar(_ context.Context, p auth.Pelaku, id uint64) ([]bank.Soal, error) {
	s.pelaku, s.ujianID = p, id
	return s.daftar, s.errDaftar
}

func (s *soalHalamanPalsu) Buat(_ context.Context, p auth.Pelaku, id uint64, m bank.MasukanSoal) (bank.Soal, error) {
	s.pelaku, s.ujianID, s.masukan = p, id, m
	s.panggilBuat++
	return bank.Soal{ID: 9, UjianID: id, Tipe: m.Tipe, Pertanyaan: m.Pertanyaan}, s.errBuat
}

func (s *soalHalamanPalsu) Ubah(_ context.Context, p auth.Pelaku, id uint64, m bank.MasukanSoal) (bank.Soal, error) {
	s.pelaku, s.soalID, s.masukan = p, id, m
	s.panggilUbah++
	return bank.Soal{ID: id, Tipe: m.Tipe, Pertanyaan: m.Pertanyaan}, s.errUbah
}

func (s *soalHalamanPalsu) Hapus(_ context.Context, p auth.Pelaku, id uint64) error {
	s.pelaku, s.soalID = p, id
	s.panggilHapus++
	return s.errHapus
}

func (s *soalHalamanPalsu) AturUrutan(_ context.Context, p auth.Pelaku, id uint64, urutan []uint64) error {
	s.pelaku, s.ujianID, s.urutan = p, id, urutan
	return s.errUrutan
}

func routerSoal(t *testing.T, sp *soalHalamanPalsu, errUjian error) http.Handler {
	t.Helper()
	return siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 7, Nama: "Admin", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 8, Nama: "Guru", Peran: auth.PeranGuru},
			"tok-siswa": {ID: 9, Nama: "Siswa", Peran: auth.PeranSiswa},
		}},
		KelolaUjian: &kelolaUjianPalsu{
			ambil:     map[uint64]ujian.Ujian{7: {ID: 7, Judul: "Ujian <b>"}},
			errDaftar: errUjian,
		},
		Soal: sp,
	})
}

func formPG(overrides map[string]string) string {
	f := map[string]string{
		"pertanyaan": "Pilih jawaban",
		"arah_teks":  "ltr",
		"bobot":      "2",
		"opsi_A":     "Satu",
		"opsi_B":     "Dua",
		"opsi_C":     "Tiga",
		"opsi_D":     "Empat",
		"kunci":      "B",
	}
	for k, v := range overrides {
		f[k] = v
	}
	var b strings.Builder
	for k, v := range f {
		if b.Len() > 0 {
			b.WriteByte('&')
		}
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(v)
	}
	return b.String()
}

func TestSoalHalaman_Akses(t *testing.T) {
	h := routerSoal(t, &soalHalamanPalsu{}, nil)
	for _, tc := range []struct {
		token string
		path  string
		code  int
	}{
		{"", "/admin/ujian/7/soal", http.StatusSeeOther},
		{"tok-siswa", "/admin/ujian/7/soal", http.StatusForbidden},
		{"tok-guru", "/admin/ujian/7/soal", http.StatusForbidden},
		{"tok-admin", "/guru/ujian/7/soal", http.StatusForbidden},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqToken(http.MethodGet, tc.path, "", tc.token))
		if rec.Code != tc.code {
			t.Fatalf("%s %s = %d, harap %d", tc.token, tc.path, rec.Code, tc.code)
		}
	}
}

func TestSoalHalaman_DaftarKosongDanEscape(t *testing.T) {
	sp := &soalHalamanPalsu{daftar: []bank.Soal{{
		ID: 3, UjianID: 7, Urutan: 1, Tipe: bank.TipePG, Pertanyaan: "<script>alert(1)</script>",
		Opsi:  json.RawMessage(`[{"id":"A","teks":"<b>"},{"id":"B","teks":"Dua"},{"id":"C","teks":"Tiga"},{"id":"D","teks":"Empat"}]`),
		Kunci: json.RawMessage(`"B"`), BobotSeratus: 250,
	}}}
	h := routerSoal(t, sp, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/ujian/7/soal", "", "tok-admin"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status daftar = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{"Bank soal", "Ujian &lt;b&gt;", "&lt;script&gt;alert(1)&lt;/script&gt;", "&lt;b&gt;", "name=\"opsi_A\"", "Pratinjau"} {
		if !strings.Contains(body, want) {
			t.Fatalf("halaman tidak memuat %q", want)
		}
	}
	if strings.Contains(body, "<script>alert(1)</script>") || strings.Contains(body, "<b>") {
		t.Fatal("data soal tidak di-escape")
	}

	sp.daftar = nil
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/guru/ujian/7/soal", "", "tok-guru"))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Belum ada soal") {
		t.Fatalf("state kosong: status=%d", rec.Code)
	}
}

func TestSoalHalaman_BuatDanValidasi(t *testing.T) {
	sp := &soalHalamanPalsu{}
	h := routerSoal(t, sp, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/guru/ujian/7/soal", formPG(nil), "tok-guru"))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/guru/ujian/7/soal?pesan=soal-dibuat" {
		t.Fatalf("buat: status=%d lokasi=%q", rec.Code, rec.Header().Get("Location"))
	}
	if sp.panggilBuat != 1 || sp.masukan.Tipe != bank.TipePG || string(sp.masukan.Kunci) != `"B"` || sp.masukan.BobotSeratus != 200 {
		t.Fatalf("masukan buat: %+v", sp.masukan)
	}
	var opsi []bank.OpsiPG
	if err := json.Unmarshal(sp.masukan.Opsi, &opsi); err != nil || len(opsi) != 4 || opsi[0].ID != "A" {
		t.Fatalf("opsi buat: %s, err=%v", sp.masukan.Opsi, err)
	}

	sp.panggilBuat = 0
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/7/soal", formPG(map[string]string{"opsi_C": ""}), "tok-admin"))
	if rec.Code != http.StatusBadRequest || sp.panggilBuat != 0 || !strings.Contains(rec.Body.String(), "Periksa isian soal") {
		t.Fatalf("validasi: status=%d panggil=%d body=%s", rec.Code, sp.panggilBuat, rec.Body.String())
	}
}

func TestSoalHalaman_UbahPG(t *testing.T) {
	sp := &soalHalamanPalsu{daftar: []bank.Soal{{
		ID: 4, UjianID: 7, Urutan: 1, Tipe: bank.TipePG, Pertanyaan: "Lama", ArahTeks: "rtl",
		Opsi:  json.RawMessage(`[{"id":"A","teks":"Satu"},{"id":"B","teks":"Dua"},{"id":"C","teks":"Tiga"},{"id":"D","teks":"Empat"}]`),
		Kunci: json.RawMessage(`"C"`), BobotSeratus: 125,
	}}}
	h := routerSoal(t, sp, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/guru/ujian/7/soal?ubah=4", "", "tok-guru"))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET ubah = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{`action="/guru/ujian/7/soal/4"`, `value="rtl" selected`, `value="C" checked`, `value="1.25"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("form ubah tidak memuat %q", want)
		}
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/guru/ujian/7/soal/4", formPG(map[string]string{"pertanyaan": "Baru"}), "tok-guru"))
	if rec.Code != http.StatusSeeOther || sp.panggilUbah != 1 || sp.soalID != 4 || sp.masukan.Pertanyaan != "Baru" {
		t.Fatalf("POST ubah: status=%d panggil=%d id=%d masukan=%+v", rec.Code, sp.panggilUbah, sp.soalID, sp.masukan)
	}
}

func TestSoalHalaman_AksiDanGalatDomain(t *testing.T) {
	sp := &soalHalamanPalsu{daftar: []bank.Soal{
		{ID: 1, UjianID: 7, Urutan: 1, Tipe: bank.TipePG, Pertanyaan: "Satu", Opsi: json.RawMessage(`[{"id":"A","teks":"Satu"},{"id":"B","teks":"Dua"},{"id":"C","teks":"Tiga"},{"id":"D","teks":"Empat"}]`), Kunci: json.RawMessage(`"A"`)},
		{ID: 2, UjianID: 7, Urutan: 2, Tipe: bank.TipeEssayKertas, Pertanyaan: "Dua"},
	}}
	h := routerSoal(t, sp, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/7/soal/urutan", "soal_id=1&geser=turun", "tok-admin"))
	if rec.Code != http.StatusSeeOther || len(sp.urutan) != 2 || sp.urutan[0] != 2 || sp.urutan[1] != 1 {
		t.Fatalf("urut: status=%d urutan=%v", rec.Code, sp.urutan)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/7/soal/2/hapus", "", "tok-admin"))
	if rec.Code != http.StatusSeeOther || sp.panggilHapus != 1 {
		t.Fatalf("hapus: status=%d panggil=%d", rec.Code, sp.panggilHapus)
	}

	sp.errBuat = akses.ErrTidakBerwenang
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/7/soal", formPG(nil), "tok-admin"))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("galat akses domain: status=%d", rec.Code)
	}

	sp.errBuat = errors.New("db mati")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/7/soal", formPG(nil), "tok-admin"))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("galat server domain: status=%d", rec.Code)
	}
}

func TestSoalHalaman_UbahTolakNonPGDanSoalLuarUjian(t *testing.T) {
	sp := &soalHalamanPalsu{daftar: []bank.Soal{
		{ID: 2, UjianID: 7, Urutan: 1, Tipe: bank.TipeEssayKertas, Pertanyaan: "Uraian"},
	}}
	h := routerSoal(t, sp, nil)
	for _, soalID := range []string{"2", "99"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/7/soal/"+soalID, formPG(nil), "tok-admin"))
		if rec.Code != http.StatusNotFound || sp.panggilUbah != 0 {
			t.Fatalf("ubah soal %s: status=%d panggilUbah=%d, harus 404 tanpa memanggil domain", soalID, rec.Code, sp.panggilUbah)
		}
	}
}
