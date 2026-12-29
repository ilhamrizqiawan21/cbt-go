package halaman_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/ujian"
)

// G-143: BOBOT_SOAL=admin. Editor soal guru tidak menampilkan isian bobot.
func TestSoalHalaman_BobotDiaturAdmin(t *testing.T) {
	for _, mode := range []bool{false, true} {
		h := siapkanRouter(t, halaman.Deps{
			Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
				"tok-guru": {ID: 8, Nama: "Guru", Peran: auth.PeranGuru},
			}},
			KelolaUjian:    &kelolaUjianPalsu{ambil: map[uint64]ujian.Ujian{7: {ID: 7, Judul: "Ujian"}}},
			Soal:           &soalHalamanPalsu{},
			BobotDariMapel: mode,
		})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqToken(http.MethodGet, "/guru/ujian/7/soal?tambah=1", "", "tok-guru"))
		body := rec.Body.String()
		if rec.Code != http.StatusOK {
			t.Fatalf("mode admin=%v: status %d", mode, rec.Code)
		}
		if adaIsian := strings.Contains(body, `id="soal-bobot"`); adaIsian == mode {
			t.Fatalf("mode admin=%v: isian bobot tampil=%v", mode, adaIsian)
		}
		if adaCatatan := strings.Contains(body, "Diatur admin per mapel"); adaCatatan != mode {
			t.Fatalf("mode admin=%v: catatan admin tampil=%v", mode, adaCatatan)
		}
	}
}
