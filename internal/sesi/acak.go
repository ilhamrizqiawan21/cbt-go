package sesi

import (
	"math/rand/v2"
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

func AcakKanan(seed, soalID uint64, o bank.OpsiJodoh, acak bool) bank.OpsiJodoh {
	return bank.OpsiJodoh{Kiri: slices.Clone(o.Kiri), Kanan: salinAcak(seed, soalID, o.Kanan, acak)}
}
