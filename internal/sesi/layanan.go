package sesi

// File ini adalah KONTRAK SE-01 dari perancang (Claude). Implementasi per method
// dikerjakan eksekutor sesuai tiket SE-02..SE-10, test-first.

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/galat"
)

// Error domain sesi. Masing-masing membungkus sentinel galat sehingga
// httpx.TulisGalatDomain memetakan status HTTP tanpa kode tambahan di handler.
// ErrSesiTidakAktif dan ErrTokenLama ada di pelanggaran.go. ErrTidakBerwenang
// berasal dari akses.ErrTidakBerwenang (AU-05).
var (
	ErrSesiTidakAda    = fmt.Errorf("sesi: sesi tidak ada: %w", galat.ErrTidakDitemukan)                 // 404, juga bila milik siswa lain
	ErrBukanPeserta    = fmt.Errorf("sesi: siswa tidak terdaftar di ujian: %w", galat.ErrTidakDitemukan) // 404
	ErrDiLuarJadwal    = fmt.Errorf("sesi: di luar jadwal ujian: %w", galat.ErrTerlarang)                // 403
	ErrTokenUjianSalah = fmt.Errorf("sesi: token ujian salah: %w", galat.ErrTerlarang)                   // 403; pembatasan percobaan di UJ-06
	ErrBelumAdaSoal    = fmt.Errorf("sesi: ujian belum punya soal: %w", galat.ErrKonflik)                // 409, SE-11
	ErrSudahSelesai    = fmt.Errorf("sesi: %w", galat.ErrSudahSelesai)                                   // 409 sudah_selesai (G-062)
	ErrInputTidakSah   = fmt.Errorf("sesi: input tidak sah: %w", galat.ErrTidakValid)                    // 400
	ErrTidakTerkunci   = fmt.Errorf("sesi: sesi tidak sedang terkunci: %w", galat.ErrKonflik)            // 409, SE-06
)

// MaksAlasanBukaKunci: panjang alasan buka kunci dalam karakter (rune), sesuai
// buka_kunci.alasan VARCHAR(255) utf8mb4 (SE-06).
const MaksAlasanBukaKunci = 255

// Pembatasan token ujian salah (UJ-06, G-044). Dihitung per pasangan (siswa, ujian)
// di memori proses: MaksSalahToken kegagalan dalam JedaSalahToken sejak kegagalan
// pertama mengunci pasangan itu selama JedaSalahToken sejak kegagalan terakhir.
// Selama terkunci Mulai ditolak ErrTerlaluBanyakPercobaan tanpa menyentuh DB.
// Galat yang dikembalikan membawa sisa jeda (GalatTunggu di mulai_terbatas.go) agar
// handler bisa mengisi header Retry-After.
var ErrTerlaluBanyakPercobaan = fmt.Errorf("sesi: terlalu banyak token ujian salah: %w", galat.ErrTerlaluBanyak) // 429

const (
	MaksSalahToken = 5
	JedaSalahToken = time.Minute
)

// Batas tambah waktu per panggilan (SE-10).
const (
	MinTambahMenit  = 1
	MaksTambahMenit = 120
)

// JedaDetak: terakhir_aktif ditulis paling sering sekali per jeda ini per sesi (SE-08).
// Monitor menganggap siswa online bila terakhir_aktif > NOW() - 3*JedaDetak (PW-01, HO-166).
const JedaDetak = 15 * time.Second

// Perangkat adalah siswa yang memanggil, berasal dari auth.Pelaku (Peran siswa).
// DeviceHash = sesi_login.device_token_hash milik login ini (hex SHA-256), bukan
// token mentah. sesi_ujian.device_token menyimpan nilai yang sama (G-026).
// Setiap method siswa membandingkannya dengan sesi_ujian.device_token di dalam
// transaksi (FOR UPDATE untuk method yang menulis); beda -> ErrTokenLama (409).
type Perangkat struct {
	SiswaID    uint64
	DeviceHash string
	Jenis      string // "hp" | "laptop", dari AU-07; "" sebelum AU-07 selesai
}

// Info adalah keadaan sesi untuk klien dan untuk event realtime (dikirim SESUDAH commit).
type Info struct {
	SesiID           uint64      `json:"sesi_id"`
	UjianID          uint64      `json:"ujian_id"`
	Status           Status      `json:"status"`
	CaraSelesai      CaraSelesai `json:"cara_selesai,omitempty"`
	BatasWaktu       time.Time   `json:"batas_waktu"`
	SisaDetik        int64       `json:"sisa_detik"` // GREATEST(0, TIMESTAMPDIFF(SECOND, NOW(), batas_waktu)) dari DB
	Pelanggaran      int         `json:"pelanggaran"`
	BatasPelanggaran int         `json:"batas_pelanggaran"`
}

