package tampilan

import (
	"io/fs"
	"strings"
	"testing"

	"cbt-go/web"
)

// Dialog yang dibuka server tidak punya elemen terfokus sebelum showModal(); dasar.js harus
// mencari tautan pemicu agar fokus kembali ke sana sesudah Esc (UI-10e, G-100).
func TestDasarJSMengembalikanFokusKePemicu(t *testing.T) {
	b, err := fs.ReadFile(web.Static(), "js/dasar.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"cariPemicu", "pemicu.focus()"} {
		if !strings.Contains(string(b), s) {
			t.Errorf("dasar.js kehilangan %q", s)
		}
	}
}
