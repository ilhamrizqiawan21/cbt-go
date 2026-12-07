// Package akses memegang otorisasi domain: siapa boleh mengelola mapel, ujian,
// soal, dan nilai.
//
// File ini adalah KONTRAK dari perancang (Claude, AU-05). Implementasi di
// akses.go sesuai docs/tiket/AU-05.md.
package akses

import (
	"fmt"

	"cbt-go/internal/galat"
)

// ErrTidakBerwenang: pelaku login tetapi tidak berhak atas objek ini (403).
// Guru yang meminta objek mapel lain menerima error ini, bukan 404, kecuali
// handler memilih menyembunyikan keberadaan objek (ditulis di tiket fitur).
var ErrTidakBerwenang = fmt.Errorf("akses: tidak berwenang: %w", galat.ErrTerlarang)
