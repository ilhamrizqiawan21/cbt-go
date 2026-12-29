package laporan

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg" // pendaftar dekoder untuk DecodeConfig logo
	_ "image/png"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/go-pdf/fpdf"
)

// OpsiPDF melengkapi Tabel untuk PDF: logo sekolah (PNG/JPEG, boleh kosong) dan tanggal cetak
// panjang untuk blok tanda tangan. TandaTangan false menghilangkan blok tanda tangan.
type OpsiPDF struct {
	Logo                 []byte
	Tanggal              string
	TandaTangan          bool
	TandaTanganKananSaja bool
	LabelPenandaTangan   string
	NamaPenandaTangan    string
}

// Warna dan ukuran dokumen, dalam milimeter dan poin.
var (
	pdfWarnaTinta   = [3]int{23, 37, 84}
	pdfWarnaTeks    = [3]int{30, 41, 59}
	pdfWarnaRedup   = [3]int{100, 116, 139}
	pdfWarnaGaris   = [3]int{203, 213, 225}
	pdfWarnaKepala  = [3]int{51, 65, 85}
	pdfWarnaZebra   = [3]int{248, 250, 252}
	pdfWarnaRingkas = [3]int{239, 246, 255}
)

const (
	marginSisi   = 14.0
	marginAtas   = 12.0
	marginBawah  = 16.0
	padSel       = 1.8
	tinggiGaris  = 4.6
	lebarMaksKol = 70.0
)

// BatasKolomPotret: tabel dengan kolom lebih dari ini (rekap ujian, leger nilai, analisis butir,
// daftar ujian, papan nilai essay yang soalnya banyak) dicetak A4 lanskap agar tetap terbaca;
// tabel yang lebih sempit tetap A4 potret (G-131, menggantikan G-130 butir 2).
const BatasKolomPotret = 8

// LanskapPDF melaporkan apakah tabel berkolom jmlKolom dicetak A4 lanskap.
func LanskapPDF(jmlKolom int) bool { return jmlKolom > BatasKolomPotret }

// TulisPDFTabel menyusun laporan tabel sebagai PDF A4: kop sekolah berlogo, judul, ringkasan,
// tabel berkepala berwarna dengan baris selang-seling dan kepala berulang tiap halaman, blok
// tanda tangan, serta nomor halaman. Potret, kecuali kolom lebih dari BatasKolomPotret.
func TulisPDFTabel(w io.Writer, t Tabel, o OpsiPDF) error {
	orient := "P"
	if LanskapPDF(len(t.Kolom)) {
		orient = "L"
	}
	t.Baris = BarisTampil(t.Kolom, t.Baris)
	pdf := fpdf.New(orient, "mm", "A4", "")
	tr := pdf.UnicodeTranslatorFromDescriptor("")
	judulDok := t.Judul
	if t.Instansi != "" {
		judulDok += " - " + t.Instansi
	}
	pdf.SetTitle(tr(judulDok), false)
	pdf.SetAuthor(tr(t.Instansi), false)
	pdf.SetCreator("CBT Sekolah", false)
	pdf.SetMargins(marginSisi, marginAtas, marginSisi)
	pdf.SetAutoPageBreak(false, 0)
	pdf.AliasNbPages("{nb}")
	lebarHal, tinggiHal := pdf.GetPageSize()
	lebar := lebarHal - 2*marginSisi
	batasBawah := tinggiHal - marginBawah

	pdf.SetFooterFunc(func() {
		pdf.SetY(-11)
		pdf.SetFont("Helvetica", "", 7.5)
		pdf.SetTextColor(pdfWarnaRedup[0], pdfWarnaRedup[1], pdfWarnaRedup[2])
		kiri := t.Judul
		if t.Instansi != "" {
			kiri += " · " + t.Instansi
		}
		pdf.SetX(marginSisi)
		pdf.CellFormat(lebar*0.75, 4, tr(kiri), "", 0, "L", false, 0, "")
		pdf.CellFormat(lebar*0.25, 4, fmt.Sprintf("Halaman %d dari {nb}", pdf.PageNo()), "", 0, "R", false, 0, "")
	})
	if tabelAdaArab(t) {
		pdf.AddUTF8FontFromBytes(fontArab, "", fontAmiri)
	}
	pdf.AddPage()

	tulisKop(pdf, tr, t, o.Logo, lebar)
	tulisJudul(pdf, tr, t, lebar)

	if len(t.Kolom) > 0 {
		tulisTabel(pdf, tr, t, lebar, batasBawah)
	}
	if o.TandaTangan {
		tulisTandaTangan(pdf, tr, o, lebar, batasBawah)
	}
	if err := pdf.Error(); err != nil {
		return fmt.Errorf("laporan: susun pdf: %w", err)
	}
	return pdf.Output(w)
}

