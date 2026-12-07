# MS-08a: Domain mapel + penugasan guru↔mapel [DB] (tanpa UI)
Eksekutor: Gemini
Dep: AU-03 [x]. Dipecah dari MS-08 (G-031); halaman UI = MS-08b setelah GV-02.
Konteks: TODO MS-08. Dipakai AU-05 (`BolehKelolaMapel`) dan UJ-01. Skema: `mapel(kode UNIQUE, nama)`, `guru_mapel(pengguna_id, mapel_id)`, `ujian.mapel_id` FK tanpa CASCADE.

Kontrak:
```go
// internal/master/mapel.go
package master

var (
	ErrMapelTidakAda   = errors.New("master: mapel tidak ada")            // 404
	ErrKodeMapelDipakai = errors.New("master: kode mapel sudah dipakai")   // 409
	ErrMapelDipakai    = errors.New("master: mapel masih dipakai ujian")   // 409
	ErrInputMapel      = errors.New("master: input mapel tidak sah")       // 400
	ErrBukanGuru       = errors.New("master: pengguna bukan guru aktif")   // 400
)

type Mapel struct {
	ID   uint64
	Kode string // TrimSpace, huruf besar (strings.ToUpper), ^[A-Z0-9-]{1,20}$
	Nama string // TrimSpace, 1..100 rune
}

type Layanan struct{ conn *sql.DB }

func BaruLayanan(conn *sql.DB) *Layanan

// Semua mutasi menerima pelakuID (admin) dan menulis log_aktivitas dalam transaksi yang sama
// (audit.Catat, aksi baru: mapel.buat, mapel.ubah, mapel.hapus, mapel.atur_guru; detail tanpa data rahasia).
func (l *Layanan) Buat(ctx context.Context, pelakuID uint64, kode, nama string) (Mapel, error)
func (l *Layanan) Ubah(ctx context.Context, pelakuID, id uint64, kode, nama string) (Mapel, error)
// Hapus: ditolak ErrMapelDipakai bila ada baris ujian dengan mapel_id ini (cek dalam tx dengan
// SELECT ... FOR UPDATE pada baris mapel, lalu COUNT ujian; juga tangkap MySQL 1451 sebagai ErrMapelDipakai).
func (l *Layanan) Hapus(ctx context.Context, pelakuID, id uint64) error
func (l *Layanan) Daftar(ctx context.Context) ([]Mapel, error) // urut kode
func (l *Layanan) Ambil(ctx context.Context, id uint64) (Mapel, error)

// AturGuru mengganti SELURUH guru pengampu mapel dengan guruIDs (idempoten, duplikat di input diabaikan)
// dalam satu transaksi: validasi semua ID adalah pengguna peran='guru' AND aktif (bila tidak -> ErrBukanGuru,
// tanpa perubahan), DELETE lalu INSERT batch.
func (l *Layanan) AturGuru(ctx context.Context, pelakuID, mapelID uint64, guruIDs []uint64) error
func (l *Layanan) GuruMapel(ctx context.Context, mapelID uint64) ([]uint64, error) // urut id
// MapelGuru: daftar mapel_id yang diampu guru (dipakai AU-05). Satu query.
func (l *Layanan) MapelGuru(ctx context.Context, guruID uint64) ([]uint64, error)
```
- Tambah konstanta aksi di `internal/audit/audit.go`: `AksiMapelBuat`, `AksiMapelUbah`, `AksiMapelHapus`, `AksiMapelAturGuru` (nilai seperti di atas).
- Duplikat kode (MySQL 1062) -> `ErrKodeMapelDipakai`. Semua query memakai `?`.

File boleh diubah: `internal/master/mapel.go`, `internal/master/mapel_test.go`, `internal/audit/audit.go` (empat konstanta).
Tes wajib [DB] (`testdb.Baru`, seed pengguna/ujian via SQL):
- `TestMapel_BuatDanDaftar` (kode di-normalisasi huruf besar, urut kode), `TestMapel_KodeDipakai`, `TestMapel_InputTidakSah` (tabel), `TestMapel_UbahTidakAda`.
- `TestMapel_HapusDipakaiUjian` (ditolak, baris tetap), `TestMapel_HapusTanpaUjian` (guru_mapel ikut terhapus via CASCADE).
- `TestMapel_AturGuru` (ganti set, idempoten, duplikat input), `TestMapel_AturGuruBukanGuru` (admin/guru nonaktif/ID tak ada -> ErrBukanGuru, set lama utuh), `TestMapel_MapelGuru`.
- `TestMapel_AuditDitulis` (satu baris log per mutasi dengan aksi yang benar).
Kriteria terima: `make check`, `make test-race`, `bash docs/eksekusi/scripts/verifikasi.sh` LULUS (keluaran ditempel).
Di luar scope: handler HTTP dan halaman (MS-08b), `BolehKelolaMapel`/WajibPeran (AU-05).
