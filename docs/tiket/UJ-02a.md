# UJ-02a: Domain penugasan kelas ke ujian [DB] (tanpa UI)
Eksekutor: Gemini (kerjakan SETELAH MS-01a berstatus [r])
Dep: UJ-01a [x], MS-01a (untuk data kelas; tes boleh seed kelas via SQL). Dipecah dari UJ-02 (G-043); halaman = UJ-02b setelah GV-02. Dipakai SE-02 (siswa hanya boleh mulai ujian kelasnya).
Konteks: TODO UJ-02. Tambahan pada `internal/ujian` (lihat `ujian.go`, `kontrak.go`).

Kontrak:
```go
// internal/ujian/kelas.go
const MaksKelasPerUjian = 100

// AturKelas mengganti SELURUH kelas peserta ujian dengan kelasIDs (duplikat input diabaikan).
//   - BolehKelolaUjian lebih dulu.
//   - len setelah dedup > MaksKelasPerUjian -> ErrInputUjian.
//   - Dalam tx: SELECT ujian FOR UPDATE (tidak ada -> ErrUjianTidakAda); semua kelasIDs ada
//     (SELECT COUNT ... FOR SHARE), bila tidak -> ErrInputUjian tanpa perubahan.
//   - Kelas yang DICABUT (ada di set lama, tidak di set baru) dan punya siswa dengan baris
//     sesi_ujian pada ujian ini -> fmt.Errorf("%w: kelas %d sudah punya sesi", ErrUjianDipakai, id),
//     tanpa perubahan. Satu query untuk semua kelas yang dicabut.
//   - DELETE yang dicabut, INSERT batch yang baru. Audit ujian.atur_kelas, detail {"kelas_ids": [...]}.
func (l *Layanan) AturKelas(ctx context.Context, p auth.Pelaku, ujianID uint64, kelasIDs []uint64) error

// KelasUjian: BolehKelolaUjian, lalu id kelas peserta urut id.
func (l *Layanan) KelasUjian(ctx context.Context, p auth.Pelaku, ujianID uint64) ([]uint64, error)
```
- Konstanta audit baru: `AksiUjianAturKelas` ("ujian.atur_kelas").
- Mengunci ujian `FOR UPDATE` menyerialkan AturKelas dengan Mulai (SE-02 membaca ujian `FOR SHARE`), jadi siswa tidak bisa mulai di kelas yang sedang dicabut.

File boleh diubah: `internal/ujian/kelas.go`, `internal/ujian/kelas_test.go`, `internal/audit/audit.go` (satu konstanta). JANGAN ubah `kontrak.go`, `ujian.go`.

Tes wajib [DB]:
- `TestAturKelas_GantiSet` (tambah, cabut, idempoten, duplikat input, set kosong mencabut semua).
- `TestAturKelas_KelasTidakAda` (set lama utuh).
- `TestAturKelas_CabutKelasBersesi` (siswa kelas X punya sesi di ujian ini -> ditolak, set lama utuh; sesi di ujian LAIN tidak menghalangi).
- `TestAturKelas_Lebih100` dan `TestAturKelas_IDOR` (guru lain -> akses.ErrTidakBerwenang).
- `TestAturKelas_AuditDitulis`.

Kriteria terima: `make check`, `make test-race`, `bash docs/eksekusi/scripts/verifikasi.sh` LULUS (keluaran asli ditempel). Entri HANDOFF dengan nomor setelah entri TERAKHIR di file.
Di luar scope: daftar ujian di beranda siswa (AU-12), halaman (UJ-02b), Mulai (SE-02).