func tabelAdaArab(t Tabel) bool {
	for _, k := range t.Kolom {
		if adaArab(k) {
			return true
		}
	}
	for _, b := range t.Baris {
		for _, s := range b {
			if adaArab(s) {
				return true
			}
		}
	}
	return false
}

func tulisKop(pdf *fpdf.Fpdf, tr func(string) string, t Tabel, logo []byte, lebar float64) {
	y := marginAtas
	const ukLogo = 20.0
	adaLogo := false
	if cfg, jenis, err := image.DecodeConfig(bytes.NewReader(logo)); err == nil && len(logo) > 0 && (jenis == "png" || jenis == "jpeg") && cfg.Width > 0 && cfg.Height > 0 {
		w, h := ukLogo, ukLogo*float64(cfg.Height)/float64(cfg.Width)
		if h > ukLogo {
			w, h = ukLogo*float64(cfg.Width)/float64(cfg.Height), ukLogo
		}
		jenisFpdf := "PNG"
		if jenis == "jpeg" {
			jenisFpdf = "JPG"
		}
		pdf.RegisterImageOptionsReader("logo", fpdf.ImageOptions{ImageType: jenisFpdf}, bytes.NewReader(logo))
		pdf.ImageOptions("logo", marginSisi, y+(ukLogo-h)/2, w, h, false, fpdf.ImageOptions{ImageType: jenisFpdf}, 0, "")
		adaLogo = true
	}
	// Teks kop dipusatkan pada seluruh lebar; ruang logo dikosongkan di kedua sisi agar simetris.
	sisi := 0.0
	if adaLogo {
		sisi = ukLogo + 4
	}
	pdf.SetXY(marginSisi+sisi, y+1)
	pdf.SetTextColor(pdfWarnaTinta[0], pdfWarnaTinta[1], pdfWarnaTinta[2])
	pdf.SetFont("Helvetica", "B", 14)
	if t.Instansi != "" {
		pdf.CellFormat(lebar-2*sisi, 6.5, tr(strings.ToUpper(t.Instansi)), "", 1, "C", false, 0, "")
	}
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetTextColor(pdfWarnaRedup[0], pdfWarnaRedup[1], pdfWarnaRedup[2])
	for _, baris := range t.Kop {
		if strings.TrimSpace(baris) == "" {
			continue
		}
		pdf.SetX(marginSisi + sisi)
		pdf.CellFormat(lebar-2*sisi, 4.2, tr(strings.TrimSpace(baris)), "", 1, "C", false, 0, "")
	}
	if adaLogo {
		y = max(pdf.GetY(), y+ukLogo)
	} else {
		y = pdf.GetY()
	}
	y += 2.5
	// Garis ganda khas kop surat: tebal di atas, tipis di bawah.
	pdf.SetDrawColor(pdfWarnaTinta[0], pdfWarnaTinta[1], pdfWarnaTinta[2])
	pdf.SetLineWidth(0.9)
	pdf.Line(marginSisi, y, marginSisi+lebar, y)
	pdf.SetLineWidth(0.25)
	pdf.Line(marginSisi, y+1.3, marginSisi+lebar, y+1.3)
	pdf.SetY(y + 5)
}

