// Package db membuka koneksi MySQL dan menjalankan migrasi SQL ter-embed.
package db

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"cbt-go/migrations"
)

// Open membuka pool koneksi. DSN wajib memuat parseTime=true&loc=Asia%2FJakarta.
func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	conn, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("buka db: %w", err)
	}
	return aturPool(ctx, conn)
}

// OpenConnector membuka pool dari konektor dengan pengaturan yang sama dengan Open.
func OpenConnector(ctx context.Context, c driver.Connector) (*sql.DB, error) {
	return aturPool(ctx, sql.OpenDB(c))
}

func aturPool(ctx context.Context, conn *sql.DB) (*sql.DB, error) {
	conn.SetMaxOpenConns(50)
	conn.SetMaxIdleConns(25)
	conn.SetConnMaxLifetime(30 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := conn.PingContext(pingCtx); err != nil {
		conn.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}
	return conn, nil
}

// Migrate menjalankan file migrations/*.sql yang belum tercatat, berurutan.
// Satu file = satu migrasi. Pernyataan dipisah dengan baris "-- +statement".
func Migrate(ctx context.Context, conn *sql.DB) error {
	if _, err := conn.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		versi VARCHAR(100) PRIMARY KEY,
		dijalankan_pada DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`); err != nil {
		return fmt.Errorf("tabel schema_migrations: %w", err)
	}

	names, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil {
		return err
	}
	sort.Strings(names)

	for _, name := range names {
		var ada int
		err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE versi = ?`, name).Scan(&ada)
		if err != nil {
			return fmt.Errorf("cek migrasi %s: %w", name, err)
		}
		if ada > 0 {
			continue
		}
		body, err := fs.ReadFile(migrations.FS, name)
		if err != nil {
			return err
		}
		// DDL MySQL melakukan commit implisit, jadi tidak dibungkus transaksi.
		for _, stmt := range SplitStatements(string(body)) {
			if _, err := conn.ExecContext(ctx, stmt); err != nil {
				return fmt.Errorf("migrasi %s: %w", name, err)
			}
		}
		if _, err := conn.ExecContext(ctx, `INSERT INTO schema_migrations (versi) VALUES (?)`, name); err != nil {
			return fmt.Errorf("catat migrasi %s: %w", name, err)
		}
	}
	return nil
}

// SplitStatements memecah isi file migrasi pada penanda "-- +statement".
func SplitStatements(body string) []string {
	var out []string
	for _, part := range strings.Split(body, "-- +statement") {
		if s := strings.TrimSpace(part); s != "" {
			out = append(out, s)
		}
	}
	return out
}
