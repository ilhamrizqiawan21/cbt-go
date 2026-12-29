package sesi

// File ini KONTRAK RT-01 (Claude, G-066): bacaan monitor pengawas. Implementasi di
// monitor.go oleh eksekutor (RT-02), test-first. Jangan ubah file ini.
//
// G-066: v1 TANPA WebSocket/SSE. Pembaruan status lewat polling HTTP:
//   - Siswa: POST /api/sesi/{id}/jawaban tiap JedaSinkronKlien (batch kosong boleh,
//     G-054 aturan 1) mengembalikan Info, jadi kunci, buka kunci, tambah waktu, dan
//     paksa selesai terlihat paling lambat satu jeda. Saat terkunci (Sinkron menolak
//     dengan ErrSesiTidakAktif) klien memanggil Muat tiap JedaSinkronKlien.
//   - Pengawas: GET /api/ujian/{id}/monitor tiap JedaMonitorKlien (Monitor di bawah).
// Database tetap satu-satunya sumber keadaan; restart server tidak kehilangan apa pun.

import (
	"fmt"
	"time"

	"cbt-go/internal/galat"
)

// ErrUjianTidakAda: ujian untuk Monitor tidak ada (404).
var ErrUjianTidakAda = fmt.Errorf("sesi: ujian tidak ada: %w", galat.ErrTidakDitemukan)

const (
	// JedaSinkronKlien: jarak maksimum antar sinkron siswa (juga jarak cek status).
	JedaSinkronKlien = 5 * time.Second
	// JedaMonitorKlien: jarak polling halaman monitor (PRD T4: jeda < 3 detik).
	JedaMonitorKlien = 2 * time.Second
	// BatasPutus: jeda antar detak yang dihitung sebagai putus (3*JedaDetak, sama dengan batas Online).
	BatasPutus = 3 * JedaDetak
	// MaksBarisMonitor: batas peserta satu ujian di Monitor. Lebih -> ErrInputTidakSah
	// (ujian sebesar itu di luar target 450 siswa; jangan dipotong diam-diam).
	MaksBarisMonitor = 1000
)

// BarisMonitor adalah satu peserta ujian: siswa aktif di kelas yang ditugaskan
// (ujian_kelas), DITAMBAH siswa yang sudah punya sesi pada ujian itu walau kelasnya
// berubah atau ia dinonaktifkan sesudah mulai (jawabannya tetap harus terlihat).
type BarisMonitor struct {
	SiswaID      uint64 `json:"siswa_id"`
	NIS          string `json:"nis"`
	NomorPeserta string `json:"nomor_peserta"`
	Nama         string `json:"nama"`
	Kelas        string `json:"kelas"` // kelas.nama saat ini
	// SesiID 0 dan Status "belum_mulai" bila belum ada baris sesi_ujian.
	SesiID      uint64      `json:"sesi_id"`
	Status      Status      `json:"status"`
	CaraSelesai CaraSelesai `json:"cara_selesai,omitempty"`
	Perangkat   string      `json:"perangkat"` // sesi_ujian.device_type: "hp" | "laptop" | ""
	Dijawab     int         `json:"dijawab"`   // baris jawaban dengan isi bukan JSON null
	SisaDetik   int64       `json:"sisa_detik"`
	// Pelanggaran dihitung seperti Info: hanya sesudah buka_kunci terakhir.
	Pelanggaran int `json:"pelanggaran"`
	// Online: status sedang_ujian/keluar_paksa DAN terakhir_aktif > NOW() - 3*JedaDetak
	// (45 detik). Bukan 2*: Detak menulis paling sering sekali per JedaDetak dan klien
	// berdetak tiap JedaDetak, jadi umur terakhir_aktif bisa mencapai 2*JedaDetak
	// pada siswa yang sehat (HO-166, PW-01).
	Online bool `json:"online"`
	// DetikTakAktif: TIMESTAMPDIFF(SECOND, terakhir_aktif, NOW()); -1 bila NULL.
	// UI memakai ini untuk "offline > 2 menit" (perlu tindakan).
	DetikTakAktif int64 `json:"detik_tak_aktif"`
	// Jejak kumulatif (HO pindah perangkat): berapa kali ujian dipindah ke perangkat lain,
	// berapa kali detak putus lebih dari BatasPutus, dan putus terlama dalam detik.
	PindahPerangkat   int   `json:"pindah_perangkat"`
	PutusJumlah       int   `json:"putus_jumlah"`
	PutusTerlamaDetik int64 `json:"putus_terlama_detik"`
}

// Monitor adalah respons GET /api/ujian/{id}/monitor.
type Monitor struct {
	UjianID          uint64         `json:"ujian_id"`
	Judul            string         `json:"judul"`
	TokenUjian       string         `json:"token_ujian"` // "" bila tanpa token; hanya untuk staf
	JumlahSoal       int            `json:"jumlah_soal"`
	BatasPelanggaran int            `json:"batas_pelanggaran"`
	Kini             time.Time      `json:"kini"`    // NOW() database, untuk teks "diperbarui pukul"
	Selesai          time.Time      `json:"selesai"` // ujian.selesai (PW-01: hitung mundur "Ujian ditutup dalam")
	Baris            []BarisMonitor `json:"baris"`
}

// Kontrak (method *LayananDB, diimplementasikan eksekutor di monitor.go):
//
//	// Monitor membaca keadaan semua peserta satu ujian untuk pengawas.
//	func (l *LayananDB) Monitor(ctx context.Context, oleh auth.Pelaku, ujianID uint64) (Monitor, error)
//
// Aturan:
//  1. ujianID 0 -> ErrInputTidakSah tanpa statement.
//  2. akses.BolehKelolaUjian(ctx, oleh, ujianID) SEBELUM query data (guru di luar
//     mapelnya -> galat akses apa adanya, 403). Kueri kepala tanpa baris ->
//     ErrUjianTidakAda (404). Admin pada ujian tidak ada juga 404, bukan 500.
//  3. Baca-saja, TANPA transaksi dan tanpa kunci. Jumlah statement TETAP (tidak
//     bergantung jumlah peserta): 1 untuk kepala ujian (judul, token, batas,
//     jumlah soal lewat subquery, NOW(), u.selesai) + 1 untuk semua baris. Tes memakai
//     testdb.BaruHitung: 1 vs 300 peserta -> jumlah sama (konstanta bernama).
//  4. Kueri baris: peserta = UNION dua himpunan di atas (tanpa duplikat), LEFT JOIN
//     sesi_ujian, agregat jawaban (COUNT isi <> JSON null per sesi) dan pelanggaran
//     sesudah buka_kunci terakhir lewat subquery/derived table ber-GROUP BY, BUKAN
//     subquery berkorelasi per baris bila EXPLAIN menunjukkan scan berulang.
//     SisaDetik, Online, DetikTakAktif dihitung di SQL terhadap NOW().
//     Sesi selesai: SisaDetik 0, Online false.
//  5. Urutan: kelas.nama, siswa.nama, siswa.id. Pengurutan "perlu tindakan" milik UI.
//  6. LIMIT MaksBarisMonitor+1; lebih dari MaksBarisMonitor -> ErrInputTidakSah.
//  7. Tanpa log_aktivitas (baca-saja). Tanpa PIN/device_token di hasil.
