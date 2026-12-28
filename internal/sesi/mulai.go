package sesi

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"cbt-go/internal/db"
	"cbt-go/internal/peserta"
)

// Mulai membuat sesi sekali atau melanjutkannya tanpa mengganti waktu dan seed.
func (l *LayananDB) Mulai(ctx context.Context, p Perangkat, ujianID uint64, tokenUjian string) (Info, error) {
	if p.DeviceHash == "" {
		return Info{}, ErrInputTidakSah
	}
	var out Info
	err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var siswaID uint64
		if err := tx.QueryRowContext(ctx, "SELECT id FROM siswa WHERE id=? AND aktif=TRUE FOR UPDATE", p.SiswaID).Scan(&siswaID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrBukanPeserta
			}
			return err
		}
		var token sql.NullString
		var pesertaSah, pesertaBeku bool
		if err := tx.QueryRowContext(ctx, `SELECT u.token_ujian, u.peserta_beku,
  EXISTS(SELECT 1 FROM ujian_kelas uk JOIN siswa s ON s.kelas_id=uk.kelas_id WHERE uk.ujian_id=u.id AND s.id=?)
  FROM ujian u WHERE u.id=? FOR SHARE`, p.SiswaID, ujianID).Scan(&token, &pesertaBeku, &pesertaSah); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrBukanPeserta
			}
			return err
		}
		if !pesertaSah {
			return ErrBukanPeserta
		}
		var sesiID uint64
		var status Status
		var device sql.NullString
		var susulanMulai, susulanSelesai sql.NullTime
		err := tx.QueryRowContext(ctx, `SELECT id,status,device_token,susulan_mulai,susulan_selesai
  FROM sesi_ujian WHERE ujian_id=? AND siswa_id=? FOR UPDATE`, ujianID, p.SiswaID).Scan(&sesiID, &status, &device, &susulanMulai, &susulanSelesai)
		baru := errors.Is(err, sql.ErrNoRows)
		if err != nil && !baru {
			return err
		}
		if !baru {
			if status == StatusSelesai {
				return ErrSudahSelesai
			}
			if status == StatusSedangUjian || status == StatusKeluarPaksa {
				if !device.Valid || device.String != p.DeviceHash {
					return ErrTokenLama
				}
				out, err = bacaInfo(ctx, tx, sesiID)
				return err
			}
			if !TransisiSah(status, StatusSedangUjian) {
				return ErrSesiTidakAktif
			}
		}
		// Kunci siswa juga dipegang login, sehingga pembacaan ini melihat login yang sudah commit.
		var terbaru sql.NullString
		var mapelLogin sql.NullInt64
		if err := tx.QueryRowContext(ctx, `SELECT device_token_hash,mapel_id FROM sesi_login WHERE siswa_id=? AND kedaluwarsa>NOW() ORDER BY id DESC LIMIT 1`, p.SiswaID).Scan(&terbaru, &mapelLogin); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrTokenLama
			}
			return err
		}
		if !terbaru.Valid || terbaru.String != p.DeviceHash {
			return ErrTokenLama
		}
		if mapelLogin.Valid {
			// Login memakai PIN mapel: hanya ujian mapel itu yang boleh dimulai atau dilanjutkan.
			var cocok bool
			if err := tx.QueryRowContext(ctx, `SELECT mapel_id=? FROM ujian WHERE id=?`, mapelLogin.Int64, ujianID).Scan(&cocok); err != nil {
				return err
			}
			if !cocok {
				return ErrBukanPeserta
			}
		}
		var dalamJadwal bool
		if err := tx.QueryRowContext(ctx, `SELECT NOW()>=COALESCE(s.susulan_mulai,u.mulai) AND NOW()<COALESCE(s.susulan_selesai,u.selesai)
  FROM ujian u LEFT JOIN sesi_ujian s ON s.id=? WHERE u.id=?`, sesiID, ujianID).Scan(&dalamJadwal); err != nil {
			return err
		}
		if !dalamJadwal {
			return ErrDiLuarJadwal
		}
		// SE-11: sesi baru tidak boleh dibuka untuk ujian yang belum punya soal.
		var adaSoal bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM soal WHERE ujian_id=?)`, ujianID).Scan(&adaSoal); err != nil {
			return err
		}
		if !adaSoal {
			return ErrBelumAdaSoal
		}
		if token.Valid && subtle.ConstantTimeCompare([]byte(strings.ToUpper(strings.TrimSpace(tokenUjian))), []byte(strings.ToUpper(token.String))) != 1 {
			return ErrTokenUjianSalah
		}
		var jenis any
		if p.Jenis != "" {
			jenis = p.Jenis
		}
		if baru {
			var raw [8]byte
			if _, err := rand.Read(raw[:]); err != nil {
				return err
			}
			var seed uint64
			for _, b := range raw {
				seed = seed<<8 | uint64(b)
			}
			result, err := tx.ExecContext(ctx, `INSERT INTO sesi_ujian(ujian_id,siswa_id,status,device_token,device_type,seed_acak,mulai_pada,batas_waktu)
   SELECT u.id,?,'sedang_ujian',?,?,?,NOW(),LEAST(NOW()+INTERVAL u.durasi_menit MINUTE,u.selesai) FROM ujian u WHERE u.id=?`, p.SiswaID, p.DeviceHash, jenis, seed, ujianID)
			if err != nil {
				return err
			}
			id, err := result.LastInsertId()
			if err != nil {
				return err
			}
			sesiID = uint64(id)
		} else {
			result, err := tx.ExecContext(ctx, `UPDATE sesi_ujian s JOIN ujian u ON u.id=s.ujian_id
   SET s.status='sedang_ujian',s.mulai_pada=NOW(),
   s.batas_waktu=LEAST(NOW()+INTERVAL (u.durasi_menit+s.tambahan_menit) MINUTE,COALESCE(s.susulan_selesai,u.selesai)),s.device_type=?,s.device_token=?
   WHERE s.id=? AND s.status='belum_mulai'`, jenis, p.DeviceHash, sesiID)
			if err != nil {
				return err
			}
			n, err := result.RowsAffected()
			if err != nil {
				return err
			}
			if n != 1 {
				if err := tx.QueryRowContext(ctx, "SELECT status FROM sesi_ujian WHERE id=?", sesiID).Scan(&status); err != nil {
					return err
				}
				if status == StatusSelesai {
					return ErrSudahSelesai
				}
				return ErrSesiTidakAktif
			}
		}
		if pesertaBeku {
			if err := peserta.CatatSesi(ctx, tx, ujianID, p.SiswaID); err != nil {
				return err
			}
		}
		out, err = bacaInfo(ctx, tx, sesiID)
		return err
	})
	if err != nil {
		for _, sentinel := range []error{ErrBukanPeserta, ErrSudahSelesai, ErrTokenLama, ErrSesiTidakAktif, ErrDiLuarJadwal, ErrTokenUjianSalah, ErrBelumAdaSoal} {
			if errors.Is(err, sentinel) {
				return Info{}, sentinel
			}
		}
		return Info{}, fmt.Errorf("sesi: mulai: %w", err)
	}
	return out, nil
}