func tulisJudul(pdf *fpdf.Fpdf, tr func(string) string, t Tabel, lebar float64) {
	pdf.SetX(marginSisi)
	pdf.SetFont("Helvetica", "B", 12.5)
	pdf.SetTextColor(pdfWarnaTinta[0], pdfWarnaTinta[1], pdfWarnaTinta[2])
	pdf.CellFormat(lebar, 6.5, tr(strings.ToUpper(t.Judul)), "", 1, "C", false, 0, "")
	if t.Subjudul != "" {
		pdf.SetX(marginSisi)
		pdf.SetFont("Helvetica", "", 10)
		pdf.SetTextColor(pdfWarnaTeks[0], pdfWarnaTeks[1], pdfWarnaTeks[2])
		pdf.CellFormat(lebar, 5.5, tr(t.Subjudul), "", 1, "C", false, 0, "")
	}
	if len(t.Ringkasan) > 0 {
		pdf.Ln(1.5)
		pdf.SetFont("Helvetica", "", 9)
		pdf.SetFillColor(pdfWarnaRingkas[0], pdfWarnaRingkas[1], pdfWarnaRingkas[2])
		pdf.SetDrawColor(191, 219, 254)
		pdf.SetTextColor(pdfWarnaTeks[0], pdfWarnaTeks[1], pdfWarnaTeks[2])
		pdf.SetLineWidth(0.2)
		tinggi := float64(len(t.Ringkasan))*4.6 + 3
		y := pdf.GetY()
		pdf.RoundedRect(marginSisi, y, lebar, tinggi, 1.2, "1234", "DF")
		pdf.SetY(y + 1.5)
		for _, r := range t.Ringkasan {
			pdf.SetX(marginSisi)
			pdf.CellFormat(lebar, 4.6, tr(r), "", 1, "C", false, 0, "")
		}
		pdf.SetY(y + tinggi)
	}
	pdf.Ln(4)
}

// lebarKolom membagi lebar halaman ke kolom: lebar alami (isi terpanjang, dibatasi) diperkecil
// serentak sampai muat, tetapi tidak di bawah kata terpanjang pada kepala; sisa lebar dibagi
// sebanding bila tabel lebih sempit dari halaman.
func lebarKolom(pdf *fpdf.Fpdf, t Tabel, lebar float64) []float64 {
	n := len(t.Kolom)
	alami, minim := make([]float64, n), make([]float64, n)
	for c, judul := range t.Kolom {
		pdf.SetFont("Helvetica", "B", 8.5)
		// Kepala boleh melipat ke beberapa baris, jadi hanya menyumbang lebar sampai batas wajar.
		for _, kata := range strings.Fields(judul) {
			minim[c] = max(minim[c], pdf.GetStringWidth(kata)+2*padSel+1)
		}
		alami[c] = min(pdf.GetStringWidth(judul)+2*padSel+1, max(minim[c], 24))
		pdf.SetFont("Helvetica", "", 8.5)
		for _, b := range t.Baris {
			if c < len(b) {
				alami[c] = max(alami[c], pdf.GetStringWidth(b[c])+2*padSel+1)
				// Kata tak terpecah (NIS, nilai) jangan dipotong; kata sangat panjang boleh.
				for _, kata := range strings.Fields(b[c]) {
					minim[c] = max(minim[c], min(pdf.GetStringWidth(kata)+2*padSel+1, 30))
				}
			}
		}
		if lb := kolomLebar[judul]; lb > alami[c] {
			alami[c] = lb
		}
		alami[c] = min(alami[c], lebarMaksKol)
		minim[c] = min(max(minim[c], 9), alami[c])
	}
	var jmlAlami, jmlMinim float64
	for c := range alami {
		jmlAlami += alami[c]
		jmlMinim += minim[c]
	}
	out := make([]float64, n)
	switch {
	case jmlAlami <= lebar:
		for c := range out {
			out[c] = alami[c] * lebar / jmlAlami
		}
	case jmlMinim >= lebar:
		for c := range out {
			out[c] = minim[c] * lebar / jmlMinim
		}
	default:
		f := (lebar - jmlMinim) / (jmlAlami - jmlMinim)
		for c := range out {
			out[c] = minim[c] + (alami[c]-minim[c])*f
		}
	}
	return out
}

// kolomTengah: kolom yang isinya pendek (nomor, NIS, nilai, status) dipusatkan; teks panjang rata kiri.
func kolomTengah(t Tabel, c int) bool {
	for _, b := range t.Baris {
		if c < len(b) && utf8.RuneCountInString(b[c]) > 14 {
			return false
		}
	}
	return t.Kolom[c] != "Nama" && t.Kolom[c] != "Ujian"
}

// ukuranTabelPDF mengecilkan huruf, padding, dan tinggi baris saat kolom padat: potret 7-8
// kolom, atau lanskap lebih dari 12 kolom (leger dengan banyak mapel, analisis butir).
func ukuranTabelPDF(jmlKolom int) (font, pad, tinggi float64) {
	switch {
	case jmlKolom > 12:
		return 7.0, 1.1, 3.8
	case jmlKolom > BatasKolomPotret:
		return 8.0, 1.4, 4.2
	case jmlKolom > 6:
		return 7.5, 1.4, 4.2
	default:
		return 8.5, padSel, tinggiGaris
	}
}

