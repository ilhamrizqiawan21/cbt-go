package halaman_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbt-go/internal/master"
)

func ambilKelas(t *testing.T, kp *kelasPalsu, target string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	siapkanRouterKelas(t, kp).ServeHTTP(rec, reqAdmin(http.MethodGet, target, ""))
	return rec.Code, rec.Body.String()
}

func kelasContoh() *kelasPalsu {
	return &kelasPalsu{daftar: []master.Kelas{
		{ID: 1, Nama: "9B", Tingkat: 9, JumlahSiswa: 20},
		{ID: 2, Nama: "7A", Tingkat: 7, JumlahSiswa: 31},
		{ID: 3, Nama: "8<i>A</i>", Tingkat: 8, JumlahSiswa: 5},
		{ID: 4, Nama: "7B", Tingkat: 7, JumlahSiswa: 31},
	}}
}

func TestKelasTabel_CariFilterUrut(t *testing.T) {
	kp := kelasContoh()
	_, b := ambilKelas(t, kp, "/admin/kelas")
	if got := urutanTeks(b, "7A", "7B", "8&lt;i&gt;A&lt;/i&gt;", "9B"); strings.Join(got, "|") != "7A|7B|8&lt;i&gt;A&lt;/i&gt;|9B" {
		t.Errorf("bawaan urut tingkat lalu nama, dapat %v", got)
	}
	_, b = ambilKelas(t, kp, "/admin/kelas?urut=siswa&arah=turun")
	if got := urutanTeks(b, "7A", "7B", "9B", "8&lt;i&gt;A"); strings.Join(got, "|") != "7A|7B|9B|8&lt;i&gt;A" {
		t.Errorf("urut jumlah siswa turun (seri dipecah nama), dapat %v", got)
	}
	_, b = ambilKelas(t, kp, "/admin/kelas?tingkat=7")
	if strings.Contains(b, "9B") || strings.Contains(b, "8&lt;i&gt;") || !strings.Contains(b, "7A") || !strings.Contains(b, `<option value="7" selected>`) {
		t.Error("filter tingkat 7 salah")
	}
	_, b = ambilKelas(t, kp, "/admin/kelas?cari=b")
	if !strings.Contains(b, "9B") || !strings.Contains(b, "7B") || strings.Contains(b, "7A") {
		t.Error("cari nama tanpa beda huruf gagal")
	}
	_, b = ambilKelas(t, kp, "/admin/kelas?cari=zzz")
	if !strings.Contains(b, "Tidak ada kelas yang cocok") || !strings.Contains(b, "Hapus filter") || strings.Contains(b, "Belum ada kelas") {
		t.Error("state tidak ada hasil")
	}
	_, b = ambilKelas(t, &kelasPalsu{}, "/admin/kelas")
	if !strings.Contains(b, "Belum ada kelas") {
		t.Error("state belum ada data")
	}
	if strings.Contains(b, "bilah-filter") {
		t.Error("tanpa data tidak perlu bilah cari")
	}
}

func TestKelasTabel_TidakSahDitolak(t *testing.T) {
	for _, target := range []string{"/admin/kelas?urut=hapus", "/admin/kelas?tingkat=10", "/admin/kelas?tingkat=abc", "/admin/kelas?arah=0", "/admin/kelas?cari=" + strings.Repeat("k", 101)} {
		kode, b := ambilKelas(t, kelasContoh(), target)
		if kode != http.StatusBadRequest || !strings.Contains(b, "7A") {
			t.Errorf("%s: status %d, harap 400 dengan daftar bawaan", target, kode)
		}
	}
}
