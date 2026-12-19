package sesi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"cbt-go/internal/db"
	"cbt-go/internal/penilaian"
)

func (l *LayananDB) Selesai(ctx context.Context, p Perangkat, sesiID uint64) (Info, error) {
	return l.selesai(ctx, p, sesiID, false)
}

// SelesaiOtomatis dipanggil klien saat hitung mundurnya habis (HO-359 #1). Batas
// waktu dibaca ulang di transaksi yang sama: bila pengawas sudah menambah waktu,
// sesi tidak diubah dan Info berisi sisa_detik terbaru.
func (l *LayananDB) SelesaiOtomatis(ctx context.Context, p Perangkat, sesiID uint64) (Info, error) {
	return l.selesai(ctx, p, sesiID, true)
}

func (l *LayananDB) selesai(ctx context.Context, p Perangkat, sesiID uint64, otomatis bool) (Info, error) {
	if p.DeviceHash == "" {
		return Info{}, ErrInputTidakSah
	}
	var out Info
	err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var siswaID uint64
		var status Status
		var device sql.NullString
		var habis sql.NullBool
		if err := tx.QueryRowContext(ctx, "SELECT siswa_id,status,device_token,NOW()>=batas_waktu FROM sesi_ujian WHERE id=? FOR UPDATE", sesiID).Scan(&siswaID, &status, &device, &habis); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrSesiTidakAda
			}
			return err
		}
		if siswaID != p.SiswaID {
			return ErrSesiTidakAda
		}
		if status == StatusSelesai {
			return ErrSudahSelesai
		}
		if !device.Valid || device.String != p.DeviceHash {
			return ErrTokenLama
		}
		if otomatis && !habis.Bool && status == StatusSedangUjian {
			var err error
			out, err = bacaInfo(ctx, tx, sesiID)
			return err
		}
		cara := CaraSiswa
		if habis.Bool {
			cara = CaraWaktuHabis
		}
		if status != StatusSedangUjian || !TransisiSah(status, StatusSelesai) || !CaraSah(status, cara) {
			return ErrSesiTidakAktif
		}
		r, err := tx.ExecContext(ctx, "UPDATE sesi_ujian SET status='selesai',selesai_pada=NOW(),cara_selesai=? WHERE id=? AND status='sedang_ujian'", cara, sesiID)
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
		out, err = bacaInfo(ctx, tx, sesiID)
		return err
	})
	if err != nil {
		for _, sentinel := range []error{ErrSesiTidakAda, ErrSudahSelesai, ErrTokenLama, ErrSesiTidakAktif} {
			if errors.Is(err, sentinel) {
				return Info{}, sentinel
			}
		}
		return Info{}, fmt.Errorf("sesi: selesai: %w", err)
	}
	return out, nil
}
