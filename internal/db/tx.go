package db

import (
	"context"
	"database/sql"
	"fmt"
)

// DalamTx membuka transaksi, menjalankan fn, lalu commit tepat sekali bila fn mengembalikan nil.
// Bila fn mengembalikan error atau panic, transaksi di-rollback.
func DalamTx(ctx context.Context, conn *sql.DB, fn func(tx *sql.Tx) error) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("db: mulai tx: %w", err)
	}

	selesai := false
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
		if !selesai {
			_ = tx.Rollback()
		}
	}()

	if err := fn(tx); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("db: commit tx: %w", err)
	}
	selesai = true
	return nil
}