// SoalSesi adalah soal untuk siswa beserta jawaban tersimpannya (SE-09).
// Jawaban null dan Versi 0 bila belum pernah dijawab. Tidak ada field kunci/bobot.
type SoalSesi struct {
	bank.SoalSiswa
	Jawaban json.RawMessage `json:"jawaban"`
	Versi   uint32          `json:"versi"`
	// TanpaHuruf: pilihan ganda ditampilkan tanpa huruf A-D (UI-13, lihat TanpaHurufPG).
	TanpaHuruf bool `json:"tanpa_huruf,omitempty"`
}

// Muatan adalah respons GET /api/sesi/{id}/soal: soal terurut seed, opsi teracak
// sesuai ujian.acak_soal/acak_opsi (fungsi SE-03), tanpa kunci.
type Muatan struct {
	Info
	Soal []SoalSesi `json:"soal"`
}

// Tambahan adalah masukan TambahWaktu. SesiID 0 berarti semua sesi ujian itu
// yang berstatus sedang_ujian atau keluar_paksa.
type Tambahan struct {
	UjianID uint64
	SesiID  uint64
	Menit   int // MinTambahMenit..MaksTambahMenit, selain itu ErrInputTidakSah
}

// PemeriksaAkses diimplementasikan akses.Pemeriksa (AU-05). Admin selalu boleh;
// guru hanya untuk ujian mapel yang ia ampu (guru_mapel). Selain itu error yang
// membungkus akses.ErrTidakBerwenang (403).
type PemeriksaAkses interface {
	BolehKelolaUjian(ctx context.Context, p auth.Pelaku, ujianID uint64) error
}

