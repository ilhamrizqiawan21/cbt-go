package halaman_test

import (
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

func TestBerandaAdmin_StateKosongRuangDanSlotPengawas(t *testing.T) {
	kini := wib(2026, 12, 29, 9, 0)
	base := halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{"tok-admin": {ID: 1, Nama: "Admin Uji", Peran: auth.PeranAdmin}}},
		Ujian:     &ujianPalsu{daftar: []ujian.Ujian{}},
		Jam:       func() time.Time { return kini },
	}

	// Tanpa ruang: tampil ajakan tambah ruang.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin", nil)
	req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-admin"})
	siapkanRouter(t, base).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Belum ada ruang ujian yang dibuat") {
		t.Fatalf("state kosong tanpa ruang tidak tampil: %d", rec.Code)
	}

	// Ada ruang, tetapi tidak ada jadwal/slot hari ini.
	d2 := base
	d2.Ruang = &ruangPengawasPalsu{ruangPalsu: ruangPalsu{daftar: []master.Ruang{{ID: 1, Nama: "Ruang A", JumlahBangku: 10}}}}
	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/admin", nil)
	req2.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-admin"})
	siapkanRouter(t, d2).ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK || !strings.Contains(rec2.Body.String(), "Belum ada jadwal ujian atau slot pengawas untuk hari ini") {
		t.Fatalf("state kosong tanpa slot tidak tampil: %d", rec2.Code)
	}
}
