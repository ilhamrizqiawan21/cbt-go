package halaman_test

import (
	"io/fs"
	"strings"
	"testing"

	"cbt-go/internal/auth"
	"cbt-go/internal/halaman"
	"cbt-go/web"
)

// Setiap item menu satu peran harus punya ikon sendiri (tanpa kembar) dan ikonnya ada di sprite.
func TestMenu_IkonUnikDanAdaDiSprite(t *testing.T) {
	sprite, err := fs.ReadFile(web.Static(), "icons/ikon.svg")
	if err != nil {
		t.Fatal(err)
	}
	for _, peran := range []auth.Peran{auth.PeranAdmin, auth.PeranGuru} {
		dipakai := map[string]string{}
		for _, m := range halaman.MenuUntuk(peran, "/") {
			if !strings.Contains(string(sprite), `id="`+m.Ikon+`"`) {
				t.Errorf("%s: ikon %q (%s) tidak ada di sprite", peran, m.Ikon, m.Label)
			}
			if lain, ada := dipakai[m.Ikon]; ada {
				t.Errorf("%s: ikon %q dipakai ganda oleh %q dan %q", peran, m.Ikon, lain, m.Label)
			}
			dipakai[m.Ikon] = m.Label
		}
	}
}

func TestMenu_KartuLoginAktifBukanSiswa(t *testing.T) {
	var aktif []string
	for _, it := range halaman.MenuUntuk(auth.PeranAdmin, "/admin/siswa/kartu") {
		if it.Aktif {
			aktif = append(aktif, it.Label)
		}
	}
	if len(aktif) != 1 || aktif[0] != "Kartu login" {
		t.Fatalf("menu aktif = %v, ingin [Kartu login]", aktif)
	}
}
