package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
)

var hashStafTiruan = sync.OnceValues(func() (string, error) { return Hash("sandi-tiruan-staf") })

// MasukStaf memverifikasi username dan sandi staf (admin/guru) lalu menerbitkan sesi.
func MasukStaf(ctx context.Context, conn *sql.DB, p Penyimpan, in MasukStafInput) (SesiTerbit, Peran, error) {
	username := strings.TrimSpace(in.Username)
	if username == "" || in.Sandi == "" || len(in.Sandi) > MaksPanjangSandi {
		return SesiTerbit{}, "", ErrKredensialSalah
	}

	var id uint64
	var hash string
	var peranRaw string
	var aktif bool
	err := conn.QueryRowContext(
		ctx,
		`SELECT id, password_hash, peran, aktif FROM pengguna WHERE username = ?`,
		username,
	).Scan(&id, &hash, &peranRaw, &aktif)
	tidakAda := errors.Is(err, sql.ErrNoRows)
	if tidakAda {
		hash, err = hashStafTiruan()
	}
	if err != nil {
		return SesiTerbit{}, "", fmt.Errorf("auth: masuk staf: %w", err)
	}

	cocok, err := Cocok(hash, in.Sandi)
	if err != nil {
		return SesiTerbit{}, "", fmt.Errorf("auth: masuk staf: %w", err)
	}
	if tidakAda || !cocok {
		return SesiTerbit{}, "", ErrKredensialSalah
	}
	if !aktif {
		return SesiTerbit{}, "", ErrAkunNonaktif
	}

	out, err := p.Buat(ctx, SesiBaru{
		PenggunaID: id,
		UserAgent:  in.UserAgent,
		IP:         in.IP,
		TokenLama:  in.TokenLama,
	})
	if err != nil {
		return SesiTerbit{}, "", fmt.Errorf("auth: masuk staf: %w", err)
	}
	out.AkunID = id
	return out, Peran(peranRaw), nil
}

// MasukStafTerbatas membungkus MasukStaf dengan pembatas laju per IP dan per akun.
func MasukStafTerbatas(ctx context.Context, conn *sql.DB, p Penyimpan, b *PembatasMasuk, in MasukStafInput) (SesiTerbit, Peran, error) {
	if sisa := b.ip.Ambil(in.IP); sisa > 0 {
		return SesiTerbit{}, "", &GalatTunggu{Sisa: sisa}
	}
	if len(in.Username) > maksIdentitasMasuk {
		return SesiTerbit{}, "", ErrKredensialSalah
	}
	kunci := kunciStaf(in.Username, in.IP)
	if sisa := b.akun.Sisa(kunci); sisa > 0 {
		return SesiTerbit{}, "", &GalatTunggu{Sisa: sisa}
	}

	out, peran, err := MasukStaf(ctx, conn, p, in)
	if err == nil {
		b.akun.Lupakan(kunci)
		catatMasukBerhasil(ctx, conn, "pengguna", out.AkunID, string(peran), in.IP)
		return out, peran, nil
	}
	if errors.Is(err, ErrKredensialSalah) || errors.Is(err, ErrAkunNonaktif) {
		b.akun.Gagal(kunci)
		catatMasukGagal(ctx, conn, "staf", err, b.akun.Sisa(kunci) > 0, in.IP)
	}
	return SesiTerbit{}, "", err
}
