package sesi

// Status sesi ujian. Nilai sama dengan ENUM sesi_ujian.status.
type Status string

const (
	StatusBelumMulai  Status = "belum_mulai" // baris dibuat lebih dulu (susulan B6); Mulai biasa langsung sedang_ujian
	StatusSedangUjian Status = "sedang_ujian"
	StatusKeluarPaksa Status = "keluar_paksa" // terkunci karena pelanggaran, menunggu pengawas
	StatusSelesai     Status = "selesai"      // final, tidak bisa diubah kecuali dihapus (SE-07)
)

// CaraSelesai sama dengan ENUM sesi_ujian.cara_selesai.
type CaraSelesai string

const (
	CaraSiswa             CaraSelesai = "siswa"
	CaraWaktuHabis        CaraSelesai = "waktu_habis"
	CaraPaksaPengawas     CaraSelesai = "paksa_pengawas"
	CaraAutofinalizeKunci CaraSelesai = "autofinalize_kunci"
)

// Perpindahan status yang sah (TransisiSah, diimplementasikan di tiket SE-03).
// Setiap UPDATE status wajib memakai WHERE status=<asal> dan cek RowsAffected.
//
//	belum_mulai  -> sedang_ujian  (Mulai, SE-02)
//	sedang_ujian -> keluar_paksa  (pelanggaran mencapai batas, AC-01)
//	keluar_paksa -> sedang_ujian  (BukaKunci, SE-06)
//	sedang_ujian -> selesai       (Selesai, autofinalize waktu habis, PaksaSelesai)
//	keluar_paksa -> selesai       (autofinalize kunci, PaksaSelesai)
//
// Cara selesai yang sah per status asal (CaraSah, tiket SE-03):
//
//	siswa, waktu_habis   <- sedang_ujian
//	autofinalize_kunci   <- keluar_paksa
//	paksa_pengawas       <- sedang_ujian atau keluar_paksa
//
// Siswa tidak bisa menyelesaikan sesi yang terkunci; ia menunggu pengawas.
