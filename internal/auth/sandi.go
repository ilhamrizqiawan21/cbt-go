package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"cbt-go/internal/audit"
	"cbt-go/internal/db"
	"cbt-go/internal/galat"
)

type LayananSandi struct{ conn *sql.DB }

func BaruLayananSandi(conn *sql.DB) *LayananSandi { return &LayananSandi{conn: conn} }

type akunSandi struct {
	id             uint64
	username, hash string
	peran          Peran
	aktif          bool
}

func (a akunSandi) boleh(p Pelaku) bool {
	return a.id == p.ID && a.aktif && a.peran == p.Peran && (a.peran == PeranAdmin || a.peran == PeranGuru)
}
func bacaAkunSandi(ctx context.Context, ex interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, id uint64, kunci bool) (akunSandi, error) {
	var a akunSandi
	q := `SELECT id,username,password_hash,peran,aktif FROM pengguna WHERE id=?`
	if kunci {
		q += ` FOR UPDATE`
	}
	err := ex.QueryRowContext(ctx, q, id).Scan(&a.id, &a.username, &a.hash, &a.peran, &a.aktif)
	if errors.Is(err, sql.ErrNoRows) {
		return a, galat.ErrTerlarang
	}
	if err != nil {
		return a, fmt.Errorf("auth: baca akun sandi: %w", err)
	}
	return a, nil
}
func cekSesiSandi(ctx context.Context, tx *sql.Tx, p Pelaku) error {
	var id uint64
	err := tx.QueryRowContext(ctx, `SELECT id FROM sesi_login WHERE id=? AND pengguna_id=? AND kedaluwarsa>NOW() FOR UPDATE`, p.SesiID, p.ID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrSesiKedaluwarsa
	}
	if err != nil {
		return fmt.Errorf("auth: cek sesi sandi: %w", err)
	}
	return nil
}
func simpanSandi(ctx context.Context, tx *sql.Tx, p Pelaku, target uint64, hash string, aksi audit.Aksi, pertahankan uint64) error {
	res, err := tx.ExecContext(ctx, `UPDATE pengguna SET password_hash=? WHERE id=?`, hash, target)
	if err != nil {
		return fmt.Errorf("auth: simpan sandi: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("auth: jumlah sandi berubah: %w", err)
	}
	if n != 1 {
		return ErrSandiBerubah
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sesi_login WHERE pengguna_id=? AND id<>?`, target, pertahankan); err != nil {
		return fmt.Errorf("auth: cabut sesi sandi: %w", err)
	}
	if err := audit.Catat(ctx, tx, audit.Entri{PenggunaID: int64(p.ID), Aksi: aksi, Objek: "pengguna", ObjekID: int64(target)}); err != nil {
		return fmt.Errorf("auth: audit sandi: %w", err)
	}
	return nil
}
func (l *LayananSandi) GantiSandi(ctx context.Context, p Pelaku, lama, baru string) error {
	if p.ID == 0 || (p.Peran != PeranAdmin && p.Peran != PeranGuru) {
		return galat.ErrTerlarang
	}
	if len(baru) < MinPanjangSandi || len(baru) > MaksPanjangSandi {
		return ErrInputSandi
	}
	if lama == "" || len(lama) > MaksPanjangSandi {
		return ErrKredensialSalah
	}
	awal, err := bacaAkunSandi(ctx, l.conn, p.ID, false)
	if err != nil {
		return err
	}
	if !awal.boleh(p) {
		return galat.ErrTerlarang
	}
	cocok, err := Cocok(awal.hash, lama)
	if err != nil {
		return fmt.Errorf("auth: cocok sandi lama: %w", err)
	}
	if !cocok {
		return ErrKredensialSalah
	}
	hash, err := Hash(baru)
	if err != nil {
		return fmt.Errorf("auth: hash sandi baru: %w", err)
	}
	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		a, err := bacaAkunSandi(ctx, tx, p.ID, true)
		if err != nil {
			return err
		}
		if !a.boleh(p) {
			return galat.ErrTerlarang
		}
		if err := cekSesiSandi(ctx, tx, p); err != nil {
			return err
		}
		// Hash awal menjadi versi optimistis; hashing tidak menahan kunci DB.
		if a.hash != awal.hash {
			return ErrSandiBerubah
		}
		return simpanSandi(ctx, tx, p, p.ID, hash, audit.AksiPenggunaGantiSandi, p.SesiID)
	})
}
func (l *LayananSandi) ResetSandiAdmin(ctx context.Context, p Pelaku, username string) (SandiAdmin, error) {
	if p.ID == 0 || p.Peran != PeranAdmin {
		return SandiAdmin{}, galat.ErrTerlarang
	}
	username = strings.ToLower(strings.TrimSpace(username))
	if len(username) < 3 || len(username) > 64 {
		return SandiAdmin{}, ErrAdminTidakAda
	}
	awal, err := bacaAkunSandi(ctx, l.conn, p.ID, false)
	if err != nil {
		return SandiAdmin{}, err
	}
	if !awal.boleh(p) {
		return SandiAdmin{}, galat.ErrTerlarang
	}
	sandi, err := tokenSesi()
	if err != nil {
		return SandiAdmin{}, err
	}
	sandi = sandi[:16]
	hash, err := Hash(sandi)
	if err != nil {
		return SandiAdmin{}, fmt.Errorf("auth: hash reset admin: %w", err)
	}
	var target akunSandi
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		// Reset silang mengunci kedua pengguna dalam urutan ID yang sama.
		rows, err := tx.QueryContext(ctx, `SELECT id,username,password_hash,peran,aktif FROM pengguna WHERE id=? OR username=? ORDER BY id FOR UPDATE`, p.ID, username)
		if err != nil {
			return fmt.Errorf("auth: kunci reset admin: %w", err)
		}
		defer rows.Close()
		var pelaku akunSandi
		for rows.Next() {
			var a akunSandi
			if err := rows.Scan(&a.id, &a.username, &a.hash, &a.peran, &a.aktif); err != nil {
				return fmt.Errorf("auth: baca reset admin: %w", err)
			}
			if a.id == p.ID {
				pelaku = a
			} else {
				target = a
			}
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("auth: iterasi reset admin: %w", err)
		}
		if err := rows.Close(); err != nil {
			return fmt.Errorf("auth: tutup reset admin: %w", err)
		}
		if !pelaku.boleh(p) {
			return galat.ErrTerlarang
		}
		if err := cekSesiSandi(ctx, tx, p); err != nil {
			return err
		}
		if target.id == 0 || target.peran != PeranAdmin {
			return ErrAdminTidakAda
		}
		return simpanSandi(ctx, tx, p, target.id, hash, audit.AksiPenggunaResetSandi, 0)
	})
	if err != nil {
		return SandiAdmin{}, err
	}
	return SandiAdmin{Username: target.username, Sandi: sandi}, nil
}
