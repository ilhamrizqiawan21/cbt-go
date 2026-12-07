// Package galat mendefinisikan error domain bersama agar paket domain tidak mengimpor httpx.
package galat

import "errors"

var (
	ErrTidakDitemukan = errors.New("tidak ditemukan")
	ErrTerlarang      = errors.New("terlarang")
	ErrTidakValid     = errors.New("tidak valid")
	ErrKonflik        = errors.New("konflik")
	ErrSesiTidakAktif = errors.New("sesi tidak aktif")
	ErrTokenLama      = errors.New("token perangkat lama")
	ErrTerlaluBanyak  = errors.New("terlalu banyak percobaan") // 429 (UJ-06, G-044)
)
