package master

// File ini KONTRAK MS-08b dari perancang (Claude, G-072). Implementasi di mapel.go oleh
// eksekutor, test-first. Jangan ubah file ini. Perilaku MS-08a (Buat/Ubah/Hapus/Daftar/
// Ambil/AturGuru/GuruMapel/MapelGuru) TIDAK berubah.

// MaksRuneNamaMapel dipakai handler untuk galat inline (nilai = batas normalisasi MS-08a).
const MaksRuneNamaMapel = maksRuneNamaMapel

// Pengampu adalah guru yang ditugaskan ke satu mapel, untuk tampilan halaman mapel.
type Pengampu struct {
	ID    uint64
	Nama  string
	Aktif bool // guru nonaktif tetap tampil (ditandai), karena guru_mapel tidak dihapus saat nonaktif
}

// Tambahan (diimplementasikan eksekutor di mapel.go):
//
//	// KodeMapelSah melaporkan apakah kode, SESUDAH ToUpper(TrimSpace), cocok polaKodeMapel.
//	func KodeMapelSah(kode string) bool
//
//	// PengampuSemua mengembalikan pengampu per mapel_id untuk SEMUA mapel dalam SATU
//	// query (guru_mapel JOIN pengguna, peran 'guru'), tiap irisan urut nama lalu id.
//	// Mapel tanpa pengampu tidak punya kunci di peta. Tidak boleh satu query per mapel.
//	func (l *Layanan) PengampuSemua(ctx context.Context) (map[uint64][]Pengampu, error)
