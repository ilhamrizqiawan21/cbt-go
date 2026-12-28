package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"

	"cbt-go/internal/db"
	"cbt-go/internal/perangkat"
)

type penyimpanDB struct{ conn *sql.DB }

// BaruPenyimpanDB menyimpan sesi pada database agar tetap sah setelah restart.
func BaruPenyimpanDB(conn *sql.DB) Penyimpan { return &penyimpanDB{conn: conn} }

func tokenSesi() (string, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("auth: acak token sesi: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw[:]), nil
}
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (p *penyimpanDB) Buat(ctx context.Context, s SesiBaru) (SesiTerbit, error) {
	if (s.PenggunaID == 0) == (s.SiswaID == 0) {
		return SesiTerbit{}, errors.New("auth: tepat satu ID pengguna atau siswa wajib terisi")
	}
	var out SesiTerbit
	err := db.DalamTx(ctx, p.conn, func(tx *sql.Tx) error {
		if s.SiswaID != 0 {
			var id uint64
			if err := tx.QueryRowContext(ctx, "SELECT id FROM siswa WHERE id=? FOR UPDATE", s.SiswaID).Scan(&id); err != nil {
				return fmt.Errorf("auth: kunci siswa: %w", err)
			}
		}
		var perangkatLama sql.NullString
		if s.SiswaID != 0 {
			var err error
			if perangkatLama, err = tolakAmbilAlihAktif(ctx, tx, s); err != nil {
				return err
			}
		}
		if s.TokenLama != "" {
			if _, err := tx.ExecContext(ctx, "DELETE FROM sesi_login WHERE token_hash=?", hashToken(s.TokenLama)); err != nil {
				return fmt.Errorf("auth: hapus sesi lama: %w", err)
			}
		}
		var err error
		out.Token, err = tokenSesi()
		if err != nil {
			return err
		}
		var pengguna, siswa, device, mapel any
		expiry := "NOW() + INTERVAL 12 HOUR"
		if s.SiswaID != 0 {
			siswa = s.SiswaID
			if s.MapelID != 0 {
				mapel = s.MapelID
			}
			out.DeviceToken, err = tokenSesi()
			if err != nil {
				return err
			}
			device = hashToken(out.DeviceToken)
			expiry = "TIMESTAMP(CURDATE(), '23:59:59')"
		} else {
			pengguna = s.PenggunaID
		}
		ua := []rune(s.UserAgent)
		if len(ua) > 255 {
			ua = ua[:255]
		}
		// Ekspresi waktu berasal dari cabang peran, tidak pernah dari input pengguna.
		result, err := tx.ExecContext(ctx, "INSERT INTO sesi_login(token_hash,pengguna_id,siswa_id,mapel_id,device_token_hash,user_agent,ip,kedaluwarsa) VALUES (?,?,?,?,?,?,?,"+expiry+")", hashToken(out.Token), pengguna, siswa, mapel, device, string(ua), s.IP)
		if err != nil {
			return fmt.Errorf("auth: simpan sesi: %w", err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			return fmt.Errorf("auth: baca ID sesi: %w", err)
		}
		out.SesiID = uint64(id)
		if s.SiswaID != 0 {
			rows, err := tx.QueryContext(ctx, "SELECT id FROM sesi_ujian WHERE siswa_id=? AND status IN ('sedang_ujian','keluar_paksa') ORDER BY id FOR UPDATE", s.SiswaID)
			if err != nil {
				return fmt.Errorf("auth: kunci sesi ujian: %w", err)
			}
			defer rows.Close()
			for rows.Next() {
				var sesiID uint64
				if err := rows.Scan(&sesiID); err != nil {
					return fmt.Errorf("auth: baca sesi ujian: %w", err)
				}
				out.DiambilAlih = append(out.DiambilAlih, sesiID)
			}
			if err := rows.Err(); err != nil {
				return fmt.Errorf("auth: iterasi sesi ujian: %w", err)
			}
			if err := rows.Close(); err != nil {
				return fmt.Errorf("auth: tutup sesi ujian: %w", err)
			}
			// pindah_perangkat dihitung sebelum device_token diganti (MySQL mengevaluasi assignment dari kiri):
			// login ulang dari perangkat yang sama (cookie lama membawa token yang sama) tidak dihitung.
			if _, err := tx.ExecContext(ctx, "UPDATE sesi_ujian SET pindah_perangkat=pindah_perangkat+IF(device_token<=>?,0,1), device_token=?, device_type=? WHERE siswa_id=? AND status IN ('sedang_ujian','keluar_paksa')", perangkatLama, device, perangkat.Jenis(string(ua)), s.SiswaID); err != nil {
				return fmt.Errorf("auth: ambil alih perangkat: %w", err)
			}
		}
		if err := tx.QueryRowContext(ctx, "SELECT kedaluwarsa FROM sesi_login WHERE id=?", out.SesiID).Scan(&out.Kedaluwarsa); err != nil {
			return fmt.Errorf("auth: baca kedaluwarsa sesi: %w", err)
		}
		return nil
	})
	if err != nil {
		return SesiTerbit{}, fmt.Errorf("auth: buat sesi: %w", err)
	}
	return out, nil
}

// tolakAmbilAlihAktif menolak login siswa baru bila ada sesi ujiannya (sedang_ujian/keluar_paksa)
// yang detaknya masih segar di perangkat lain. Login ulang dari perangkat yang sama (cookie lama
// membawa device token yang sama dengan sesi ujian) tetap boleh. Baris siswa sudah terkunci
// FOR UPDATE oleh pemanggil, sehingga pemeriksaan ini tidak berlomba dengan login lain.
// Mengembalikan hash perangkat dari cookie lama (NULL bila tidak ada) untuk menghitung pindah perangkat.
func tolakAmbilAlihAktif(ctx context.Context, tx *sql.Tx, s SesiBaru) (sql.NullString, error) {
	var perangkatLama sql.NullString
	if s.TokenLama != "" {
		err := tx.QueryRowContext(ctx, "SELECT device_token_hash FROM sesi_login WHERE token_hash=? AND siswa_id=?", hashToken(s.TokenLama), s.SiswaID).Scan(&perangkatLama)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return sql.NullString{}, fmt.Errorf("auth: baca perangkat lama: %w", err)
		}
	}
	var aktifDiLain bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sesi_ujian
 WHERE siswa_id=? AND status IN ('sedang_ujian','keluar_paksa')
 AND COALESCE(terakhir_aktif, mulai_pada) > NOW() - INTERVAL ? SECOND
 AND (? IS NULL OR device_token IS NULL OR device_token <> ?))`,
		s.SiswaID, int(MasaAktifSesiUjian.Seconds()), perangkatLama, perangkatLama).Scan(&aktifDiLain)
	if err != nil {
		return sql.NullString{}, fmt.Errorf("auth: cek sesi aktif: %w", err)
	}
	if aktifDiLain {
		return sql.NullString{}, ErrSesiAktifDiPerangkatLain
	}
	return perangkatLama, nil
}

func (p *penyimpanDB) Cari(ctx context.Context, token string) (Pelaku, error) {
	var out Pelaku
	var device, ua sql.NullString
	var mapel sql.NullInt64
	var terverifikasi bool
	err := p.conn.QueryRowContext(ctx, `SELECT sl.id,COALESCE(u.id,s.id),
 CASE WHEN u.id IS NOT NULL THEN u.peran ELSE 'siswa' END,
 COALESCE(u.nama,s.nama),sl.device_token_hash,sl.user_agent,sl.mapel_id,
 sl.aplikasi_terverifikasi_pada IS NOT NULL
 FROM sesi_login sl
 LEFT JOIN pengguna u ON u.id=sl.pengguna_id
 LEFT JOIN siswa s ON s.id=sl.siswa_id
 WHERE sl.token_hash=? AND sl.kedaluwarsa>NOW()
 AND ((sl.pengguna_id IS NOT NULL AND sl.siswa_id IS NULL AND u.aktif=TRUE)
 OR (sl.pengguna_id IS NULL AND sl.siswa_id IS NOT NULL AND s.aktif=TRUE))`, hashToken(token)).Scan(&out.SesiID, &out.ID, &out.Peran, &out.Nama, &device, &ua, &mapel, &terverifikasi)
	if errors.Is(err, sql.ErrNoRows) {
		return Pelaku{}, ErrSesiKedaluwarsa
	}
	if err != nil {
		return Pelaku{}, fmt.Errorf("auth: cari sesi: %w", err)
	}
	if out.Peran == PeranSiswa {
		out.DeviceHash = device.String
		out.MapelID = uint64(mapel.Int64)
		out.Jenis = perangkat.Jenis(ua.String)
		out.Aplikasi = perangkat.Aplikasi(ua.String)
		out.AplikasiTerverifikasi = terverifikasi
	}
	return out, nil
}

// TandaiAplikasiTerverifikasi menandai sesi login siswa lolos bukti APK asli (EB-07, G-127).
// Sesi yang sudah tidak ada atau bukan milik siswa -> ErrSesiKedaluwarsa.
func TandaiAplikasiTerverifikasi(ctx context.Context, conn *sql.DB, sesiLoginID uint64) error {
	r, err := conn.ExecContext(ctx, "UPDATE sesi_login SET aplikasi_terverifikasi_pada=NOW() WHERE id=? AND siswa_id IS NOT NULL AND kedaluwarsa>NOW()", sesiLoginID)
	if err != nil {
		return fmt.Errorf("auth: tandai aplikasi terverifikasi: %w", err)
	}
	n, err := r.RowsAffected()
	if err != nil {
		return fmt.Errorf("auth: tandai aplikasi terverifikasi: %w", err)
	}
	if n == 0 {
		// MySQL menghitung baris yang berubah: tanda yang sudah sama (detik yang sama) bernilai 0.
		var ada bool
		if err := conn.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sesi_login WHERE id=? AND siswa_id IS NOT NULL AND kedaluwarsa>NOW())", sesiLoginID).Scan(&ada); err != nil {
			return fmt.Errorf("auth: cek sesi terverifikasi: %w", err)
		}
		if !ada {
			return ErrSesiKedaluwarsa
		}
	}
	return nil
}

func (p *penyimpanDB) Hapus(ctx context.Context, token string) error {
	if _, err := p.conn.ExecContext(ctx, "DELETE FROM sesi_login WHERE token_hash=?", hashToken(token)); err != nil {
		return fmt.Errorf("auth: hapus sesi: %w", err)
	}
	return nil
}