func tulisTabel(pdf *fpdf.Fpdf, tr func(string) string, t Tabel, lebar, batasBawah float64) {
	ukuranFont, pad, tinggi := ukuranTabelPDF(len(t.Kolom))
	lk := lebarKolom(pdf, t, lebar)
	tengah := make([]bool, len(t.Kolom))
	for c := range tengah {
		tengah[c] = kolomTengah(t, c)
	}
	pdf.SetLineWidth(0.2)
	pdf.SetDrawColor(pdfWarnaGaris[0], pdfWarnaGaris[1], pdfWarnaGaris[2])

	// larikSel membungkus tiap sel satu baris tabel menjadi garis visual.
	larikSel := func(sel []string, gaya string) [][]garis {
		out := make([][]garis, len(t.Kolom))
		for c := range t.Kolom {
			s := ""
			if c < len(sel) {
				s = sel[c]
			}
			out[c] = bungkusSel(pdf, tr, s, lk[c]-2*pad, gaya, ukuranFont)
		}
		return out
	}
	tinggiGaris := func(n int) float64 { return float64(n)*tinggi + 2*pad - 1 }
	// gambar menulis garis [dari, dari+n) tiap sel; potongan baris yang terbelah rata atas.
	gambar := func(larik [][]garis, dari, n int, y, h float64, kepala, zebra, belah bool) {
		x := marginSisi
		gaya := ""
		if kepala {
			gaya = "B"
		}
		for c := range t.Kolom {
			switch {
			case kepala:
				pdf.SetFillColor(pdfWarnaKepala[0], pdfWarnaKepala[1], pdfWarnaKepala[2])
				pdf.Rect(x, y, lk[c], h, "DF")
				pdf.SetTextColor(255, 255, 255)
			case zebra:
				pdf.SetFillColor(pdfWarnaZebra[0], pdfWarnaZebra[1], pdfWarnaZebra[2])
				pdf.Rect(x, y, lk[c], h, "DF")
				pdf.SetTextColor(pdfWarnaTeks[0], pdfWarnaTeks[1], pdfWarnaTeks[2])
			default:
				pdf.Rect(x, y, lk[c], h, "D")
				pdf.SetTextColor(pdfWarnaTeks[0], pdfWarnaTeks[1], pdfWarnaTeks[2])
			}
			rata := "L"
			if kepala || tengah[c] {
				rata = "C"
			}
			gs := larik[c][min(dari, len(larik[c])):min(dari+n, len(larik[c]))]
			atas := y + pad - 0.5
			if !belah {
				atas = y + (h-float64(len(gs))*tinggi)/2 // pusatkan secara vertikal
			}
			for i, g := range gs {
				tulisGaris(pdf, g, x+pad, atas+float64(i)*tinggi, lk[c]-2*pad, tinggi, rata, gaya, ukuranFont)
			}
			x += lk[c]
		}
	}
	jumlahGaris := func(larik [][]garis) int {
		n := 1
		for _, g := range larik {
			n = max(n, len(g))
		}
		return n
	}

	kepala := larikSel(t.Kolom, "B")
	tinggiKepala := max(tinggiGaris(jumlahGaris(kepala)), 8)
	y := pdf.GetY()
	if y+tinggiKepala+10 > batasBawah {
		pdf.AddPage()
		y = marginAtas
	}
	gambar(kepala, 0, jumlahGaris(kepala), y, tinggiKepala, true, false, false)
	y += tinggiKepala
	if len(t.Baris) == 0 {
		pdf.SetXY(marginSisi, y+3)
		pdf.SetFont("Helvetica", "I", 9)
		pdf.SetTextColor(pdfWarnaRedup[0], pdfWarnaRedup[1], pdfWarnaRedup[2])
		pdf.CellFormat(lebar, 6, "Tidak ada data.", "", 1, "C", false, 0, "")
		pdf.SetY(y + 10)
		return
	}
	halamanBaru := func() {
		pdf.AddPage()
		y = marginAtas
		gambar(kepala, 0, jumlahGaris(kepala), y, tinggiKepala, true, false, false)
		y += tinggiKepala
	}
	for i, b := range t.Baris {
		minTinggi := 0.0
		for c, judul := range t.Kolom {
			if judul == "Tanda tangan" && c < len(b) {
				minTinggi = 9
			}
		}
		larik := larikSel(b, "")
		n := jumlahGaris(larik)
		h := max(tinggiGaris(n), minTinggi)
		muatSehalaman := marginAtas+tinggiKepala+h <= batasBawah
		if y+h > batasBawah && muatSehalaman {
			halamanBaru()
		}
		if y+h <= batasBawah {
			gambar(larik, 0, n, y, h, false, i%2 == 1, false)
			y += h
			continue
		}
		// HO-359 #10: baris lebih tinggi dari satu halaman dipecah dan diteruskan.
		for dari := 0; dari < n; {
			muat := int((batasBawah - y - 2*pad + 1) / tinggi)
			if muat < 1 {
				halamanBaru()
				continue
			}
			k := min(muat, n-dari)
			hk := tinggiGaris(k)
			gambar(larik, dari, k, y, hk, false, i%2 == 1, true)
			y += hk
			dari += k
			if dari < n {
				halamanBaru()
			}
		}
	}
	pdf.SetY(y + 6)
}

