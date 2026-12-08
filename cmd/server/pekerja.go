package main

import (
	"context"
	"database/sql"
	"log/slog"
	"sync"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/sesi"
)

// mulaiPekerja menjalankan semua pekerja latar dengan ctx milik server dan
// mengembalikan tunggu, yang memblokir sampai semua pekerja kembali.
func mulaiPekerja(ctx context.Context, conn *sql.DB, log *slog.Logger) (tunggu func()) {
	var wg sync.WaitGroup
	wg.Go(func() {
		auth.JalankanPembersihSesi(ctx, conn, auth.JedaBersihSesi, log)
	})
	layananSesi := sesi.BaruLayananDB(conn, akses.Baru(conn))
	wg.Go(func() {
		sesi.JalankanAutofinalize(ctx, layananSesi, sesi.JedaAutofinalize, sesi.BatchAutofinalize, log, nil)
	})
	return wg.Wait
}
