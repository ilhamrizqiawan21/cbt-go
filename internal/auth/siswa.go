package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type MasukSiswaInput struct {
	NIS       string
	PIN       string
	UserAgent string
	IP        string
	TokenLama string
}

// MasukSiswa memeriksa nomor peserta dan PIN mapel. PIN dibagi seluruh siswa satu tingkat untuk satu
// mapel (tabel pin_mapel) dan unik per tingkat, sehingga nomor peserta + PIN menentukan mapel yang
// boleh dikerjakan. Sesi login yang terbit terikat pada mapel itu.
func MasukSiswa(ctx context.Context, conn *sql.DB, p Penyimpan, in MasukSiswaInput) (SesiTerbit, error) {
	if len(in.PIN) != 6 || strings.IndexFunc(in.PIN, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
		return SesiTerbit{}, ErrKredensialSalah
	}
	var id uint64
	var aktif bool
	var tingkat int
	err := conn.QueryRowContext(ctx, "SELECT s.id,s.aktif,k.tingkat FROM siswa s JOIN kelas k ON k.id=s.kelas_id WHERE NULLIF(s.nomor_peserta, '')=?", strings.TrimSpace(in.NIS)).Scan(&id, &aktif, &tingkat)
	if errors.Is(err, sql.ErrNoRows) {
		return SesiTerbit{}, errNISTidakAda
	}
	if err != nil {
		return SesiTerbit{}, fmt.Errorf("auth: masuk siswa: %w", err)
	}
	var mapelID uint64
	err = conn.QueryRowContext(ctx, "SELECT mapel_id FROM pin_mapel WHERE tingkat=? AND pin=?", tingkat, in.PIN).Scan(&mapelID)
	if errors.Is(err, sql.ErrNoRows) {
		return SesiTerbit{}, errPINSalah
	}
	if err != nil {
		return SesiTerbit{}, fmt.Errorf("auth: masuk siswa: %w", err)
	}
	if !aktif {
		return SesiTerbit{}, ErrAkunNonaktif
	}
	out, err := p.Buat(ctx, SesiBaru{SiswaID: id, MapelID: mapelID, UserAgent: in.UserAgent, IP: in.IP, TokenLama: in.TokenLama})
	if errors.Is(err, ErrSesiAktifDiPerangkatLain) {
		return SesiTerbit{}, err
	}
	if err != nil {
		return SesiTerbit{}, fmt.Errorf("auth: masuk siswa: %w", err)
	}
	out.AkunID = id
	return out, nil
}
