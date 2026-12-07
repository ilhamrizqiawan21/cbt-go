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
		var pengguna, siswa, device any
		expiry := "NOW() + INTERVAL 12 HOUR"
		if s.SiswaID != 0 {
			siswa = s.SiswaID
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
		result, err := tx.ExecContext(ctx, "INSERT INTO sesi_login(token_hash,pengguna_id,siswa_id,device_token_hash,user_agent,ip,kedaluwarsa) VALUES (?,?,?,?,?,?,"+expiry+")", hashToken(out.Token), pengguna, siswa, device, string(ua), s.IP)
		if err != nil {
			return fmt.Errorf("auth: simpan sesi: %w", err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			return fmt.Errorf("auth: baca ID sesi: %w", err)
		}
		out.SesiID = uint64(id)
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
func (p *penyimpanDB) Cari(ctx context.Context, token string) (Pelaku, error) {
	var out Pelaku
	err := p.conn.QueryRowContext(ctx, `SELECT sl.id,COALESCE(u.id,s.id),
 CASE WHEN u.id IS NOT NULL THEN u.peran ELSE 'siswa' END,
 COALESCE(u.nama,s.nama)
 FROM sesi_login sl
 LEFT JOIN pengguna u ON u.id=sl.pengguna_id
 LEFT JOIN siswa s ON s.id=sl.siswa_id
 WHERE sl.token_hash=? AND sl.kedaluwarsa>NOW()
 AND ((sl.pengguna_id IS NOT NULL AND sl.siswa_id IS NULL AND u.aktif=TRUE)
 OR (sl.pengguna_id IS NULL AND sl.siswa_id IS NOT NULL AND s.aktif=TRUE))`, hashToken(token)).Scan(&out.SesiID, &out.ID, &out.Peran, &out.Nama)
	if errors.Is(err, sql.ErrNoRows) {
		return Pelaku{}, ErrSesiKedaluwarsa
	}
	if err != nil {
		return Pelaku{}, fmt.Errorf("auth: cari sesi: %w", err)
	}
	return out, nil
}
func (p *penyimpanDB) Hapus(ctx context.Context, token string) error {
	if _, err := p.conn.ExecContext(ctx, "DELETE FROM sesi_login WHERE token_hash=?", hashToken(token)); err != nil {
		return fmt.Errorf("auth: hapus sesi: %w", err)
	}
	return nil
}
