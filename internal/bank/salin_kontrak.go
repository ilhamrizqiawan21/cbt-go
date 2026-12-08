package bank

// File ini KONTRAK BS-06a dari perancang (Claude, G-051). Implementasi di salin.go
// oleh eksekutor, test-first. Jangan ubah file ini.

import (
	"fmt"

	"cbt-go/internal/galat"
)

// ErrSalinBedaMapel: ujian asal dan tujuan tidak satu mapel (TODO BS-06). 400.
var ErrSalinBedaMapel = fmt.Errorf("bank: salin soal hanya antarujian satu mapel: %w", galat.ErrTidakValid)

// Kontrak fungsi (diimplementasikan eksekutor di salin.go):
//
//	// Salin menyalin soal terpilih dari ujian asal ke akhir ujian tujuan dalam satu
//	// transaksi dan mengembalikan salinan baru, urut menurut urutan di tujuan.
//	func (l *LayananSoal) Salin(ctx context.Context, p auth.Pelaku, asalID, tujuanID uint64, soalID []uint64) ([]Soal, error)
//
// Aturan (urutan cek = urutan galat):
//  1. Masukan: asalID != tujuanID; 1 <= len(soalID) <= MaksSoalPerUjian; tanpa
//     duplikat -> selain itu ErrInputSoal.
//  2. Akses: l.akses.BolehKelolaUjian untuk asal DAN tujuan.
//  3. Satu query `SELECT id, mapel_id FROM ujian WHERE id IN (?, ?)`: salah satu
//     tidak ada -> ErrSoalTidakAda; mapel beda -> ErrSalinBedaMapel.
//  4. db.DalamTx:
//     a. kunciUjianDanCekBerjalan(tujuan) (FOR UPDATE + 409 ErrSoalTerkunci, BS-07).
//     Ujian asal TIDAK dikunci dan boleh sedang berjalan (hanya dibaca).
//     b. Satu query soal asal `WHERE ujian_id = asal AND id IN (...) ORDER BY urutan`;
//     jumlah baris != len(soalID) -> ErrInputSoal ("soal bukan milik ujian asal").
//     c. COUNT + MAX(urutan) tujuan; jumlah + len > MaksSoalPerUjian -> ErrInputSoal.
//     d. SATU INSERT banyak baris (maks MaksSoalPerUjian baris), urutan MAX+1..
//     mengikuti urutan asal. Semua kolom disalin apa adanya: tipe, pertanyaan,
//     arah_teks, gambar (path sama, berkas tidak digandakan, G-051), opsi, kunci, bobot.
//     e. Ambil ID baru dengan `SELECT ... FROM soal WHERE ujian_id = tujuan AND
//     urutan > MAX lama ORDER BY urutan` (jangan menurunkan ID dari LastInsertId).
//     f. SATU audit.Catat: Aksi AksiSoalSalin, Objek "ujian", ObjekID tujuan,
//     Detail {"asal_id": asal, "jumlah": n}. Tanpa pertanyaan/kunci.
//  5. Tidak ada query di dalam loop. Jumlah query tetap, tidak bergantung len(soalID).
