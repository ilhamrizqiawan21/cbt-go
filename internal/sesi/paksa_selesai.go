package sesi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/db"
	"cbt-go/internal/penilaian"
)

func (l *LayananDB) PaksaSelesai(ctx context.Context, oleh auth.Pelaku, sesiID uint64) (Info, error) {
	if sesiID == 0 {
		return Info{}, ErrInputTidakSah
	}
	var ujianID uint64
	if err := l.conn.QueryRowContext(ctx, "SELECT ujian_id FROM sesi_ujian WHERE id=?", sesiID).Scan(&ujianID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Info{}, ErrSesiTidakAda
		}
		return Info{}, fmt.Errorf("sesi: paksa selesai: %w", err)
	}
	if err := l.akses.BolehKelolaUjian(ctx, oleh, ujianID); err != nil {
		return Info{}, err
	}
	var out Info
	err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var asal Status
		if err := tx.QueryRowContext(ctx, "SELECT status FROM sesi_ujian WHERE id=? FOR UPDATE", sesiID).Scan(&asal); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrSesiTidakAda
			}
			return err
		}
		if asal == StatusSelesai {
			return ErrSudahSelesai
		}
		if !TransisiSah(asal, StatusSelesai) || !CaraSah(asal, CaraPaksaPengawas) {
			return ErrSesiTidakAktif
		}
		r, err := tx.ExecContext(ctx, "UPDATE sesi_ujian SET status='selesai',selesai_pada=NOW(),cara_selesai='paksa_pengawas' WHERE id=? AND status=?", sesiID, asal)
		if err != nil {
			return err
		}
		n, err := r.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrSesiTidakAktif
		}
		if err := penilaian.HitungSesi(ctx, tx, sesiID); err != nil {
			return err
		}
		if err := audit.Catat(ctx, tx, audit.Entri{PenggunaID: int64(oleh.ID), Aksi: audit.AksiSesiPaksaSelesai, Objek: "sesi", ObjekID: int64(sesiID), Detail: map[string]any{"ujian_id": ujianID, "status_asal": asal}}); err != nil {
			return err
		}
		out, err = bacaInfo(ctx, tx, sesiID)
		return err
	})
	if err != nil {
		return Info{}, galatSE10("sesi: paksa selesai", err)
	}
	return out, nil
}
