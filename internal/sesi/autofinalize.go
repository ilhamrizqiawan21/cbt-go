package sesi

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"cbt-go/internal/db"
	"cbt-go/internal/penilaian"
)

func (l *LayananDB) Autofinalize(ctx context.Context, maks int) ([]Info, error) {
	if maks < 1 {
		return nil, ErrInputTidakSah
	}
	kandidat, err := bacaIDSesi(ctx, l.conn, `SELECT id FROM sesi_ujian FORCE INDEX (idx_sesi_batas)
 WHERE status IN ('sedang_ujian','keluar_paksa') AND batas_waktu < NOW() - INTERVAL 30 SECOND ORDER BY id LIMIT ?`, maks)
	if err != nil {
		return nil, fmt.Errorf("sesi: kandidat autofinalize: %w", err)
	}
	if len(kandidat) == 0 {
		return []Info{}, nil
	}
	var ids []uint64
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var err error
		ids, err = bacaIDSesi(ctx, tx, `SELECT id FROM sesi_ujian FORCE INDEX (PRIMARY) WHERE id IN (`+tandaIDSesi(kandidat)+`)
 AND status IN ('sedang_ujian','keluar_paksa') AND batas_waktu < NOW() - INTERVAL 30 SECOND
 ORDER BY id FOR UPDATE SKIP LOCKED`, argIDSesi(kandidat)...)
		if err != nil {
			return err
		}
		if len(ids) == 0 {
			return nil
		}
		args := []any{StatusKeluarPaksa, CaraAutofinalizeKunci, CaraWaktuHabis, StatusSelesai}
		args = append(args, argIDSesi(ids)...)
		args = append(args, StatusSedangUjian, StatusKeluarPaksa)
		result, err := tx.ExecContext(ctx, `UPDATE sesi_ujian FORCE INDEX (PRIMARY) SET cara_selesai = IF(status = ?, ?, ?),
 status = ?, selesai_pada = NOW() WHERE id IN (`+tandaIDSesi(ids)+`) AND status IN (?, ?)`, args...)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != int64(len(ids)) {
			return fmt.Errorf("autofinalize memperbarui %d sesi, ingin %d", n, len(ids))
		}
		if err := penilaian.HitungBanyak(ctx, tx, ids); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("sesi: autofinalize: %w", err)
	}
	return bacaInfoBanyak(ctx, l.conn, ids)
}

func JalankanAutofinalize(ctx context.Context, l *LayananDB, jeda time.Duration, maks int, log *slog.Logger, sesudah func([]Info)) {
	if jeda <= 0 {
		jeda = JedaAutofinalize
	}
	if log == nil {
		log = slog.Default()
	}
	ticker := time.NewTicker(jeda)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		for ctx.Err() == nil {
			out, err := l.Autofinalize(ctx, maks)
			if err != nil {
				if ctx.Err() == nil {
					log.Warn("autofinalize gagal", "error", err)
				}
				break
			}
			if len(out) > 0 && sesudah != nil {
				sesudah(out)
			}
			if len(out) < maks {
				break
			}
		}
	}
}
