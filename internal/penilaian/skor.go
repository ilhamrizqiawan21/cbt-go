package penilaian

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/bits"

	"cbt-go/internal/bank"
)

func bacaJodoh(raw json.RawMessage) (map[string]*string, bool) {
	var out map[string]*string
	if err := json.Unmarshal(raw, &out); err != nil || out == nil {
		return nil, false
	}
	for _, v := range out {
		if v == nil {
			return nil, false
		}
	}
	return out, true
}

func Hitung(butir []Butir) (Hasil, error) {
	var hasil Hasil
	for _, b := range butir {
		if b.BobotSeratus < 0 {
			return Hasil{}, fmt.Errorf("%w: soal %d: bobot negatif", ErrKunciRusak, b.SoalID)
		}
		if b.BobotSeratus > int(^uint(0)>>1)-hasil.MaksSeratus {
			return Hasil{}, fmt.Errorf("%w: soal %d: total bobot melampaui kapasitas integer", ErrKunciRusak, b.SoalID)
		}
		hasil.MaksSeratus += b.BobotSeratus
		benar := false
		switch b.Tipe {
		case bank.TipePG:
			var kunci, jawaban *string
			if err := json.Unmarshal(b.Kunci, &kunci); err != nil || kunci == nil {
				return Hasil{}, fmt.Errorf("%w: soal %d: kunci PG harus string JSON", ErrKunciRusak, b.SoalID)
			}
			benar = json.Unmarshal(b.Jawaban, &jawaban) == nil && jawaban != nil && *jawaban == *kunci
		case bank.TipeMenjodohkan:
			kunci, ok := bacaJodoh(b.Kunci)
			if !ok {
				return Hasil{}, fmt.Errorf("%w: soal %d: kunci menjodohkan harus objek string", ErrKunciRusak, b.SoalID)
			}
			jawaban, ok := bacaJodoh(b.Jawaban)
			benar = ok && len(jawaban) == len(kunci)
			if benar {
				for kiri, kanan := range kunci {
					v, ada := jawaban[kiri]
					if !ada || *v != *kanan {
						benar = false
						break
					}
				}
			}
		case bank.TipeBenarSalah:
			var kunci, jawaban *string
			if err := json.Unmarshal(b.Kunci, &kunci); err != nil || kunci == nil || (*kunci != bank.KunciBenar && *kunci != bank.KunciSalah) {
				return Hasil{}, fmt.Errorf("%w: soal %d: kunci benar/salah tidak sah", ErrKunciRusak, b.SoalID)
			}
			benar = json.Unmarshal(b.Jawaban, &jawaban) == nil && jawaban != nil && *jawaban == *kunci
		case bank.TipeEssayKertas, bank.TipeEssayKetik:
			kunci := bytes.TrimSpace(b.Kunci)
			if len(kunci) != 0 && !bytes.Equal(kunci, []byte("null")) {
				return Hasil{}, fmt.Errorf("%w: soal %d: kunci essay harus null", ErrKunciRusak, b.SoalID)
			}
			hasil.AdaEssay = true
		default:
			return Hasil{}, fmt.Errorf("%w: soal %d: tipe tidak dikenal", ErrKunciRusak, b.SoalID)
		}
		if benar {
			hasil.SkorOtomatisSeratus += b.BobotSeratus
		}
	}
	return hasil, nil
}

func NilaiAkhir(totalSeratus, maksSeratus int) int {
	if maksSeratus <= 0 || totalSeratus <= 0 {
		return 0
	}
	if totalSeratus >= maksSeratus {
		return 100
	}
	// Produk 128 bit menjaga pembulatan integer tetap eksak untuk seluruh rentang int.
	hi, lo := bits.Mul64(uint64(totalSeratus), 100)
	nilai, sisa := bits.Div64(hi, lo, uint64(maksSeratus))
	if sisa >= uint64(maksSeratus)-sisa {
		nilai++
	}
	return int(nilai)
}
