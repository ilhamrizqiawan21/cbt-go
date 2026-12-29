package halaman_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/master"
	"cbt-go/internal/ujian"
)

type kesiapanPalsu struct {
	kelolaUjianPalsu
	hasil []ujian.Kesiapan
}

func (k *kesiapanPalsu) Kesiapan(context.Context, auth.Pelaku) ([]ujian.Kesiapan, error) {
	return k.hasil, nil
}

func TestKesiapan_Halaman(t *testing.T) {
	mulai := wib(2026, 12, 18, 7, 30)
	kp := &kesiapanPalsu{hasil: []ujian.Kesiapan{
		{UjianID: 3, Judul: "PAS <b>IPA</b>", Mapel: "IPA", Mulai: mulai, Selesai: mulai.Add(2 * time.Hour), Masalah: []ujian.Masalah{
			{Kode: "tanpa_soal", Tingkat: ujian.MasalahBahaya, Teks: "Belum ada soal."},
			{Kode: "pin", Tingkat: ujian.MasalahBahaya, Teks: "PIN mapel untuk kelas 8 belum dibuat."},
			{Kode: "tanpa_nomor", Tingkat: ujian.MasalahBahaya, Teks: "3 dari 3 peserta belum punya nomor peserta."},
		}},
		{UjianID: 4, Judul: "PAS Matematika", Mapel: "Matematika", Mulai: mulai, Selesai: mulai.Add(2 * time.Hour), JumlahSoal: 40, Rombel: 3, Peserta: 96,
			Masalah: []ujian.Masalah{{Kode: "bentrok", Tingkat: ujian.MasalahPeringatan, Teks: "Jadwal bertumpuk."}}},
	}}
	h := siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 77, Nama: "Admin Uji", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 88, Nama: "Guru Uji", Peran: auth.PeranGuru},
		}},
		KelolaUjian: kp,
		Ruang:       &ruangPalsu{ringkas: master.RingkasanRuang{JumlahRuang: 2, Kursi: 80, SiswaAktif: 96}},
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/kesiapan", "", "tok-guru"))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("guru: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/kesiapan", "", "tok-admin"))
	b := rec.Body.String()
	if rec.Code != http.StatusOK || strings.Contains(b, "<b>IPA</b>") {
		t.Fatalf("status %d atau judul tidak di-escape", rec.Code)
	}
	for _, w := range []string{"Perlu perbaikan", "Siap, ada catatan", `href="/admin/ujian/3/soal"`, `href="/admin/pin-ujian"`, `href="/admin/ujian?ubah=4"`, `href="/admin/siswa?nomor=kosong&amp;status=aktif"`, "Isi nomor peserta", "Kursi kurang 16"} {
		if !strings.Contains(b, w) {
			t.Fatalf("kesiapan tanpa %q", w)
		}
	}
	kosong := siapkanRouter(t, halaman.Deps{
		Penyimpan:   &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{"tok-admin": {ID: 77, Peran: auth.PeranAdmin}}},
		KelolaUjian: &kesiapanPalsu{},
	})
	rec = httptest.NewRecorder()
	kosong.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/kesiapan", "", "tok-admin"))
	if b := rec.Body.String(); !strings.Contains(b, "Tidak ada ujian terjadwal") || strings.Contains(b, "Ruang dan kursi") {
		t.Fatal("keadaan kosong tanpa ruang")
	}
}
