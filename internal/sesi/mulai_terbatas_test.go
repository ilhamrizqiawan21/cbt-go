package sesi_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"cbt-go/internal/batas"
	"cbt-go/internal/galat"
	"cbt-go/internal/sesi"
)

type pemulaiPalsu struct {
	calls int
	fn    func(ctx context.Context, p sesi.Perangkat, ujianID uint64, tokenUjian string) (sesi.Info, error)
}

func (f *pemulaiPalsu) Mulai(ctx context.Context, p sesi.Perangkat, ujianID uint64, tokenUjian string) (sesi.Info, error) {
	f.calls++
	return f.fn(ctx, p, ujianID, tokenUjian)
}

type jamPalsuSesi struct {
	mu  sync.Mutex
	now time.Time
}

func (j *jamPalsuSesi) Now() time.Time {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.now
}

func (j *jamPalsuSesi) Maju(d time.Duration) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.now = j.now.Add(d)
}

func TestMulaiTerbatas_KunciSetelahMaksDanBlokirTokenBenar(t *testing.T) {
	j := &jamPalsuSesi{now: time.Date(2026, 12, 8, 8, 0, 0, 0, time.UTC)}
	b := batas.Baru(sesi.MaksSalahToken, sesi.JedaSalahToken, j.Now)

	dalam := &pemulaiPalsu{
		fn: func(_ context.Context, _ sesi.Perangkat, ujianID uint64, token string) (sesi.Info, error) {
			if token == "BENAR1" {
				return sesi.Info{SesiID: 1, UjianID: ujianID, Status: sesi.StatusSedangUjian}, nil
			}
			return sesi.Info{}, sesi.ErrTokenUjianSalah
		},
	}
	m := sesi.BaruMulaiTerbatas(dalam, b)
	p := sesi.Perangkat{SiswaID: 10}
	ctx := context.Background()

	for i := 1; i <= 4; i++ {
		_, err := m.Mulai(ctx, p, 99, "SALAH")
		if !errors.Is(err, sesi.ErrTokenUjianSalah) {
			t.Fatalf("percobaan ke-%d = %v, harap ErrTokenUjianSalah", i, err)
		}
	}

	// Percobaan ke-5 -> *GalatTunggu dengan Sisa = JedaSalahToken
	_, err := m.Mulai(ctx, p, 99, "SALAH")
	var gt *sesi.GalatTunggu
	if !errors.As(err, &gt) {
		t.Fatalf("percobaan ke-5 = %v, harap *GalatTunggu", err)
	}
	if gt.Sisa != sesi.JedaSalahToken {
		t.Fatalf("gt.Sisa = %v, harap %v", gt.Sisa, sesi.JedaSalahToken)
	}
	if !errors.Is(err, sesi.ErrTerlaluBanyakPercobaan) || !errors.Is(err, galat.ErrTerlaluBanyak) {
		t.Fatalf("GalatTunggu tidak membungkus ErrTerlaluBanyakPercobaan / galat.ErrTerlaluBanyak: %v", err)
	}
	if !strings.Contains(err.Error(), "60") {
		t.Fatalf("Error() = %q, harap memuat sisa detik 60", err.Error())
	}

	// Percobaan ke-6 dengan token benar -> tetap ditolak GalatTunggu dan dalam TIDAK dipanggil.
	_, err = m.Mulai(ctx, p, 99, "BENAR1")
	if !errors.As(err, &gt) {
		t.Fatalf("percobaan ke-6 = %v, harap *GalatTunggu", err)
	}
	if dalam.calls != 5 {
		t.Fatalf("dalam.calls = %d, harap 5 (percobaan ke-6 tidak menyentuh dalam)", dalam.calls)
	}

	// Setelah jeda berlalu, token benar berhasil.
	j.Maju(sesi.JedaSalahToken)
	info, err := m.Mulai(ctx, p, 99, "BENAR1")
	if err != nil || info.SesiID != 1 {
		t.Fatalf("setelah jeda selesai: info=%+v err=%v", info, err)
	}
}

func TestMulaiTerbatas_KunciTerpisahDanLupakanDanErrorLain(t *testing.T) {
	j := &jamPalsuSesi{now: time.Date(2026, 12, 8, 8, 0, 0, 0, time.UTC)}
	b := batas.Baru(sesi.MaksSalahToken, sesi.JedaSalahToken, j.Now)

	dalam := &pemulaiPalsu{
		fn: func(_ context.Context, _ sesi.Perangkat, ujianID uint64, token string) (sesi.Info, error) {
			switch token {
			case "BENAR":
				return sesi.Info{SesiID: 2, UjianID: ujianID}, nil
			case "JADWAL":
				return sesi.Info{}, sesi.ErrDiLuarJadwal
			case "LAMA":
				return sesi.Info{}, sesi.ErrTokenLama
			default:
				return sesi.Info{}, sesi.ErrTokenUjianSalah
			}
		},
	}
	m := sesi.BaruMulaiTerbatas(dalam, b)
	ctx := context.Background()
	p1 := sesi.Perangkat{SiswaID: 1}
	p2 := sesi.Perangkat{SiswaID: 2}

	// Kunci (p1, ujian 10)
	for i := 0; i < 5; i++ {
		_, _ = m.Mulai(ctx, p1, 10, "SALAH")
	}
	// Siswa sama ujian lain -> tidak terkunci
	if _, err := m.Mulai(ctx, p1, 11, "BENAR"); err != nil {
		t.Fatalf("siswa sama ujian lain terkunci: %v", err)
	}
	// Siswa lain ujian sama -> tidak terkunci
	if _, err := m.Mulai(ctx, p2, 10, "BENAR"); err != nil {
		t.Fatalf("siswa lain ujian sama terkunci: %v", err)
	}

	// 4x salah -> benar (Lupakan) -> 4x salah lagi -> belum terkunci
	for i := 0; i < 4; i++ {
		_, _ = m.Mulai(ctx, p2, 20, "SALAH")
	}
	if _, err := m.Mulai(ctx, p2, 20, "BENAR"); err != nil {
		t.Fatalf("token benar pada ke-5: %v", err)
	}
	// Error lain (ErrDiLuarJadwal / ErrTokenLama) tidak menambah hitungan
	for i := 0; i < 3; i++ {
		if _, err := m.Mulai(ctx, p2, 20, "JADWAL"); !errors.Is(err, sesi.ErrDiLuarJadwal) {
			t.Fatalf("harap ErrDiLuarJadwal, dapat %v", err)
		}
		if _, err := m.Mulai(ctx, p2, 20, "LAMA"); !errors.Is(err, sesi.ErrTokenLama) {
			t.Fatalf("harap ErrTokenLama, dapat %v", err)
		}
	}
	for i := 0; i < 4; i++ {
		if _, err := m.Mulai(ctx, p2, 20, "SALAH"); !errors.Is(err, sesi.ErrTokenUjianSalah) {
			t.Fatalf("4x salah setelah Lupakan ke-%d = %v, harap ErrTokenUjianSalah", i+1, err)
		}
	}
}
