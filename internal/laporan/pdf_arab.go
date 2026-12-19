package laporan

import (
	_ "embed"
	"strings"
	"unicode"
)

// Huruf Arab di PDF (HO-359 #9, G-133): Helvetica bawaan fpdf tidak punya glyph Arab dan fpdf
// tidak melakukan shaping. Potongan Arab ditulis dengan Amiri (OFL, TTF hasil konversi woff2
// yang sudah dipakai web) dalam bentuk sajian Unicode (FE70-FEFF) dan urutan visual; teks lain
// tetap Helvetica. Cukup untuk teks soal; tidak menangani kasus bidi Unicode yang lengkap.

//go:embed font/amiri-regular.ttf
var fontAmiri []byte

const fontArab = "amiri"

// bentukArab: isolated, final, initial, medial. Nol berarti bentuk itu tidak ada.
var bentukArab = func() map[rune][4]rune {
	m := map[rune][4]rune{0x0621: {0xFE80}}
	// Huruf yang hanya menyambung ke kanan (dua bentuk) dan yang menyambung dua arah (empat).
	kanan := []rune{0x0622, 0x0623, 0x0624, 0x0625, 0x0627, 0x0629, 0x062F, 0x0630, 0x0631, 0x0632, 0x0648, 0x0649}
	dua := []rune{0x0626, 0x0628, 0x062A, 0x062B, 0x062C, 0x062D, 0x062E, 0x0633, 0x0634, 0x0635, 0x0636, 0x0637, 0x0638, 0x0639, 0x063A, 0x0641, 0x0642, 0x0643, 0x0644, 0x0645, 0x0646, 0x0647, 0x064A}
	urut := []rune{0x0622, 0x0623, 0x0624, 0x0625, 0x0626, 0x0627, 0x0628, 0x0629, 0x062A, 0x062B, 0x062C, 0x062D, 0x062E, 0x062F, 0x0630, 0x0631, 0x0632, 0x0633, 0x0634, 0x0635, 0x0636, 0x0637, 0x0638, 0x0639, 0x063A, 0x0641, 0x0642, 0x0643, 0x0644, 0x0645, 0x0646, 0x0647, 0x0648, 0x0649, 0x064A}
	jenis := map[rune]int{}
	for _, r := range kanan {
		jenis[r] = 2
	}
	for _, r := range dua {
		jenis[r] = 4
	}
	kode := rune(0xFE81)
	for _, r := range urut {
		var f [4]rune
		for i := range jenis[r] {
			f[i] = kode + rune(i)
		}
		m[r] = f
		kode += rune(jenis[r])
	}
	return m
}()

// ligaturLamAlif: alif setelah lam menjadi satu glyph (isolated, final).
var ligaturLamAlif = map[rune][2]rune{0x0622: {0xFEF5, 0xFEF6}, 0x0623: {0xFEF7, 0xFEF8}, 0x0625: {0xFEF9, 0xFEFA}, 0x0627: {0xFEFB, 0xFEFC}}

func runeArab(r rune) bool {
	return r >= 0x0600 && r <= 0x06FF || r >= 0x0750 && r <= 0x077F || r >= 0xFB50 && r <= 0xFDFF || r >= 0xFE70 && r <= 0xFEFF
}

func harakat(r rune) bool { return r >= 0x064B && r <= 0x065F || r == 0x0670 }

func adaArab(s string) bool { return strings.IndexFunc(s, runeArab) >= 0 }

// sambungKiri: huruf ini bisa menyambung ke huruf sesudahnya (dua arah atau tatwil).
func sambungKiri(r rune) bool { return r == 0x0640 || bentukArab[r][2] != 0 }

// menyambung: huruf ini bisa menerima sambungan dari huruf sebelumnya.
func menyambung(r rune) bool { return r == 0x0640 || bentukArab[r][1] != 0 }

// visualArab membentuk satu potongan Arab (tanpa spasi) lalu membalik urutannya per gugus
// (huruf + harakatnya) agar bisa ditulis kiri ke kanan.
func visualArab(s string) string {
	rs := []rune(s)
	huruf := func(i, arah int) rune { // huruf bukan harakat terdekat
		for i += arah; i >= 0 && i < len(rs); i += arah {
			if !harakat(rs[i]) {
				return rs[i]
			}
		}
		return 0
	}
	var gugus [][]rune
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		if harakat(r) && len(gugus) > 0 {
			gugus[len(gugus)-1] = append(gugus[len(gugus)-1], r)
			continue
		}
		dariKanan := sambungKiri(huruf(i, -1))
		f, ada := bentukArab[r]
		if r == 0x0644 {
			if lig, ok := ligaturLamAlif[huruf(i, 1)]; ok {
				g := []rune{lig[0]}
				if dariKanan {
					g[0] = lig[1]
				}
				for i++; i < len(rs) && harakat(rs[i]); i++ {
					g = append(g, rs[i])
				}
				gugus = append(gugus, g) // rs[i] adalah alif: dilewati
				continue
			}
		}
		if ada {
			keKiri := sambungKiri(r) && menyambung(huruf(i, 1))
			idx := 0
			switch {
			case dariKanan && keKiri:
				idx = 3
			case dariKanan:
				idx = 1
			case keKiri:
				idx = 2
			}
			if f[idx] != 0 {
				r = f[idx]
			} else if f[0] != 0 {
				r = f[0]
			}
		}
		gugus = append(gugus, []rune{r})
	}
	// Harakat Amiri ber-advance nol dan digambar ke kanan titik asal, jadi ditulis sebelum
	// hurufnya agar jatuh di atas/bawah huruf itu.
	var b strings.Builder
	for i := len(gugus) - 1; i >= 0; i-- {
		b.WriteString(string(gugus[i][1:]))
		b.WriteRune(gugus[i][0])
	}
	return b.String()
}

