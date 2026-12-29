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
	"cbt-go/internal/ujian"
)

type verifikatorPalsu struct {
	kelolaUjianPalsu
	daftar  []ujian.BarisVerifikasi
	jumlah  ujian.JumlahSoal
	aksi    []string
	catatan string
	ids     []uint64
	aturan  ujian.AturanSoal
	err     error
}

func (v *verifikatorPalsu) AjukanSoal(_ context.Context, _ auth.Pelaku, id uint64) error {
	v.aksi = append(v.aksi, "ajukan")
	return v.err
}
func (v *verifikatorPalsu) TarikPengajuan(context.Context, auth.Pelaku, uint64) error {
	v.aksi = append(v.aksi, "tarik")
	return v.err
}
func (v *verifikatorPalsu) LoloskanSoal(context.Context, auth.Pelaku, uint64) error {
	v.aksi = append(v.aksi, "loloskan")
	return v.err
}
func (v *verifikatorPalsu) MintaRevisi(_ context.Context, _ auth.Pelaku, _ uint64, c string) error {
	v.aksi, v.catatan = append(v.aksi, "revisi"), c
	if strings.TrimSpace(c) == "" {
		return ujian.ErrCatatanSoal
	}
	return v.err
}
func (v *verifikatorPalsu) AturSoalMassal(_ context.Context, _ auth.Pelaku, ids []uint64, a ujian.AturanSoal) (int, error) {
	v.ids, v.aturan = ids, a
	return len(ids), v.err
}
func (v *verifikatorPalsu) DaftarVerifikasi(context.Context, auth.Pelaku, string) ([]ujian.BarisVerifikasi, error) {
	return v.daftar, nil
}
func (v *verifikatorPalsu) HitungSoal(context.Context, auth.Pelaku, uint64) (ujian.JumlahSoal, error) {
	return v.jumlah, nil
}

func routerVerifikasi(t *testing.T, v *verifikatorPalsu) http.Handler {
	return siapkanRouterDengan(t, v)
}

func siapkanRouterDengan(t *testing.T, ku halaman.PengelolaUjian) http.Handler {
	return siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 77, Nama: "Admin", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 8, Nama: "Guru", Peran: auth.PeranGuru},
		}},
		KelolaUjian: ku,
		Soal:        &soalHalamanPalsu{},
	})
}

func TestVerifikasiSoal_PapanBenarSalahDanJadwalMultiHari(t *testing.T) {
	mulai := wib(2026, 12, 28, 18, 30)
	v := &verifikatorPalsu{daftar: []ujian.BarisVerifikasi{
		{Ujian: ujian.Ujian{ID: 7, Judul: "Contoh", Mulai: mulai, Selesai: wib(2027, 1, 27, 19, 30), StatusSoal: ujian.StatusSoalDraf},
			NamaMapel: "MTK", Jumlah: ujian.JumlahSoal{PG: 2, Jodoh: 1, Essay: 1, BS: 1, Total: 5}},
		{Ujian: ujian.Ujian{ID: 8, Judul: "Tanpa BS", Mulai: mulai, Selesai: mulai.Add(time.Hour), StatusSoal: ujian.StatusSoalDraf},
			NamaMapel: "IPA", Jumlah: ujian.JumlahSoal{PG: 1, Total: 1}},
	}}
	rec := httptest.NewRecorder()
	routerVerifikasi(t, v).ServeHTTP(rec, reqToken(http.MethodGet, "/admin/verifikasi-soal", "", "tok-admin"))
	b := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if n := strings.Count(b, "Benar-salah "); n != 1 {
		t.Fatalf("hitungan benar-salah tampil %d kali, ingin 1 (hanya ujian yang punya)", n)
	}
	if !strings.Contains(b, "Benar-salah 1") {
		t.Fatal("hitungan benar-salah tidak tampil")
	}
	if !strings.Contains(b, "27 Jan 2027 19.30") {
		t.Fatal("jadwal multi-hari tanpa tanggal selesai")
	}
	if !strings.Contains(b, "18.30–19.30 WIB") {
		t.Fatal("jadwal satu hari berubah format")
	}
}

