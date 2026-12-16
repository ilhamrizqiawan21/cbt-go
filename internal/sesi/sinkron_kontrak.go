package sesi

// File ini KONTRAK JW-01 dari perancang (Claude, G-054). Implementasi di sinkron.go
// oleh eksekutor (JW-02), test-first. Jangan ubah file ini.

import (
	"encoding/json"
	"fmt"
	"time"

	"cbt-go/internal/galat"
)

// Batas sinkron jawaban (JW-04, bagian domain). Batas body 256 KB ada di handler (AU-12).
const (
	MaksItemSinkron = 100       // lebih dari ini -> ErrInputTidakSah, batch ditolak utuh
	MaksIsiJawaban  = 30 * 1024 // byte JSON mentah per item; lebih -> item AckTidakSah
)

// MasaTenggangSinkron: batch yang tiba tepat pada atau sesudah batas_waktu ditolak (tanpa tenggang), supaya
// siswa tidak punya tambahan waktu berpikir di luar durasi ujian (keputusan pemilik; sebelumnya
// 30 detik, G-054/G-057). Dibandingkan di SQL dengan NOW() DB lewat parameter:
// NOW() < batas_waktu + INTERVAL ? SECOND (int(MasaTenggangSinkron.Seconds())).
const MasaTenggangSinkron time.Duration = 0

// ErrWaktuHabis: NOW() mencapai batas_waktu. Sesi tetap
// sedang_ujian sampai Selesai/autofinalize (SE-05); hanya penyimpanan yang ditolak. 403.
var ErrWaktuHabis = fmt.Errorf("sesi: %w", galat.ErrWaktuHabis) // 403 waktu_habis (G-062)

// ItemJawaban adalah satu jawaban dari antrean klien.
// Isi: pg `"B"`, menjodohkan `{"k1":"n3"}` (boleh sebagian), `null` = kosongkan.
// Field isi yang tidak dikirim sama sekali (RawMessage kosong) = tidak sah.
// Versi naik per soal di klien, mulai 1; klien melanjutkan dari
// max(versi lokal, SoalSesi.Versi dari Muat) + 1 agar ganti perangkat tidak basi.
type ItemJawaban struct {
	SoalID uint64          `json:"soal_id"`
	Isi    json.RawMessage `json:"isi"`
	Versi  uint32          `json:"versi"`
}

// StatusAck per item. Klien mengirim ulang AckKonflik dengan versi berikutnya,
// menghapus ACK lainnya dari antrean, dan menampilkan peringatan untuk AckTidakSah.
type StatusAck string

const (
	AckOK       StatusAck = "ok"        // tersimpan, atau versi dan isi sama dengan yang tersimpan
	AckKonflik  StatusAck = "konflik"   // versi sama, isi berbeda; belum ditulis
	AckBasi     StatusAck = "basi"      // versi lebih kecil dari yang tersimpan; tidak ditulis
	AckTidakSah StatusAck = "tidak_sah" // gagal validasi item; tidak ditulis
)

// Ack untuk satu item masukan; urutan dan jumlah sama dengan masukan.
// Versi = versi yang dikirim klien (bukan versi tersimpan).
type Ack struct {
	SoalID uint64    `json:"soal_id"`
	Versi  uint32    `json:"versi"`
	Status StatusAck `json:"status"`
}

// HasilSinkron: Info dibaca di transaksi yang sama sesudah penulisan, untuk
// menyinkronkan timer klien (sisa_detik) di setiap sinkron.
type HasilSinkron struct {
	Ack  []Ack `json:"ack"`
	Sesi Info  `json:"sesi"`
}

