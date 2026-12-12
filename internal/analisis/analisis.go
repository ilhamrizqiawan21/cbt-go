// Package analisis menghitung analisis butir soal pilihan ganda: tingkat kesukaran (P),
// daya pembeda (D), korelasi butir-total, sebaran pengecoh, dan reliabilitas (KR-20).
//
// Paket ini murni: tidak membaca DB maupun HTTP. Rumus, ambang kategori, dan aturan
// rekomendasi mengikuti mesin acuan jurnal-harian-guru (`src/itemAnalysis.js`), ambang
// bawaan Arikunto. Skor butir selalu 0/1; bobot soal tidak dipakai di sini.
package analisis

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

// Batas dan ambang (sama dengan AMBANG_BAWAAN mesin acuan).
const (
	MinPeserta  = 5  // di bawah ini halaman tidak menampilkan angka (keputusan acuan: statistik tak bermakna)
	SampelKecil = 30 // di bawah ini hasil diberi peringatan
	// PengecohMatiPersen: pengecoh yang dipilih kurang dari ini dianggap tidak berfungsi.
	PengecohMatiPersen = 5.0

	SukarMaks  = 0.30 // P <= ini: sukar
	SedangMaks = 0.70 // P <= ini: sedang; di atasnya mudah

	DJelekMaks = 0.20 // D <= ini: jelek
	DCukupMaks = 0.40
	DBaikMaks  = 0.70 // di atasnya sangat baik
)

// Kategori kesukaran.
const (
	Sukar  = "sukar"
	Sedang = "sedang"
	Mudah  = "mudah"
)

// Kategori daya pembeda.
const (
	DNegatif      = "negatif"
	DJelek        = "jelek"
	DCukup        = "cukup"
	DBaik         = "baik"
	DSangatBaik   = "sangat-baik"
	DTakTerhitung = "tidak-dapat-dihitung"
)

// Rekomendasi per butir.
const (
	Pertahankan = "pertahankan"
	Revisi      = "revisi"
	Buang       = "buang"
)

// Kategori reliabilitas.
const (
	RelDipertanyakan = "dipertanyakan"
	RelRendah        = "rendah"
	RelCukupRendah   = "cukup-rendah"
	RelCukup         = "cukup"
	RelBaik          = "baik"
	RelSangatBaik    = "sangat-baik"
	RelTakTerhitung  = "tidak-dapat-dihitung"
)

// ErrMasukan dibungkus untuk masukan yang tidak dapat dianalisis.
// epsilon sama dengan Number.EPSILON di mesin acuan (pembulatan setengah ke atas yang stabil).
const epsilon = 2.220446049250313e-16

var ErrMasukan = errors.New("analisis: masukan tidak sah")

// Opsi adalah satu pilihan jawaban sebuah butir.
type Opsi struct {
	ID   string
	Teks string
}

// Butir adalah satu soal pilihan ganda (atau benar/salah) beserta kuncinya.
type Butir struct {
	SoalID uint64
	Nomor  int
	Teks   string
	Kunci  string // id opsi yang benar
	Opsi   []Opsi
}

// Peserta adalah jawaban satu siswa, urut sama dengan butir. "" = tidak menjawab (dihitung salah).
type Peserta struct {
	Jawaban []string
}

// HasilOpsi adalah sebaran satu pilihan.
type HasilOpsi struct {
	ID, Teks         string
	Jumlah           int
	Persen           float64
	RerataTerkoreksi *float64 // rerata skor total tanpa butir ini, dari pemilih opsi; nil bila tak ada pemilih
	Kunci            bool
	PengecohMati     bool
}

// HasilButir adalah hasil analisis satu butir. Pointer nil = tidak dapat dihitung.
type HasilButir struct {
	SoalID uint64
	Nomor  int
	Teks   string
	Kunci  string

	Benar, Peserta int
	P              float64
	KategoriP      string
	D              *float64
	KategoriD      string
	NAtas, NBawah  int
	// KorelasiTerkoreksi: korelasi point-biserial butir dengan skor total tanpa butir itu.
	KorelasiTerkoreksi *float64

	Opsi              []HasilOpsi
	KunciMencurigakan bool
	Rekomendasi       string
	Alasan            []string
}

