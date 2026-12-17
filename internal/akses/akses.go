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

// WajibAdmin menolak semua peran selain admin. Dipakai untuk penjadwalan ujian
// (UJ-07, G-122): jadwal, rombel peserta, token, dan susulan hanya diatur admin.
func WajibAdmin(p auth.Pelaku) error {
	if p.Peran != auth.PeranAdmin {
		return ErrTidakBerwenang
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

// SyaratRombelUjian berlaku pada JOIN guru_mapel gm. Ujian tanpa peserta
// tetap dapat disiapkan, dan penugasan lama mencakup seluruh rombel.
func SyaratRombelUjian(alias string) string {
	return `NOT EXISTS (
  SELECT 1 FROM ujian_kelas uk_akses
  WHERE uk_akses.ujian_id = ` + alias + `.id AND NOT (` + SyaratRombel("uk_akses.kelas_id") + `)
 ) AND NOT EXISTS (
  SELECT 1 FROM riwayat_peserta_ujian r_akses
  WHERE r_akses.ujian_id = ` + alias + `.id AND NOT (` + SyaratRombel("r_akses.kelas_id") + `)
 )`
}

func SyaratRombel(kelas string) string {
	return `(NOT EXISTS (
  SELECT 1 FROM guru_mapel_kelas gmk
  WHERE gmk.pengguna_id = gm.pengguna_id AND gmk.mapel_id = gm.mapel_id
 ) OR EXISTS (
  SELECT 1 FROM guru_mapel_kelas gmk
  WHERE gmk.pengguna_id = gm.pengguna_id AND gmk.mapel_id = gm.mapel_id AND gmk.kelas_id = ` + kelas + `
 ))`
}

func SyaratUjianGuru(alias string) string {
	return `EXISTS (SELECT 1 FROM guru_mapel gm WHERE gm.pengguna_id = ?
  AND gm.mapel_id = ` + alias + `.mapel_id AND ` + SyaratRombelUjian(alias) + `)`
}

// BolehKelolaUjian mengizinkan admin tanpa query, dan guru hanya bila mengampu mapel ujian tersebut.
func (a *Pemeriksa) BolehKelolaUjian(ctx context.Context, p auth.Pelaku, ujianID uint64) error {
	return a.cekAksesGuru(
		ctx,
		p,
		"cek ujian guru",
		`SELECT 1 FROM ujian u WHERE u.id = ? AND `+SyaratUjianGuru("u"),
		ujianID,
		p.ID,
	)
}
