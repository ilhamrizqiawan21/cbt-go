package main

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"

	"cbt-go/internal/perangkat"
)

func alamatKosong(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

func isiAlamat(t *testing.T, addr string) string {
	t.Helper()
	var galat error
	for range 50 {
		resp, err := http.Get("http://" + addr + "/")
		if err == nil {
			defer resp.Body.Close()
			b, _ := io.ReadAll(resp.Body)
			return string(b)
		}
		galat = err
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("%s tidak menjawab: %v", addr, galat)
	return ""
}

func TestLayani_DuaAlamat(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if perangkat.LaptopSekolah(r.Context(), perangkat.Laptop, "") {
			_, _ = io.WriteString(w, "laptop")
			return
		}
		_, _ = io.WriteString(w, "biasa")
	})
	biasa, laptop := alamatKosong(t), alamatKosong(t)
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	selesai := make(chan error, 1)
	go func() { selesai <- layani(ctx, log, buatServer(biasa, laptop, h)) }()

	if got := isiAlamat(t, biasa); got != "biasa" {
		t.Fatalf("alamat biasa: %q", got)
	}
	if got := isiAlamat(t, laptop); got != "laptop" {
		t.Fatalf("alamat laptop: %q", got)
	}
	stop()
	select {
	case err := <-selesai:
		if err != nil {
			t.Fatalf("berhenti dengan galat: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("server tidak berhenti")
	}
	if c, err := net.DialTimeout("tcp", laptop, time.Second); err == nil {
		c.Close()
		t.Fatal("alamat laptop masih terbuka setelah berhenti")
	}
}

func TestLayani_TanpaAlamatLaptop(t *testing.T) {
	if n := len(buatServer(":8080", "", http.NotFoundHandler())); n != 1 {
		t.Fatalf("jumlah server %d, mau 1", n)
	}
}

func TestLayani_AlamatTerpakai(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	biasa := alamatKosong(t)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := layani(context.Background(), log, buatServer(biasa, l.Addr().String(), http.NotFoundHandler())); err == nil {
		t.Fatal("harus gagal bila alamat laptop sudah dipakai")
	}
	if c, err := net.DialTimeout("tcp", biasa, time.Second); err == nil {
		c.Close()
		t.Fatal("alamat biasa tetap terbuka padahal server gagal start")
	}
}

func TestBuatServer_BatasWaktu(t *testing.T) {
	for _, srv := range buatServer(":8080", ":8081", http.NotFoundHandler()) {
		if srv.ReadHeaderTimeout <= 0 || srv.ReadTimeout <= 0 || srv.IdleTimeout <= 0 {
			t.Fatalf("%s tanpa batas waktu: header=%v baca=%v anggur=%v", srv.Addr, srv.ReadHeaderTimeout, srv.ReadTimeout, srv.IdleTimeout)
		}
		if srv.WriteTimeout != 0 {
			t.Fatalf("%s: WriteTimeout memutus unduhan besar", srv.Addr)
		}
	}
}
