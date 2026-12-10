package halaman_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbt-go/internal/master"
)

func ambilMapel(t *testing.T, mp *mapelPalsu, target string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	siapkanRouterMapel(t, mp, nil).ServeHTTP(rec, reqAdmin(http.MethodGet, target, ""))
	return rec.Code, rec.Body.String()
}

func mapelContoh() []master.Mapel {
	return []master.Mapel{
		{ID: 1, Kode: "MAT", Nama: "Matematika"},
		{ID: 2, Kode: "BIO", Nama: "Ilmu Hayat <i>"},
		{ID: 3, Kode: "AKH", Nama: "Akidah Akhlak"},
	}
}

func TestMapelTabel_CariUrut(t *testing.T) {
	mp := &mapelPalsu{daftar: mapelContoh()}

	_, b := ambilMapel(t, mp, "/admin/mapel")
	if got := urutanTeks(b, "AKH", "BIO", "MAT"); strings.Join(got, "|") != "AKH|BIO|MAT" {
		t.Errorf("bawaan urut kode naik, dapat %v", got)
	}
	_, b = ambilMapel(t, mp, "/admin/mapel?urut=nama&arah=turun")
	if got := urutanTeks(b, "Akidah Akhlak", "Ilmu Hayat &lt;i&gt;", "Matematika"); strings.Join(got, "|") != "Matematika|Ilmu Hayat &lt;i&gt;|Akidah Akhlak" {
		t.Errorf("urut nama turun, dapat %v", got)
	}
	_, b = ambilMapel(t, mp, "/admin/mapel?cari=bio")
	if !strings.Contains(b, "Ilmu Hayat &lt;i&gt;") || strings.Contains(b, "Matematika") {
		t.Error("cari kode gagal")
	}
	_, b = ambilMapel(t, mp, "/admin/mapel?cari=AKIDAH")
	if !strings.Contains(b, "Akidah Akhlak") || strings.Contains(b, "Matematika") {
		t.Error("cari nama gagal")
	}
	if !strings.Contains(b, `aria-sort="none"`) || !strings.Contains(b, `aria-sort="ascending"`) {
		t.Error("header kolom harus punya aria-sort")
	}
	_, b = ambilMapel(t, mp, "/admin/mapel?cari=zzz")
	if !strings.Contains(b, "Tidak ada mapel yang cocok") || !strings.Contains(b, "Hapus filter") {
		t.Error("state tidak ada hasil")
	}
	_, b = ambilMapel(t, &mapelPalsu{}, "/admin/mapel")
	if !strings.Contains(b, "Belum ada mapel") {
		t.Error("state belum ada data")
	}
}

func TestMapelTabel_TidakSahDanPaginasi(t *testing.T) {
	mp := &mapelPalsu{daftar: mapelContoh()}
	for _, target := range []string{"/admin/mapel?urut=id%3B--", "/admin/mapel?urut=pengampu", "/admin/mapel?arah=x", "/admin/mapel?cari=" + strings.Repeat("z", 101)} {
		kode, b := ambilMapel(t, mp, target)
		if kode != http.StatusBadRequest || !strings.Contains(b, "Matematika") {
			t.Errorf("%s: status %d, harap 400 dengan daftar bawaan", target, kode)
		}
	}
	var banyak []master.Mapel
	for i := 1; i <= 55; i++ {
		banyak = append(banyak, master.Mapel{ID: uint64(i), Kode: fmt.Sprintf("K%02d", i), Nama: fmt.Sprintf("Mapel %02d", i)})
	}
	_, b := ambilMapel(t, &mapelPalsu{daftar: banyak}, "/admin/mapel?hal=2&urut=nama")
	if !strings.Contains(b, "Menampilkan 51-55 dari 55 mapel") || !strings.Contains(b, "urut=nama") {
		t.Error("paginasi halaman 2 harus mempertahankan urut")
	}
}
