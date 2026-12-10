package halaman_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Tombol Keluar tetap punya nama aksesibel saat labelnya disembunyikan di layar sempit.
func TestTopbar_KeluarBisaIkonSaja(t *testing.T) {
	h := routerUjian(t, &kelolaUjianPalsu{}, wib(2026, 12, 10, 8, 0))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/ujian", "", "tok-admin"))
	b := rec.Body.String()
	for _, mau := range []string{`aria-label="Keluar"`, `title="Keluar"`, `<span class="teks-keluar">Keluar</span>`} {
		if !strings.Contains(b, mau) {
			t.Errorf("topbar tidak memuat %q", mau)
		}
	}
}
