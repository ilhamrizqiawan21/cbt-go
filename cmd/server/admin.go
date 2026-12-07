package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"golang.org/x/term"

	"cbt-go/internal/auth"
	"cbt-go/internal/config"
	"cbt-go/internal/db"
)

// PembacaSandi memisahkan IO pembacaan kata sandi dari logika CLI agar mudah diuji.
type PembacaSandi func(prompt string) (string, error)

func runAdmin(args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	conn, err := db.Open(ctx, cfg.DatabaseDSN)
	if err != nil {
		return err
	}
	defer conn.Close()

	if err := db.CekZonaWaktu(ctx, conn); err != nil {
		return err
	}

	if cfg.AutoMigrate {
		if err := db.Migrate(ctx, conn); err != nil {
			return err
		}
	}

	return jalankanAdmin(ctx, args, conn, bacaSandiTerminal, os.Stdout)
}

func jalankanAdmin(ctx context.Context, args []string, conn *sql.DB, baca PembacaSandi, out io.Writer) error {
	if len(args) == 0 || args[0] != "buat" {
		return errors.New("subperintah admin tidak dikenal (gunakan: admin buat --username <username>)")
	}

	fs := flag.NewFlagSet("admin buat", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	username := fs.String("username", "", "username admin")
	nama := fs.String("nama", "", "nama lengkap admin (opsional)")
	if err := fs.Parse(args[1:]); err != nil {
		return fmt.Errorf("argumen tidak sah: %w", err)
	}

	uname := strings.TrimSpace(*username)
	if uname == "" {
		return errors.New("flag --username wajib diisi")
	}

	sandi1, err := baca("Kata sandi: ")
	if err != nil {
		return fmt.Errorf("baca kata sandi: %w", err)
	}
	sandi2, err := baca("Ulangi kata sandi: ")
	if err != nil {
		return fmt.Errorf("baca ulang kata sandi: %w", err)
	}
	if sandi1 != sandi2 {
		return errors.New("kata sandi tidak sama")
	}

	id, err := auth.BuatAdmin(ctx, conn, auth.AdminBaru{
		Username: uname,
		Nama:     *nama,
		Password: sandi1,
	})
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(out, "Admin %s dibuat (id %d).\n", uname, id)
	return err
}

func bacaSandiTerminal(prompt string) (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return "", errors.New("stdin bukan terminal interaktif")
	}
	fmt.Fprint(os.Stderr, prompt)
	b, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
