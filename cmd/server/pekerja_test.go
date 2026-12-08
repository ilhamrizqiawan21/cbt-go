package main

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"cbt-go/internal/testdb"
)

func TestMulaiPekerja_BerhentiRapi(t *testing.T) {
	conn := testdb.Baru(t)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	ctx, cancel := context.WithCancel(context.Background())
	tunggu := mulaiPekerja(ctx, conn, log)

	selesai := make(chan struct{})
	go func() {
		tunggu()
		close(selesai)
	}()

	// Sebelum ctx dibatalkan, tunggu() tidak boleh langsung kembali.
	select {
	case <-selesai:
		t.Fatal("tunggu() kembali sebelum ctx dibatalkan")
	case <-time.After(100 * time.Millisecond):
	}

	cancel()
	select {
	case <-selesai:
	case <-time.After(2 * time.Second):
		t.Fatal("tunggu() tidak kembali dalam 2 detik sesudah cancel")
	}
}
