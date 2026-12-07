package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/testdb"
)

func TestJalankanAdmin_SandiTidakSama(t *testing.T) {
	conn := testdb.Baru(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	panggilan := 0
	baca := func(prompt string) (string, error) {
		panggilan++
		if panggilan == 1 {
			return "sandi-pertama-12", nil
		}
		return "sandi-berbeda-12", nil
	}

	var out bytes.Buffer
	err := jalankanAdmin(ctx, []string{"buat", "--username", "admin1"}, conn, baca, &out)
	if err == nil || !strings.Contains(err.Error(), "kata sandi tidak sama") {
		t.Fatalf("err = %v, harap mengandung %q", err, "kata sandi tidak sama")
	}

	var jumlah int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM pengguna`).Scan(&jumlah); err != nil {
		t.Fatalf("hitung pengguna: %v", err)
	}
	if jumlah != 0 {
		t.Fatalf("jumlah pengguna = %d, harap 0", jumlah)
	}
}

func TestJalankanAdmin_TanpaUsername(t *testing.T) {
	baca := func(prompt string) (string, error) {
		return "sandi-tidak-dipakai", nil
	}
	var out bytes.Buffer
	err := jalankanAdmin(context.Background(), []string{"buat"}, nil, baca, &out)
	if err == nil {
		t.Fatal("jalankanAdmin tanpa --username seharusnya gagal")
	}
}

func TestJalankanAdmin_SubperintahTakDikenal(t *testing.T) {
	baca := func(prompt string) (string, error) {
		return "sandi-tidak-dipakai", nil
	}
	var out bytes.Buffer
	err := jalankanAdmin(context.Background(), []string{"hapus"}, nil, baca, &out)
	if err == nil {
		t.Fatal("jalankanAdmin subperintah tak dikenal seharusnya gagal")
	}
}
