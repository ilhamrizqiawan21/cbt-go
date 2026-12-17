package halaman_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbt-go/internal/akses"
	"cbt-go/internal/ujian"
)

func ujianHub() *kelolaUjianPalsu {
	return &kelolaUjianPalsu{
		daftar: []ujian.Ujian{{ID: 7, Judul: "UTS <b>Fisika</b>", MapelID: 1, DurasiMenit: 90, Token: "ABC234",
			Mulai: wib(2026, 12, 11, 8, 0), Selesai: wib(2026, 12, 11, 10, 0)}},
		ambil: map[uint64]ujian.Ujian{7: {ID: 7, Judul: "UTS <b>Fisika</b>", MapelID: 1, DurasiMenit: 90, Token: "ABC234",
			BatasPelanggaran: 3, Mulai: wib(2026, 12, 11, 8, 0), Selesai: wib(2026, 12, 11, 10, 0)}},
		peta:       map[uint64][]uint64{7: {5, 6}},
		kelasUjian: map[uint64][]uint64{7: {5, 6}},
	}
}

func TestHubUjian_TabTautanDanEscape(t *testing.T) {
	h := routerUjian(t, ujianHub(), wib(2026, 12, 10, 8, 0))
	for _, c := range []struct{ path, token, awal string }{
		{"/admin/ujian/7", "tok-admin", "/admin"},
		{"/guru/ujian/7", "tok-guru", "/guru"},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqToken(http.MethodGet, c.path, "", c.token))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d", c.path, rec.Code)
		}
		b := rec.Body.String()
		if strings.Contains(b, "<b>Fisika</b>") {
			t.Errorf("%s: judul tidak di-escape", c.path)
		}
		for _, mau := range []string{
			"Ringkasan", "Soal", "Monitor", "Nilai essay", "Rekap",
			`href="` + c.awal + `/ujian/7/soal"`,
			`href="` + c.awal + `/ujian/7/monitor"`,
			`href="` + c.awal + `/ujian/7/nilai-essay"`,
			`href="` + c.awal + `/ujian/7/rekap"`,
			"ABC234", "7A", "7B", "Matematika",
			`href="` + c.awal + `/ujian"`, // remah Daftar ujian
		} {
			if !strings.Contains(b, mau) {
				t.Errorf("%s: hub kurang %q", c.path, mau)
			}
		}
		// UJ-07 (G-122): pengaturan jadwal, rombel, token, dan hapus hanya untuk admin.
		khususAdmin := []string{
			`href="` + c.awal + `/ujian?kelas=7"`,
			`href="` + c.awal + `/ujian?token=7"`,
			`data-muat-dialog="` + c.awal + `/ujian?ubah=7"`,
			`data-aksi="` + c.awal + `/ujian/7/hapus"`,
		}
		for _, x := range khususAdmin {
			if ada := strings.Contains(b, x); ada != (c.awal == "/admin") {
				t.Errorf("%s: kontrol jadwal %q tampil=%v", c.path, x, ada)
			}
		}
	}
}

func TestHubUjian_AksesDanParameter(t *testing.T) {
	h := routerUjian(t, ujianHub(), wib(2026, 12, 10, 8, 0))
	kode := func(path, tok string) int {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, reqToken(http.MethodGet, path, "", tok))
		return rec.Code
	}
	if c := kode("/admin/ujian/999", "tok-admin"); c != http.StatusNotFound {
		t.Errorf("ujian tak ada = %d, harap 404", c)
	}
	if c := kode("/admin/ujian/abc", "tok-admin"); c != http.StatusNotFound {
		t.Errorf("id bukan angka = %d, harap 404", c)
	}
	if c := kode("/admin/ujian/7", "tok-guru"); c == http.StatusOK {
		t.Errorf("guru di rute admin harus ditolak, dapat 200")
	}
	if c := kode("/guru/ujian/7", "tok-siswa"); c == http.StatusOK {
		t.Errorf("siswa harus ditolak, dapat 200")
	}
	ku := ujianHub()
	ku.errAmbil = akses.ErrTidakBerwenang
	h2 := routerUjian(t, ku, wib(2026, 12, 10, 8, 0))
	rec := httptest.NewRecorder()
	h2.ServeHTTP(rec, reqToken(http.MethodGet, "/guru/ujian/7", "", "tok-guru"))
	if rec.Code != http.StatusForbidden {
		t.Errorf("guru bukan pengampu = %d, harap 403", rec.Code)
	}
}

func TestBarisUjian_HanyaTigaAksi(t *testing.T) {
	h := routerUjian(t, ujianHub(), wib(2026, 12, 10, 8, 0))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/admin/ujian", "", "tok-admin"))
	b := rec.Body.String()
	for _, mau := range []string{`aria-label="Buka `, `aria-label="Ubah `, `aria-label="Hapus `} {
		if !strings.Contains(b, mau) {
			t.Errorf("aksi baris kurang %q", mau)
		}
	}
	for _, tidak := range []string{`aria-label="Monitor `, `aria-label="Soal ujian `, `aria-label="Nilai essay `,
		`aria-label="Rekap nilai `, `aria-label="Atur kelas `, `aria-label="Atur token `} {
		if strings.Contains(b, tidak) {
			t.Errorf("baris tabel tidak boleh memuat %q lagi", tidak)
		}
	}
}

func TestHubUjian_BankSoalMenautKeHub(t *testing.T) {
	h := routerSoal(t, &soalHalamanPalsu{}, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqToken(http.MethodGet, "/guru/ujian/7/soal", "", "tok-guru"))
	b := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if strings.Count(b, `href="/guru/ujian/7"`) < 2 {
		t.Errorf("remah dan tombol Kembali harus menaut ke hub:\n%s", b)
	}
}