func TestVerifikasiSoal_Papan(t *testing.T) {
	mulai := wib(2026, 12, 30, 7, 30)
	v := &verifikatorPalsu{daftar: []ujian.BarisVerifikasi{
		{Ujian: ujian.Ujian{ID: 5, Judul: "PAS <i>Ganjil</i>", Mulai: mulai, Selesai: mulai.Add(90 * time.Minute), StatusSoal: ujian.StatusSoalDiajukan,
			Target: ujian.TargetSoal{PG: 30, Jodoh: 10, Essay: 5}}, NamaMapel: "IPA", Pengampu: "Bu Sari", Kelas: "7A, 7B",
			Jumlah: ujian.JumlahSoal{PG: 30, Jodoh: 8, Essay: 5, Total: 43}},
		{Ujian: ujian.Ujian{ID: 6, Judul: "PAS", Mulai: mulai, Selesai: mulai.Add(time.Hour), StatusSoal: ujian.StatusSoalDraf}, NamaMapel: "IPS"},
	}}
	h := routerVerifikasi(t, v)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/verifikasi-soal", "", "tok-guru"))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("guru membuka papan: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/verifikasi-soal?pesan=diloloskan", "", "tok-admin"))
	b := rec.Body.String()
	if rec.Code != http.StatusOK || strings.Contains(b, "<i>Ganjil</i>") {
		t.Fatalf("status %d atau judul tidak di-escape", rec.Code)
	}
	for _, w := range []string{"Menunggu panitia", "Bu Sari", "7A, 7B", "PG 30/30", "Jodoh 8/10", `action="/admin/ujian/5/soal/loloskan"`,
		`href="/admin/verifikasi-soal?revisi=5"`, "Soal diloloskan", `href="/admin/verifikasi-soal?status=diajukan"`} {
		if !strings.Contains(b, w) {
			t.Fatalf("papan tanpa %q", w)
		}
	}
	if strings.Contains(b, "/admin/ujian/6/soal/loloskan") {
		t.Fatal("ujian tanpa soal tidak boleh punya tombol Loloskan")
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/verifikasi-soal?revisi=5", "", "tok-admin"))
	if b := rec.Body.String(); !strings.Contains(b, `action="/admin/ujian/5/soal/revisi"`) || !strings.Contains(b, "IPA · PAS") {
		t.Fatal("dialog revisi tidak terbuka")
	} else if strings.Contains(b, "Tenggat ujian ini sudah lewat") {
		t.Fatal("ujian tanpa tenggat diberi peringatan tenggat lewat")
	}
	lewat := wib(2020, 1, 1, 7, 0)
	v.daftar[0].TenggatSoal = &lewat
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/verifikasi-soal?revisi=5", "", "tok-admin"))
	if !strings.Contains(rec.Body.String(), "Tenggat ujian ini sudah lewat") {
		t.Fatal("dialog revisi tanpa peringatan tenggat lewat")
	}
	v.daftar[0].TenggatSoal = nil

	form := url.Values{"catatan": {" "}, "kembali": {"papan"}}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/5/soal/revisi", form.Encode(), "tok-admin"))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Tulis catatan untuk guru") {
		t.Fatalf("revisi kosong: %d", rec.Code)
	}
	form.Set("catatan", "Soal 4 ganda")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/5/soal/revisi", form.Encode(), "tok-admin"))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/verifikasi-soal?pesan=direvisi" || v.catatan != "Soal 4 ganda" {
		t.Fatalf("revisi: %d %q", rec.Code, rec.Header().Get("Location"))
	}

	atur := url.Values{"ujian_id": {"5", "6"}, "ubah_tenggat": {"1"}, "tenggat": {"2026-12-29T15:00"}, "ubah_target": {"1"},
		"target_pg": {"30"}, "target_jodoh": {"10"}, "target_essay": {"5"}}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/verifikasi-soal/atur", atur.Encode(), "tok-admin"))
	if rec.Code != http.StatusSeeOther || !strings.HasSuffix(rec.Header().Get("Location"), "pesan=diatur") {
		t.Fatalf("atur: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if len(v.ids) != 2 || v.aturan.Tenggat == nil || v.aturan.Tenggat.Hour() != 15 || v.aturan.Target.Jodoh != 10 {
		t.Fatalf("aturan terbaca salah: %+v %+v", v.ids, v.aturan)
	}
	atur.Set("target_pg", "abc")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/verifikasi-soal/atur", atur.Encode(), "tok-admin"))
	if !strings.HasSuffix(rec.Header().Get("Location"), "pesan=galat-target") {
		t.Fatalf("target salah: %q", rec.Header().Get("Location"))
	}
	kosong := url.Values{"ujian_id": {"5"}, "ubah_target": {"1"}}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/verifikasi-soal/atur", kosong.Encode(), "tok-admin"))
	if !strings.HasSuffix(rec.Header().Get("Location"), "pesan=galat-target-kosong") {
		t.Fatalf("target kosong: %q", rec.Header().Get("Location"))
	}
	semua := url.Values{"semua": {"1"}, "ubah_target": {"1"}, "target_pg": {"25"}}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/verifikasi-soal/atur", semua.Encode(), "tok-admin"))
	if len(v.ids) != 2 || v.aturan.Target.PG != 25 {
		t.Fatalf("semua ujian di daftar: %+v", v.ids)
	}
}

func TestVerifikasiSoal_PanelHalamanSoal(t *testing.T) {
	lewat := wib(2020, 1, 1, 7, 0)
	kasus := []struct {
		nama, token string
		u           ujian.Ujian
		ada, tidak  []string
	}{
		{"guru draf", "tok-guru", ujian.Ujian{ID: 7, Judul: "U", StatusSoal: ujian.StatusSoalDraf, Target: ujian.TargetSoal{PG: 30}},
			[]string{"Belum diajukan", `action="/guru/ujian/7/soal/ajukan"`, "Tambah pilihan ganda", "/ 30"}, []string{"Loloskan", "Terkunci"}},
		{"guru diajukan", "tok-guru", ujian.Ujian{ID: 7, Judul: "U", StatusSoal: ujian.StatusSoalDiajukan},
			[]string{"Menunggu panitia", `action="/guru/ujian/7/soal/tarik"`, "Terkunci"}, []string{"Tambah pilihan ganda", "/soal/ajukan"}},
		{"guru revisi", "tok-guru", ujian.Ujian{ID: 7, Judul: "U", StatusSoal: ujian.StatusSoalRevisi, CatatanSoal: "Perbaiki <b>no 2</b>"},
			[]string{"Catatan panitia", "Perbaiki &lt;b&gt;no 2&lt;/b&gt;", "/soal/ajukan", "Tambah pilihan ganda"}, nil},
		{"guru lewat tenggat", "tok-guru", ujian.Ujian{ID: 7, Judul: "U", StatusSoal: ujian.StatusSoalDraf, TenggatSoal: &lewat},
			[]string{"sudah lewat", "Terkunci"}, []string{"Tambah pilihan ganda", "/soal/ajukan"}},
		{"admin lolos", "tok-admin", ujian.Ujian{ID: 7, Judul: "U", StatusSoal: ujian.StatusSoalLolos},
			[]string{"Lolos, dikunci", "Tambah pilihan ganda", `href="/admin/verifikasi-soal?revisi=7"`}, []string{"Terkunci", "/soal/loloskan"}},
		{"admin diajukan", "tok-admin", ujian.Ujian{ID: 7, Judul: "U", StatusSoal: ujian.StatusSoalDiajukan},
			[]string{`action="/admin/ujian/7/soal/loloskan"`}, nil},
	}
	for _, k := range kasus {
		v := &verifikatorPalsu{kelolaUjianPalsu: kelolaUjianPalsu{ambil: map[uint64]ujian.Ujian{7: k.u}}, jumlah: ujian.JumlahSoal{PG: 3, Total: 3}}
		h := routerVerifikasi(t, v)
		awal := "/guru"
		if k.token == "tok-admin" {
			awal = "/admin"
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqToken(http.MethodGet, awal+"/ujian/7/soal", "", k.token))
		b := rec.Body.String()
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d", k.nama, rec.Code)
		}
		for _, w := range k.ada {
			if !strings.Contains(b, w) {
				t.Fatalf("%s: tanpa %q", k.nama, w)
			}
		}
		for _, w := range k.tidak {
			if strings.Contains(b, w) {
				t.Fatalf("%s: tidak boleh ada %q", k.nama, w)
			}
		}
	}

	v := &verifikatorPalsu{err: ujian.ErrTenggatSoal}
	h := routerVerifikasi(t, v)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/guru/ujian/7/soal/ajukan", "", "tok-guru"))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/guru/ujian/7/soal?pesan=galat-tenggat" {
		t.Fatalf("ajukan lewat tenggat: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/guru/ujian/7/soal/loloskan", "", "tok-guru"))
	if rec.Code == http.StatusSeeOther {
		t.Fatal("guru tidak punya rute loloskan")
	}
}
