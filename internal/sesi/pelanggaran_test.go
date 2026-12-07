package sesi

import "testing"

func TestJenisSah(t *testing.T) {
	for _, j := range []string{JenisPindahTab, JenisBlur, JenisKeluarFullscreen, JenisCopyPaste} {
		if !JenisSah(j) {
			t.Errorf("%q harus sah", j)
		}
	}
	for _, j := range []string{"", "contextmenu", "PINDAH_TAB"} {
		if JenisSah(j) {
			t.Errorf("%q harus ditolak", j)
		}
	}
}
