package apisiswa_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"cbt-go/internal/apisiswa"
	"cbt-go/internal/auth"
	"cbt-go/internal/httpx"
	"cbt-go/internal/sesi"
)

// layananKeluar menambah KeluarAplikasi (EB-02) pada tiruan bersama.
type layananKeluar struct {
	layananTiruan
	pinBenar string
	errSesi  error
	panggil  int
	pin      string
}

func (l *layananKeluar) KeluarAplikasi(_ context.Context, p sesi.Perangkat, id uint64, pin string) error {
	l.panggil++
	l.catat("keluar", p, id)
	l.pin = pin
	if l.errSesi != nil {
		return l.errSesi
	}
	if pin != l.pinBenar {
		return sesi.ErrPINKeluarSalah
	}
	return nil
}

func muxKeluar(l *layananKeluar) *http.ServeMux {
	m := http.NewServeMux()
	apisiswa.Pasang(m, apisiswa.Deps{Sesi: l, Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	return m
}

func TestAPI_KeluarAplikasi(t *testing.T) {
	t.Parallel()
	l := &layananKeluar{pinBenar: "482913"}
	m := muxKeluar(l)
	a := auth.Pelaku{ID: 201, Peran: auth.PeranSiswa, DeviceHash: "dev-a", Jenis: "hp", Aplikasi: "1.1.0"}
	b := auth.Pelaku{ID: 202, Peran: auth.PeranSiswa, DeviceHash: "dev-b", Jenis: "hp", Aplikasi: "1.1.0"}
	kirim := func(p *auth.Pelaku, body string) *httptest.ResponseRecorder {
		return minta(m, "POST", "/api/sesi/5/keluar-aplikasi", body, "application/json", p)
	}

	w := kirim(&a, `{"pin":"482913"}`)
	if w.Code != http.StatusNoContent || l.id != 5 || l.p.DeviceHash != "dev-a" || l.p.SiswaID != 201 || l.pin != "482913" {
		t.Fatalf("PIN benar: status=%d p=%+v id=%d pin=%q", w.Code, l.p, l.id, l.pin)
	}
	cacheUji(t, w)

	galatUji(t, kirim(&a, `{"pin":`), http.StatusBadRequest, httpx.KodeTidakValid)

	for i := 0; i < sesi.MaksSalahPINKeluar-1; i++ {
		galatUji(t, kirim(&a, `{"pin":"000000"}`), http.StatusForbidden, httpx.KodeTerlarang)
	}
	// Galat sesi (bukan PIN salah) tidak menambah hitungan percobaan.
	l.errSesi = sesi.ErrSesiTidakAktif
	galatUji(t, kirim(&a, `{"pin":"000000"}`), http.StatusForbidden, httpx.KodeSesiTidakAktif)
	l.errSesi = nil
	galatUji(t, kirim(&a, `{"pin":"000000"}`), http.StatusTooManyRequests, httpx.KodeTerlaluBanyak)

	sebelum := l.panggil
	w = kirim(&a, `{"pin":"482913"}`)
	galatUji(t, w, http.StatusTooManyRequests, httpx.KodeTerlaluBanyak)
	if ra := w.Header().Get("Retry-After"); ra == "" || ra == "0" {
		t.Fatalf("Retry-After=%q", ra)
	}
	if l.panggil != sebelum {
		t.Fatal("selama jeda, layanan tidak boleh dipanggil")
	}
	if w := kirim(&b, `{"pin":"482913"}`); w.Code != http.StatusNoContent {
		t.Fatalf("siswa lain terkena batas: %d", w.Code)
	}
}
