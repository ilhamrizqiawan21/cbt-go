package laporan

import (
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

// Tabel adalah satu lembar laporan Excel: blok judul (kop sekolah, judul,
// subjudul, ringkasan), lalu tabel data. Semua sel masuk sebagai teks kecuali
// kolom yang seluruh isinya angka (lihat jenisKolom), supaya NIS tidak kehilangan
// angka nol di depan dan teks tidak pernah dibaca sebagai rumus.
type Tabel struct {
	Lembar    string   // nama lembar; dibersihkan dan dipotong 31 karakter
	Instansi  string   // nama sekolah (baris pertama, tebal)
	Kop       []string // baris kop tambahan (alamat, yayasan), opsional
	Judul     string
	Subjudul  string
	Ringkasan []string
	Kolom     []string
	Baris     [][]string
	Waktu     time.Time // waktu cetak; nol berarti sekarang
}

var polaAngka = regexp.MustCompile(`^(0|[1-9][0-9]*)(\.[0-9]+)?$`)

// kolomTeksPaksa selalu ditulis sebagai teks walau isinya angka (identitas, bukan hitungan).
var kolomTeksPaksa = map[string]bool{"NIS": true, "Nomor peserta": true, "NISN": true, "Kelas": true, "Nama": true}

// kolomLebar memberi lebar minimum untuk kolom yang diisi tangan setelah dicetak.
var kolomLebar = map[string]float64{"Tanda tangan": 28}

// Jenis kolom hasil jenisKolom.
const (
	jenisTeks = iota
	jenisBulat
	jenisDesimal
)

// jenisKolom menentukan tipe kolom: angka bulat, angka desimal (dua digit), atau teks.
// Kolom angka bila minimal satu sel terisi dan semua sel terisi berbentuk angka murni.
func jenisKolom(judul string, baris [][]string, c int) int {
	if kolomTeksPaksa[judul] {
		return jenisTeks
	}
	jenis, ada := jenisBulat, false
	for _, b := range baris {
		if c >= len(b) || b[c] == "" {
			continue
		}
		if !polaAngka.MatchString(b[c]) {
			return jenisTeks
		}
		ada = true
		if strings.Contains(b[c], ".") {
			jenis = jenisDesimal
		}
	}
	if !ada {
		return jenisTeks
	}
	return jenis
}

// BarisTampil menyalin baris dengan koma desimal pada kolom angka desimal, untuk layar dan PDF.
// XLSX memakai baris asli (titik) supaya selnya tetap bertipe angka.
func BarisTampil(kolom []string, baris [][]string) [][]string {
	out := make([][]string, len(baris))
	for i, b := range baris {
		out[i] = slices.Clone(b)
	}
	for c, judul := range kolom {
		if jenisKolom(judul, baris, c) != jenisDesimal {
			continue
		}
		for _, b := range out {
			if c < len(b) {
				b[c] = strings.Replace(b[c], ".", ",", 1)
			}
		}
	}
	return out
}

func bersihkanNamaLembar(s string) string {
	s = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`:\/?*[]`, r) {
			return ' '
		}
		return r
	}, s)
	s = strings.Trim(strings.TrimSpace(s), "'")
	if r := []rune(s); len(r) > 31 {
		s = string(r[:31])
	}
	if s == "" {
		return "Laporan"
	}
	return s
}

const (
	warnaHeader  = "#1F4E79"
	warnaZebra   = "#F2F6FA"
	warnaGaris   = "#BFC8D2"
	maksLebarKol = 46.0
	minLebarKol  = 6.0
)

// TulisTabelXLSX menulis tabel polos (tanpa judul) sebagai XLSX rapi.
// Baris pertama dianggap header. Dipertahankan untuk pemanggil lama.
func TulisTabelXLSX(w io.Writer, baris [][]string) error {
	if len(baris) == 0 {
		return TulisLembarXLSX(w, Tabel{})
	}
	return TulisLembarXLSX(w, Tabel{Kolom: baris[0], Baris: baris[1:]})
}