// Layanan adalah satu-satunya jalur yang mengubah sesi_ujian, dengan dua pengecualian:
//   - AC-01 PencatatPelanggaran.Catat: sedang_ujian -> keluar_paksa.
//   - AU-06 auth.Penyimpan.Buat (login siswa, G-038): HANYA kolom device_token pada
//     sesi sedang_ujian/keluar_paksa milik siswa itu, di transaksi login. Tidak
//     mengubah status, waktu, atau kolom lain; sesi selesai/belum_mulai tidak disentuh.
//
// Aturan bersama semua method:
//   - Waktu bisnis dari NOW() database, zona +07:00. Tidak ada time.Now() untuk keputusan.
//   - Perubahan status lewat TransisiSah/CaraSah, UPDATE ... WHERE id=? AND status=<asal>,
//     RowsAffected 0 -> baca ulang dan kembalikan error yang sesuai, bukan sukses palsu.
//   - Penilaian (NL-02 HitungSesi) dijalankan di transaksi yang sama dengan status selesai.
//   - Aksi staf menulis log_aktivitas (audit.Catat) di transaksi yang sama.
//   - Event realtime dan respons dikirim pemanggil SESUDAH commit, memakai Info yang dikembalikan.
//
// Rumus batas waktu (keputusan SE-01, menunggu persetujuan owner):
//
//	batas_waktu = LEAST(mulai_pada + INTERVAL (durasi_menit + tambahan_menit) MINUTE,
//	                    COALESCE(susulan_selesai, ujian.selesai))
//
// dihitung sekali saat Mulai. Siswa yang mulai terlambat mendapat sisa jendela,
// bukan durasi penuh (sama dengan CBT-Sekolah D-007). TambahWaktu menambah
// batas_waktu yang sudah ada TANPA dipotong jadwal: itu keputusan sadar pengawas.
type Layanan interface {
	// Mulai (SE-02) membuat atau melanjutkan sesi siswa pada ujian.
	//   - Ujian tidak ditugaskan ke kelas siswa -> ErrBukanPeserta.
	//   - NOW() di luar [COALESCE(susulan_mulai, ujian.mulai), COALESCE(susulan_selesai, ujian.selesai))
	//     dan sesi belum ada atau belum_mulai -> ErrDiLuarJadwal.
	//   - Token ujian hanya dicek saat sesi belum ada atau belum_mulai; ujian.token_ujian NULL
	//     berarti tanpa token; banding tidak peka huruf -> ErrTokenUjianSalah.
	//   - Sesi sudah ada: selesai -> ErrSudahSelesai; device beda -> ErrTokenLama
	//     (pindah perangkat hanya lewat login ulang, AU-06); selain itu kembalikan Info
	//     yang sama tanpa mengubah mulai_pada, batas_waktu, seed_acak.
	//   - Sesi belum ada atau belum_mulai: p.DeviceHash wajib sama dengan device_token_hash
	//     login siswa TERBARU yang belum kedaluwarsa (sesi_login id terbesar); selain itu
	//     ErrTokenLama. Perangkat lama yang masih login tidak bisa merebut ujian dari login
	//     yang lebih baru (G-038, HO-071). Dibaca sesudah kunci siswa, jadi login yang sudah
	//     commit selalu terlihat.
	//   - Paralel untuk siswa+ujian yang sama menghasilkan satu baris (uq_sesi).
	Mulai(ctx context.Context, p Perangkat, ujianID uint64, tokenUjian string) (Info, error)

	// Muat (SE-09) mengembalikan soal sesi. Status selesai -> ErrSudahSelesai.
	// keluar_paksa tetap boleh memuat (layar terkunci butuh Info), Soal berisi nil.
	Muat(ctx context.Context, p Perangkat, sesiID uint64) (Muatan, error)

	// Sinkron (JW-02) menyimpan batch jawaban berversi dari antrean klien dan
	// mengembalikan ACK per item + Info. Aturan lengkap di sinkron_kontrak.go (G-054).
	Sinkron(ctx context.Context, p Perangkat, sesiID uint64, item []ItemJawaban) (HasilSinkron, error)

	// Selesai (SE-04) oleh siswa, hanya dari sedang_ujian. Dua panggilan paralel:
	// satu menang, yang lain mendapat ErrSudahSelesai. Nilai dihitung di transaksi yang sama.
	Selesai(ctx context.Context, p Perangkat, sesiID uint64) (Info, error)
	// SelesaiOtomatis seperti Selesai, tetapi hanya mengakhiri sesi bila batas
	// waktu DB sudah lewat; bila belum, sesi tetap dan Info memuat sisa terbaru.
	SelesaiOtomatis(ctx context.Context, p Perangkat, sesiID uint64) (Info, error)

	// Detak (SE-08) memperbarui terakhir_aktif bila NULL atau lebih lama dari JedaDetak.
	// Sesi bukan sedang_ujian -> ErrSesiTidakAktif.
	Detak(ctx context.Context, p Perangkat, sesiID uint64) error

	// BukaKunci (SE-06): keluar_paksa -> sedang_ujian, INSERT buka_kunci.
	// Waktu selama terkunci TIDAK dikembalikan; pengawas memakai TambahWaktu bila perlu.
	// Aturan (G-059, pola PaksaSelesai):
	//  1. sesiID 0 -> ErrInputTidakSah. alasan = strings.TrimSpace; lebih dari
	//     MaksAlasanBukaKunci rune -> ErrInputTidakSah. Alasan kosong boleh. Tanpa statement.
	//  2. ujian_id dibaca tanpa kunci (tidak ada -> ErrSesiTidakAda), lalu
	//     akses.BolehKelolaUjian (guru di luar mapelnya -> 403) SEBELUM transaksi.
	//  3. db.DalamTx, `SELECT status, batas_waktu <= NOW() FROM sesi_ujian WHERE id=? FOR UPDATE`.
	//     selesai -> ErrSudahSelesai; sedang_ujian/belum_mulai -> ErrTidakTerkunci;
	//     keluar_paksa dengan waktu habis -> ErrWaktuHabis (sinkron_kontrak.go; pengawas menambah waktu dulu;
	//     sesi itu diambil autofinalize sebagai autofinalize_kunci bila dibiarkan).
	//  4. TransisiSah(keluar_paksa, sedang_ujian); `UPDATE sesi_ujian SET status=? WHERE id=?
	//     AND status=?` (konstanta Go), RowsAffected harus 1. device_token, batas_waktu,
	//     tambahan_menit, terakhir_aktif tidak disentuh.
	//  5. INSERT buka_kunci(sesi_id, oleh, alasan, dibuka_pada = NOW(3)). Pelanggaran lama
	//     tidak dihapus; hitungan Info mulai dari titik ini (bacaInfo, aturan 7 Catat).
	//  6. audit.Catat AksiSesiBukaKunci, objek "sesi", detail {ujian_id, alasan} di tx sama.
	//  7. Info lewat bacaInfo(tx): Status sedang_ujian, Pelanggaran 0.
	//  8. Bentuk galat seperti PaksaSelesai (sentinel dikembalikan apa adanya).
	BukaKunci(ctx context.Context, oleh auth.Pelaku, sesiID uint64, alasan string) (Info, error)

	// TambahWaktu (SE-10) menaikkan tambahan_menit dan batas_waktu dalam satu UPDATE.
	// Mengembalikan Info setiap sesi yang berubah (untuk event per siswa).
	TambahWaktu(ctx context.Context, oleh auth.Pelaku, t Tambahan) ([]Info, error)

	// PaksaSelesai (SE-10): sedang_ujian/keluar_paksa -> selesai, cara paksa_pengawas.
	PaksaSelesai(ctx context.Context, oleh auth.Pelaku, sesiID uint64) (Info, error)
}