// bungkusSel: teks tanpa huruf Arab memakai jalur lama (cp1252, kata panjang dipotong).
func bungkusSel(pdf *fpdf.Fpdf, tr func(string) string, s string, lebarMaks float64, gaya string, ukuran float64) []garis {
	if adaArab(s) {
		return bungkusArab(pdf, s, lebarMaks, gaya, ukuran, tr)
	}
	pdf.SetFont("Helvetica", gaya, ukuran)
	larik := bungkus(pdf, tr(s), lebarMaks)
	out := make([]garis, len(larik))
	for i, ln := range larik {
		out[i] = garis{bagian: []potong{{ln, false}}}
	}
	return out
}

func tulisTandaTangan(pdf *fpdf.Fpdf, tr func(string) string, o OpsiPDF, lebar, batasBawah float64) {
	const tinggi = 38.0
	y := pdf.GetY()
	if y+tinggi > batasBawah {
		pdf.AddPage()
		y = marginAtas + 4
	}
	pdf.SetFont("Helvetica", "", 9.5)
	pdf.SetTextColor(pdfWarnaTeks[0], pdfWarnaTeks[1], pdfWarnaTeks[2])
	blok := func(x float64, atas, bawah, nama string) {
		pdf.SetXY(x, y)
		pdf.CellFormat(65, 5, tr(atas), "", 1, "C", false, 0, "")
		pdf.SetX(x)
		pdf.CellFormat(65, 5, tr(bawah), "", 1, "C", false, 0, "")
		pdf.SetXY(x, y+24)
		if strings.TrimSpace(nama) == "" {
			nama = "(.................................)"
		}
		pdf.CellFormat(65, 5, tr(nama), "", 1, "C", false, 0, "")
	}
	label := strings.TrimSpace(o.LabelPenandaTangan)
	if label == "" {
		label = "Panitia / Pengawas"
	}
	if !o.TandaTanganKananSaja {
		blok(marginSisi+4, "Mengetahui,", "Kepala Sekolah", "")
	}
	blok(marginSisi+lebar-69, o.Tanggal, label, o.NamaPenandaTangan)
	pdf.SetY(y + tinggi)
}

// bungkus memecah teks (sudah diterjemahkan ke cp1252) menjadi baris selebar lebarMaks pada font
// aktif: pada spasi, dan memotong kata yang lebih lebar dari kolom. Selalu minimal satu baris.
func bungkus(pdf *fpdf.Fpdf, s string, lebarMaks float64) []string {
	var out []string
	for _, para := range strings.Split(s, "\n") {
		baris := ""
		tambah := func(kata string) {
			cobaan := kata
			if baris != "" {
				cobaan = baris + " " + kata
			}
			if pdf.GetStringWidth(cobaan) <= lebarMaks {
				baris = cobaan
				return
			}
			if baris != "" {
				out = append(out, baris)
				baris = ""
			}
			for pdf.GetStringWidth(kata) > lebarMaks && len(kata) > 1 {
				n := 1
				for n < len(kata) && pdf.GetStringWidth(kata[:n+1]) <= lebarMaks {
					n++
				}
				out = append(out, kata[:n])
				kata = kata[n:]
			}
			baris = kata
		}
		for _, kata := range strings.Fields(para) {
			tambah(kata)
		}
		out = append(out, baris)
	}
	return out
}
