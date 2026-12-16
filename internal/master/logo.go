package master

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"

	"cbt-go/internal/audit"
	"cbt-go/internal/db"
)

const (
	kunciLogoSekolah = "logo_sekolah"
	MaksBerkasLogo   = 2 << 20
	maksLogoSimpan   = 48*1024 - 1
)

func normalisasiLogo(data []byte) ([]byte, error) {
	if len(data) > MaksBerkasLogo {
		return nil, fmt.Errorf("%w: logo maksimal 2 MiB", ErrInputPengaturan)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "png" && format != "jpeg") || cfg.Width < 1 || cfg.Height < 1 ||
		cfg.Width > 512 || cfg.Height > 512 {
		return nil, fmt.Errorf("%w: logo harus PNG atau JPEG dengan dimensi maksimal 512 × 512 piksel", ErrInputPengaturan)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%w: gambar logo rusak", ErrInputPengaturan)
	}
	var bersih bytes.Buffer
	if format == "png" {
		err = png.Encode(&bersih, img)
	} else {
		err = jpeg.Encode(&bersih, img, nil)
	}
	if err != nil {
		return nil, fmt.Errorf("master: enkode logo: %w", err)
	}
	if bersih.Len() > maksLogoSimpan {
		return nil, fmt.Errorf("%w: logo setelah diproses harus di bawah 48 KiB", ErrInputPengaturan)
	}
	return bersih.Bytes(), nil
}

func (l *Layanan) AmbilLogo(ctx context.Context) ([]byte, error) {
	var nilai string
	err := l.conn.QueryRowContext(ctx, "SELECT nilai FROM pengaturan WHERE kunci = ?", kunciLogoSekolah).Scan(&nilai)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("master: ambil logo: %w", err)
	}
	data, err := base64.StdEncoding.DecodeString(nilai)
	if err != nil {
		return nil, fmt.Errorf("master: dekode logo tersimpan: %w", err)
	}
	return data, nil
}

func (l *Layanan) UbahLogo(ctx context.Context, pelakuID uint64, data []byte) error {
	bersih, err := normalisasiLogo(data)
	if err != nil {
		return err
	}
	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO pengaturan (kunci, nilai) VALUES (?, ?)
			ON DUPLICATE KEY UPDATE nilai = VALUES(nilai)`, kunciLogoSekolah, base64.StdEncoding.EncodeToString(bersih))
		if err != nil {
			return fmt.Errorf("master: simpan logo: %w", err)
		}
		if err := audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(pelakuID),
			Aksi:       audit.AksiPengaturanUbah,
			Objek:      objekPengaturan,
			Detail:     map[string]any{"logo_diubah": true},
		}); err != nil {
			return fmt.Errorf("master: audit perubahan logo: %w", err)
		}
		return nil
	})
}

func (l *Layanan) ResetLogo(ctx context.Context, pelakuID uint64) error {
	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		hasil, err := tx.ExecContext(ctx, "DELETE FROM pengaturan WHERE kunci = ?", kunciLogoSekolah)
		if err != nil {
			return fmt.Errorf("master: hapus logo: %w", err)
		}
		jumlah, err := hasil.RowsAffected()
		if err != nil {
			return fmt.Errorf("master: baca hasil reset logo: %w", err)
		}
		if jumlah == 0 {
			return nil
		}
		if err := audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(pelakuID),
			Aksi:       audit.AksiPengaturanUbah,
			Objek:      objekPengaturan,
			Detail:     map[string]any{"logo_direset": true},
		}); err != nil {
			return fmt.Errorf("master: audit reset logo: %w", err)
		}
		return nil
	})
}
