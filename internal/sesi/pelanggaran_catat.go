package sesi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"cbt-go/internal/db"
)

var _ PencatatPelanggaran = (*LayananDB)(nil)

func (l *LayananDB) Catat(ctx context.Context, p Perangkat, sesiID uint64, jenis string) (HasilPelanggaran, error) {
	if sesiID == 0 || p.DeviceHash == "" {
		return HasilPelanggaran{}, ErrInputTidakSah
	}
	if !JenisSah(jenis) {
		return HasilPelanggaran{}, ErrJenisTidakSah
	}
	var out HasilPelanggaran
	err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var siswaID uint64
		var status Status
		var device, kind sql.NullString
		var habis sql.NullBool
		err := tx.QueryRowContext(ctx, `SELECT siswa_id,status,device_token,device_type,batas_waktu <= NOW() FROM sesi_ujian WHERE id=? FOR UPDATE`, sesiID).Scan(&siswaID, &status, &device, &kind, &habis)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && siswaID != p.SiswaID) {
			return ErrSesiTidakAda
		}
		if err != nil {
			return err
		}
		if !device.Valid || device.String != p.DeviceHash {
			return ErrTokenLama
		}
		if status != StatusSedangUjian {
			return ErrSesiTidakAktif
		}
		out.Diabaikan = habis.Bool || (jenis == JenisKeluarFullscreen && kind.String == "hp")
		if !out.Diabaikan {
			var duplikat bool
			if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pelanggaran WHERE sesi_id=? AND jenis=? AND dicatat_pada > NOW(3) - INTERVAL 3 SECOND)`, sesiID, jenis).Scan(&duplikat); err != nil {
				return err
			}
			out.Diabaikan = duplikat
		}
		if !out.Diabaikan {
			_, err := tx.ExecContext(ctx, `INSERT INTO pelanggaran(sesi_id,jenis,device_type,dicatat_pada)
    VALUES (?,?,?,GREATEST(NOW(3),COALESCE((SELECT MAX(dibuka_pada) FROM buka_kunci WHERE sesi_id=?) + INTERVAL 1000 MICROSECOND,NOW(3))))`, sesiID, jenis, kind, sesiID)
			if err != nil {
				return err
			}
			var jumlah, batas int
			if err := tx.QueryRowContext(ctx, `SELECT `+hitungPelanggaranSQL+`,u.batas_pelanggaran FROM sesi_ujian s JOIN ujian u ON u.id=s.ujian_id WHERE s.id=?`, sesiID).Scan(&jumlah, &batas); err != nil {
				return err
			}
			if jumlah >= batas {
				if !TransisiSah(status, StatusKeluarPaksa) {
					return ErrSesiTidakAktif
				}
				r, err := tx.ExecContext(ctx, "UPDATE sesi_ujian SET status=? WHERE id=? AND status=?", StatusKeluarPaksa, sesiID, StatusSedangUjian)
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
			}
		}
		out.Info, err = bacaInfo(ctx, tx, sesiID)
		return err
	})
	if err != nil {
		return HasilPelanggaran{}, fmt.Errorf("sesi: catat pelanggaran: %w", err)
	}
	return out, nil
}
