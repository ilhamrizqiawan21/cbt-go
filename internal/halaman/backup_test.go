package halaman_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
)

func routerBackup(t *testing.T, dir string) http.Handler {
	t.Helper()
	return siapkanRouter(t, halaman.Deps{
		DirektoriBackup: dir,
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"tok-admin": {ID: 77, Nama: "Admin Uji", Peran: auth.PeranAdmin},
			"tok-guru":  {ID: 88, Nama: "Guru Uji", Peran: auth.PeranGuru},
		}},
	})
}

func reqBackup(path, token string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: token})
	return req
}

func TestBackup_DaftarDanUnduh(t *testing.T) {
	dir := t.TempDir()
	tulis := func(nama, isi string) {
		if err := os.WriteFile(filepath.Join(dir, nama), []byte(isi), 0o640); err != nil {
			t.Fatal(err)
		}
	}
	tulis("cbt-20261211-100000.sql.gz", "ARSIP-LAMA")
	tulis("cbt-20261211-110000.sql.gz", "ARSIP-BARU")
	tulis("catatan.txt", "bukan arsip")
	if err := os.Symlink("/etc/passwd", filepath.Join(dir, "cbt-20261211-120000.sql.gz")); err != nil {
		t.Fatal(err)
	}
	h := routerBackup(t, dir)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqBackup("/admin/backup", "tok-admin"))
	body := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("daftar: %d", rec.Code)
	}
	if strings.Contains(body, "catatan.txt") || strings.Contains(body, "120000") {
		t.Errorf("berkas non-arsip atau symlink ikut terdaftar")
	}
	baru, lama := strings.Index(body, "110000"), strings.Index(body, "100000")
	if baru < 0 || lama < 0 || baru > lama {
		t.Errorf("arsip harus terdaftar dan yang terbaru lebih dulu: baru=%d lama=%d", baru, lama)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control = %q", rec.Header().Get("Cache-Control"))
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, reqBackup("/admin/backup/cbt-20261211-110000.sql.gz", "tok-admin"))
	if rec.Code != http.StatusOK || rec.Body.String() != "ARSIP-BARU" ||
		rec.Header().Get("Content-Type") != "application/gzip" ||
		!strings.Contains(rec.Header().Get("Content-Disposition"), `attachment; filename="cbt-20261211-110000.sql.gz"`) {
		t.Errorf("unduh: %d %q %v", rec.Code, rec.Body.String(), rec.Header())
	}

	for _, nama := range []string{"catatan.txt", "cbt-20261211-120000.sql.gz", "..%2Fetc%2Fpasswd", "cbt-20261211-999999.sql.gz"} {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, reqBackup("/admin/backup/"+nama, "tok-admin"))
		if rec.Code != http.StatusNotFound {
			t.Errorf("unduh %q = %d, mau 404", nama, rec.Code)
		}
	}
}

func TestBackup_AksesDanKosong(t *testing.T) {
	dir := t.TempDir()
	h := routerBackup(t, dir)
	for _, target := range []string{"/admin/backup", "/admin/backup/cbt-20261211-110000.sql.gz"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
		if rec.Code != http.StatusSeeOther {
			t.Errorf("%s tanpa login = %d", target, rec.Code)
		}
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, reqBackup(target, "tok-guru"))
		if rec.Code == http.StatusOK {
			t.Errorf("%s oleh guru = %d, harus ditolak", target, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, reqBackup("/admin/backup", "tok-admin"))
	if rec.Code != http.StatusOK {
		t.Errorf("daftar kosong = %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	routerBackup(t, "").ServeHTTP(rec, reqBackup("/admin/backup", "tok-admin"))
	if rec.Code != http.StatusNotFound {
		t.Errorf("tanpa direktori = %d, mau 404", rec.Code)
	}
}

func TestBackup_PermintaanManual(t *testing.T) {
	dir := t.TempDir()
	penanda := filepath.Join(dir, "jalankan")
	h := siapkanRouter(t, halaman.Deps{
		DirektoriBackup:  dir,
		PermintaanBackup: penanda,
		Penyimpan: &penyimpanPalsu{sesiByToken: map[string]auth.Pelaku{
			"admin": {ID: 77, Peran: auth.PeranAdmin},
			"guru":  {ID: 88, Peran: auth.PeranGuru},
		}},
	})
	kirim := func(token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/admin/backup", nil)
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: token})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	kirim("guru")
	if _, err := os.Stat(penanda); !os.IsNotExist(err) {
		t.Fatalf("permintaan guru membuat penanda: %v", err)
	}
	for range 2 {
		res := kirim("admin")
		if res.Code != http.StatusSeeOther || res.Header().Get("Location") != "/admin/backup?pesan=diminta" {
			t.Fatalf("permintaan admin: %d, %q", res.Code, res.Header().Get("Location"))
		}
	}
	info, err := os.Stat(penanda)
	if err != nil || !info.Mode().IsRegular() || info.Size() != 0 {
		t.Fatalf("penanda backup: %v, %v", info, err)
	}
}
