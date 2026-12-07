# MS-02a: Domain siswa + PIN [DB] (tanpa UI)
Eksekutor: Gemini
Dep: MS-01a [x], AU-02 [x] (`auth.Hash`). Dipecah dari MS-02 (G-043, pola sama); halaman = MS-02b setelah GV-02. Dipakai MS-03 (impor), MS-05 (kartu), AU-06 (login sudah membaca tabel siswa).
Konteks: TODO MS-02, G-028 (PIN argon2id), G-030 O-3 (PIN 6 digit). Pola file mengikuti `internal/master/kelas.go`.

Kontrak:
```go
// internal/master/siswa.go
var (
	ErrSiswaTidakAda  = fmt.Errorf("master: siswa tidak ada: %w", galat.ErrTidakDitemukan)              // 404
	ErrNISDipakai     = fmt.Errorf("master: NIS sudah dipakai: %w", galat.ErrKonflik)                    // 409
	ErrSiswaPunyaSesi = fmt.Errorf("master: siswa sudah punya sesi ujian: %w", galat.ErrKonflik)         // 409
	ErrInputSiswa     = fmt.Errorf("master: input siswa tidak sah: %w", galat.ErrTidakValid)            // 400
)

const (
	MaksRuneNamaSiswa = 150
	UkuranHalaman     = 50
	MaksRuneCari      = 100
)

var polaNIS = regexp.MustCompile(`^[0-9A-Za-z./-]{1,32}$`) // setelah TrimSpace

type Siswa struct {
	ID        uint64
	NIS       string
	Nama      string
	KelasID   uint64
	NamaKelas string // diisi Daftar/Ambil lewat JOIN
	Aktif     bool
}

type MasukanSiswa struct {
	NIS     string
	Nama    string // TrimSpace, 1..150 rune
	KelasID uint64 // kelas wajib ada -> selain itu ErrInputSiswa
	PIN     string // "" -> dibangkitkan; selain itu wajib ^[0-9]{6}$
}

type FilterSiswa struct {
	KelasID uint64 // 0 = semua
	Cari    string // TrimSpace, maks 100 rune; cocok sebagian nama ATAU NIS
	Halaman int    // mulai 1; < 1 dianggap 1
}

type HalamanSiswa struct {
	Siswa []Siswa
	Total int // jumlah seluruh baris sesuai filter
}

// Mutasi: db.DalamTx + audit.Catat di tx yang sama, Objek "siswa". Detail audit TIDAK PERNAH memuat PIN atau hash.
// BuatSiswa mengembalikan PIN mentah SEKALI (untuk kartu login); hanya hash yang disimpan (auth.Hash).
// Hash dihitung SEBELUM membuka transaksi (argon2 lambat, jangan tahan kunci).
func (l *Layanan) BuatSiswa(ctx context.Context, pelakuID uint64, m MasukanSiswa) (Siswa, string, error)
// UbahSiswa mengubah NIS, nama, kelas, aktif. PIN tidak berubah (m.PIN diabaikan).
func (l *Layanan) UbahSiswa(ctx context.Context, pelakuID, id uint64, m MasukanSiswa, aktif bool) (Siswa, error)
// ResetPIN membangkitkan PIN baru, menyimpan hash, mengembalikan PIN mentah sekali. Audit audit.AksiSiswaResetPIN.
// Sesi login siswa (sesi_login) dihapus di tx yang sama agar PIN lama tidak bisa dipakai lagi.
func (l *Layanan) ResetPIN(ctx context.Context, pelakuID, id uint64) (string, error)
// HapusSiswa: SELECT siswa FOR UPDATE; punya baris sesi_ujian -> ErrSiswaPunyaSesi (gunakan nonaktif).
func (l *Layanan) HapusSiswa(ctx context.Context, pelakuID, id uint64) error
func (l *Layanan) AmbilSiswa(ctx context.Context, id uint64) (Siswa, error)
// DaftarSiswa: maksimal DUA query (COUNT + SELECT ... JOIN kelas LIMIT ? OFFSET ?), urut kelas.tingkat, kelas.nama, siswa.nama.
// Cari memakai LIKE dengan karakter % _ \ di-escape (ESCAPE '\\'), tidak pernah disambung ke SQL.
func (l *Layanan) DaftarSiswa(ctx context.Context, f FilterSiswa) (HalamanSiswa, error)
```
- PIN dibangkitkan dengan `crypto/rand` (`rand.Int(rand.Reader, big.NewInt(1000000))`, diformat `%06d`).
- Duplikat NIS (MySQL 1062) -> ErrNISDipakai. Kelas tidak ada (MySQL 1452 atau cek eksplisit) -> ErrInputSiswa.
- Konstanta audit baru: `AksiSiswaBuat` ("siswa.buat"), `AksiSiswaUbah` ("siswa.ubah"), `AksiSiswaHapus` ("siswa.hapus"). `AksiSiswaResetPIN` sudah ada.

File boleh diubah: `internal/master/siswa.go`, `internal/master/siswa_test.go`, `internal/audit/audit.go` (tiga konstanta). JANGAN ubah `mapel.go`, `kelas.go`, paket `auth`.

Tes wajib [DB] (data buatan, tanpa data siswa asli):
- `TestSiswa_BuatPINDibangkitkan` (PIN 6 digit, `auth.Cocok(hash, pin)` true, kolom pin_hash bukan PIN mentah) dan `TestSiswa_BuatPINDiset`.
- `TestSiswa_InputTidakSah` (tabel: NIS kosong/33 karakter/ada spasi di tengah, nama kosong/151 rune, PIN 5 digit/huruf, kelas tidak ada).
- `TestSiswa_NISDipakai`.
- `TestSiswa_ResetPIN` (PIN lama gagal, PIN baru cocok, sesi_login siswa terhapus, audit tanpa PIN).
- `TestSiswa_HapusPunyaSesi` (ditolak, baris tetap) dan `TestSiswa_HapusTanpaSesi`.
- `TestSiswa_Daftar` (filter kelas, cari nama sebagian, cari NIS, cari `%` dan `_` diperlakukan harfiah, halaman 2 dari 120 siswa berisi 50, Total benar).
- `TestSiswa_AuditTanpaPIN` (semua baris log siswa: detail tidak memuat PIN mentah maupun hash).

Kriteria terima: `make check`, `make test-race`, `bash docs/eksekusi/scripts/verifikasi.sh` LULUS (keluaran asli ditempel). Entri HANDOFF dengan nomor setelah entri TERAKHIR di file.
Di luar scope: impor (MS-03), aksi massal (MS-04), kartu login (MS-05), halaman (MS-02b).
