# AU-08a: Pembatas login per akun dan per IP (domain, tanpa HTTP) ⚡
Eksekutor: Gemini (G-048)
Dep: AU-06 [x], UJ-06 [x] (paket `internal/batas`). AU-08b (memasang di handler login siswa AU-12 dan staf AU-04, header Retry-After, pesan Indonesia) menyusul setelah GV-02.
Konteks: TODO AU-08, G-048. Kontrak Claude (JANGAN diubah): konstanta `MaksGagalAkun`, `JedaGagalAkun`, `MaksPercobaanIP`, `JendelaIP` dan `ErrTerlaluBanyakPercobaan` (sekarang membungkus `galat.ErrTerlaluBanyak` -> 429) di `internal/auth/kontrak.go`.

## 1. `internal/batas/laju.go` (baru): penghitung jendela tetap
```go
// Laju menghitung SEMUA percobaan per kunci dalam jendela tetap (bukan hanya kegagalan).
// Aman paralel (sync.Mutex). Catatan yang jendelanya lewat disapu paling sering sekali
// per jendela, O(n), tanpa goroutine (pola sama dengan Pembatas).
type Laju struct{ /* ... */ }
// BaruLaju panik bila maks < 1 atau jendela <= 0; jam nil -> time.Now.
func BaruLaju(maks int, jendela time.Duration, jam func() time.Time) *Laju
// Ambil mencatat satu percobaan. Mengembalikan 0 bila percobaan ini ke-1..maks dalam
// jendela berjalan; selain itu sisa waktu sampai jendela berganti (> 0) dan percobaan
// TIDAK dihitung lagi (tidak memperpanjang).
func (l *Laju) Ambil(kunci string) time.Duration
```
Jendela mulai pada percobaan pertama kunci itu dan berakhir `jendela` kemudian.

## 2. `internal/auth/terbatas.go` (baru)
```go
// GalatTunggu: Unwrap() -> ErrTerlaluBanyakPercobaan; Error() memuat sisa detik (ceil, min 1).
type GalatTunggu struct{ Sisa time.Duration }

// PembatasMasuk menggabungkan batas.Pembatas per akun (MaksGagalAkun, JedaGagalAkun)
// dan batas.Laju per IP (MaksPercobaanIP, JendelaIP).
type PembatasMasuk struct{ /* akun *batas.Pembatas; ip *batas.Laju */ }
func BaruPembatasMasuk(jam func() time.Time) *PembatasMasuk

// MasukSiswaTerbatas: urutan
//  1. IP: b.ip.Ambil(in.IP) > 0 -> &GalatTunggu (tanpa DB, tanpa menghitung akun).
//  2. Akun: kunci "siswa:" + strings.ToLower(strings.TrimSpace(in.NIS)); terkunci -> &GalatTunggu tanpa DB.
//  3. Panggil MasukSiswa. ErrKredensialSalah atau ErrAkunNonaktif -> akun.Gagal(kunci);
//     bila Gagal mengembalikan > 0 tetap kembalikan error ASLI percobaan ini (penguncian berlaku mulai berikutnya).
//     Sukses -> akun.Lupakan(kunci). Error lain (DB) tidak menghitung.
// NIS yang tidak ada ikut dihitung (tidak membocorkan keberadaan akun).
func MasukSiswaTerbatas(ctx context.Context, conn *sql.DB, p Penyimpan, b *PembatasMasuk, in MasukSiswaInput) (SesiTerbit, error)
```
Catatan di kode: IP diambil handler (AU-12) dari RemoteAddr/proxy tepercaya, bukan dari header klien sembarang.

## Tes wajib (jam disuntikkan, tanpa time.Sleep)
`internal/batas/laju_test.go`: `TestLaju_MaksLaluTolak`, `TestLaju_JendelaBerganti`, `TestLaju_TidakMemperpanjang`, `TestLaju_Sapuan` (kunci lama terhapus), `TestLaju_Paralel` ⚡ (1000 goroutine, tepat `maks` yang lolos), `TestBaruLaju_Panik`.
`internal/auth/terbatas_test.go` [DB]:
- `TestRateLimit_450SiswaSatuIP` ⚡: 450 siswa berbeda (seed via SQL) login paralel dari IP sama dengan PIN benar -> semua sukses.
- `TestRateLimit_BruteForceSatuAkun`: 5 PIN salah -> percobaan ke-6 (walau PIN benar) mendapat GalatTunggu, `errors.Is(err, galat.ErrTerlaluBanyak)`; maju jam > JedaGagalAkun -> PIN benar sukses.
- `TestRateLimit_SuksesMereset`: 4 salah, 1 benar, 4 salah lagi -> belum terkunci.
- `TestRateLimit_IPMelebihi`: 601 percobaan dari satu IP -> ke-601 GalatTunggu tanpa query DB (boleh pakai NIS tidak ada).
- `TestRateLimit_Paralel` ⚡: 50 goroutine PIN salah akun sama -> tanpa race, dan sesudahnya akun terkunci (PIN benar mendapat GalatTunggu). Catat di HANDOFF bahwa cek Sisa lalu Gagal tidak atomik (MINOR HO-081), jadi lebih dari MaksGagalAkun percobaan paralel bisa mencapai DB; jangan menguji batas atas itu.
- `TestGalatTunggu_Pesan`.

File boleh diubah: `internal/batas/laju.go`, `laju_test.go`, `internal/auth/terbatas.go`, `terbatas_test.go` (semua baru), `docs/TODO.md`, `docs/HANDOFF.md`.
DILARANG: `internal/sesi/**` (Codex paralel SE-04/SE-08), `internal/batas/batas.go`, `internal/auth/kontrak.go`, `siswa.go`, `sesi.go`, paket lain. Tidak ada dependensi baru.
Kriteria terima: tes gagal dulu (tempel), `gofmt -l` kosong, `go vet ./...`, `CBT_WAJIB_DB=1 go test -race -count=1 ./internal/batas ./internal/auth` hijau, `make check` hijau.
Di luar scope: handler HTTP, header Retry-After, login staf (AU-04 belum ada), penyimpanan hitungan di DB.
