package sesi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

func (l *LayananDB) Detak(ctx context.Context, p Perangkat, sesiID uint64) error {
	if p.DeviceHash == "" {
		return ErrInputTidakSah
	}
	r, err := l.conn.ExecContext(ctx, `UPDATE sesi_ujian SET terakhir_aktif=NOW()
 WHERE id=? AND siswa_id=? AND device_token=? AND status='sedang_ujian'
 AND (terakhir_aktif IS NULL OR terakhir_aktif < NOW()-INTERVAL ? SECOND)`, sesiID, p.SiswaID, p.DeviceHash, int(JedaDetak.Seconds()))
	if err != nil {
		return fmt.Errorf("sesi: detak: %w", err)
	}
	n, err := r.RowsAffected()
	if err != nil {
		return fmt.Errorf("sesi: detak: %w", err)
	}
	if n == 1 {
		return nil
	}
	var siswaID uint64
	var status Status
	var device sql.NullString
	if err := l.conn.QueryRowContext(ctx, "SELECT siswa_id,status,device_token FROM sesi_ujian WHERE id=?", sesiID).Scan(&siswaID, &status, &device); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrSesiTidakAda
		}
		return fmt.Errorf("sesi: detak: %w", err)
	}
	if siswaID != p.SiswaID {
		return ErrSesiTidakAda
	}
	if !device.Valid || device.String != p.DeviceHash {
		return ErrTokenLama
	}
	if status != StatusSedangUjian {
		return ErrSesiTidakAktif
	}
	return nil
}
