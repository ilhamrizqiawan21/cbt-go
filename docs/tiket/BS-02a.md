# BS-02a: Domain soal (PG, menjodohkan, essay_kertas) + kunci saat ujian berjalan [DB] (tanpa UI)
Eksekutor: Gemini
Dep: BS-01 [x], UJ-01a [x], AU-05 [x]. Dipecah dari BS-02 (G-043, pola sama); halaman = BS-02b/BS-03/BS-10 setelah GV-02. BS-07 (hitung ulang + uji balapan) tetap Codex.
Konteks: TODO BS-02, BS-07 (bagian kunci), G-010 (soal terkunci selama ada sesi berjalan), G-027 (tiga tipe), G-039. Tipe `bank.Soal` sudah ada di `internal/bank/tipe.go`; validator `bank.Validasi` di `validasi.go`.

Kontrak:
```go
// internal/bank/soal.go
var (
	ErrSoalTidakAda = fmt.Errorf("bank: soal tidak ada: %w", galat.ErrTidakDitemukan)                 // 404
	ErrInputSoal    = fmt.Errorf("bank: input soal tidak sah: %w", galat.ErrTidakValid)               // 400
	ErrSoalTerkunci = fmt.Errorf("bank: soal terkunci, ujian sedang berjalan: %w", galat.ErrKonflik)  // 409 (G-010)
)

const (
	MaksSoalPerUjian   = 200
	MaksRunePertanyaan = 10000
	BawaanBobotSeratus = 200   // 2 poin (PRD §5)
	MaksBobotSeratus   = 10000 // 100 poin
)

type MasukanSoal struct {
	Tipe         Tipe
	Pertanyaan   string          // TrimSpace, 1..MaksRunePertanyaan rune; disimpan polos (render selalu escape)
	ArahTeks     string          // "ltr" | "rtl"; "" -> "ltr"
	Opsi         json.RawMessage // diperiksa bank.Validasi
	Kunci        json.RawMessage
	BobotSeratus int             // 0 -> BawaanBobotSeratus; selain itu 1..MaksBobotSeratus
}

type LayananSoal struct {
	conn  *sql.DB
	akses *akses.Pemeriksa
}
func BaruLayananSoal(conn *sql.DB, a *akses.Pemeriksa) *LayananSoal

// Aturan bersama mutasi (Buat, Ubah, Hapus, AturUrutan):
//  1. Validasi masukan (Validasi gagal -> fmt.Errorf("%w: %w", ErrInputSoal, err), sehingga errors.Is
//     cocok ke ErrInputSoal DAN sentinel bank asal, mis. ErrKunciTidakSah).
//  2. akses.BolehKelolaUjian(p, ujianID). Untuk Ubah/Hapus, ujianID dibaca dari soal lebih dulu.
//  3. db.DalamTx: SELECT ujian FOR UPDATE (tidak ada -> ErrSoalTidakAda); EXISTS sesi_ujian status IN
//     ('sedang_ujian','keluar_paksa') -> ErrSoalTerkunci tanpa perubahan. Lalu tulis + audit.Catat (Objek "soal").
//  Opsi/Kunci disimpan hasil json.Compact; essay_kertas -> NULL. Bobot ditulis sebagai string desimal
//  fmt.Sprintf("%d.%02d", v/100, v%100), tanpa float.

// Buat menambah soal di urutan terakhir (MAX(urutan)+1, dihitung di tx). Jumlah soal ujian sudah
// MaksSoalPerUjian -> ErrInputSoal. Audit soal.buat.
func (l *LayananSoal) Buat(ctx context.Context, p auth.Pelaku, ujianID uint64, m MasukanSoal) (Soal, error)
// Ubah mengganti isi soal (urutan tetap). Audit soal.ubah (detail: tipe, tanpa kunci).
func (l *LayananSoal) Ubah(ctx context.Context, p auth.Pelaku, soalID uint64, m MasukanSoal) (Soal, error)
// Hapus menghapus soal lalu merapatkan urutan soal sesudahnya (urutan-1) di tx yang sama. Audit soal.hapus.
func (l *LayananSoal) Hapus(ctx context.Context, p auth.Pelaku, soalID uint64) error
// AturUrutan: urutanID harus permutasi PERSIS seluruh id soal ujian itu (tidak kurang, tidak lebih,
// tanpa duplikat), selain itu ErrInputSoal. Urutan baru = posisi+1. Audit soal.atur_urutan.
func (l *LayananSoal) AturUrutan(ctx context.Context, p auth.Pelaku, ujianID uint64, urutanID []uint64) error
// Daftar (untuk staf, TERMASUK kunci dan bobot): BolehKelolaUjian, satu query urut urutan.
func (l *LayananSoal) Daftar(ctx context.Context, p auth.Pelaku, ujianID uint64) ([]Soal, error)
```
- Konstanta audit baru: `AksiSoalBuat` ("soal.buat"), `AksiSoalAturUrutan` ("soal.atur_urutan"). `AksiSoalUbah`, `AksiSoalHapus` sudah ada. Detail audit tidak memuat kunci.
- Bobot dibaca dengan `CAST(bobot*100 AS UNSIGNED)` ke `Soal.BobotSeratus` (sama dengan NL-02).
- Gambar (BS-04) di luar scope: kolom `gambar` tidak ditulis.

File boleh diubah: `internal/bank/soal.go`, `internal/bank/soal_test.go`, `internal/audit/audit.go` (dua konstanta). JANGAN ubah `tipe.go`, `validasi.go`, `validasi_test.go`.

Tes wajib [DB]:
- `TestSoal_BuatTigaTipe` (pg, menjodohkan, essay_kertas; urutan 1,2,3; opsi/kunci essay NULL; bobot 0 -> 2.00; bobot 250 -> 2.50 persis).
- `TestSoal_InputTidakSah` (tabel: pertanyaan kosong/terlalu panjang, arah "x", bobot -1/10001, opsi PG 3 elemen -> `errors.Is` ErrInputSoal DAN bank.ErrOpsiTidakSah, kunci "E" -> ErrKunciTidakSah).
- `TestSoal_Maks200`.
- `TestSoal_DitolakSaatUjianBerjalan`: sesi sedang_ujian dan keluar_paksa -> Buat/Ubah/Hapus/AturUrutan semua ErrSoalTerkunci, data tetap; hanya sesi selesai -> boleh.
- `TestSoal_HapusMerapatkanUrutan` dan `TestSoal_AturUrutan` (permutasi sah; kurang satu, lebih satu, duplikat, id ujian lain -> ErrInputSoal).
- `TestSoal_IDOR` (guru mapel lain: semua method -> akses.ErrTidakBerwenang).
- `TestSoal_AuditTanpaKunci`.

Kriteria terima: `make check`, `make test-race`, `bash docs/eksekusi/scripts/verifikasi.sh` LULUS (keluaran asli ditempel; bila gagal HANYA karena pekerjaan Codex yang sedang berjalan di paket lain, tulis jelas paket mana). Entri HANDOFF dengan nomor setelah entri TERAKHIR di file.
Di luar scope: hitung ulang nilai setelah ubah (BS-07), gambar (BS-04), impor/salin (BS-05/BS-06), halaman.
