# MS-01a: Domain kelas [DB] (tanpa UI)
Eksekutor: Gemini
Dep: AU-05 [x]. Dipecah dari MS-01 (G-043); halaman = MS-01b setelah GV-02. Dipakai UJ-02a, MS-02.
Konteks: TODO MS-01. Pola sama dengan MS-08a (`internal/master/mapel.go`): ikuti gaya file itu. Error baru membungkus `galat` (G-039).

Kontrak:
```go
// internal/master/kelas.go
var (
	ErrKelasTidakAda    = fmt.Errorf("master: kelas tidak ada: %w", galat.ErrTidakDitemukan)            // 404
	ErrNamaKelasDipakai = fmt.Errorf("master: nama kelas sudah dipakai: %w", galat.ErrKonflik)          // 409
	ErrKelasDipakai     = fmt.Errorf("master: kelas masih punya siswa atau ujian: %w", galat.ErrKonflik) // 409
	ErrInputKelas       = fmt.Errorf("master: input kelas tidak sah: %w", galat.ErrTidakValid)          // 400
)

const (
	MaksRuneNamaKelas = 50
	TingkatMin        = 7 // SMP: 7, 8, 9
	TingkatMaks       = 9
)

type Kelas struct {
	ID          uint64
	Nama        string // TrimSpace, 1..50 rune; unik (collation tidak peka huruf)
	Tingkat     int    // TingkatMin..TingkatMaks
	JumlahSiswa int    // hanya diisi Daftar
}

// Method pada *Layanan yang sudah ada (mapel.go). Mutasi: db.DalamTx + audit.Catat
// di tx yang sama, Objek "kelas". Pemanggil (handler) sudah memastikan peran admin.
func (l *Layanan) BuatKelas(ctx context.Context, pelakuID uint64, nama string, tingkat int) (Kelas, error)
func (l *Layanan) UbahKelas(ctx context.Context, pelakuID, id uint64, nama string, tingkat int) (Kelas, error)
// HapusKelas: SELECT kelas FOR UPDATE; ada siswa (kelas_id) ATAU ujian_kelas -> ErrKelasDipakai,
// baris tetap. Tangkap juga MySQL 1451 sebagai ErrKelasDipakai.
func (l *Layanan) HapusKelas(ctx context.Context, pelakuID, id uint64) error
// DaftarKelas: SATU query LEFT JOIN siswa + COUNT, urut tingkat lalu nama.
func (l *Layanan) DaftarKelas(ctx context.Context) ([]Kelas, error)
func (l *Layanan) AmbilKelas(ctx context.Context, id uint64) (Kelas, error)
```
- Duplikat nama (MySQL 1062) -> ErrNamaKelasDipakai. Tingkat di luar 7..9 atau nama tidak sah -> `fmt.Errorf("%w: <alasan>", ErrInputKelas)`.
- Konstanta audit baru di `internal/audit/audit.go`: `AksiKelasBuat` ("kelas.buat"), `AksiKelasUbah` ("kelas.ubah"), `AksiKelasHapus` ("kelas.hapus").

File boleh diubah: `internal/master/kelas.go`, `internal/master/kelas_test.go`, `internal/audit/audit.go` (tiga konstanta). JANGAN ubah `mapel.go`.

Tes wajib [DB]:
- `TestKelas_BuatDanDaftar` (urut tingkat lalu nama, JumlahSiswa benar untuk kelas berisi 2 siswa dan kelas kosong).
- `TestKelas_NamaDipakai` (termasuk beda huruf besar/kecil: "7A" vs "7a").
- `TestKelas_InputTidakSah` (tabel: nama kosong/spasi/51 rune, tingkat 6 dan 10).
- `TestKelas_UbahTidakAda`, `TestKelas_HapusBerisiSiswa`, `TestKelas_HapusDitugaskanUjian`, `TestKelas_HapusKosong`.
- `TestKelas_AuditDitulis`.

Kriteria terima: `make check`, `make test-race`, `bash docs/eksekusi/scripts/verifikasi.sh` LULUS (keluaran asli ditempel). Entri HANDOFF dengan nomor setelah entri TERAKHIR di file.
Di luar scope: siswa (MS-02), halaman (MS-01b).
