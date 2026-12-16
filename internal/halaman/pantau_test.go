package halaman_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/halaman"
	"cbt-go/internal/laporan"
)

type pantauPalsu struct{ panggil, panggilGuru int }

func (p *pantauPalsu) Pemantauan(context.Context, auth.Pelaku) ([]laporan.BarisPantau, error) {
	p.panggil++
	w := time.Date(2026, 12, 10, 8, 0, 0, 0, time.FixedZone("WIB", 7*3600))
	return []laporan.BarisPantau{{UjianID: 5, Judul: "PTS <b>MTK</b>", Mapel: "Matematika", Mulai: w, Selesai: w.Add(time.Hour),
		Peserta: 30, Mengerjakan: 20, Terkunci: 2, SelesaiN: 5, BelumMulai: 3, Online: 18, Offline: 4, Pelanggaran: 7, JumlahSoal: 40, Progres: 55}}, nil
}
func (p *pantauPalsu) DaftarPelanggaran(_ context.Context, _ auth.Pelaku, f laporan.FilterPelanggaran) (laporan.HalamanPelanggaran, error) {
	p.panggil++
	if f.Dari == "salah" {
		return laporan.HalamanPelanggaran{}, galat.ErrTidakValid
	}
	w := time.Date(2026, 12, 10, 8, 5, 0, 0, time.FixedZone("WIB", 7*3600))
	return laporan.HalamanPelanggaran{Total: 1, Halaman: 1, JumlahHalaman: 1,
		Ringkasan: []laporan.JumlahJenis{{Jenis: "pindah_tab", Jumlah: 1}},
		Baris:     []laporan.BarisPelanggaran{{Waktu: w, NIS: "001", Siswa: "Ani <i>", Kelas: "X-A", UjianID: 5, Ujian: "PTS", Jenis: "pindah_tab", Perangkat: "hp"}}}, nil
}
func (p *pantauPalsu) OpsiFilterPelanggaran(context.Context, auth.Pelaku) ([]laporan.OpsiUjian, []laporan.KelasOpsi, error) {
	return []laporan.OpsiUjian{{ID: 5, Judul: "PTS"}}, []laporan.KelasOpsi{{ID: 1, Nama: "X-A"}}, nil
}
func (p *pantauPalsu) PemantauanGuru(ctx context.Context, a auth.Pelaku) ([]laporan.BarisPantau, error) {
	p.panggilGuru++
	return p.Pemantauan(ctx, a)
}
func (p *pantauPalsu) DaftarPelanggaranGuru(ctx context.Context, a auth.Pelaku, f laporan.FilterPelanggaran) (laporan.HalamanPelanggaran, error) {
	return p.DaftarPelanggaran(ctx, a, f)
}
func (p *pantauPalsu) OpsiFilterPelanggaranGuru(ctx context.Context, a auth.Pelaku) ([]laporan.OpsiUjian, []laporan.KelasOpsi, error) {
	return p.OpsiFilterPelanggaran(ctx, a)
}

