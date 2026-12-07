// Package perangkat menentukan skema ujian (hp atau laptop) dari User-Agent (AU-07, G-024, G-046).
//
// Server yang memutuskan, bukan klaim klien (temuan A7). User-Agent bisa dipalsukan,
// jadi ini hanya penghalang ringan. Bila ragu, hasilnya Laptop karena skema laptop
// lebih ketat (layar penuh wajib).
package perangkat

// Nilai sama persis dengan ENUM sesi_ujian.device_type.
const (
	HP     = "hp"
	Laptop = "laptop"
)

// Kontrak fungsi (diimplementasikan di jenis.go, tiket AU-07):
//
//	func Jenis(userAgent string) string
//
// Mengembalikan HP bila userAgent memuat salah satu penanda seluler (tidak peka huruf
// besar/kecil): "android", "iphone", "ipad", "ipod". Selain itu Laptop, termasuk
// string kosong. Tidak pernah mengembalikan nilai lain. Fungsi murni, tanpa I/O.
