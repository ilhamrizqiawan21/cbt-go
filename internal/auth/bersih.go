package auth

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"
)

const (
	// JedaBersihSesi adalah selang pembersihan berkala baris sesi_login kedaluwarsa.
	JedaBersihSesi = time.Hour
	// BatasHapusSesi adalah jumlah maksimum baris per batch DELETE agar tidak mengunci tabel lama.
	BatasHapusSesi = 1000
)

// BersihkanSesi menghapus baris sesi_login dengan kedaluwarsa < NOW() (jam DB) dalam batch
// DELETE ... LIMIT BatasHapusSesi berulang sampai RowsAffected < BatasHapusSesi. Mengembalikan total terhapus.
func BersihkanSesi(ctx context.Context, conn *sql.DB) (int64, error) {
	var total int64
	for {
		res, err := conn.ExecContext(ctx,
			`DELETE FROM sesi_login WHERE kedaluwarsa < NOW() LIMIT ?`,
			BatasHapusSesi,
		)
		if err != nil {
			return total, fmt.Errorf("auth: bersihkan sesi: %w", err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return total, fmt.Errorf("auth: baris terhapus sesi: %w", err)
		}
		total += n
		if n < BatasHapusSesi {
			break
		}
	}
	return total, nil
}

// JalankanPembersihSesi memanggil BersihkanSesi sekali saat mulai, lalu setiap `jeda` (time.Ticker),
// sampai ctx selesai. Error dicatat log level warn dan job tetap jalan. Jumlah terhapus > 0 dicatat level info.
func JalankanPembersihSesi(ctx context.Context, conn *sql.DB, jeda time.Duration, log *slog.Logger) {
	if log == nil {
		log = slog.Default()
	}

	bersihkanSekali := func() {
		n, err := BersihkanSesi(ctx, conn)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Warn("bersihkan sesi kedaluwarsa gagal", "err", err)
			return
		}
		if n > 0 {
			log.Info("sesi kedaluwarsa dibersihkan", "jumlah", n)
		}
	}

	bersihkanSekali()

	ticker := time.NewTicker(jeda)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			bersihkanSekali()
		}
	}
}
