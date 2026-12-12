package halaman_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/laporan"
)

type antreanPalsu struct {
	pantauPalsu
	baris   []laporan.BarisAntreanEssay
	panggil int
}

func (a *antreanPalsu) AntreanEssay(context.Context, auth.Pelaku) ([]laporan.BarisAntreanEssay, error) {
	a.panggil++
	return a.baris, nil
}

func routerAntrean(t *testing.T, a *antreanPalsu) http.Handler {
	t.Helper()
	return siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 7, Nama: "Admin", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 8, Nama: "Guru", Peran: auth.PeranGuru},
		}},
		Pantau: a,
	})
}

func TestAntreanEssay_AksesIsiDanKosong(t *testing.T) {
	a := &antreanPalsu{baris: []laporan.BarisAntreanEssay{{UjianID: 5, Judul: "PTS <b>IPA</b>", Mapel: "IPA", Selesai: time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC), Menunggu: 3, Dikirim: 30}}}
	h := routerAntrean(t, a)
	if rec := jalankanEssay(h, reqToken("GET", "/guru/perlu-dinilai", "", "")); rec.Code != http.StatusSeeOther {
		t.Errorf("anonim: %d", rec.Code)
	}
	if rec := jalankanEssay(h, reqToken("GET", "/guru/perlu-dinilai", "", "tok-admin")); rec.Code != http.StatusForbidden {
		t.Errorf("admin di rute guru: %d", rec.Code)
	}
	if a.panggil != 0 {
		t.Fatalf("domain tidak boleh dipanggil saat akses ditolak")
	}
	rec := jalankanEssay(h, reqToken("GET", "/guru/perlu-dinilai", "", "tok-guru"))
	if rec.Code != http.StatusOK {
		t.Fatalf("guru: %d", rec.Code)
	}
	r := rec.Body.String()
	if strings.Contains(r, "<b>IPA</b>") || !strings.Contains(r, "PTS &lt;b&gt;IPA&lt;/b&gt;") {
		t.Errorf("judul harus di-escape")
	}
	for _, s := range []string{`href="/guru/ujian/5/nilai-essay"`, `href="/guru/perlu-dinilai"`, "dari 30 selesai"} {
		if !strings.Contains(r, s) {
			t.Errorf("halaman tidak memuat %q", s)
		}
	}
	a.baris = nil
	r = jalankanEssay(h, reqToken("GET", "/guru/perlu-dinilai", "", "tok-guru")).Body.String()
	if !strings.Contains(r, "Tidak ada essay yang menunggu penilaian") {
		t.Errorf("keadaan kosong tidak tampil")
	}
}
