// Package galat mendefinisikan error domain bersama agar paket domain tidak mengimpor httpx.
package galat

import (
	"errors"
	"fmt"
)

var (
	ErrTidakDitemukan = errors.New("tidak ditemukan")
	ErrTerlarang      = errors.New("terlarang")
	ErrTidakValid     = errors.New("tidak valid")
	ErrKonflik        = errors.New("konflik")
	ErrSesiTidakAktif = errors.New("sesi tidak aktif")
	ErrTokenLama      = errors.New("token perangkat lama")
	ErrTerlaluBanyak  = errors.New("terlalu banyak percobaan") // 429 (UJ-06, G-044)
)

// Sentinel turunan (G-062): tetap errors.Is terhadap induknya (403/409), tetapi
// httpx memberi kode sendiri agar klien ujian bisa membedakan layar yang ditampilkan.
// httpx.petaGalatDomain WAJIB mencocokkan keduanya SEBELUM ErrTerlarang/ErrKonflik.
var (
	ErrWaktuHabis   = fmt.Errorf("waktu ujian habis: %w", ErrTerlarang) // 403, kode waktu_habis
	ErrSudahSelesai = fmt.Errorf("ujian sudah selesai: %w", ErrKonflik) // 409, kode sudah_selesai
)
