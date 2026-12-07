package sesi

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"cbt-go/internal/batas"
)

// GalatTunggu dikembalikan saat pasangan (siswa, ujian) terkunci karena terlalu banyak token salah.
type GalatTunggu struct{ Sisa time.Duration }

func (g *GalatTunggu) Error() string {
	detik := int(math.Ceil(g.Sisa.Seconds()))
	if detik < 1 {
		detik = 1
	}
	return fmt.Sprintf("%s (%d detik)", ErrTerlaluBanyakPercobaan.Error(), detik)
}

func (g *GalatTunggu) Unwrap() error {
	return ErrTerlaluBanyakPercobaan
}

// Pemulai dipenuhi oleh *LayananDB (method Mulai dari SE-02).
type Pemulai interface {
	Mulai(ctx context.Context, p Perangkat, ujianID uint64, tokenUjian string) (Info, error)
}

// MulaiTerbatas membungkus Pemulai dengan pembatasan token salah (UJ-06).
type MulaiTerbatas struct {
	dalam Pemulai
	batas *batas.Pembatas
}

// BaruMulaiTerbatas membuat pembungkus MulaiTerbatas di atas dalam dan pembatas b.
func BaruMulaiTerbatas(dalam Pemulai, b *batas.Pembatas) *MulaiTerbatas {
	return &MulaiTerbatas{dalam: dalam, batas: b}
}

// Mulai memeriksa batas token salah per (siswaID, ujianID) sebelum meneruskan ke Pemulai.
func (m *MulaiTerbatas) Mulai(ctx context.Context, p Perangkat, ujianID uint64, tokenUjian string) (Info, error) {
	kunci := fmt.Sprintf("%d:%d", p.SiswaID, ujianID)
	if sisa := m.batas.Sisa(kunci); sisa > 0 {
		return Info{}, &GalatTunggu{Sisa: sisa}
	}

	info, err := m.dalam.Mulai(ctx, p, ujianID, tokenUjian)
	if err == nil {
		m.batas.Lupakan(kunci)
		return info, nil
	}
	if errors.Is(err, ErrTokenUjianSalah) {
		if sisa := m.batas.Gagal(kunci); sisa > 0 {
			return Info{}, &GalatTunggu{Sisa: sisa}
		}
	}
	return Info{}, err
}
