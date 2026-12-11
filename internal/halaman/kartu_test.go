package halaman_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/halaman"
	"cbt-go/internal/master"
)

func siswaKartu(n int) []master.SiswaTerimpor {
	out := make([]master.SiswaTerimpor, n)
	for i := range out {
		out[i] = master.SiswaTerimpor{ID: uint64(i + 1), NIS: fmt.Sprintf("NIS-%02d", i+1), Nama: fmt.Sprintf("Siswa %02d <b>", i+1), NamaKelas: "7A", PIN: fmt.Sprintf("%06d", 100000+i)}
	}
	return out
}

func TestImpor_HasilTanpaLembarKartuDanPIN(t *testing.T) {
	jam := func() time.Time { return time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC) }
	pratinjau := halaman.BaruPratinjauMemori(halaman.UmurPratinjauImpor, halaman.MaksPratinjauImpor, jam)
	ip := &pengimporPalsu{hasilSimpan: siswaKartu(9)}
	h := siapkanRouterImpor(t, ip, pratinjau, []master.Kelas{{ID: 5, Nama: "7A", Tingkat: 7}}, nil)
	tok, _ := pratinjau.Taruh(77, master.FormatCSV, []master.BarisImpor{{Baris: 2, NIS: "1", Nama: "A", Kelas: "7A"}})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/siswa/impor/simpan", url.Values{"token": {tok}}.Encode()))
	b := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(b, "9 siswa berhasil disimpan") {
		t.Fatalf("hasil impor: status %d", rec.Code)
	}
	for _, dilarang := range []string{`class="lembar"`, `class="kartu-login"`, "Cetak kartu", "js/kartu.js", "100000"} {
		if strings.Contains(b, dilarang) {
			t.Fatalf("hasil impor tidak boleh memuat %q", dilarang)
		}
	}
}
