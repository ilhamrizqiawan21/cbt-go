package master

import (
	"fmt"
	"sort"
)

// pesertaSusun adalah siswa yang akan diberi kursi. Pemanggil mengurutkan tingkat, kelas,
// lalu nama; urutan itu dipertahankan di dalam satu jenjang.
type pesertaSusun struct {
	SiswaID uint64
	Tingkat int
}

type ruangSusun struct {
	ID     uint64
	Bangku int
}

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
	sisaBangku := totalBangku
	for _, r := range ruang {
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
