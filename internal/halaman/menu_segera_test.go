package halaman_test

import (
	"testing"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
)

func TestMenu_SegeraBukanTautanDanTakPernahAktif(t *testing.T) {
	sumber := []halaman.ItemMenu{
		{Label: "Laporan", Href: "/admin/laporan"},
		{Label: "Fitur baru", Segera: true},
	}
	for _, m := range halaman.PilihMenuUntuk(sumber, "/admin/laporan") {
		if m.Segera && (m.Href != "" || m.Aktif) {
			t.Fatalf("item segera %q harus tanpa Href dan tidak aktif", m.Label)
		}
	}
	// Semua halaman menu sudah dibangun (analisis butir soal, G-103 dibuka): tak ada item segera tersisa.
	for _, peran := range []auth.Peran{auth.PeranAdmin, auth.PeranGuru} {
		for _, m := range halaman.MenuUntuk(peran, "/") {
			if m.Segera {
				t.Fatalf("menu %s memuat item segera: %q", peran, m.Label)
			}
		}
	}
}

func TestMenu_AnalisisButirAdaUntukAdminDanGuru(t *testing.T) {
	var aktifAdmin bool
	for _, m := range halaman.MenuUntuk(auth.PeranAdmin, "/admin/analisis/") {
		if m.Href == "/admin/analisis" {
			aktifAdmin = m.Aktif
		}
	}
	if !aktifAdmin {
		t.Fatal("menu admin: Analisis butir soal harus ada dan aktif di /admin/analisis")
	}
	var aktifGuru bool
	for _, m := range halaman.MenuUntuk(auth.PeranGuru, "/guru/analisis/") {
		if m.Href == "/guru/laporan" {
			aktifGuru = m.Aktif
		}
	}
	if !aktifGuru {
		t.Fatal("menu guru: /guru/analisis harus menyorot menu Laporan")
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
	for _, h := range []string{"/admin/pemetaan-rombel", "/admin/akun"} {
		if !ada[h] {
			t.Fatalf("menu admin tidak memuat %s", h)
		}
	}
}
