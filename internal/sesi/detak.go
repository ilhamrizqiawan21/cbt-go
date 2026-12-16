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
	// Jeda lebih dari BatasPutus sejak detak terakhir dicatat sebagai putus (jejak untuk pengawas).
	// Assignment dievaluasi dari kiri, jadi terakhir_aktif lama masih terbaca di dua kolom putus.
	r, err := l.conn.ExecContext(ctx, `UPDATE sesi_ujian SET
 putus_jumlah=putus_jumlah+IF(terakhir_aktif IS NOT NULL AND terakhir_aktif < NOW()-INTERVAL ? SECOND,1,0),
 putus_terlama_detik=GREATEST(putus_terlama_detik,IF(terakhir_aktif IS NOT NULL AND terakhir_aktif < NOW()-INTERVAL ? SECOND,TIMESTAMPDIFF(SECOND,terakhir_aktif,NOW()),0)),
 terakhir_aktif=NOW()
 WHERE id=? AND siswa_id=? AND device_token=? AND status='sedang_ujian'
 AND (terakhir_aktif IS NULL OR terakhir_aktif < NOW()-INTERVAL ? SECOND)`,
		int(BatasPutus.Seconds()), int(BatasPutus.Seconds()), sesiID, p.SiswaID, p.DeviceHash, int(JedaDetak.Seconds()))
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
