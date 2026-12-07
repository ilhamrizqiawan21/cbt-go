package akses

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"cbt-go/internal/auth"
)

// Pemeriksa memverifikasi otorisasi domain guru terhadap mapel dan ujian.
type Pemeriksa struct{ conn *sql.DB }

// Baru membuat Pemeriksa otorisasi domain di atas koneksi pool conn.
func Baru(conn *sql.DB) *Pemeriksa {
	return &Pemeriksa{conn: conn}
}

func (a *Pemeriksa) cekAksesGuru(ctx context.Context, p auth.Pelaku, konteks, query string, args ...any) error {
	if p.Peran == auth.PeranAdmin {
		return nil
	}
	if p.Peran != auth.PeranGuru {
		return ErrTidakBerwenang
	}

	var ada int
	err := a.conn.QueryRowContext(ctx, query, args...).Scan(&ada)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrTidakBerwenang
	}
	if err != nil {
		return fmt.Errorf("akses: %s: %w", konteks, err)
	}
	return nil
}

// BolehKelolaMapel mengizinkan admin tanpa query, dan guru hanya bila mengampu mapel tersebut.
func (a *Pemeriksa) BolehKelolaMapel(ctx context.Context, p auth.Pelaku, mapelID uint64) error {
	return a.cekAksesGuru(
		ctx,
		p,
		"cek mapel guru",
		`SELECT 1 FROM guru_mapel WHERE pengguna_id = ? AND mapel_id = ? LIMIT 1`,
		p.ID,
		mapelID,
	)
}

// BolehKelolaUjian mengizinkan admin tanpa query, dan guru hanya bila mengampu mapel ujian tersebut.
func (a *Pemeriksa) BolehKelolaUjian(ctx context.Context, p auth.Pelaku, ujianID uint64) error {
	return a.cekAksesGuru(
		ctx,
		p,
		"cek ujian guru",
		`SELECT 1 FROM ujian u JOIN guru_mapel gm ON gm.mapel_id = u.mapel_id WHERE u.id = ? AND gm.pengguna_id = ? LIMIT 1`,
		ujianID,
		p.ID,
	)
}
