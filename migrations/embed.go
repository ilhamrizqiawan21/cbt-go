// Package migrations menyimpan file SQL migrasi. Jangan ubah file yang sudah
// dijalankan di server; tambahkan file baru bernomor berikutnya.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
