package halaman_test

import (
	"testing"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
)

func TestMenu_SegeraBukanTautanDanTakPernahAktif(t *testing.T) {
	var segera int
	for _, m := range halaman.MenuUntuk(auth.PeranAdmin, "/admin/pengaturan") {
		if !m.Segera {
			continue
		}
		segera++
		if m.Href != "" || m.Aktif {
			t.Fatalf("item segera %q harus tanpa Href dan tidak aktif", m.Label)
		}
	}
	if segera != 1 {
		t.Fatalf("item segera = %d, harap 1", segera)
	}
	for _, m := range halaman.MenuUntuk(auth.PeranGuru, "/guru") {
		if m.Segera {
			t.Fatalf("menu guru tidak boleh memuat item segera: %q", m.Label)
		}
	}
}

func TestMenu_AdminHalamanSistemAda(t *testing.T) {
	ada := map[string]bool{}
	for _, m := range halaman.MenuUntuk(auth.PeranAdmin, "/admin/akun") {
		ada[m.Href] = true
		if m.Href == "/admin/akun" && !m.Aktif {
			t.Fatal("Akun admin harus aktif di /admin/akun")
		}
		if m.Href == "/admin/backup" {
			t.Fatal("Backup harus tersembunyi bila unduh backup belum terpasang")
		}
	}
	for _, h := range []string{"/admin/tahun-ajaran", "/admin/pemetaan-rombel", "/admin/akun"} {
		if !ada[h] {
			t.Fatalf("menu admin tidak memuat %s", h)
		}
	}
}
