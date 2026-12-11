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

type logPalsu struct {
	hasil   laporan.HalamanLog
	err     error
	filter  laporan.FilterLog
	panggil int
}

func (l *logPalsu) DaftarLog(_ context.Context, _ auth.Pelaku, f laporan.FilterLog) (laporan.HalamanLog, error) {
	l.filter = f
	l.panggil++
	return l.hasil, l.err
}

func (l *logPalsu) PelakuLog(context.Context, auth.Pelaku) ([]laporan.OpsiPelaku, error) {
	return []laporan.OpsiPelaku{{ID: 7, Nama: "Admin"}, {ID: 8, Nama: "Guru <b>"}}, nil
}

func (l *logPalsu) RingkasanLog(context.Context, auth.Pelaku, laporan.FilterLog) ([]laporan.RingkasKelompok, error) {
	return []laporan.RingkasKelompok{{Kelompok: "kelas", Jumlah: 90}, {Kelompok: "login", Jumlah: 30}}, nil
}

func routerLog(t *testing.T, lp *logPalsu) http.Handler {
	t.Helper()
	return siapkanRouter(t, halaman.Deps{
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 7, Nama: "Admin", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 8, Nama: "Guru", Peran: auth.PeranGuru},
		}},
		LogAktivitas: lp,
	})
}

func logContoh() laporan.HalamanLog {
	w := time.Date(2026, 12, 10, 21, 39, 0, 0, time.FixedZone("WIB", 7*3600))
	return laporan.HalamanLog{
		Total: 120, Halaman: 2, JumlahHalaman: 3,
		Baris: []laporan.BarisLog{
			{ID: 3, Waktu: w, PenggunaID: 7, NamaPengguna: "Admin <i>", Aksi: "kelas.buat", Objek: "kelas", ObjekID: 4, IP: "10.0.0.1", Ringkasan: "nama: <script>alert(1)</script>"},
			{ID: 2, Waktu: w, Aksi: "login.gagal", IP: "10.0.0.9", Ringkasan: "alasan: kredensial"},
			{ID: 1, Waktu: w, PenggunaID: 55, Aksi: "aksi.lama", IP: "10.0.0.2"},
		},
	}
}

func TestLog_Akses(t *testing.T) {
	lp := &logPalsu{hasil: logContoh()}
	h := routerLog(t, lp)
	for _, k := range []struct {
		tok  string
		kode int
	}{{"", http.StatusSeeOther}, {"tok-guru", http.StatusForbidden}, {"tok-admin", http.StatusOK}} {
		if rec := jalankanEssay(h, reqToken("GET", "/admin/log", "", k.tok)); rec.Code != k.kode {
			t.Errorf("token %q: harap %d, dapat %d", k.tok, k.kode, rec.Code)
		}
	}
	if lp.panggil != 1 {
		t.Fatalf("domain dipanggil %d kali, harap 1 (hanya admin)", lp.panggil)
	}
}

func TestLog_RenderEscapeLabelDanPaginasi(t *testing.T) {
	lp := &logPalsu{hasil: logContoh()}
	rec := jalankanEssay(routerLog(t, lp), reqToken("GET", "/admin/log?pelaku=7&kelompok=kelas&dari=2026-12-01&sampai=2026-12-10&hal=2", "", "tok-admin"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	want := laporan.FilterLog{PenggunaID: 7, Kelompok: "kelas", Dari: "2026-12-01", Sampai: "2026-12-10", Halaman: 2}
	if lp.filter != want {
		t.Fatalf("filter = %+v, harap %+v", lp.filter, want)
	}
	body := rec.Body.String()
	for _, perlu := range []string{
		"Menambah kelas", `title="kelas.buat"`, "10 Des 2026", "21.39 WIB", "IP 10.0.0.1", "Kelas #4",
		"75% dari semua aksi", "25% dari semua aksi", `aria-current="true"`, "Nama: ",
		"Gagal masuk", "Tidak dikenal", "Pengguna dihapus", "aksi.lama",
		"Menampilkan 51-53 dari 120 aktivitas",
		"dari=2026-12-01&amp;kelompok=kelas&amp;pelaku=7&amp;sampai=2026-12-10", // paginasi mempertahankan filter
		`aria-label="Halaman berikutnya"`, "Hapus filter",
		"<option value=\"7\" selected>Admin</option>",
	} {
		if !strings.Contains(body, perlu) {
			t.Errorf("tidak memuat %q", perlu)
		}
	}
	for _, mentah := range []string{"<script>alert(1)</script>", "Guru <b>", "Admin <i>"} {
		if strings.Contains(body, mentah) {
			t.Errorf("HTML tidak di-escape: %q", mentah)
		}
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control = %q", rec.Header().Get("Cache-Control"))
	}
}

func TestLog_KosongDanFilterTidakValid(t *testing.T) {
	lp := &logPalsu{hasil: laporan.HalamanLog{Halaman: 1, JumlahHalaman: 1}}
	rec := jalankanEssay(routerLog(t, lp), reqToken("GET", "/admin/log", "", "tok-admin"))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Belum ada aktivitas") {
		t.Fatalf("state kosong: %d", rec.Code)
	}
	lp = &logPalsu{err: galat.ErrTidakValid}
	rec = jalankanEssay(routerLog(t, lp), reqToken("GET", "/admin/log?dari=kemarin", "", "tok-admin"))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Filter tidak valid") {
		t.Fatalf("filter tidak valid: %d", rec.Code)
	}
}

func TestMenu_AdminPunyaLog(t *testing.T) {
	var ada bool
	for _, m := range halaman.MenuUntuk(auth.PeranAdmin, "/admin/log") {
		if m.Href == "/admin/log" && m.Aktif && m.Grup == "Pemantauan" {
			ada = true
		}
	}
	if !ada {
		t.Fatal("menu admin tidak memuat Log aktivitas (grup Pemantauan) sebagai item aktif")
	}
	for _, m := range halaman.MenuUntuk(auth.PeranGuru, "/guru") {
		if m.Href == "/admin/log" {
			t.Fatal("guru tidak boleh punya menu log")
		}
	}
}

func TestMenu_AdminPunyaKartuLogin(t *testing.T) {
	var aktif, siswaAktif bool
	for _, m := range halaman.MenuUntuk(auth.PeranAdmin, "/admin/siswa/kartu") {
		if m.Href == "/admin/siswa/kartu" && m.Aktif && m.Grup == "Data master" {
			aktif = true
		}
		if m.Href == "/admin/siswa" && m.Aktif {
			siswaAktif = true
		}
	}
	if !aktif || siswaAktif {
		t.Fatalf("Kartu login harus satu-satunya item aktif di /admin/siswa/kartu (kartu=%v siswa=%v)", aktif, siswaAktif)
	}
	for _, m := range halaman.MenuUntuk(auth.PeranGuru, "/guru") {
		if m.Href == "/admin/siswa/kartu" {
			t.Fatal("guru tidak boleh punya menu kartu login")
		}
	}
}
