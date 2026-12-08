package auth

// File ini KONTRAK AU-04 (login staf) dari perancang (Claude, G-055). Implementasi
// di staf.go oleh eksekutor, test-first. Jangan ubah file ini.

// MasukStafInput adalah masukan login admin/guru dari form /login.
type MasukStafInput struct {
	Username  string
	Sandi     string
	UserAgent string
	IP        string // host dari r.RemoteAddr (LAN, tanpa proxy tepercaya)
	TokenLama string // cookie sesi lama bila ada (rotasi, cegah fixation)
}

// MaksPanjangSandi membatasi masukan sebelum argon2id agar sandi raksasa tidak
// menjadi beban CPU. Lebih panjang -> ErrKredensialSalah tanpa menyentuh DB.
const MaksPanjangSandi = 256

// Kontrak fungsi (diimplementasikan eksekutor di staf.go):
//
//	// MasukStaf memverifikasi username + sandi pengguna (admin/guru) lalu
//	// menerbitkan sesi lewat p.Buat(SesiBaru{PenggunaID: id, ...}).
//	func MasukStaf(ctx context.Context, conn *sql.DB, p Penyimpan, in MasukStafInput) (SesiTerbit, Peran, error)
//
//	// MasukStafTerbatas membungkus MasukStaf dengan PembatasMasuk yang SAMA dengan
//	// siswa (per IP lalu per akun), kunci akun "staf:" + lower(trim(username)).
//	// Pola persis MasukSiswaTerbatas: IP dicek dulu, lalu akun; sukses melupakan
//	// hitungan akun; ErrKredensialSalah dan ErrAkunNonaktif menambah gagal akun.
//	func MasukStafTerbatas(ctx context.Context, conn *sql.DB, p Penyimpan, b *PembatasMasuk, in MasukStafInput) (SesiTerbit, Peran, error)
//
// Aturan MasukStaf (pola MasukSiswa):
//  1. Tanpa DB: username kosong sesudah TrimSpace, sandi kosong, atau
//     len(sandi) > MaksPanjangSandi -> ErrKredensialSalah. Sandi TIDAK di-trim.
//  2. Satu query `SELECT id, password_hash, peran, aktif FROM pengguna WHERE username = ?`
//     dengan username sesudah TrimSpace (collation DB tidak peka huruf).
//  3. Tidak ada baris: tetap jalankan Cocok terhadap hash tiruan (sync.OnceValues),
//     agar waktu respons akun ada/tidak ada setara. Lalu ErrKredensialSalah.
//  4. Sandi salah -> ErrKredensialSalah. Sandi benar tetapi aktif=false ->
//     ErrAkunNonaktif (dicek SESUDAH Cocok, sehingga tanpa sandi benar status akun
//     tidak bocor). Handler menampilkan pesan yang SAMA untuk keduanya.
//  5. Sukses: Peran dari kolom peran; galat lain dibungkus "auth: masuk staf: %w".
//     Tidak ada log_aktivitas di sini (login dicatat oleh tiket audit terpisah bila perlu).
//
// Tambahan MS-06 (G-071), diimplementasikan eksekutor di terbatas.go (pola BukaSiswa):
//
//	// BukaStaf menghapus hitungan gagal username itu dari SEMUA IP (awalan
//	// "staf:" + lower(trim(username)) + "|"), tanpa menyentuh batas laju per IP.
//	// Dipanggil handler sesudah reset sandi guru SUKSES (bukan sebelum, bukan saat gagal).
//	func (b *PembatasMasuk) BukaStaf(username string)
