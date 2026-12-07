# UJ-01a: Domain ujian + token ujian [DB] (tanpa UI)
Eksekutor: Gemini
Dep: AU-05 [x], MS-08a [x]. Dipecah dari UJ-01 (G-042); halaman = UJ-01b setelah GV-02.
Konteks: TODO UJ-01, UJ-04. Kontrak tipe/error/konstanta di `internal/ujian/kontrak.go` (Claude). Keputusan G-039 (otorisasi), G-041 (token), G-042 (pemecahan). Dipakai UJ-02, SE-02, BS-02.

Kontrak:
```go
// internal/ujian/ujian.go
type Layanan struct {
	conn  *sql.DB
	akses *akses.Pemeriksa
}
func BaruLayanan(conn *sql.DB, a *akses.Pemeriksa) *Layanan

// Semua method menerima pelaku (auth.Pelaku). Otorisasi lewat akses.Pemeriksa SEBELUM
// menulis apa pun; errornya dikembalikan apa adanya (membungkus akses.ErrTidakBerwenang).
// Mutasi: db.DalamTx + audit.Catat di transaksi yang sama, Objek "ujian".

// Buat: validasi Masukan (gagal -> fmt.Errorf("%w: <alasan>", ErrInputUjian)),
// BolehKelolaMapel(MapelID), INSERT dengan guru_id = p.ID, token NULL. Aksi audit ujian.buat.
func (l *Layanan) Buat(ctx context.Context, p auth.Pelaku, m Masukan) (Ujian, error)

// Ubah: validasi, BolehKelolaUjian(id); bila MapelID berubah juga BolehKelolaMapel(baru).
// Di tx: SELECT ujian FOR UPDATE (tidak ada -> ErrUjianTidakAda), lalu cek
// EXISTS sesi_ujian status IN ('sedang_ujian','keluar_paksa'). Bila ada dan field selain
// Judul berubah -> ErrUjianBerjalan tanpa perubahan. Aksi audit ujian.ubah (detail: field yang berubah).
func (l *Layanan) Ubah(ctx context.Context, p auth.Pelaku, id uint64, m Masukan) (Ujian, error)

// Hapus: BolehKelolaUjian; di tx SELECT ujian FOR UPDATE, bila ada baris sesi_ujian
// (status apa pun) -> ErrUjianDipakai. DELETE (soal, ujian_kelas ikut CASCADE). Aksi ujian.hapus.
func (l *Layanan) Hapus(ctx context.Context, p auth.Pelaku, id uint64) error

// Ambil: BolehKelolaUjian lalu SELECT. Admin + id tak ada -> ErrUjianTidakAda.
func (l *Layanan) Ambil(ctx context.Context, p auth.Pelaku, id uint64) (Ujian, error)

// Daftar: admin semua ujian; guru hanya ujian yang mapelnya ada di guru_mapel miliknya
// (SATU query JOIN, tanpa N+1); peran lain -> akses.ErrTidakBerwenang.
// Urut mulai DESC, id DESC.
func (l *Layanan) Daftar(ctx context.Context, p auth.Pelaku) ([]Ujian, error)

// AturToken (UJ-04, G-041): BolehKelolaUjian. aktif=true -> token baru PanjangToken karakter
// dari AlfabetToken memakai crypto/rand (rand.Int atau byte acak dengan penolakan bias),
// aktif=false -> NULL. Boleh saat sesi berjalan (token hanya dicek saat mulai).
// Mengembalikan token baru ("" bila dimatikan). Aksi ujian.atur_token; detail HANYA {"aktif":bool},
// token tidak ditulis ke log.
func (l *Layanan) AturToken(ctx context.Context, p auth.Pelaku, id uint64, aktif bool) (string, error)
```
- Tambah konstanta di `internal/audit/audit.go`: `AksiUjianBuat` ("ujian.buat"), `AksiUjianUbah` ("ujian.ubah"), `AksiUjianHapus` ("ujian.hapus"), `AksiUjianAturToken` ("ujian.atur_token").
- Validasi Masukan: Judul, DurasiMenit, BatasPelanggaran sesuai konstanta; `Selesai.After(Mulai)`; Mulai/Selesai tidak nol; MapelID != 0. Tidak ada `time.Now()` (jadwal lampau boleh, misal untuk impor).
- Semua query memakai `?`. Waktu ditulis/dibaca lewat driver (DSN `loc=Asia/Jakarta`).

File boleh diubah: `internal/ujian/ujian.go`, `internal/ujian/ujian_test.go`, `internal/audit/audit.go` (empat konstanta). JANGAN ubah `internal/ujian/kontrak.go`, `internal/akses/*`, `internal/sesi/*`.

Tes wajib [DB] (`testdb.Baru`, seed via SQL atau `master.Layanan`; tanpa data siswa asli):
- `TestUjian_BuatDanAmbil` (BatasPelanggaran 0 -> 3, guru_id = pelaku, waktu kembali sama persis).
- `TestUjian_InputTidakSah` (tabel: judul kosong/spasi/201 rune, durasi 0/481, batas 21, selesai = mulai, selesai < mulai, mapel 0).
- `TestUjian_IDOR`: guru B Buat di mapel guru A, Ubah/Hapus/Ambil/AturToken ujian guru A -> `errors.Is(err, akses.ErrTidakBerwenang)`; Ubah memindah ujian ke mapel yang tidak diampu -> ditolak.
- `TestUjian_Daftar`: admin melihat semua; guru hanya mapelnya; siswa ditolak.
- `TestUjian_UbahSaatBerjalan`: seed sesi_ujian sedang_ujian -> ubah durasi/jadwal -> ErrUjianBerjalan, baris tetap; ubah judul saja -> sukses. Sesi `selesai` saja -> ubah durasi sukses.
- `TestUjian_HapusPunyaSesi` (ditolak, baris tetap) dan `TestUjian_HapusTanpaSesi` (soal ikut terhapus).
- `TestUjian_AturToken`: 6 karakter, semua dari AlfabetToken, dua panggilan beda token, aktif=false -> NULL; log_aktivitas tidak memuat token.
- `TestUjian_AuditDitulis` (satu baris per mutasi, aksi benar).

Kriteria terima: `make check`, `make test-race`, `bash docs/eksekusi/scripts/verifikasi.sh` LULUS (keluaran asli ditempel). Entri HANDOFF dengan nomor setelah entri TERAKHIR di file, berisi bukti tes gagal lebih dulu.
Di luar scope: handler dan halaman (UJ-01b), penugasan kelas (UJ-02), verifikasi token + pembatasan percobaan (UJ-06), soal (BS-02).
Catatan untuk SE-02: Mulai wajib membaca ujian dengan `FOR SHARE` agar tidak balapan dengan Ubah yang memegang `FOR UPDATE`.
