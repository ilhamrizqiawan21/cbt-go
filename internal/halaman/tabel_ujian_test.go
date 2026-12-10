package halaman_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/ujian"
)

func ujianTabelContoh() []ujian.Ujian {
	return []ujian.Ujian{
		{ID: 1, Judul: "UjianAlfa", MapelID: 1, DurasiMenit: 30, Mulai: wib(2026, 12, 11, 8, 0), Selesai: wib(2026, 12, 11, 10, 0)},
		{ID: 2, Judul: "UjianBeta", MapelID: 2, DurasiMenit: 90, Mulai: wib(2026, 12, 10, 7, 0), Selesai: wib(2026, 12, 10, 9, 0)},
		{ID: 3, Judul: "UjianGamma", MapelID: 1, DurasiMenit: 150, Mulai: wib(2026, 12, 9, 7, 0), Selesai: wib(2026, 12, 9, 9, 0)},
	}
}

func ambilUjian(t *testing.T, daftar []ujian.Ujian, path, tok string) (int, string, *kelolaUjianPalsu) {
	t.Helper()
	ku := &kelolaUjianPalsu{daftar: daftar, peta: map[uint64][]uint64{1: {5}, 2: {6}, 3: {5, 6}}}
	rec := httptest.NewRecorder()
	routerUjian(t, ku, wib(2026, 12, 10, 8, 0)).ServeHTTP(rec, reqToken(http.MethodGet, path, "", tok))
	return rec.Code, rec.Body.String(), ku
}

func TestUjianTabel_CariUrutFilterMapel(t *testing.T) {
	d := ujianTabelContoh()
	urut := func(path string) string {
		_, b, _ := ambilUjian(t, d, path, "tok-admin")
		return strings.Join(urutanTeks(b, "UjianAlfa", "UjianBeta", "UjianGamma"), "|")
	}
	if got := urut("/admin/ujian"); got != "UjianAlfa|UjianBeta|UjianGamma" {
		t.Errorf("bawaan jadwal terbaru dulu, dapat %s", got)
	}
	if got := urut("/admin/ujian?urut=jadwal&arah=naik"); got != "UjianGamma|UjianBeta|UjianAlfa" {
		t.Errorf("jadwal naik, dapat %s", got)
	}
	if got := urut("/admin/ujian?urut=judul"); got != "UjianAlfa|UjianBeta|UjianGamma" {
		t.Errorf("judul naik, dapat %s", got)
	}
	if got := urut("/admin/ujian?urut=judul&arah=turun"); got != "UjianGamma|UjianBeta|UjianAlfa" {
		t.Errorf("judul turun, dapat %s", got)
	}
	cek := func(path string, harap ...string) {
		t.Helper()
		_, b, _ := ambilUjian(t, d, path, "tok-admin")
		for _, n := range []string{"UjianAlfa", "UjianBeta", "UjianGamma"} {
			mau := false
			for _, h := range harap {
				mau = mau || h == n
			}
			if strings.Contains(b, n) != mau {
				t.Errorf("%s: %s tampil=%v, harap %v", path, n, !mau, mau)
			}
		}
	}
	cek("/admin/ujian?cari=BETA", "UjianBeta")
	cek("/admin/ujian?cari=bahasa", "UjianBeta") // cocok nama mapel
	cek("/admin/ujian?cari=%25")
	cek("/admin/ujian?mapel_filter=1", "UjianAlfa", "UjianGamma")
	cek("/admin/ujian?mapel_filter=1&cari=gamma&status=selesai", "UjianGamma")
	cek("/admin/ujian?mapel_filter=abc", "UjianAlfa", "UjianBeta", "UjianGamma") // non-angka diabaikan

	_, b, _ := ambilUjian(t, d, "/admin/ujian?status=selesai&cari=u", "tok-admin")
	for _, mau := range []string{"status=selesai", "cari=u", "urut=judul"} {
		if !strings.Contains(b, mau) {
			t.Errorf("tautan header harus mempertahankan/menyetel %q", mau)
		}
	}
	if !strings.Contains(b, `aria-sort="descending"`) {
		t.Error("kolom jadwal bawaan harus descending")
	}
}

func TestUjianTabel_TidakSahPaginasiKosongDanGuru(t *testing.T) {
	d := ujianTabelContoh()
	for _, path := range []string{"/admin/ujian?urut=token", "/admin/ujian?urut=judul%3B--", "/admin/ujian?arah=acak", "/admin/ujian?cari=" + strings.Repeat("u", 101)} {
		kode, b, _ := ambilUjian(t, d, path, "tok-admin")
		if kode != http.StatusBadRequest || !strings.Contains(b, "UjianAlfa") {
			t.Errorf("%s: status %d, harap 400 dengan daftar bawaan", path, kode)
		}
	}
	var banyak []ujian.Ujian
	for i := 1; i <= 55; i++ {
		banyak = append(banyak, ujian.Ujian{ID: uint64(i), Judul: fmt.Sprintf("Ujian %02d", i), MapelID: 1, DurasiMenit: 60,
			Mulai: wib(2026, 12, 1, 8, 0).Add(timeHari(i)), Selesai: wib(2026, 12, 1, 10, 0).Add(timeHari(i))})
	}
	_, b, _ := ambilUjian(t, banyak, "/admin/ujian?hal=2&cari=ujian", "tok-admin")
	if !strings.Contains(b, "Menampilkan 51-55 dari 55 ujian") || !strings.Contains(b, "cari=ujian") {
		t.Error("paginasi halaman 2 harus tampil dan mempertahankan cari")
	}
	_, b, _ = ambilUjian(t, d, "/admin/ujian?cari=tidak-ada", "tok-admin")
	if !strings.Contains(b, "Tidak ada ujian yang cocok") || !strings.Contains(b, "Hapus filter") || strings.Contains(b, "Belum ada ujian") {
		t.Error("state tidak ada hasil")
	}
	_, b, _ = ambilUjian(t, nil, "/admin/ujian", "tok-admin")
	if !strings.Contains(b, "Belum ada ujian") {
		t.Error("state belum ada data")
	}
	// Guru: kueri diterapkan di atas hasil yang sudah dibatasi domain (pelaku guru diteruskan).
	kode, b, ku := ambilUjian(t, d, "/guru/ujian?cari=alfa", "tok-guru")
	if kode != 200 || ku.pelaku.ID != 88 || !strings.Contains(b, "UjianAlfa") || strings.Contains(b, "UjianBeta") {
		t.Errorf("guru: status %d pelaku %d", kode, ku.pelaku.ID)
	}
}

func timeHari(n int) time.Duration { return time.Duration(n) * 24 * time.Hour }
