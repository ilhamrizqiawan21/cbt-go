package perangkat

import (
	"strconv"
	"strings"
)

// PenandaAplikasi ditambahkan APK ujian sekolah ke User-Agent WebView (EB-01, G-123):
// "<UA WebView> CBTGoUjian/<versi>". Bisa dipalsukan seperti UA lain (G-046), jadi ini
// penghalang, bukan bukti.
const PenandaAplikasi = "CBTGoUjian/"

// VersiAPKMinimal: APK di bawah versi ini ditolak di gerbang ujian dengan ajakan memperbarui
// (EB-04). 1.2.1 = versi pertama bertanda tangan kunci rilis baru (G-132; kunci 1.2.0 hilang)
// dan dengan penjaga jembatan selesaiKunci.
const VersiAPKMinimal = "1.2.1"

const maksPanjangVersi = 20

// Aplikasi mengembalikan versi APK sekolah dari User-Agent ("1.0.0"), atau "" bila
// User-Agent tidak memuat penanda dengan versi angka. Peka huruf besar/kecil.
func Aplikasi(userAgent string) string {
	i := strings.Index(userAgent, PenandaAplikasi)
	if i < 0 {
		return ""
	}
	sisa := userAgent[i+len(PenandaAplikasi):]
	n := 0
	for n < len(sisa) && n < maksPanjangVersi && (sisa[n] == '.' || (sisa[n] >= '0' && sisa[n] <= '9')) {
		n++
	}
	versi := strings.TrimRight(sisa[:n], ".")
	if versi == "" || versi[0] == '.' {
		return ""
	}
	return versi
}

// VersiDiBawah: true bila versi (angka bertitik) lebih rendah dari minimal. Bagian yang
// tidak ada dianggap 0; versi kosong selalu di bawah minimal yang tidak kosong.
func VersiDiBawah(versi, minimal string) bool {
	if minimal == "" {
		return false
	}
	if versi == "" {
		return true
	}
	a, b := strings.Split(versi, "."), strings.Split(minimal, ".")
	for i := 0; i < len(a) || i < len(b); i++ {
		x, y := bagianVersi(a, i), bagianVersi(b, i)
		if x != y {
			return x < y
		}
	}
	return false
}

func bagianVersi(bagian []string, i int) int {
	if i >= len(bagian) {
		return 0
	}
	n, err := strconv.Atoi(bagian[i])
	if err != nil {
		return 0
	}
	return n
}
