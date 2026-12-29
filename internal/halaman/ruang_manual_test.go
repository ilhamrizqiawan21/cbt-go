package halaman_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"cbt-go/internal/master"
)

// Penempatan manual per kelas: daftar "Belum punya kursi" tampil walau belum ada siswa
// yang ditempatkan, bisa disaring per kelas, dan saringan ikut kembali setelah beri kursi.
func TestRuang_ManualPerKelas(t *testing.T) {
	rp := ruangIsi()
	rp.ringkas = master.RingkasanRuang{JumlahRuang: 1, Kursi: 4, SiswaAktif: 3, Belum: []master.SiswaKursi{
		{SiswaID: 11, NIS: "A1", Nama: "Ahmad", Kelas: "VII-A", Tingkat: 7},
		{SiswaID: 12, NIS: "A2", Nama: "Bunga", Kelas: "VII-A", Tingkat: 7},
		{SiswaID: 21, NIS: "B1", Nama: "Cahya", Kelas: "VIII-A", Tingkat: 8},
	}}
	h := routerRuang(t, rp)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/ruang", ""))
	b := rec.Body.String()
	for _, w := range []string{`id="judul-belum-kursi"`, "Ahmad", "Cahya", `>VII-A (2 siswa)<`, `>VIII-A (1 siswa)<`, "beri kursi sendiri per kelas"} {
		if !strings.Contains(b, w) {
			t.Errorf("tanpa penempatan: tidak memuat %q", w)
		}
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/ruang?kelas=VIII-A", ""))
	b = rec.Body.String()
	if !strings.Contains(b, "Cahya") || strings.Contains(b, "Ahmad") || !strings.Contains(b, `value="VIII-A" selected`) || !strings.Contains(b, `name="saring_kelas" value="VIII-A"`) {
		t.Errorf("saringan VIII-A tidak berlaku")
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodGet, "/admin/ruang?kelas=IX-Z", ""))
	if b = rec.Body.String(); !strings.Contains(b, "Semua siswa kelas <strong>IX-Z</strong> sudah punya kursi") || !strings.Contains(b, "Ahmad") {
		t.Errorf("kelas tanpa sisa tidak dijelaskan")
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/ruang/pindah", url.Values{"siswa_id": {"21"}, "ruang_id": {"1"}, "kursi": {"1"}, "kembali": {"/admin/ruang"}, "saring_kelas": {"VIII-A"}}.Encode()))
	if loc := rec.Header().Get("Location"); loc != "/admin/ruang?pesan=kursi-pindah&kelas=VIII-A" {
		t.Errorf("redirect beri kursi = %q", loc)
	}
	// Saringan tidak dibawa ke halaman denah.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqAdmin(http.MethodPost, "/admin/ruang/pindah", url.Values{"siswa_id": {"21"}, "ruang_id": {"1"}, "kursi": {"1"}, "kembali": {"/admin/ruang/1"}, "saring_kelas": {"VIII-A"}}.Encode()))
	if loc := rec.Header().Get("Location"); loc != "/admin/ruang/1?pesan=kursi-pindah" {
		t.Errorf("redirect denah = %q", loc)
	}
}
