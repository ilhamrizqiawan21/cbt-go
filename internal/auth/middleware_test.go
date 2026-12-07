package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type penyimpanTes struct {
	err   error
	calls int
}

func (p *penyimpanTes) Buat(context.Context, SesiBaru) (SesiTerbit, error) { return SesiTerbit{}, nil }
func (p *penyimpanTes) Hapus(context.Context, string) error                { return nil }
func (p *penyimpanTes) Cari(context.Context, string) (Pelaku, error) {
	p.calls++
	return Pelaku{ID: 42, Peran: PeranAdmin}, p.err
}
func TestSesi_FlagCookie(t *testing.T) {
	exp := time.Date(2026, 12, 8, 12, 0, 0, 0, time.FixedZone("WIB", 7*3600))
	for _, aman := range []bool{false, true} {
		for _, hapus := range []bool{false, true} {
			w := httptest.NewRecorder()
			if hapus {
				HapusCookie(w, aman)
			} else {
				TulisCookie(w, SesiTerbit{Token: "uji-token", Kedaluwarsa: exp}, aman)
			}
			cs := w.Result().Cookies()
			if len(cs) != 1 {
				t.Fatal("jumlah cookie")
			}
			c := cs[0]
			if c.Name != NamaCookie || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.Domain != "" || c.Secure != aman {
				t.Fatalf("flag cookie salah: %+v", c)
			}
			if hapus {
				if c.MaxAge != -1 || c.Value != "" || !c.Expires.Before(exp) {
					t.Fatal("cookie hapus salah")
				}
			} else if c.Value != "uji-token" || !c.Expires.Equal(exp) {
				t.Fatal("cookie terbit salah")
			}
		}
	}
}
func TestSesi_Middleware(t *testing.T) {
	for _, tc := range []struct {
		name, token   string
		err           error
		status, calls int
		pelaku, hapus bool
	}{
		{name: "tanpa cookie", status: 204},
		{name: "sah", token: "token", status: 204, calls: 1, pelaku: true},
		{name: "kedaluwarsa", token: "token", err: fmt.Errorf("cari: %w", ErrSesiKedaluwarsa), status: 204, calls: 1, hapus: true},
		{name: "galat DB", token: "token", err: errors.New("rahasia database"), status: 500, calls: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := &penyimpanTes{err: tc.err}
			called := false
			h := Sesi(p, false, slog.Default())(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				pel, ok := PelakuDari(r.Context())
				if ok != tc.pelaku || (ok && pel.ID != 42) {
					t.Error("context pelaku salah")
				}
				w.WriteHeader(204)
			}))
			r := httptest.NewRequest("GET", "https://sekolah/", nil)
			if tc.token != "" {
				r.AddCookie(&http.Cookie{Name: NamaCookie, Value: tc.token})
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.status || p.calls != tc.calls || called != (tc.status == 204) {
				t.Fatalf("status/calls/next %d/%d/%v", w.Code, p.calls, called)
			}
			if (len(w.Result().Cookies()) > 0) != tc.hapus {
				t.Fatal("penghapusan cookie salah")
			}
			if tc.status == 500 && w.Body.String() != "{\"error\":{\"kode\":\"internal\",\"pesan\":\"Terjadi kesalahan pada server\"}}\n" {
				t.Fatal("galat tidak standar/bocor")
			}
		})
	}
}

func TestSesi_HapusCookieIkutConfig(t *testing.T) {
	p := &penyimpanTes{err: ErrSesiKedaluwarsa}
	h := Sesi(p, true, slog.Default())(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(204)
	}))
	// Request HTTP biasa (tanpa TLS), mensimulasikan traffic di belakang reverse proxy TLS.
	r := httptest.NewRequest("GET", "http://sekolah/", nil)
	r.AddCookie(&http.Cookie{Name: NamaCookie, Value: "token-kedaluwarsa"})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	cs := w.Result().Cookies()
	if len(cs) != 1 {
		t.Fatalf("jumlah cookie = %d, harap 1", len(cs))
	}
	c := cs[0]
	if !c.Secure || c.MaxAge != -1 {
		t.Fatalf("cookie penghapus tidak mengikuti aman=true: %+v", c)
	}
}