func TestPantau_GuruMonitorUjianMenuDanTautan(t *testing.T) {
	p := &pantauPalsu{}
	h := routerPantau(t, p)
	if rec := jalankanEssay(h, reqToken("GET", "/guru/pemantauan", "", "tok-admin")); rec.Code != http.StatusForbidden {
		t.Errorf("admin di rute guru: %d", rec.Code)
	}
	if rec := jalankanEssay(h, reqToken("GET", "/guru/pemantauan", "", "")); rec.Code != http.StatusSeeOther {
		t.Errorf("anonim: %d", rec.Code)
	}
	if p.panggilGuru != 0 {
		t.Fatalf("domain tidak boleh dipanggil untuk akses ditolak")
	}
	rec := jalankanEssay(h, reqToken("GET", "/guru/pemantauan", "", "tok-guru"))
	if rec.Code != http.StatusOK || p.panggilGuru != 1 {
		t.Fatalf("guru: %d, panggilGuru=%d", rec.Code, p.panggilGuru)
	}
	r := rec.Body.String()
	for _, s := range []string{`href="/guru/pemantauan"`, `/guru/ujian/5/monitor`, `/guru/pelanggaran?ujian=5`} {
		if !strings.Contains(r, s) {
			t.Errorf("halaman guru tidak memuat %q", s)
		}
	}
	if strings.Contains(r, `/admin/`) {
		t.Errorf("halaman guru tidak boleh memuat tautan /admin/")
	}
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
	for _, path := range []string{"/admin/pemantauan", "/admin/pelanggaran"} {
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
	if p.panggil != 2 {
		t.Errorf("domain dipanggil %d kali, harap 2 (hanya admin)", p.panggil)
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
	if !strings.Contains(r, `href="/admin/pelanggaran?jenis=pindah_tab"`) || !strings.Contains(r, `href="/admin/pelanggaran"`) {
		t.Errorf("pelanggaran: ringkasan jenis harus berupa tautan filter")
	}
	if rec := jalankanEssay(h, reqToken("GET", "/admin/hasil", "", "tok-admin")); rec.Code != http.StatusMovedPermanently || rec.Header().Get("Location") != "/admin/laporan" {
		t.Errorf("/admin/hasil harus dialihkan ke laporan: %d %q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestPantau_CetakPelanggaranPDF(t *testing.T) {
	p := &pantauPalsu{}
	h := routerPantau(t, p)
	daftar := jalankanEssay(h, reqToken("GET", "/admin/pelanggaran", "", "tok-admin")).Body.String()
	for _, s := range []string{`formaction="/admin/pelanggaran/cetak"`, `aria-label="Ekspor PDF"`, `formaction="/admin/pelanggaran/ekspor.xlsx"`, `aria-label="Ekspor Excel"`} {
		if !strings.Contains(daftar, s) {
			t.Errorf("daftar pelanggaran tidak memuat %q", s)
		}
	}
	if rec := jalankanEssay(h, reqToken("GET", "/admin/pelanggaran/cetak", "", "tok-guru")); rec.Code != http.StatusForbidden {
		t.Errorf("cetak guru di rute admin: %d", rec.Code)
	}
	if rec := jalankanEssay(h, reqToken("GET", "/admin/pelanggaran/cetak", "", "")); rec.Code != http.StatusSeeOther {
		t.Errorf("cetak anonim: %d", rec.Code)
	}
	rec := jalankanEssay(h, reqToken("GET", "/admin/pelanggaran/cetak?kelas=1&dari=2026-12-01&sampai=2026-12-10", "", "tok-admin"))
	if rec.Code != http.StatusOK {
		t.Fatalf("cetak admin: %d", rec.Code)
	}
	r := rec.Body.String()
	if strings.Contains(r, "Ani <i>") || !strings.Contains(r, "Ani &lt;i&gt;") {
		t.Errorf("nama siswa harus di-escape")
	}
	for _, s := range []string{"Rekap pelanggaran", "Periode 2026-12-01 sampai 2026-12-10", "1 pelanggaran · Pindah tab 1", ">HP<", "kartu.js", `href="/admin/pelanggaran?dari=2026-12-01&amp;kelas=1&amp;sampai=2026-12-10"`} {
		if !strings.Contains(r, s) {
			t.Errorf("cetak tidak memuat %q", s)
		}
	}
	if strings.Contains(r, "Leger nilai") {
		t.Errorf("cetak pelanggaran tidak boleh menampilkan pilihan laporan lain")
	}
	rec = jalankanEssay(h, reqToken("GET", "/admin/pelanggaran/cetak?dari=salah", "", "tok-admin"))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Filter tidak valid") {
		t.Errorf("filter salah: kode %d, harap 400", rec.Code)
	}
	rec = jalankanEssay(h, reqToken("GET", "/admin/pelanggaran/cetak?kelas=1&format=pdf", "", "tok-admin"))
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/pdf" || !strings.HasPrefix(rec.Body.String(), "%PDF-") ||
		!strings.HasPrefix(rec.Header().Get("Content-Disposition"), `attachment; filename="rekap-pelanggaran-`) {
		t.Errorf("unduh pdf: kode %d tipe %q", rec.Code, rec.Header().Get("Content-Type"))
	}
}
