package halaman_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/internal/laporan"
)

type pantauPalsu struct{ panggil int }

func (p *pantauPalsu) Pemantauan(context.Context, auth.Pelaku) ([]laporan.BarisPantau, error) {
	p.panggil++
	w := time.Date(2026, 12, 10, 8, 0, 0, 0, time.FixedZone("WIB", 7*3600))
	return []laporan.BarisPantau{{UjianID: 5, Judul: "PTS <b>MTK</b>", Mapel: "Matematika", Mulai: w, Selesai: w.Add(time.Hour),
		Peserta: 30, Mengerjakan: 20, Terkunci: 2, SelesaiN: 5, BelumMulai: 3, Online: 18, Offline: 4, Pelanggaran: 7, JumlahSoal: 40, Progres: 55}}, nil
}
func (p *pantauPalsu) DaftarPelanggaran(context.Context, auth.Pelaku, laporan.FilterPelanggaran) (laporan.HalamanPelanggaran, error) {
	p.panggil++
	w := time.Date(2026, 12, 10, 8, 5, 0, 0, time.FixedZone("WIB", 7*3600))
	return laporan.HalamanPelanggaran{Total: 1, Halaman: 1, JumlahHalaman: 1,
		Ringkasan: []laporan.JumlahJenis{{Jenis: "pindah_tab", Jumlah: 1}},
		Baris:     []laporan.BarisPelanggaran{{Waktu: w, NIS: "001", Siswa: "Ani <i>", Kelas: "X-A", UjianID: 5, Ujian: "PTS", Jenis: "pindah_tab", Perangkat: "hp"}}}, nil
}
func (p *pantauPalsu) OpsiFilterPelanggaran(context.Context, auth.Pelaku) ([]laporan.OpsiUjian, []laporan.KelasOpsi, error) {
	return []laporan.OpsiUjian{{ID: 5, Judul: "PTS"}}, []laporan.KelasOpsi{{ID: 1, Nama: "X-A"}}, nil
}
func (p *pantauPalsu) HasilLintas(context.Context, auth.Pelaku, int) (laporan.HalamanHasil, error) {
	p.panggil++
	w := time.Date(2026, 12, 10, 8, 0, 0, 0, time.FixedZone("WIB", 7*3600))
	return laporan.HalamanHasil{Total: 1, Halaman: 1, JumlahHalaman: 1, Baris: []laporan.BarisHasil{{UjianID: 5, Judul: "PTS", Mapel: "MTK", Mulai: w, Status: "selesai",
		Ringkas: laporan.StatusUjian{Peserta: 30, Selesai: 28, AdaNilai: true, RataNilai: 77}}}}, nil
}

func routerPantau(t *testing.T, p *pantauPalsu) http.Handler {
	t.Helper()
	return siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 7, Nama: "Admin", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 8, Nama: "Guru", Peran: auth.PeranGuru},
		}},
		Pantau: p,
	})
}

func TestPantau_HalamanAdminSajaDanMenu(t *testing.T) {
	p := &pantauPalsu{}
	h := routerPantau(t, p)
	for _, path := range []string{"/admin/pemantauan", "/admin/pelanggaran", "/admin/hasil"} {
		if rec := jalankanEssay(h, reqToken("GET", path, "", "tok-guru")); rec.Code != http.StatusForbidden {
			t.Errorf("%s guru: %d", path, rec.Code)
		}
		if rec := jalankanEssay(h, reqToken("GET", path, "", "")); rec.Code != http.StatusSeeOther {
			t.Errorf("%s anonim: %d", path, rec.Code)
		}
		rec := jalankanEssay(h, reqToken("GET", path, "", "tok-admin"))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s admin: %d", path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), `href="`+path+`"`) {
			t.Errorf("%s: menu sidebar tidak memuat tautan ke dirinya", path)
		}
	}
	if p.panggil != 3 {
		t.Errorf("domain dipanggil %d kali, harap 3 (hanya admin)", p.panggil)
	}
}

func TestPantau_RenderEscapeDanIsi(t *testing.T) {
	h := routerPantau(t, &pantauPalsu{})
	r := jalankanEssay(h, reqToken("GET", "/admin/pemantauan", "", "tok-admin")).Body.String()
	if strings.Contains(r, "<b>MTK</b>") || !strings.Contains(r, "PTS &lt;b&gt;MTK&lt;/b&gt;") {
		t.Errorf("judul harus di-escape")
	}
	for _, s := range []string{`/admin/ujian/5/monitor`, `value="55"`, `pantau.js`} {
		if !strings.Contains(r, s) {
			t.Errorf("pemantauan tidak memuat %q", s)
		}
	}
	r = jalankanEssay(h, reqToken("GET", "/admin/pelanggaran", "", "tok-admin")).Body.String()
	if strings.Contains(r, "<i>") || !strings.Contains(r, "Pindah tab") || !strings.Contains(r, "HP") {
		t.Errorf("pelanggaran: escape/label salah")
	}
	r = jalankanEssay(h, reqToken("GET", "/admin/hasil", "", "tok-admin")).Body.String()
	if !strings.Contains(r, "/admin/ujian/5/rekap") || !strings.Contains(r, ">77,00<") {
		t.Errorf("hasil: tautan rekap atau rata-rata hilang")
	}
}
