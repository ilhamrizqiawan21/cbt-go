package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"

	"cbt-go/internal/perangkat"
)

const batasBerhenti = 15 * time.Second

// Batas waktu koneksi, terutama untuk pemasangan LAN tanpa reverse proxy. Body terbesar 10 MiB
// (httpx.MaksBodyMultipart): 2 menit cukup untuk unggahan di jaringan sekolah yang lambat.
// WriteTimeout sengaja tidak dipasang agar unduhan besar (APK, cadangan) tidak terputus.
const (
	batasBacaHeader = 5 * time.Second
	batasBaca       = 2 * time.Minute
	batasMenganggur = 2 * time.Minute
)

func serverBaru(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: batasBacaHeader,
		ReadTimeout:       batasBaca,
		IdleTimeout:       batasMenganggur,
	}
}

// buatServer menyiapkan server alamat biasa dan, bila addrLaptop diisi, alamat khusus laptop
// (G-135). Keduanya memakai handler yang sama; yang kedua menandai permintaannya.
func buatServer(addr, addrLaptop string, h http.Handler) []*http.Server {
	srvs := []*http.Server{serverBaru(addr, h)}
	if addrLaptop != "" {
		srvs = append(srvs, serverBaru(addrLaptop, perangkat.TandaiAlamatLaptop(h)))
	}
	return srvs
}

// layani membuka semua alamat sebelum melayani satu pun, lalu berjalan sampai ctx selesai
// atau salah satu server gagal; semua server dihentikan bersama.
func layani(ctx context.Context, log *slog.Logger, srvs []*http.Server) error {
	pendengar := make([]net.Listener, 0, len(srvs))
	for _, srv := range srvs {
		l, err := net.Listen("tcp", srv.Addr)
		if err != nil {
			for _, p := range pendengar {
				p.Close()
			}
			return err
		}
		pendengar = append(pendengar, l)
	}

	errc := make(chan error, len(srvs))
	for i, srv := range srvs {
		log.Info("server mulai", "addr", srv.Addr, "versi", versi, "khusus_laptop", i > 0)
		go func() { errc <- srv.Serve(pendengar[i]) }()
	}

	var gagal error
	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			gagal = err
		}
	case <-ctx.Done():
	}

	henti, cancel := context.WithTimeout(context.Background(), batasBerhenti)
	defer cancel()
	hasil := make(chan error, len(srvs))
	for _, srv := range srvs {
		go func() { hasil <- srv.Shutdown(henti) }()
	}
	for range srvs {
		gagal = errors.Join(gagal, <-hasil)
	}
	return gagal
}
