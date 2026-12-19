package halaman_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/gambar"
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

func formJodoh() string {
	v := url.Values{
		"tipe":       {"menjodohkan"},
		"pertanyaan": {"Pasangkan istilah"},
		"arah_teks":  {"rtl"},
		"bobot":      {"3,5"},
		"kiri_id":    {"k1", "k2"},
		"kiri_teks":  {"Satu", "Dua"},
		"kanan_id":   {"n1", "n2", "n3"},
		"kanan_teks": {"Jawaban satu", "Jawaban dua", "Pengecoh"},
		"kunci":      {"n2", "n1"},
	}
	return v.Encode()
}

func formEssay(overrides map[string]string) string {
	v := url.Values{
		"tipe":       {"essay_kertas"},
		"pertanyaan": {"Jelaskan langkahnya"},
		"arah_teks":  {"rtl"},
		"bobot":      {"4,25"},
	}
	for k, value := range overrides {
		v.Set(k, value)
	}
	return v.Encode()
}

func opsiJodohJSON() (json.RawMessage, json.RawMessage) {
	return json.RawMessage(`{"kiri":[{"id":"k1","teks":"Satu"},{"id":"k2","teks":"Dua"}],"kanan":[{"id":"n1","teks":"Jawaban satu"},{"id":"n2","teks":"Jawaban dua"},{"id":"n3","teks":"Pengecoh"}]}`), json.RawMessage(`{"k1":"n2","k2":"n1"}`)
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
	for _, want := range []string{"Soal ujian", "Ujian &lt;b&gt;", "&lt;script&gt;alert(1)&lt;/script&gt;", "&lt;b&gt;", "name=\"opsi_A\"", "Pratinjau"} {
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

func TestSoalHalaman_BuatDanUbahMenjodohkan(t *testing.T) {
	sp := &soalHalamanPalsu{}
	h := routerSoal(t, sp, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/guru/ujian/7/soal?tipe=menjodohkan", formJodoh(), "tok-guru"))
	if rec.Code != http.StatusSeeOther || sp.panggilBuat != 1 || sp.masukan.Tipe != bank.TipeMenjodohkan || sp.masukan.BobotSeratus != 350 {
		t.Fatalf("buat menjodohkan: status=%d panggil=%d tipe=%s bobot=%d", rec.Code, sp.panggilBuat, sp.masukan.Tipe, sp.masukan.BobotSeratus)
	}
	var opsi bank.OpsiJodoh
	var kunci bank.KunciJodoh
	if err := json.Unmarshal(sp.masukan.Opsi, &opsi); err != nil || len(opsi.Kiri) != 2 || len(opsi.Kanan) != 3 {
		t.Fatalf("opsi menjodohkan: %s, err=%v", sp.masukan.Opsi, err)
	}
	if err := json.Unmarshal(sp.masukan.Kunci, &kunci); err != nil || kunci["k1"] != "n2" || kunci["k2"] != "n1" {
		t.Fatalf("kunci menjodohkan: %s, err=%v", sp.masukan.Kunci, err)
	}

	opsiRaw, kunciRaw := opsiJodohJSON()
	sp.daftar = []bank.Soal{{ID: 4, UjianID: 7, Urutan: 1, Tipe: bank.TipeMenjodohkan, Pertanyaan: "Lama", ArahTeks: "rtl", Opsi: opsiRaw, Kunci: kunciRaw, BobotSeratus: 275}}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/guru/ujian/7/soal?ubah=4", "", "tok-guru"))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET ubah menjodohkan = %d: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{`action="/guru/ujian/7/soal/4"`, `value="k1"`, `value="n3"`, `value="n2" selected`, `value="2.75"`, "Ubah soal menjodohkan"} {
		if !strings.Contains(body, want) {
			t.Fatalf("form menjodohkan tidak memuat %q", want)
		}
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/guru/ujian/7/soal/4", formJodoh(), "tok-guru"))
	if rec.Code != http.StatusSeeOther || sp.panggilUbah != 1 || sp.soalID != 4 || sp.masukan.Tipe != bank.TipeMenjodohkan {
		t.Fatalf("ubah menjodohkan: status=%d panggil=%d id=%d tipe=%s", rec.Code, sp.panggilUbah, sp.soalID, sp.masukan.Tipe)
	}
}

func TestSoalHalaman_ValidasiMenjodohkan(t *testing.T) {
	v := url.Values{
		"tipe":       {"menjodohkan"},
		"pertanyaan": {"Pasangkan"},
		"arah_teks":  {"ltr"},
		"bobot":      {"2"},
		"kiri_id":    {"K!", "k1"},
		"kiri_teks":  {"Satu", "Dua"},
		"kanan_id":   {"n1"},
		"kanan_teks": {"Jawaban"},
		"kunci":      {"", "n9"},
	}
	sp := &soalHalamanPalsu{}
	h := routerSoal(t, sp, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/7/soal", v.Encode(), "tok-admin"))
	if rec.Code != http.StatusBadRequest || sp.panggilBuat != 0 {
		t.Fatalf("validasi menjodohkan: status=%d panggil=%d", rec.Code, sp.panggilBuat)
	}
	for _, want := range []string{"ID 1 sampai 8", "Pilih pasangan kanan"} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("galat validasi tidak memuat %q", want)
		}
	}
}

func TestSoalHalaman_MenjodohkanIDKosongOtomatis(t *testing.T) {
	v := url.Values{
		"tipe":       {"menjodohkan"},
		"pertanyaan": {"Pasangkan istilah"},
		"arah_teks":  {"ltr"},
		"bobot":      {"2"},
		"kiri_id":    {"", ""},
		"kiri_teks":  {"Satu", "Dua"},
		"kanan_id":   {"", ""},
		"kanan_teks": {"Jawaban satu", "Jawaban dua"},
		"kunci":      {"n2", "n1"},
	}
	sp := &soalHalamanPalsu{}
	h := routerSoal(t, sp, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/guru/ujian/7/soal", v.Encode(), "tok-guru"))
	if rec.Code != http.StatusSeeOther || sp.panggilBuat != 1 {
		t.Fatalf("status=%d panggil=%d body=%s", rec.Code, sp.panggilBuat, rec.Body.String())
	}
}

func TestSoalHalaman_DaftarMenjodohkanEscape(t *testing.T) {
	opsi, kunci := opsiJodohJSON()
	sp := &soalHalamanPalsu{daftar: []bank.Soal{{
		ID: 8, UjianID: 7, Urutan: 1, Tipe: bank.TipeMenjodohkan, Pertanyaan: "<script>alert(1)</script>",
		Opsi: opsi, Kunci: kunci, BobotSeratus: 200,
	}}}
	h := routerSoal(t, sp, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/ujian/7/soal", "", "tok-admin"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status daftar menjodohkan = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{"Menjodohkan", "Lihat pasangan", "&lt;script&gt;alert(1)&lt;/script&gt;", "Jawaban dua", "Pengecoh"} {
		if !strings.Contains(body, want) {
			t.Fatalf("daftar menjodohkan tidak memuat %q: %s", want, body)
		}
	}
	if strings.Contains(body, "<script>alert(1)</script>") {
		t.Fatal("pertanyaan menjodohkan tidak di-escape")
	}
}

func TestSoalHalaman_BuatDanUbahEssayKertas(t *testing.T) {
	sp := &soalHalamanPalsu{}
	h := routerSoal(t, sp, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/guru/ujian/7/soal", formEssay(nil), "tok-guru"))
	if rec.Code != http.StatusSeeOther || sp.panggilBuat != 1 || sp.masukan.Tipe != bank.TipeEssayKertas {
		t.Fatalf("buat essay: status=%d panggil=%d tipe=%s", rec.Code, sp.panggilBuat, sp.masukan.Tipe)
	}
	if len(sp.masukan.Opsi) != 0 || len(sp.masukan.Kunci) != 0 || sp.masukan.ArahTeks != "rtl" || sp.masukan.BobotSeratus != 425 {
		t.Fatalf("masukan essay: %+v", sp.masukan)
	}

	sp.daftar = []bank.Soal{{ID: 6, UjianID: 7, Urutan: 1, Tipe: bank.TipeEssayKertas, Pertanyaan: "Lama", ArahTeks: "ltr", BobotSeratus: 275}}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/guru/ujian/7/soal?ubah=6", "", "tok-guru"))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET ubah essay = %d: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{`action="/guru/ujian/7/soal/6"`, `value="2.75"`, "Ubah soal essay kertas", "Jawab soal ini di lembar jawaban kertas"} {
		if !strings.Contains(body, want) {
			t.Fatalf("form essay tidak memuat %q", want)
		}
	}
	if strings.Contains(body, `name="opsi_A"`) || strings.Contains(body, `name="kunci"`) {
		t.Fatal("form essay memuat pilihan atau kunci")
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/guru/ujian/7/soal/6", formEssay(map[string]string{"tipe": "pg", "pertanyaan": "Baru"}), "tok-guru"))
	if rec.Code != http.StatusSeeOther || sp.panggilUbah != 1 || sp.soalID != 6 || sp.masukan.Tipe != bank.TipeEssayKertas || sp.masukan.Pertanyaan != "Baru" {
		t.Fatalf("ubah essay: status=%d panggil=%d id=%d masukan=%+v", rec.Code, sp.panggilUbah, sp.soalID, sp.masukan)
	}
}

func TestSoalHalaman_ValidasiEssayKertas(t *testing.T) {
	sp := &soalHalamanPalsu{}
	h := routerSoal(t, sp, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/7/soal", formEssay(map[string]string{"pertanyaan": "", "arah_teks": "diagonal", "bobot": "0"}), "tok-admin"))
	if rec.Code != http.StatusBadRequest || sp.panggilBuat != 0 {
		t.Fatalf("validasi essay: status=%d panggil=%d", rec.Code, sp.panggilBuat)
	}
	for _, want := range []string{"Pertanyaan wajib diisi", "Pilih arah teks", "Bobot harus"} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("galat essay tidak memuat %q", want)
		}
	}
}

func TestSoalHalaman_DaftarEssayKertasEscape(t *testing.T) {
	sp := &soalHalamanPalsu{daftar: []bank.Soal{{
		ID: 11, UjianID: 7, Urutan: 1, Tipe: bank.TipeEssayKertas, Pertanyaan: "<script>alert(1)</script>", BobotSeratus: 400,
	}}}
	h := routerSoal(t, sp, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/ujian/7/soal", "", "tok-admin"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status daftar essay = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{"Essay kertas", "&lt;script&gt;alert(1)&lt;/script&gt;", "4,00", "Ubah soal 1"} {
		if !strings.Contains(body, want) {
			t.Fatalf("daftar essay tidak memuat %q", want)
		}
	}
	if strings.Contains(body, "<script>alert(1)</script>") {
		t.Fatal("pertanyaan essay tidak di-escape")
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

func TestSoalHalaman_UbahTolakSoalLuarUjian(t *testing.T) {
	sp := &soalHalamanPalsu{}
	h := routerSoal(t, sp, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/7/soal/99", formEssay(nil), "tok-admin"))
	if rec.Code != http.StatusNotFound || sp.panggilUbah != 0 {
		t.Fatalf("ubah soal luar ujian: status=%d panggilUbah=%d, harus 404 tanpa memanggil domain", rec.Code, sp.panggilUbah)
	}
}

func TestSoalHalaman_Gambar(t *testing.T) {
	sp := &soalHalamanPalsu{}
	dir := t.TempDir()
	store := gambar.Baru(dir)
	h := siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-guru":  {ID: 8, Nama: "Guru", Peran: auth.PeranGuru},
			"tok-siswa": {ID: 9, Nama: "Siswa", Peran: auth.PeranSiswa},
		}},
		KelolaUjian: &kelolaUjianPalsu{ambil: map[uint64]ujian.Ujian{7: {ID: 7, Judul: "Ujian"}}},
		Soal:        sp,
		GambarSoal:  store,
	})
	kirim := func(isi []byte) *httptest.ResponseRecorder {
		t.Helper()
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		for name, value := range map[string]string{"tipe": "essay_kertas", "pertanyaan": "Jelaskan gambar.", "bobot": "2"} {
			if err := mw.WriteField(name, value); err != nil {
				t.Fatal(err)
			}
		}
		f, err := mw.CreateFormFile("gambar", "soal.png")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write(isi); err != nil {
			t.Fatal(err)
		}
		if err := mw.Close(); err != nil {
			t.Fatal(err)
		}
		r := reqToken(http.MethodPost, "/guru/ujian/7/soal", body.String(), "tok-guru")
		r.Header.Set("Content-Type", mw.FormDataContentType())
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := kirim([]byte("<?php echo 1; ?>")); w.Code != http.StatusBadRequest || sp.panggilBuat != 0 {
		t.Fatalf("gambar palsu: status %d, mutasi %d", w.Code, sp.panggilBuat)
	}
	var pngBytes bytes.Buffer
	if err := png.Encode(&pngBytes, image.NewRGBA(image.Rect(0, 0, 3, 3))); err != nil {
		t.Fatal(err)
	}
	sp.errDaftar = akses.ErrTidakBerwenang
	if w := kirim(pngBytes.Bytes()); w.Code != http.StatusForbidden || sp.panggilBuat != 0 {
		t.Fatalf("ujian guru lain: status %d, mutasi %d", w.Code, sp.panggilBuat)
	}
	sp.errDaftar = nil
	if w := kirim(pngBytes.Bytes()); w.Code != http.StatusSeeOther || !gambar.NamaSah(sp.masukan.Gambar) {
		t.Fatalf("unggah PNG: status %d, nama %q", w.Code, sp.masukan.Gambar)
	}
	url := "/media/soal/" + sp.masukan.Gambar
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, url, nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("media anonim: %d", w.Code)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, reqToken(http.MethodGet, url, "", "tok-siswa"))
	if w.Code != http.StatusNotFound {
		t.Fatalf("media siswa tanpa handle DB harus gagal tertutup (404): %d", w.Code)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, reqToken(http.MethodGet, url, "", "tok-guru"))
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/png" ||
		w.Header().Get("Cache-Control") != "private, max-age=3600" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("media guru: status %d, header %v", w.Code, w.Header())
	}
}

// HO-359 #5: PG berlima (opsi E, G-103) dari impor harus bisa dibuka dan disimpan lewat form ubah.
func TestSoalHalaman_UbahPGLimaOpsi(t *testing.T) {
	sp := &soalHalamanPalsu{daftar: []bank.Soal{{
		ID: 4, UjianID: 7, Urutan: 1, Tipe: bank.TipePG, Pertanyaan: "Lama", ArahTeks: "ltr",
		Opsi:  json.RawMessage(`[{"id":"A","teks":"Satu"},{"id":"B","teks":"Dua"},{"id":"C","teks":"Tiga"},{"id":"D","teks":"Empat"},{"id":"E","teks":"Lima"}]`),
		Kunci: json.RawMessage(`"E"`), BobotSeratus: 200,
	}}}
	h := routerSoal(t, sp, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/guru/ujian/7/soal?ubah=4", "", "tok-guru"))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `value="Lima"`) || !strings.Contains(rec.Body.String(), `value="E" checked`) {
		t.Fatalf("GET ubah = %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/guru/ujian/7/soal/4", formPG(map[string]string{"opsi_E": "Lima", "kunci": "E"}), "tok-guru"))
	var opsi []bank.OpsiPG
	if rec.Code != http.StatusSeeOther || json.Unmarshal(sp.masukan.Opsi, &opsi) != nil || len(opsi) != 5 || string(sp.masukan.Kunci) != `"E"` {
		t.Fatalf("POST lima: status=%d masukan=%s %s", rec.Code, sp.masukan.Opsi, sp.masukan.Kunci)
	}
	sp.panggilUbah = 0
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/guru/ujian/7/soal/4", formPG(map[string]string{"kunci": "E"}), "tok-guru"))
	if rec.Code != http.StatusBadRequest || sp.panggilUbah != 0 {
		t.Fatalf("kunci E tanpa opsi E: status=%d panggil=%d", rec.Code, sp.panggilUbah)
	}
}
