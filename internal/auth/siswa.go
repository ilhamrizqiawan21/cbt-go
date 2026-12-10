package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
)

type MasukSiswaInput struct {
	NIS       string
	PIN       string
	UserAgent string
	IP        string
	TokenLama string
}

var hashSiswaTiruan = sync.OnceValues(func() (string, error) { return Hash("000000") })

func MasukSiswa(ctx context.Context, conn *sql.DB, p Penyimpan, in MasukSiswaInput) (SesiTerbit, error) {
	if len(in.PIN) != 6 || strings.IndexFunc(in.PIN, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
		return SesiTerbit{}, ErrKredensialSalah
	}
	var id uint64
	var hash string
	var aktif bool
	err := conn.QueryRowContext(ctx, "SELECT id,pin_hash,aktif FROM siswa WHERE nis=?", strings.TrimSpace(in.NIS)).Scan(&id, &hash, &aktif)
	tidakAda := errors.Is(err, sql.ErrNoRows)
	if tidakAda {
		hash, err = hashSiswaTiruan()
	}
	if err != nil {
		return SesiTerbit{}, fmt.Errorf("auth: masuk siswa: %w", err)
	}
	cocok, err := Cocok(hash, in.PIN)
	if err != nil {
		return SesiTerbit{}, fmt.Errorf("auth: masuk siswa: %w", err)
	}
	if tidakAda || !cocok {
		return SesiTerbit{}, ErrKredensialSalah
	}
	if !aktif {
		return SesiTerbit{}, ErrAkunNonaktif
	}
	out, err := p.Buat(ctx, SesiBaru{SiswaID: id, UserAgent: in.UserAgent, IP: in.IP, TokenLama: in.TokenLama})
	if err != nil {
		return SesiTerbit{}, fmt.Errorf("auth: masuk siswa: %w", err)
	}
	out.AkunID = id
	return out, nil
}
