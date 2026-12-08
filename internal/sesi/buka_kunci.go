package sesi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/db"
)

var _ Layanan = (*LayananDB)(nil)

func (l *LayananDB) BukaKunci(ctx context.Context, oleh auth.Pelaku, sesiID uint64, alasan string) (Info, error) {
	alasan = strings.TrimSpace(alasan)
	if sesiID == 0 || utf8.RuneCountInString(alasan) > MaksAlasanBukaKunci {
		return Info{}, ErrInputTidakSah
	}
	var ujianID uint64
	if err := l.conn.QueryRowContext(ctx, "SELECT ujian_id FROM sesi_ujian WHERE id=?", sesiID).Scan(&ujianID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Info{}, ErrSesiTidakAda
		}
		return Info{}, fmt.Errorf("sesi: buka kunci: %w", err)
	}
	if err := l.akses.BolehKelolaUjian(ctx, oleh, ujianID); err != nil {
		return Info{}, err
	}
	var out Info
	err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var status Status
		var habis sql.NullBool
		if err := tx.QueryRowContext(ctx, "SELECT status,batas_waktu <= NOW() FROM sesi_ujian WHERE id=? FOR UPDATE", sesiID).Scan(&status, &habis); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrSesiTidakAda
			}
			return err
		}
		if status == StatusSelesai {
			return ErrSudahSelesai
		}
		if status != StatusKeluarPaksa {
			return ErrTidakTerkunci
		}
		if habis.Bool {
			return ErrWaktuHabis
		}
		if !TransisiSah(status, StatusSedangUjian) {
			return ErrTidakTerkunci
		}
		r, err := tx.ExecContext(ctx, "UPDATE sesi_ujian SET status=? WHERE id=? AND status=?", StatusSedangUjian, sesiID, StatusKeluarPaksa)
		if err != nil {
			return err
		}
		n, err := r.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return fmt.Errorf("buka kunci memperbarui %d sesi, ingin 1", n)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO buka_kunci(sesi_id,oleh,alasan,dibuka_pada) VALUES (?,?,?,NOW(3))", sesiID, oleh.ID, alasan); err != nil {
			return err
		}
		if err := audit.Catat(ctx, tx, audit.Entri{PenggunaID: int64(oleh.ID), Aksi: audit.AksiSesiBukaKunci, Objek: "sesi", ObjekID: int64(sesiID), Detail: map[string]any{"ujian_id": ujianID, "alasan": alasan}}); err != nil {
			return err
		}
		out, err = bacaInfo(ctx, tx, sesiID)
		return err
	})
	if err != nil {
		return Info{}, galatSE10("sesi: buka kunci", err)
	}
	return out, nil
}
