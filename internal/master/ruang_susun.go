package master

import (
	"fmt"
	"sort"
	"strings"
)

// pesertaSusun adalah siswa yang akan diberi kursi. Pemanggil mengurutkan tingkat, kelas,
// lalu nama; urutan itu dipertahankan di dalam satu jenjang.
type pesertaSusun struct {
	SiswaID uint64
	Tingkat int
}

// ruangSusun: Kiri/Kanan = tingkat wajib di sisi itu (0 = bebas, G-151).
type ruangSusun struct {
	ID     uint64
	Bangku int
	Kiri   int
	Kanan  int
}

func (r ruangSusun) bersisi() bool { return r.Kiri != 0 && r.Kanan != 0 }

type kursiSusun struct {
	SiswaID uint64
	RuangID uint64
	Kursi   int
}

// ringkasSusun: Sejenjang = bangku berisi dua siswa satu jenjang (terpaksa karena kursi
// kurang); Sendiri = bangku berisi satu siswa (sisa ganjil, atau sengaja dikosongkan
// sebelahnya agar tidak sebangku sejenjang).
type ringkasSusun struct {
	Sejenjang int
	Sendiri   int
}

// susunPenempatan mengisi bangku berurutan per ruang. Tiap bangku memasangkan jenjang
// dengan sisa terbanyak dan jenjang lain dengan sisa terbanyak berikutnya, sehingga
// pasangan beda jenjang paling banyak (G-122). Bila hanya satu jenjang yang tersisa,
// siswanya duduk sendiri selama bangku masih cukup; bila tidak cukup, dua siswa sejenjang
// terpaksa sebangku dan dihitung di Sejenjang.
//
// Ruang bersisi (G-151) diisi lebih dulu: kursi kiri hanya untuk tingkat kirinya dan kursi
// kanan untuk tingkat kanannya, urut bangku; kursi yang tidak kebagian dibiarkan kosong.
// Sisa siswa lalu mengisi ruang bebas dengan cara di atas.
func susunPenempatan(ruang []ruangSusun, peserta []pesertaSusun) ([]kursiSusun, ringkasSusun, error) {
	var ringkas ringkasSusun
	totalBangku := 0
	for _, r := range ruang {
		totalBangku += r.Bangku
	}
	if len(peserta) > totalBangku*2 {
		return nil, ringkas, fmt.Errorf("%w: %d siswa, %d kursi", ErrKapasitasRuang, len(peserta), totalBangku*2)
	}

	antre := map[int][]uint64{}
	var jenjang []int
	for _, p := range peserta {
		if _, ada := antre[p.Tingkat]; !ada {
			jenjang = append(jenjang, p.Tingkat)
		}
		antre[p.Tingkat] = append(antre[p.Tingkat], p.SiswaID)
	}
	sort.Ints(jenjang)

	// terbanyak mengembalikan jenjang dengan sisa terbanyak selain kecuali (0 = tidak ada).
	terbanyak := func(kecuali int) int {
		pilih, maks := 0, 0
		for _, t := range jenjang {
			if t != kecuali && len(antre[t]) > maks {
				pilih, maks = t, len(antre[t])
			}
		}
		return pilih
	}
	ambil := func(t int) uint64 {
		id := antre[t][0]
		antre[t] = antre[t][1:]
		return id
	}

	hasil := make([]kursiSusun, 0, len(peserta))
	sisa := len(peserta)
	for _, r := range ruang {
		if !r.bersisi() {
			continue
		}
		for b := 1; b <= r.Bangku; b++ {
			n := 0
			if len(antre[r.Kiri]) > 0 {
				hasil = append(hasil, kursiSusun{SiswaID: ambil(r.Kiri), RuangID: r.ID, Kursi: 2*b - 1})
				n++
			}
			if len(antre[r.Kanan]) > 0 {
				hasil = append(hasil, kursiSusun{SiswaID: ambil(r.Kanan), RuangID: r.ID, Kursi: 2 * b})
				n++
			}
			if n == 1 {
				ringkas.Sendiri++
			}
			sisa -= n
		}
	}
	sisaBangku := 0
	for _, r := range ruang {
		if !r.bersisi() {
			sisaBangku += r.Bangku
		}
	}
	if sisa > sisaBangku*2 {
		return nil, ringkas, fmt.Errorf("%w: %s", ErrKapasitasRuang, kurangPerTingkat(antre, jenjang, sisaBangku*2))
	}
	for _, r := range ruang {
		if r.bersisi() {
			continue
		}
		for b := 1; b <= r.Bangku && sisa > 0; b++ {
			sisaBangku--
			kiri := terbanyak(0)
			hasil = append(hasil, kursiSusun{SiswaID: ambil(kiri), RuangID: r.ID, Kursi: 2*b - 1})
			sisa--
			if sisa == 0 {
				ringkas.Sendiri++
				break
			}
			kanan := terbanyak(kiri)
			switch {
			case kanan != 0:
			case sisa <= sisaBangku:
				ringkas.Sendiri++
				continue
			default:
				kanan = kiri
				ringkas.Sejenjang++
			}
			hasil = append(hasil, kursiSusun{SiswaID: ambil(kanan), RuangID: r.ID, Kursi: 2 * b})
			sisa--
		}
	}
	return hasil, ringkas, nil
}

// kurangPerTingkat menjelaskan siswa yang tidak kebagian kursi sisi jenjangnya.
func kurangPerTingkat(antre map[int][]uint64, jenjang []int, kursiBebas int) string {
	var bagian []string
	for _, t := range jenjang {
		if n := len(antre[t]); n > 0 {
			bagian = append(bagian, fmt.Sprintf("kelas %d tersisa %d siswa", t, n))
		}
	}
	return fmt.Sprintf("%s, kursi ruang bebas %d", strings.Join(bagian, ", "), kursiBebas)
}
