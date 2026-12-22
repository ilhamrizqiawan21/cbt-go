package master

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"cbt-go/internal/audit"
	"cbt-go/internal/db"
)

// LepasKursi mengosongkan kursi satu siswa (G-137). Seperti PindahKursi, boleh saat ujian berjalan.
func (l *Layanan) LepasKursi(ctx context.Context, pelakuID, siswaID uint64) error {
	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var ruangID uint64
		var kursi int
		err := tx.QueryRowContext(ctx, `SELECT ruang_id, kursi FROM penempatan_ruang WHERE siswa_id = ? FOR UPDATE`, siswaID).Scan(&ruangID, &kursi)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrSiswaTanpaKursi
		}
		if err != nil {
			return fmt.Errorf("master: kunci kursi siswa: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM penempatan_ruang WHERE siswa_id = ?`, siswaID); err != nil {
			return fmt.Errorf("master: lepas kursi siswa: %w", err)
		}
		return catatRuang(ctx, tx, pelakuID, audit.AksiRuangLepas, "siswa", siswaID, map[string]any{"ruang_id": ruangID, "kursi": kursi})
	})
}

// KosongkanPenempatan menghapus kursi semua siswa dan mengembalikan jumlahnya. Ruang tidak dihapus.
// Ditolak saat ada ujian berjalan, sama seperti TempatkanOtomatis.
func (l *Layanan) KosongkanPenempatan(ctx context.Context, pelakuID uint64) (int, error) {
	var jumlah int64
	err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		berjalan, err := adaUjianBerjalan(ctx, tx)
		if err != nil {
			return err
		}
		if berjalan {
			return ErrPenempatanSaatUjian
		}
		res, err := tx.ExecContext(ctx, `DELETE FROM penempatan_ruang`)
		if err != nil {
			return fmt.Errorf("master: kosongkan penempatan: %w", err)
		}
		if jumlah, err = res.RowsAffected(); err != nil {
			return fmt.Errorf("master: jumlah kursi dikosongkan: %w", err)
		}
		return catatRuang(ctx, tx, pelakuID, audit.AksiRuangKosongkan, "ruang", 0, map[string]any{"siswa": jumlah})
	})
	return int(jumlah), err
}