// Kontrak method (diimplementasikan eksekutor di sinkron.go, sudah tercantum di
// interface Layanan):
//
//	Sinkron(ctx context.Context, p Perangkat, sesiID uint64, item []ItemJawaban) (HasilSinkron, error)
//
// Aturan (urutan cek = urutan galat):
//  1. Tanpa DB: p.DeviceHash "" atau len(item) > MaksItemSinkron -> ErrInputTidakSah.
//     len(item) == 0 sah: tidak menulis apa pun, mengembalikan Ack [] dan Info (sinkron timer).
//  2. db.DalamTx. Query pertama mengunci baris sesi:
//     `SELECT siswa_id, status, device_token, NOW() < batas_waktu + INTERVAL ? SECOND
//     FROM sesi_ujian WHERE id = ? FOR UPDATE`.
//     FOR UPDATE (bukan FOR SHARE) menyerikan semua Sinkron satu sesi, sehingga tidak ada
//     gap lock/deadlock antar batch paralel, dan Selesai (yang juga FOR UPDATE baris sesi,
//     G-047) menunggu batch commit: jawaban yang ber-ACK selalu ikut dinilai.
//     Urutan cek sama dengan Muat: tidak ada / siswa lain -> ErrSesiTidakAda; device beda
//     atau NULL -> ErrTokenLama; selesai -> ErrSudahSelesai; belum_mulai atau keluar_paksa
//     -> ErrSesiTidakAktif; lewat grace -> ErrWaktuHabis. Semua menolak batch utuh.
//  3. Validasi per item TANPA DB, menghasilkan AckTidakSah tanpa menggagalkan item lain:
//     SoalID 0, Versi 0, Isi kosong (len 0), len(Isi) > MaksIsiJawaban, Isi bukan JSON sah.
//  4. SATU query soal: `SELECT id, tipe, opsi FROM soal WHERE ujian_id = <ujian sesi>
//     AND id IN (...)` untuk SoalID unik yang lolos langkah 3. Tidak ada di hasil (soal
//     ujian lain / tidak ada) -> AckTidakSah. Lalu bank.ValidasiJawaban(tipe, opsi, isi)
//     (satu jalur validasi; essay_kertas hanya menerima null) gagal -> AckTidakSah.
//     Kolom kunci/bobot TIDAK dipilih.
//  5. Duplikat SoalID dalam satu batch (di antara item yang lolos 3-4): yang dipakai versi
//     terbesar, seri = kemunculan pertama; sisanya AckBasi.
//  6. SATU query jawaban tersimpan: `SELECT soal_id, versi, isi FROM jawaban WHERE sesi_id = ?
//     AND soal_id IN (...)` (baca biasa; aman karena baris sesi sudah dikunci).
//     Versi < tersimpan -> AckBasi; == -> AckOK jika isi sama atau AckKonflik jika isi berbeda; > atau belum ada -> ditulis.
//  7. SATU INSERT banyak baris untuk item yang ditulis, URUT soal_id naik:
//     `INSERT INTO jawaban (sesi_id, soal_id, isi, versi) VALUES ... AS baru
//     ON DUPLICATE KEY UPDATE isi = IF(baru.versi > jawaban.versi, baru.isi, jawaban.isi),
//     versi = GREATEST(jawaban.versi, baru.versi)`. Penjaga versi tetap ada di SQL
//     (pertahanan berlapis) dan `isi` WAJIB ditulis sebelum `versi` (MySQL mengevaluasi
//     dari kiri). Sintaks alias baris MySQL 8.0.19+, bukan VALUES() yang usang. Tidak ada
//     tulis -> INSERT dilewati.
//  8. bacaInfo(ctx, tx, sesiID) untuk HasilSinkron.Sesi.
//  9. Tidak ada query di dalam loop. Query 4, 6, 7 dilewati bila daftar masukannya kosong.
//     Jumlah statement tidak bergantung len(item): batch yang semua itemnya ditulis = 5
//     (kunci, soal, versi, insert, info); batch kosong = 2 (kunci, info). Sinkron TIDAK
//     memperbarui terakhir_aktif (itu Detak) dan TIDAK menulis log_aktivitas.