// potong adalah bagian satu kata dengan satu font: Arab (sudah visual) atau Latin (cp1252).
type potong struct {
	teks string
	arab bool
}

// kataArab memecah satu kata menjadi potongan Arab dan bukan Arab dalam urutan logis.
func kataArab(kata string, tr func(string) string) []potong {
	var out []potong
	mulai, arab := 0, false
	tutup := func(akhir int) {
		if akhir > mulai {
			s := kata[mulai:akhir]
			if arab {
				out = append(out, potong{visualArab(s), true})
			} else {
				out = append(out, potong{tr(s), false})
			}
		}
		mulai = akhir
	}
	for i, r := range kata {
		a := runeArab(r)
		if i > 0 && a != arab {
			tutup(i)
		}
		arab = a
	}
	tutup(len(kata))
	return out
}

// arahRTL: paragraf dianggap kanan ke kiri bila huruf kuat pertamanya Arab.
func arahRTL(s string) bool {
	for _, r := range s {
		if runeArab(r) && !harakat(r) {
			return true
		}
		if unicode.IsLetter(r) {
			return false
		}
	}
	return false
}

// garis adalah satu baris teks sel dalam urutan visual.
type garis struct {
	bagian []potong
	rtl    bool
}

// tulisGaris menulis satu garis di (x, y) selebar w dengan rata "L"/"C"; paragraf RTL rata kanan.
func tulisGaris(pdf pdfTeks, g garis, x, y, w, tinggi float64, rata, gaya string, ukuran float64) {
	lebar := make([]float64, len(g.bagian))
	total := 0.0
	for i, p := range g.bagian {
		lebar[i] = lebarPotong(pdf, p, gaya, ukuran)
		total += lebar[i]
	}
	switch {
	case rata == "C":
		x += (w - total) / 2
	case g.rtl:
		x += w - total
	}
	for i, p := range g.bagian {
		pakaiFont(pdf, p.arab, gaya, ukuran)
		pdf.SetXY(x, y)
		pdf.CellFormat(lebar[i], tinggi, p.teks, "", 0, "L", false, 0, "")
		x += lebar[i]
	}
	pakaiFont(pdf, false, gaya, ukuran)
}

// pdfTeks: bagian fpdf yang dipakai penulis garis (memudahkan uji).
type pdfTeks interface {
	SetFont(family, style string, size float64)
	GetStringWidth(s string) float64
	SetXY(x, y float64)
	CellFormat(w, h float64, txtStr, borderStr string, ln int, alignStr string, fill bool, link int, linkStr string)
}

func pakaiFont(pdf pdfTeks, arab bool, gaya string, ukuran float64) {
	if arab {
		pdf.SetFont(fontArab, "", ukuran)
		return
	}
	pdf.SetFont("Helvetica", gaya, ukuran)
}

func lebarPotong(pdf pdfTeks, p potong, gaya string, ukuran float64) float64 {
	pakaiFont(pdf, p.arab, gaya, ukuran)
	w := pdf.GetStringWidth(p.teks)
	pakaiFont(pdf, false, gaya, ukuran)
	return w
}

// bungkusArab membungkus teks yang memuat huruf Arab per kata (kata Arab tidak dipotong),
// lalu menyusun tiap baris ke urutan visual.
func bungkusArab(pdf pdfTeks, s string, lebarMaks float64, gaya string, ukuran float64, tr func(string) string) []garis {
	var out []garis
	spasi := potong{" ", false}
	for _, para := range strings.Split(s, "\n") {
		rtl := arahRTL(para)
		var kini [][]potong
		lebarKini := 0.0
		wSpasi := lebarPotong(pdf, spasi, gaya, ukuran)
		for _, kata := range strings.Fields(para) {
			k := kataArab(kata, tr)
			w := 0.0
			for _, p := range k {
				w += lebarPotong(pdf, p, gaya, ukuran)
			}
			if len(kini) > 0 && lebarKini+wSpasi+w > lebarMaks {
				out = append(out, garis{visualBaris(kini, rtl, spasi), rtl})
				kini, lebarKini = nil, 0
			}
			if len(kini) > 0 {
				lebarKini += wSpasi
			}
			kini = append(kini, k)
			lebarKini += w
		}
		out = append(out, garis{visualBaris(kini, rtl, spasi), rtl})
	}
	return out
}

// visualBaris: kata Arab berurutan dibalik; pada paragraf RTL urutan semua deret dibalik
// tetapi deret Latin tetap kiri ke kanan.
func visualBaris(kata [][]potong, rtl bool, spasi potong) []potong {
	type deret struct {
		arab bool
		kata [][]potong
	}
	var ds []deret
	for _, k := range kata {
		a := false
		for _, p := range k {
			a = a || p.arab
		}
		if len(ds) == 0 || ds[len(ds)-1].arab != a {
			ds = append(ds, deret{arab: a})
		}
		ds[len(ds)-1].kata = append(ds[len(ds)-1].kata, k)
	}
	if rtl {
		for i, j := 0, len(ds)-1; i < j; i, j = i+1, j-1 {
			ds[i], ds[j] = ds[j], ds[i]
		}
	}
	var out []potong
	for _, d := range ds {
		urut := d.kata
		if d.arab {
			urut = make([][]potong, len(d.kata))
			for i, k := range d.kata {
				urut[len(d.kata)-1-i] = k
			}
		}
		for _, k := range urut {
			if len(out) > 0 {
				out = append(out, spasi)
			}
			if rtl {
				for i := len(k) - 1; i >= 0; i-- {
					out = append(out, k[i])
				}
			} else {
				out = append(out, k...)
			}
		}
	}
	return out
}
