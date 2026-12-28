package laporan

import (
	"fmt"
	"testing"
)

func kodeRune(s string) string {
	out := ""
	for _, r := range s {
		out += fmt.Sprintf("%04X ", r)
	}
	return out
}

func TestVisualArab_BentukDanUrutan(t *testing.T) {
	kasus := []struct{ masuk, ingin string }{
		// alif lam kaf ta alif ba: isolated, initial, medial, medial, final, isolated; dibalik.
		{"الكتاب", "\uFE8F\uFE8E\uFE98\uFEDC\uFEDF\uFE8D"},
		// lam-alif menjadi satu ligatur bentuk akhir; mim setelah alif berdiri sendiri.
		{"سلام", "\uFEE1\uFEFC\uFEB3"},
		{"لا", "\uFEFB"},
		// harakat ditulis sebelum hurufnya (advance nol, digambar ke kanan titik asal).
		{"بَ", "\u064E\uFE8F"},
	}
	for _, k := range kasus {
		if got := visualArab(k.masuk); got != k.ingin {
			t.Errorf("%s: dapat %s ingin %s", k.masuk, kodeRune(got), kodeRune(k.ingin))
		}
	}
}

func TestVisualBaris_UrutanKataCampuran(t *testing.T) {
	id := func(s string) string { return s }
	var kata [][]potong
	for _, w := range []string{"Tuliskan", "كتاب", "عربي", "dalam"} {
		kata = append(kata, kataArab(w, id))
	}
	g := visualBaris(kata, false, potong{" ", false})
	if len(g) != 7 || g[0].teks != "Tuliskan" || g[2].teks != visualArab("عربي") || g[4].teks != visualArab("كتاب") || g[6].teks != "dalam" {
		t.Fatalf("urutan LTR salah: %+v", g)
	}
	g = visualBaris(kata[1:3], true, potong{" ", false})
	if g[0].teks != visualArab("عربي") || !arahRTL("كتاب abc") || arahRTL("abc كتاب") {
		t.Fatalf("urutan RTL salah: %+v", g)
	}
}
