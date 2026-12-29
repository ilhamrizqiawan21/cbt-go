package halaman_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"cbt-go/internal/auth"
	"cbt-go/internal/ujian"
)

type jadwalPalsu struct {
	verifikatorPalsu
	rencana []ujian.RencanaUjian
	galat   []ujian.GalatJadwal
	simpan  ujian.PengaturanJadwal
	errSimp error
}

func (j *jadwalPalsu) SiapkanJadwal(context.Context, auth.Pelaku, string, string) ([]ujian.RencanaUjian, []ujian.GalatJadwal, error) {
	return j.rencana, j.galat, nil
}
func (j *jadwalPalsu) SimpanJadwal(_ context.Context, _ auth.Pelaku, _ string, a ujian.PengaturanJadwal) (int, error) {
	j.simpan = a
	return len(j.rencana), j.errSimp
}

func TestJadwalUjian_Halaman(t *testing.T) {
	mulai := wib(2026, 12, 30, 7, 30)
	j := &jadwalPalsu{rencana: []ujian.RencanaUjian{{Baris: 2, Judul: "PAS <b>MTK</b> Kelas 7", NamaKelas: "7A, 7B", Mulai: mulai, Selesai: mulai, DurasiMenit: 90}}}
	h := siapkanRouterDengan(t, j)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/ujian/jadwal", "", "tok-guru"))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("guru: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/ujian/jadwal", "", "tok-admin"))
	if b := rec.Body.String(); rec.Code != http.StatusOK || !strings.Contains(b, `value="30"`) || !strings.Contains(b, "Periksa jadwal") {
		t.Fatalf("form kosong: %d", rec.Code)
	}
	form := url.Values{"teks": {"x"}, "jenis": {"PAS"}, "target_pg": {"30"}, "aksi": {"periksa"}}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/jadwal", form.Encode(), "tok-admin"))
	b := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(b, "Simpan 1 ujian") || !strings.Contains(b, `formaction="/admin/ujian/jadwal?aksi=simpan"`) || strings.Contains(b, "<b>MTK</b>") || !strings.Contains(b, "7A, 7B") {
		t.Fatalf("pratinjau: %d", rec.Code)
	}
	j.galat = []ujian.GalatJadwal{{Baris: 3, Pesan: "Mapel \"X\" tidak ditemukan."}}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/jadwal", form.Encode(), "tok-admin"))
	if b := rec.Body.String(); rec.Code != http.StatusBadRequest || strings.Contains(b, "Simpan 1 ujian") || !strings.Contains(b, "Baris 3:") {
		t.Fatalf("galat: %d", rec.Code)
	}
	j.galat = nil
	// Tombol simpan dinonaktifkan dasar.js saat submit, jadi aksi datang dari URL formaction.
	form.Del("aksi")
	form.Set("tenggat", "2026-12-23T15:00")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/jadwal?aksi=simpan", form.Encode(), "tok-admin"))
	if rec.Code != http.StatusSeeOther || !strings.HasPrefix(rec.Header().Get("Location"), "/admin/verifikasi-soal?pesan=jadwal") {
		t.Fatalf("simpan: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if j.simpan.Target.PG != 30 || j.simpan.Tenggat == nil || j.simpan.Jenis != "PAS" {
		t.Fatalf("pengaturan: %+v", j.simpan)
	}
	form.Set("target_pg", "x")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodPost, "/admin/ujian/jadwal?aksi=simpan", form.Encode(), "tok-admin"))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Target soal harus angka") {
		t.Fatalf("target salah: %d", rec.Code)
	}
}
