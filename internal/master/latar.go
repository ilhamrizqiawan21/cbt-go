package master

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"cbt-go/internal/audit"
	"cbt-go/internal/db"
	"cbt-go/internal/gambar"
)

// kunciLatarSekolah menyimpan NAMA berkas foto latar halaman depan (bukan isinya); berkasnya
// ada di folder unggahan (gambar.Penyimpan.SimpanLatar).
const kunciLatarSekolah = "latar_sekolah"

// AmbilLatar mengembalikan nama berkas foto latar, atau "" bila belum ada.
func (l *Layanan) AmbilLatar(ctx context.Context) (string, error) {
	var nama string
	err := l.conn.QueryRowContext(ctx, "SELECT nilai FROM pengaturan WHERE kunci = ?", kunciLatarSekolah).Scan(&nama)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("master: ambil latar: %w", err)
	}
	if !gambar.NamaSah(nama) {
		return "", nil
	}
	return nama, nil
}

// UbahLatar menyimpan nama berkas baru dan mengembalikan nama lama ("" bila tidak ada),
// supaya pemanggil dapat menghapus berkas lama setelah transaksi berhasil.
func (l *Layanan) UbahLatar(ctx context.Context, pelakuID uint64, nama string) (string, error) {
	if !gambar.NamaSah(nama) {
		return "", fmt.Errorf("%w: nama berkas latar tidak sah", ErrInputPengaturan)
	}
	var lama string
	err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		lama = ""
		if err := tx.QueryRowContext(ctx, "SELECT nilai FROM pengaturan WHERE kunci = ? FOR UPDATE", kunciLatarSekolah).Scan(&lama); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("master: baca latar lama: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO pengaturan (kunci, nilai) VALUES (?, ?)
			ON DUPLICATE KEY UPDATE nilai = VALUES(nilai)`, kunciLatarSekolah, nama); err != nil {
			return fmt.Errorf("master: simpan latar: %w", err)
		}
		return audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(pelakuID), Aksi: audit.AksiPengaturanUbah, Objek: objekPengaturan,
			Detail: map[string]any{"latar_diubah": true},
		})
	})
	if err != nil {
		return "", err
	}
	return lama, nil
}

// ResetLatar menghapus foto latar dan mengembalikan nama berkas yang lama ("" bila tidak ada).
func (l *Layanan) ResetLatar(ctx context.Context, pelakuID uint64) (string, error) {
	var lama string
	err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		lama = ""
		if err := tx.QueryRowContext(ctx, "SELECT nilai FROM pengaturan WHERE kunci = ? FOR UPDATE", kunciLatarSekolah).Scan(&lama); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil
			}
			return fmt.Errorf("master: baca latar untuk reset: %w", err)
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM pengaturan WHERE kunci = ?", kunciLatarSekolah); err != nil {
			return fmt.Errorf("master: hapus latar: %w", err)
		}
		return audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(pelakuID), Aksi: audit.AksiPengaturanUbah, Objek: objekPengaturan,
			Detail: map[string]any{"latar_direset": true},
		})
	})
	if err != nil {
		return "", err
	}
	return lama, nil
}
