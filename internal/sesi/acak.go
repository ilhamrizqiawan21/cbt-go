package sesi

import (
	"math/rand/v2"
	"regexp"
	"slices"

	"cbt-go/internal/bank"
)

func salinAcak[T any](seed, salt uint64, input []T, acak bool) []T {
	out := slices.Clone(input)
	if acak {
		r := rand.New(rand.NewPCG(seed, salt))
		r.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	}
	return out
}

func UrutkanSoal(seed uint64, idSoal []uint64, acak bool) []uint64 {
	return salinAcak(seed, 0, idSoal, acak)
}

func AcakOpsiPG(seed, soalID uint64, opsi []bank.OpsiPG, acak bool) []bank.OpsiPG {
	return salinAcak(seed, soalID, opsi, acak)
}

// Rujukan antar pilihan: "A dan B benar", "Pilihan C salah".
var (
	polaDaftarHuruf  = regexp.MustCompile(`(?i)(?:^|[^\pL\pN])[a-e]\)?(?:\s*[,&/]\s*(?:(?:dan|atau)\s+)?|\s+(?:dan|atau|serta|maupun)\s+)\(?[a-e](?:$|[^\pL\pN])`)
	polaSebutPilihan = regexp.MustCompile(`(?i)(?:^|[^\pL\pN])(?:jawaban|pilihan|opsi)\s+\(?[a-e](?:$|[^\pL\pN-])`)
)

// opsiMerujukHuruf: layar siswa memberi huruf menurut posisi, jadi pilihan yang menyebut
// huruf pilihan lain hanya tepat bila urutannya tidak diacak.
func opsiMerujukHuruf(opsi []bank.OpsiPG) bool {
	return slices.ContainsFunc(opsi, func(o bank.OpsiPG) bool {
		return polaDaftarHuruf.MatchString(o.Teks) || polaSebutPilihan.MatchString(o.Teks)
	})
}

// TanpaHurufPG menentukan apakah soal PG tampil tanpa huruf A-D (UI-13): hanya bila ujian
// memilih tanpa huruf dan tidak ada pilihan atau pertanyaan yang menyebut huruf pilihan.
func TanpaHurufPG(hurufOpsi bool, pertanyaan string, opsi []bank.OpsiPG) bool {
	return !hurufOpsi && !opsiMerujukHuruf(opsi) && !polaSebutPilihan.MatchString(pertanyaan)
}

func AcakKanan(seed, soalID uint64, o bank.OpsiJodoh, acak bool) bank.OpsiJodoh {
	return bank.OpsiJodoh{Kiri: slices.Clone(o.Kiri), Kanan: salinAcak(seed, soalID, o.Kanan, acak)}
}