// Kelompok histogram nilai (0-9, 10-19, ..., 90-100).
type Kelompok struct {
	Dari, Sampai, Jumlah int
}

// Ringkasan adalah statistik tes secara keseluruhan.
type Ringkasan struct {
	Peserta, JumlahButir int
	RerataSkor           float64
	RerataPersen         float64
	SimpanganBaku        *float64
	Tertinggi, Terendah  int
	KR20                 *float64
	KategoriKR20         string
	SEM                  *float64
	Histogram            []Kelompok
	SampelKecil          bool // peserta < SampelKecil
	VariansNol           bool // semua peserta skor sama
	// ButirPerhatian: jumlah butir berrekomendasi revisi atau buang.
	ButirPerhatian int
}

// Hasil adalah keluaran Hitung.
type Hasil struct {
	Ringkasan Ringkasan
	Butir     []HasilButir
}

func rata(v []float64) (float64, bool) {
	if len(v) == 0 {
		return 0, false
	}
	var s float64
	for _, x := range v {
		s += x
	}
	return s / float64(len(v)), true
}

func bulat(v float64, digit int) float64 {
	f := math.Pow10(digit)
	return math.Round((v+epsilon)*f) / f
}

func ptr(v float64) *float64 { return &v }

// pearson mengembalikan nil bila kurang dari 3 data atau salah satu peubah konstan.
func pearson(x, y []float64) *float64 {
	if len(x) < 3 || len(x) != len(y) {
		return nil
	}
	mx, _ := rata(x)
	my, _ := rata(y)
	var xx, yy, xy float64
	for i := range x {
		dx, dy := x[i]-mx, y[i]-my
		xx += dx * dx
		yy += dy * dy
		xy += dx * dy
	}
	if xx == 0 || yy == 0 {
		return nil
	}
	return ptr(xy / math.Sqrt(xx*yy))
}

func kategoriP(p float64) string {
	switch {
	case p <= SukarMaks:
		return Sukar
	case p <= SedangMaks:
		return Sedang
	}
	return Mudah
}

func kategoriD(d *float64) string {
	switch {
	case d == nil:
		return DTakTerhitung
	case *d < 0:
		return DNegatif
	case *d <= DJelekMaks:
		return DJelek
	case *d <= DCukupMaks:
		return DCukup
	case *d <= DBaikMaks:
		return DBaik
	}
	return DSangatBaik
}

func kategoriKR20(v *float64) string {
	switch {
	case v == nil:
		return RelTakTerhitung
	case *v < 0.50:
		return RelDipertanyakan
	case *v < 0.60:
		return RelRendah
	case *v < 0.70:
		return RelCukupRendah
	case *v < 0.80:
		return RelCukup
	case *v < 0.90:
		return RelBaik
	}
	return RelSangatBaik
}

func periksa(butir []Butir, peserta []Peserta) error {
	if len(butir) == 0 {
		return fmt.Errorf("%w: tidak ada butir", ErrMasukan)
	}
	if len(peserta) == 0 {
		return fmt.Errorf("%w: tidak ada peserta", ErrMasukan)
	}
	for _, b := range butir {
		if len(b.Opsi) < 2 {
			return fmt.Errorf("%w: butir %d: kurang dari dua opsi", ErrMasukan, b.Nomor)
		}
		ada := false
		for _, o := range b.Opsi {
			ada = ada || o.ID == b.Kunci
		}
		if !ada {
			return fmt.Errorf("%w: butir %d: kunci %q tidak ada di opsi", ErrMasukan, b.Nomor, b.Kunci)
		}
	}
	for i, p := range peserta {
		if len(p.Jawaban) != len(butir) {
			return fmt.Errorf("%w: peserta %d: %d jawaban untuk %d butir", ErrMasukan, i+1, len(p.Jawaban), len(butir))
		}
	}
	return nil
}

type siswaHitung struct {
	jawaban []string
	skorB   []int
	skor    int
}

