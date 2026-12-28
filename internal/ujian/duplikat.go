package ujian

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"cbt-go/internal/akses"
	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/db"
)

// Duplikat membuat ujian baru dari m, lalu menyalin soal dan kelas peserta ujian asal dalam satu
// transaksi (G-137). Mapel harus sama dengan asal. Token, sesi, susulan, dan nilai tidak ikut.
func (l *Layanan) Duplikat(ctx context.Context, p auth.Pelaku, asalID uint64, m Masukan) (Ujian, error) {
	if err := akses.WajibAdmin(p); err != nil {
		return Ujian{}, err
	}
	judul, batas, err := validasiMasukan(m)
	if err != nil {
		return Ujian{}, err
	}
	jenis, err := jenisDari(m.Jenis)
	if err != nil {
		return Ujian{}, err
	}

	var dibuat Ujian
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		// Perubahan soal mengunci baris ujian (bank.kunciUjianDanCekBerjalan), jadi kunci bersama
		// ini menahan soal dan gambar asal sampai salinannya tersimpan.
		var mapelAsal uint64
		err := tx.QueryRowContext(ctx, `SELECT mapel_id FROM ujian WHERE id = ? FOR SHARE`, asalID).Scan(&mapelAsal)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUjianTidakAda
		}
		if err != nil {
			return fmt.Errorf("ujian: kunci asal duplikat: %w", err)
		}
		if mapelAsal != m.MapelID {
			return fmt.Errorf("%w: mapel salinan harus sama dengan ujian asal", ErrInputUjian)
		}
		if dibuat, err = sisipUjian(ctx, tx, p.ID, judul, jenis, batas, m); err != nil {
			return err
		}
		soal, err := salinBaris(ctx, tx, `INSERT INTO soal (ujian_id, urutan, tipe, pertanyaan, arah_teks, gambar, opsi, kunci, bobot, bank_soal_id)
SELECT ?, urutan, tipe, pertanyaan, arah_teks, gambar, opsi, kunci, bobot, bank_soal_id FROM soal WHERE ujian_id = ? ORDER BY urutan, id`, dibuat.ID, asalID)
		if err != nil {
			return fmt.Errorf("ujian: salin soal: %w", err)
		}
		if l.bobotMapel {
			if err := bank.SelaraskanBobotUjian(ctx, tx, dibuat.ID); err != nil {
				return err
			}
		}
		kelas, err := salinBaris(ctx, tx, `INSERT INTO ujian_kelas (ujian_id, kelas_id) SELECT ?, kelas_id FROM ujian_kelas WHERE ujian_id = ?`, dibuat.ID, asalID)
		if err != nil {
			return fmt.Errorf("ujian: salin kelas: %w", err)
		}
		return catat(ctx, tx, p.ID, audit.AksiUjianDuplikat, dibuat.ID, map[string]any{
			"asal_id": asalID, "judul": judul, "soal": soal, "kelas": kelas,
		})
	})
	if err != nil {
		return Ujian{}, err
	}
	return dibuat, nil
}

func salinBaris(ctx context.Context, tx *sql.Tx, q string, tujuanID, asalID uint64) (int64, error) {
	res, err := tx.ExecContext(ctx, q, tujuanID, asalID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