// TulisLembarXLSX menulis Tabel sebagai satu lembar XLSX siap cetak: header
// berwarna dan beku, garis tipis, lebar kolom menyesuaikan isi, filter otomatis,
// kertas A4 (landscape bila kolom banyak) muat satu halaman lebar, header
// berulang di tiap halaman, dan nomor halaman di kaki.
func TulisLembarXLSX(w io.Writer, t Tabel) error {
	xf := excelize.NewFile()
	defer func() { _ = xf.Close() }()
	gagal := func(langkah string, e error) error { return fmt.Errorf("laporan: %s XLSX: %w", langkah, e) }
	lembar := bersihkanNamaLembar(t.Lembar)
	if e := xf.SetSheetName(xf.GetSheetName(0), lembar); e != nil {
		return gagal("nama lembar", e)
	}
	n := len(t.Kolom)
	if n == 0 {
		n = 1
	}
	waktu := t.Waktu
	if waktu.IsZero() {
		waktu = time.Now()
	}
	nama := func(c, r int) string { s, _ := excelize.CoordinatesToCellName(c, r); return s }
	garis := func() []excelize.Border {
		var b []excelize.Border
		for _, sisi := range []string{"left", "right", "top", "bottom"} {
			b = append(b, excelize.Border{Type: sisi, Color: warnaGaris, Style: 1})
		}
		return b
	}

	// Gaya.
	gayaInstansi, e := xf.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Size: 14, Color: warnaHeader}, Alignment: &excelize.Alignment{Vertical: "center"}})
	if e != nil {
		return gagal("gaya instansi", e)
	}
	gayaKop, e := xf.NewStyle(&excelize.Style{Font: &excelize.Font{Size: 10, Color: "#555555"}, Alignment: &excelize.Alignment{Vertical: "center"}})
	if e != nil {
		return gagal("gaya kop", e)
	}
	gayaJudul, e := xf.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Size: 12}, Alignment: &excelize.Alignment{Vertical: "center"}})
	if e != nil {
		return gagal("gaya judul", e)
	}
	gayaMeta, e := xf.NewStyle(&excelize.Style{Font: &excelize.Font{Size: 10}, Alignment: &excelize.Alignment{Vertical: "center", WrapText: true}})
	if e != nil {
		return gagal("gaya ringkasan", e)
	}
	gayaHeader, e := xf.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "#FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{warnaHeader}},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Border:    garis(),
	})
	if e != nil {
		return gagal("gaya header", e)
	}
	gayaSel := func(zebra bool, jenis int) (int, error) {
		st := &excelize.Style{Border: garis(), Alignment: &excelize.Alignment{Vertical: "center", WrapText: true}}
		if zebra {
			st.Fill = excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{warnaZebra}}
		}
		switch jenis {
		case jenisTeks:
			st.NumFmt = 49
			st.Alignment.Horizontal = "left"
		case jenisBulat:
			st.NumFmt = 1
			st.Alignment.Horizontal = "right"
		case jenisDesimal:
			st.NumFmt = 2
			st.Alignment.Horizontal = "right"
		}
		return xf.NewStyle(st)
	}

	// Blok judul.
	baris := 1
	tulisJudul := func(teks string, gaya int, tinggi float64) error {
		if teks == "" {
			return nil
		}
		if e := xf.SetCellStr(lembar, nama(1, baris), teks); e != nil {
			return gagal("judul", e)
		}
		if n > 1 {
			if e := xf.MergeCell(lembar, nama(1, baris), nama(n, baris)); e != nil {
				return gagal("gabung judul", e)
			}
		}
		if e := xf.SetCellStyle(lembar, nama(1, baris), nama(n, baris), gaya); e != nil {
			return gagal("gaya judul", e)
		}
		if tinggi > 0 {
			if e := xf.SetRowHeight(lembar, baris, tinggi); e != nil {
				return gagal("tinggi judul", e)
			}
		}
		baris++
		return nil
	}
	if e := tulisJudul(t.Instansi, gayaInstansi, 22); e != nil {
		return e
	}
	for _, k := range t.Kop {
		for _, bagian := range strings.Split(k, "\n") {
			if e := tulisJudul(strings.TrimSpace(bagian), gayaKop, 16); e != nil {
				return e
			}
		}
	}
	if e := tulisJudul(t.Judul, gayaJudul, 20); e != nil {
		return e
	}
	if e := tulisJudul(t.Subjudul, gayaMeta, 0); e != nil {
		return e
	}
	for _, r := range t.Ringkasan {
		if e := tulisJudul(r, gayaMeta, 0); e != nil {
			return e
		}
	}
	if e := tulisJudul("Dicetak "+waktu.In(zonaWIB).Format("02/01/2006 15.04")+" WIB", gayaKop, 0); e != nil {
		return e
	}
	if baris > 1 {
		baris++ // satu baris kosong sebelum tabel
	}

	if len(t.Kolom) == 0 {
		if e := xf.Write(w); e != nil {
			return gagal("tulis", e)
		}
		return nil
	}

	// Header dan lebar kolom.
	barisHeader := baris
	lebar := make([]float64, n)
	for c, h := range t.Kolom {
		if e := xf.SetCellStr(lembar, nama(c+1, barisHeader), h); e != nil {
			return gagal("header", e)
		}
		lebar[c] = float64(utf8.RuneCountInString(h)) + 3
		if l := kolomLebar[h]; l > lebar[c] {
			lebar[c] = l
		}
	}
	if e := xf.SetCellStyle(lembar, nama(1, barisHeader), nama(n, barisHeader), gayaHeader); e != nil {
		return gagal("gaya header", e)
	}
	if e := xf.SetRowHeight(lembar, barisHeader, 30); e != nil {
		return gagal("tinggi header", e)
	}

	// Isi.
	jenis := make([]int, n)
	gayaNormal := make([]int, n)
	gayaGaris := make([]int, n)
	for c := range jenis {
		jenis[c] = jenisKolom(t.Kolom[c], t.Baris, c)
		var err error
		if gayaNormal[c], err = gayaSel(false, jenis[c]); err != nil {
			return gagal("gaya sel", err)
		}
		if gayaGaris[c], err = gayaSel(true, jenis[c]); err != nil {
			return gagal("gaya sel", err)
		}
	}
	for i, b := range t.Baris {
		r := barisHeader + 1 + i
		for c := 0; c < n; c++ {
			v := ""
			if c < len(b) {
				v = b[c]
			}
			if l := float64(utf8.RuneCountInString(v)) + 2; l > lebar[c] {
				lebar[c] = l
			}
			var err error
			if v != "" && jenis[c] != jenisTeks {
				f, _ := strconv.ParseFloat(v, 64)
				err = xf.SetCellValue(lembar, nama(c+1, r), f)
			} else if v != "" {
				err = xf.SetCellStr(lembar, nama(c+1, r), v)
			}
			if err != nil {
				return gagal("isi", err)
			}
			gaya := gayaNormal[c]
			if i%2 == 1 {
				gaya = gayaGaris[c]
			}
			if err := xf.SetCellStyle(lembar, nama(c+1, r), nama(c+1, r), gaya); err != nil {
				return gagal("gaya sel", err)
			}
		}
		if len(t.Baris) > 0 && containsTandaTangan(t.Kolom) {
			if err := xf.SetRowHeight(lembar, r, 26); err != nil {
				return gagal("tinggi baris", err)
			}
		}
	}
	for c := 0; c < n; c++ {
		l := min(max(lebar[c], minLebarKol), maksLebarKol)
		huruf, _ := excelize.ColumnNumberToName(c + 1)
		if e := xf.SetColWidth(lembar, huruf, huruf, l); e != nil {
			return gagal("lebar kolom", e)
		}
	}

	akhir := barisHeader + len(t.Baris)
	if len(t.Baris) > 0 {
		if e := xf.AutoFilter(lembar, nama(1, barisHeader)+":"+nama(n, akhir), nil); e != nil {
			return gagal("filter", e)
		}
	}
	if e := xf.SetPanes(lembar, &excelize.Panes{Freeze: true, YSplit: barisHeader, TopLeftCell: nama(1, barisHeader+1), ActivePane: "bottomLeft"}); e != nil {
		return gagal("bekukan header", e)
	}

	// Cetak: A4, landscape bila lebar, muat satu halaman lebar, header berulang.
	a4, satu, nol := 9, 1, 0
	arah := "portrait"
	if n > 6 {
		arah = "landscape"
	}
	if e := xf.SetPageLayout(lembar, &excelize.PageLayoutOptions{Size: &a4, Orientation: &arah, FitToWidth: &satu, FitToHeight: &nol}); e != nil {
		return gagal("tata letak cetak", e)
	}
	fit := true
	if e := xf.SetSheetProps(lembar, &excelize.SheetPropsOptions{FitToPage: &fit}); e != nil {
		return gagal("muat halaman", e)
	}
	kiri, kanan, atas, bawah := 0.5, 0.5, 0.6, 0.7
	if e := xf.SetPageMargins(lembar, &excelize.PageLayoutMarginsOptions{Left: &kiri, Right: &kanan, Top: &atas, Bottom: &bawah}); e != nil {
		return gagal("margin", e)
	}
	if e := xf.SetHeaderFooter(lembar, &excelize.HeaderFooterOptions{OddFooter: "&L&8" + escapeFooter(t.Instansi+" · "+t.Judul) + "&R&8Halaman &P dari &N"}); e != nil {
		return gagal("kaki halaman", e)
	}
	if e := xf.SetDefinedName(&excelize.DefinedName{Name: "_xlnm.Print_Titles", RefersTo: fmt.Sprintf("'%s'!$%d:$%d", strings.ReplaceAll(lembar, "'", "''"), barisHeader, barisHeader), Scope: lembar}); e != nil {
		return gagal("header berulang", e)
	}
	if e := xf.SetDocProps(&excelize.DocProperties{Title: t.Judul, Creator: t.Instansi, Created: waktu.UTC().Format(time.RFC3339)}); e != nil {
		return gagal("properti berkas", e)
	}
	if e := xf.Write(w); e != nil {
		return gagal("tulis", e)
	}
	return nil
}

func containsTandaTangan(kolom []string) bool {
	for _, k := range kolom {
		if k == "Tanda tangan" {
			return true
		}
	}
	return false
}

// escapeFooter melipatgandakan '&' agar tidak dibaca sebagai kode kaki halaman Excel.
func escapeFooter(s string) string { return strings.ReplaceAll(s, "&", "&&") }

// NamaBerkasTabel menyusun nama berkas ASCII <bagian-bagian>-<YYYY-MM-DD>.<ext>
// dari potongan teks bebas (tanggal WIB). Bagian yang tidak punya huruf/angka dilewati.
func NamaBerkasTabel(ekstensi string, tgl time.Time, bagian ...string) string {
	var ps []string
	for _, b := range bagian {
		if s := slug(b); s != "" {
			ps = append(ps, s)
		}
	}
	if len(ps) == 0 {
		ps = []string{"laporan"}
	}
	return strings.Join(ps, "-") + "-" + tgl.In(zonaWIB).Format("2006-01-02") + "." + ekstensi
}