// Hitung menganalisis butir terhadap jawaban peserta. Jawaban di luar opsi dihitung kosong
// oleh pemanggil; di sini hanya kecocokan dengan kunci dan pencacahan per opsi yang dipakai.
func Hitung(butir []Butir, peserta []Peserta) (Hasil, error) {
	if err := periksa(butir, peserta); err != nil {
		return Hasil{}, err
	}
	n, k := len(peserta), len(butir)
	sis := make([]siswaHitung, n)
	totals := make([]float64, n)
	for i, p := range peserta {
		s := siswaHitung{jawaban: p.Jawaban, skorB: make([]int, k)}
		for j, b := range butir {
			if p.Jawaban[j] == b.Kunci {
				s.skorB[j] = 1
				s.skor++
			}
		}
		sis[i] = s
		totals[i] = float64(s.skor)
	}

	meanSkor, _ := rata(totals)
	var variansSampel *float64
	if n >= 2 {
		var ss float64
		for _, t := range totals {
			ss += (t - meanSkor) * (t - meanSkor)
		}
		variansSampel = ptr(ss / float64(n-1))
	}
	var sd *float64
	if variansSampel != nil {
		sd = ptr(math.Sqrt(*variansSampel))
	}

	// KR-20: sum(p*q) memakai varians populasi skor total (n), setara Alpha Cronbach pada skor 0/1.
	var sumPQ float64
	for j := range butir {
		var benar int
		for _, s := range sis {
			benar += s.skorB[j]
		}
		p := float64(benar) / float64(n)
		sumPQ += p * (1 - p)
	}
	var kr20 *float64
	if k >= 2 && variansSampel != nil && *variansSampel != 0 {
		varPop := *variansSampel * float64(n-1) / float64(n)
		kr20 = ptr(float64(k) / float64(k-1) * (1 - sumPQ/varPop))
	}
	var sem *float64
	if kr20 != nil && *kr20 >= 0 && *kr20 <= 1 && sd != nil {
		sem = ptr(*sd * math.Sqrt(1-*kr20))
	}

	// Kelompok atas/bawah 27%; seri (skor sama dengan batas) ikut masuk kelompok.
	urut := make([]int, n)
	for i := range urut {
		urut[i] = i
	}
	sort.SliceStable(urut, func(a, b int) bool { return sis[urut[a]].skor > sis[urut[b]].skor })
	ukuran := int(math.Floor(0.27 * float64(n)))
	if ukuran < 1 {
		ukuran = 1
	}
	batasAtas := sis[urut[min(ukuran-1, n-1)]].skor
	batasBawah := sis[urut[max(0, n-ukuran)]].skor
	var atas, bawah []int
	tumpang := false
	for i, s := range sis {
		a, b := s.skor >= batasAtas, s.skor <= batasBawah
		if a {
			atas = append(atas, i)
		}
		if b {
			bawah = append(bawah, i)
		}
		tumpang = tumpang || (a && b)
	}

	hasil := make([]HasilButir, k)
	perhatian := 0
	for j, b := range butir {
		var benar int
		for _, s := range sis {
			benar += s.skorB[j]
		}
		p := float64(benar) / float64(n)

		var d *float64
		if !tumpang && len(atas) > 0 && len(bawah) > 0 {
			var ba, bb int
			for _, i := range atas {
				ba += sis[i].skorB[j]
			}
			for _, i := range bawah {
				bb += sis[i].skorB[j]
			}
			d = ptr(float64(ba)/float64(len(atas)) - float64(bb)/float64(len(bawah)))
		}

		xs, ys := make([]float64, n), make([]float64, n)
		for i, s := range sis {
			xs[i], ys[i] = float64(s.skorB[j]), float64(s.skor-s.skorB[j])
		}
		rpb := pearson(xs, ys)

		opsi := make([]HasilOpsi, len(b.Opsi))
		for oi, o := range b.Opsi {
			var terkoreksi []float64
			jumlah := 0
			for _, s := range sis {
				if s.jawaban[j] == o.ID {
					jumlah++
					terkoreksi = append(terkoreksi, float64(s.skor-s.skorB[j]))
				}
			}
			persen := float64(jumlah) / float64(n) * 100
			ho := HasilOpsi{ID: o.ID, Teks: o.Teks, Jumlah: jumlah, Persen: bulat(persen, 2), Kunci: o.ID == b.Kunci}
			if m, ok := rata(terkoreksi); ok {
				ho.RerataTerkoreksi = ptr(bulat(m, 2))
			}
			ho.PengecohMati = !ho.Kunci && persen < PengecohMatiPersen
			opsi[oi] = ho
		}
		var kunciOpsi *HasilOpsi
		for oi := range opsi {
			if opsi[oi].Kunci {
				kunciOpsi = &opsi[oi]
			}
		}
		pengecohKuat := false
		if kunciOpsi != nil && kunciOpsi.RerataTerkoreksi != nil {
			for _, o := range opsi {
				if !o.Kunci && o.Jumlah > 0 && o.RerataTerkoreksi != nil && *o.RerataTerkoreksi > *kunciOpsi.RerataTerkoreksi {
					pengecohKuat = true
				}
			}
		}
		curiga := (d != nil && *d < 0) || (rpb != nil && *rpb < 0) || pengecohKuat

		kd := kategoriD(d)
		rek, alasan := Pertahankan, []string{}
		if kd == DNegatif && rpb != nil && *rpb < 0 {
			rek = Buang
			alasan = append(alasan, "D dan korelasi terkoreksi negatif; periksa kunci dan redaksi sebelum memutuskan butir tidak digunakan.")
		} else {
			if curiga {
				alasan = append(alasan, "Ada sinyal kunci atau pengecoh yang perlu diperiksa.")
			}
			if kd == DJelek {
				alasan = append(alasan, "Daya pembeda rendah.")
			}
			for _, o := range opsi {
				if o.PengecohMati {
					alasan = append(alasan, "Ada pengecoh yang dipilih kurang dari ambang.")
					break
				}
			}
			if len(alasan) > 0 {
				rek = Revisi
			}
		}
		if rek != Pertahankan {
			perhatian++
		}

		hb := HasilButir{
			SoalID: b.SoalID, Nomor: b.Nomor, Teks: b.Teks, Kunci: b.Kunci,
			Benar: benar, Peserta: n, P: bulat(p, 4), KategoriP: kategoriP(p),
			KategoriD: kd, NAtas: len(atas), NBawah: len(bawah),
			Opsi: opsi, KunciMencurigakan: curiga, Rekomendasi: rek, Alasan: alasan,
		}
		if d != nil {
			hb.D = ptr(bulat(*d, 4))
		}
		if rpb != nil {
			hb.KorelasiTerkoreksi = ptr(bulat(*rpb, 4))
		}
		hasil[j] = hb
	}

	hist := make([]Kelompok, 10)
	for i := range hist {
		hist[i] = Kelompok{Dari: i * 10, Sampai: (i+1)*10 - 1}
	}
	hist[9].Sampai = 100
	var sumPersen float64
	tertinggi, terendah := sis[0].skor, sis[0].skor
	for _, s := range sis {
		persen := float64(s.skor) / float64(k) * 100
		sumPersen += persen
		hist[min(9, int(math.Floor(persen/10)))].Jumlah++
		tertinggi, terendah = max(tertinggi, s.skor), min(terendah, s.skor)
	}

	r := Ringkasan{
		Peserta: n, JumlahButir: k,
		RerataSkor: bulat(meanSkor, 2), RerataPersen: bulat(sumPersen/float64(n), 2),
		Tertinggi: tertinggi, Terendah: terendah,
		KategoriKR20: kategoriKR20(kr20),
		Histogram:    hist, SampelKecil: n < SampelKecil,
		VariansNol: variansSampel != nil && *variansSampel == 0, ButirPerhatian: perhatian,
	}
	if sd != nil {
		r.SimpanganBaku = ptr(bulat(*sd, 3))
	}
	if kr20 != nil {
		r.KR20 = ptr(bulat(*kr20, 4))
	}
	if sem != nil {
		r.SEM = ptr(bulat(*sem, 3))
	}
	return Hasil{Ringkasan: r, Butir: hasil}, nil
}
