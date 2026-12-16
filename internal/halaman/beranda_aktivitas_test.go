package halaman_test

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/laporan"
	"cbt-go/internal/ujian"
)

func berandaAdmin(t *testing.T, dasbor *dasborPalsu) string {
	t.Helper()
	deps := halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{"tok-admin": {ID: 1, Nama: "Admin Uji", Peran: auth.PeranAdmin}}},
		Ujian:     &ujianPalsu{daftar: []ujian.Ujian{}},
		Dasbor:    dasbor,
		Jam:       func() time.Time { return wib(2026, 12, 8, 9, 0) },
	}
	req := httptest.NewRequest(http.MethodGet, "/admin", nil)
	req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: "tok-admin"})
	rec := httptest.NewRecorder()
	siapkanRouter(t, deps).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	b := rec.Body.String()
	i := strings.Index(b, `id="judul-aktivitas"`)
	if i < 0 {
		t.Fatal("kartu aktivitas tidak ada")
	}
	return b[i:]
}

// Baris berurutan dengan pelaku dan aksi sama digabung agar kartu tidak berisi pengulangan.
func TestBeranda_AktivitasDigabung(t *testing.T) {
	w := wib(2026, 12, 8, 8, 55)
	var daftar []laporan.Aktivitas
	for i := 0; i < 7; i++ {
		daftar = append(daftar, laporan.Aktivitas{ID: uint64(20 - i), Aksi: "siswa.buat", NamaPengguna: "Admin Uji", Waktu: w.Add(-time.Duration(i) * time.Second)})
	}
	daftar = append(daftar,
		laporan.Aktivitas{ID: 12, Aksi: "soal.buat", NamaPengguna: "Guru Uji", Waktu: w.Add(-time.Minute)},
		laporan.Aktivitas{ID: 11, Aksi: "siswa.buat", NamaPengguna: "Admin Uji", Waktu: w.Add(-2 * time.Minute)}, // tidak berurutan: tidak digabung
	)
	dasbor := &dasborPalsu{aktivitas: daftar}
	b := berandaAdmin(t, dasbor)

	if got := strings.Count(b, "menambah siswa"); got != 2 {
		t.Errorf("'menambah siswa' muncul %d kali, harap 2 (satu gabungan, satu terpisah)", got)
	}
	if !strings.Contains(b, "menambah siswa (7 kali)") {
		t.Errorf("baris gabungan harus memuat '(7 kali)':\n%s", b)
	}
	if !strings.Contains(b, "menambah soal") {
		t.Error("aksi berbeda harus tetap tampil")
	}
	if dasbor.batasAkt <= 8 {
		t.Errorf("handler harus mengambil lebih dari 8 baris agar penggabungan tidak menghabiskan kartu, batas=%d", dasbor.batasAkt)
	}
}

func TestBeranda_AktivitasMaksDelapanKelompok(t *testing.T) {
	var daftar []laporan.Aktivitas
	aksi := []string{"siswa.buat", "soal.buat", "kelas.buat", "mapel.buat", "guru.buat", "ujian.buat", "siswa.ubah", "soal.ubah", "kelas.ubah", "mapel.ubah"}
	for i, a := range aksi {
		daftar = append(daftar, laporan.Aktivitas{ID: uint64(100 - i), Aksi: a, NamaPengguna: "Admin Uji", Waktu: wib(2026, 12, 8, 8, 0)})
	}
	b := berandaAdmin(t, &dasborPalsu{aktivitas: daftar})
	if got := len(regexp.MustCompile(`<li>\s*<span class="teks-aktivitas">`).FindAllString(b, -1)); got != 8 {
		t.Errorf("kartu memuat %d kelompok, harap 8", got)
	}
}
