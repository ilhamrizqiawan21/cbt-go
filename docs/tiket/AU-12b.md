# AU-12b: Login siswa, beranda siswa, konfirmasi + mulai ujian, pemasangan API siswa [UI] [DB-baca]
Eksekutor: Gemini
Dep: AU-06 [x], AU-08a [x], UJ-06 [x] (MulaiTerbatas), SE-02 [x], PL-15 [x], MS-02b [x]. Langkah C (pemasangan `apisiswa`) menunggu AU-12a [x].
Mencakup: AU-12 (sisi HTML), AU-08b siswa (handler pembatas login siswa).
Konteks: G-026/G-038 (device token, takeover), G-030 O-1 (siswa tidak melihat nilai), G-044 (pembatas token), G-046 (jenis perangkat), G-055/G-056 (arsitektur halaman), G-062 (apisiswa), G-063 (tiket ini), mockup S1 `docs/mockups/png/s1-siswa-hp-masuk.png`, S2 `s2-siswa-hp-konfirmasi.png`, S6 `s6-siswa-hp-terkirim.png`, L1/L2 untuk laptop. Beranda siswa (daftar ujian) belum ada di mockup: pakai kartu dari `komponen.html`, satu kolom, tanpa pola baru.

## Kontrak (sudah ditulis Claude, JANGAN diubah)
- `internal/sesi/ujian_siswa_kontrak.go`: `UjianSiswa`, `Jendela`, `MaksUjianSiswa`, `DaftarUjianSiswa`, `AmbilUjianSiswa`.
- `internal/halaman/kontrak.go`: `Deps.MasukSiswa/UjianSiswa/Pemulai`, `PembacaUjianSiswa`, "Rute AU-12b siswa" (teks persis).

## Langkah A: domain baca (`internal/sesi/ujian_siswa.go`, baru)
Satu query per method, tanpa tx. `Jendela` dihitung di SQL (CASE terhadap NOW()), bukan di Go.

## Langkah B: halaman siswa
- `internal/halaman/siswa_masuk.go` (login/logout siswa), `internal/halaman/siswa_ujian.go` (beranda, konfirmasi, mulai), template `web/templates/halaman/siswa-login.html`, `siswa-beranda.html`, `siswa-konfirmasi.html`, `siswa-terkirim.html`; `pasang.go`; ubah `tanganiLogoutPost` sesuai kontrak.
- `cmd/server/main.go`: `MasukSiswa` -> `auth.MasukSiswaTerbatas(ctx, conn, penyimpan, pembatas, in)`; satu `sesi.BaruLayananDB(conn, akses.Baru(conn))` dipakai `UjianSiswa` dan sebagai dasar `Pemulai: sesi.BaruMulaiTerbatas(layananSesi, batas.Baru(sesi.MaksSalahToken, sesi.JedaSalahToken, time.Now))` (G-044; jam proses hanya untuk pembatas di memori, bukan keputusan jadwal).
- Field NIS: `inputmode` biasa (NIS bisa berisi huruf), `autocomplete="username"`; PIN: `inputmode="numeric"`, `autocomplete="current-password"`, `type="password"`, `maxlength="6"`, tombol lihat sandi seperti login staf.
- Teks persis kontrak. Tanpa emoji, tanpa ilustrasi baru.

## Langkah C: pasang `apisiswa` (HANYA bila AU-12a [x] di `docs/TODO.md`)
`Rute` di main.go memanggil `halaman.Pasang` lalu `apisiswa.Pasang(m, apisiswa.Deps{Log: log, Sesi: layananSesi})` (instance yang sama). Bila AU-12a belum [x] saat langkah A dan B selesai: BERHENTI di sini, tulis di HANDOFF bahwa langkah C tertunda, status AU-12b tetap [r] untuk A+B.

## Tes wajib (tulis dulu, tunjukkan gagal)
`internal/sesi/ujian_siswa_test.go` [DB] (fixture `mulaiBaru`):
1. `TestDaftarUjianSiswa_Kelas`: ujian kelas lain tidak muncul; ujian kemarin tanpa sesi tidak muncul; ujian kemarin dengan sesi `keluar_paksa` muncul; tiga jendela (NOW()-1j..+1j terbuka, +1j..+2j belum_dibuka, -2j..-1j hari ini ditutup) dengan urutan sesuai kontrak; PerluToken benar; JumlahSoal benar (0 dan 3 soal).
2. `TestDaftarUjianSiswa_Susulan`: sesi dengan `susulan_mulai/selesai` memakai jendela susulan.
3. `TestDaftarUjianSiswa_Kueri`: `testdb.BaruHitung`, 1 vs 30 ujian -> jumlah statement sama (konstanta bernama = 1).
4. `TestAmbilUjianSiswa`: ujian kelas lain -> ErrBukanPeserta; ujian tidak ada -> ErrBukanPeserta; sesi ada -> SesiID/StatusSesi terisi.
`internal/halaman/siswa_ujian_test.go` dan `siswa_masuk_test.go` (tiruan, tanpa DB):
5. Login: sukses 303 /siswa + cookie HttpOnly SameSite=Lax; kredensial salah 401 satu pesan, NIS diisi ulang, PIN tidak ada di HTML; GalatTunggu 429 + Retry-After dibulatkan ke atas; IP = host RemoteAddr (tanpa port); TokenLama dari cookie lama; siswa sudah login -> GET /siswa/login 303 /siswa.
6. Logout: pelaku siswa -> 303 /siswa/login; staf -> /login (tes lama tetap).
7. Akses: tanpa login GET /siswa -> 303 /siswa/login; staf -> 403 HTML.
8. Beranda: aksi per status/jendela persis kontrak (Mulai/Lanjutkan/Jawaban terkirim/Dibuka pukul/Sudah ditutup), kosong -> teks kosong; judul ter-escape.
9. Konfirmasi: sedang_ujian -> 303 /siswa/sesi/{sesi}; selesai -> halaman terkirim TANPA angka nilai; teks perangkat hp vs laptop memakai BatasPelanggaran; field token hanya bila PerluToken; jendela belum_dibuka -> tombol `disabled`.
10. Mulai: tiruan Pemulai menerima Perangkat dari pelaku + token ter-trim; sukses 303 `/siswa/sesi/{id}`; tiap galat kontrak -> status + teks persis; GalatTunggu -> Retry-After; token tidak diisi ulang di HTML saat salah.
11. POST cross-site (login siswa dan mulai) -> 403 lewat `httpx.NewRouter`.
12. (langkah C) `cmd/server`: tes perakitan `Rute` lengkap dengan Renderer nyata + halaman + apisiswa tidak panik (lihat AU-12a Revisi 1).

## Bukti mutasi (wajib ditempel; kembalikan sesudahnya)
a. Filter kelas di DaftarUjianSiswa dihapus -> tes 1 FAIL.
b. Jendela dihitung dengan `time.Now()` Go yang digeser 2 jam -> tes 1 FAIL (atau tunjukkan jendela dihitung di SQL).
c. Perangkat diambil dari form (field `siswa_id`) -> tes 10 FAIL.
d. Halaman terkirim menampilkan `nilai_akhir` -> tes 9 FAIL.

## Verifikasi browser (playwright-cli, DB `cbt_test_*` sintetis, hapus sesudahnya)
Data: 1 kelas, 2 siswa, 3 ujian (terbuka dengan token, belum dibuka, terbuka tanpa token), soal sintetis. Alur di 360 px (UA HP: `--device` atau header User-Agent Android) dan 1280 px (UA desktop): login salah -> pesan; login benar -> beranda; buka ujian bertoken -> token salah -> pesan inline; token benar -> 303 ke `/siswa/sesi/{id}` (404 wajar sampai UI-03; catat URL). Kembali ke beranda -> tombol "Lanjutkan". Login siswa yang sama dari konteks peramban kedua lalu buka beranda di konteks pertama -> diarahkan login (takeover). Teks perangkat berbeda HP vs laptop. Terang dan gelap, konsol 0 galat, scrollWidth = lebar viewport. Tempel keluaran eval dan path tangkapan layar (di luar repo).

File boleh diubah: `internal/sesi/ujian_siswa.go` (baru), `internal/sesi/ujian_siswa_test.go` (baru), `internal/halaman/siswa_masuk.go`, `internal/halaman/siswa_ujian.go`, tes keduanya (baru), `internal/halaman/masuk.go` (hanya logout), `internal/halaman/pasang.go`, `internal/halaman/halaman_test.go`, `web/templates/halaman/siswa-*.html` (baru), `web/templates/layout/siswa.html` (bila perlu), `web/static/css/app.css`, `web/static/js/dasar.js`, `cmd/server/main.go`, `cmd/server/*_test.go`, `docs/TODO.md`, `docs/HANDOFF.md`.
DILARANG: file kontrak (`*_kontrak.go`, `internal/halaman/kontrak.go`, `internal/apisiswa/kontrak.go`), `internal/sesi` selain dua file baru, `internal/auth/**`, `internal/apisiswa/**`, `internal/httpx/**` (Codex AU-12a Revisi 1), `docs/API.md`, migrasi, `go.mod`/`go.sum`.
Kriteria terima: tes gagal dulu (tempel), `gofmt -l` kosong, `go vet ./...`, `go test -race -count=3 ./internal/halaman ./cmd/server`, `CBT_WAJIB_DB=1 go test -race -count=2 -run 'UjianSiswa' ./internal/sesi`, `make check` DENGAN `TEST_DATABASE_DSN` dari `.env.example` (grep, jangan source) dan `CBT_WAJIB_DB=1`; keluaran asli ditempel; bukti browser; Design Gate antislop.
Di luar scope: halaman ujian `/siswa/sesi/{id}` (UI-03), layar status S4/S5 (UI-04), realtime, ganti PIN oleh siswa.

---

## Putaran 2 (2026-12-08, HO-150): Langkah C + Langkah D
AU-12a sudah [x] (HO-148), jadi Langkah C tidak terhalang lagi. Langkah A+B sudah [x], jangan diubah kecuali yang disebut di bawah.

### Langkah C (lihat bagian di atas)
- `cmd/server/main.go`: di `Rute`, sesudah `halaman.Pasang(mux, halamanDeps)` panggil `apisiswa.Pasang(mux, apisiswa.Deps{Log: log, Sesi: layananSesi})`. Pakai instance `layananSesi` yang SAMA dengan `UjianSiswa` dan `Pemulai`, jangan buat `BaruLayananDB` kedua.
- Tes 12 (`cmd/server/*_test.go`): rakit `Rute` lengkap seperti di main.go (Renderer nyata, halaman + apisiswa) lewat `httpx.NewRouter`. Wajib: tidak panik; `GET /api/sesi/1/soal` tanpa login -> 401 JSON dengan `Cache-Control: no-store` (bukan redirect HTML); `GET /siswa` tanpa login -> 303 `/siswa/login`; `DELETE /api/sesi/1/soal` -> 405.
- Bila rakitan main.go saat ini sulit diuji tanpa DB, ekstrak fungsi kecil di `cmd/server` (mis. `pasangRute(mux, halamanDeps, apiDeps)`) yang dipanggil main.go dan tes. Jangan ubah paket lain.

### Langkah D (temuan HO-148, G-064)
D1. MINOR `GET /` per peran. Kontrak baru di `internal/halaman/kontrak.go` (bagian Rute, `GET /{$}`): tanpa pelaku -> 303 `/login`; admin -> `/admin`; guru -> `/guru`; siswa -> `/siswa`; peran tak dikenal -> `/login`. Ubah `tanganiRoot` di `internal/halaman/masuk.go`; pakai ulang `tujuanBeranda` bila cocok (boleh diperluas untuk siswa, tetapi `POST /login` staf tetap hanya ke /admin atau /guru).
  Tes 13 (`internal/halaman/halaman_test.go` atau `masuk_test.go`, tabel): empat kasus pelaku + tanpa pelaku -> status 303 dan `Location` persis. Tambah satu kasus: siswa membuka `GET /admin` -> 403, lalu `GET /` -> 303 `/siswa` (tautan "Kembali ke beranda" di halaman galat sekarang berujung benar; template galat tidak diubah).
D2. NIT zona waktu. `internal/halaman/siswa_ujian.go`: `time.LoadLocation("Asia/Jakarta")` tidak boleh dipanggil per render. Satu variabel paket `zonaWIB` diisi sekali (fallback `time.FixedZone("WIB", 7*3600)`), dipakai `formatJamWIB` dan `formatRentangUjian`. Jangan impor helper tak-terekspor dari `internal/tampilan`, dan jangan ubah paket itu.
  Tes: tes beranda yang ada tetap hijau (teks jam tidak berubah). Tidak perlu tes baru untuk D2.

### Bukti mutasi putaran 2 (tempel, kembalikan sesudahnya)
e. Hapus `apisiswa.Pasang` dari rakitan -> tes 12 FAIL.
f. `tanganiRoot` selalu ke `/login` (perilaku lama) -> tes 13 FAIL untuk kasus siswa/admin/guru.

### Verifikasi browser (singkat, DB `cbt_test_*` sintetis, hapus sesudahnya)
360 px: login siswa -> buka `/admin` -> 403 -> klik "Kembali ke beranda" -> mendarat di `/siswa`. Login admin di konteks lain -> buka `/` -> `/admin`. Dari konteks siswa, `fetch('/api/sesi/<id sesi siswa itu>/soal')` menjawab JSON (bukan HTML 404); sesi didapat dari mulai ujian lewat beranda. Konsol 0 galat. Tempel keluaran eval.

### File boleh diubah (putaran 2)
`cmd/server/main.go`, `cmd/server/*_test.go`, `internal/halaman/masuk.go`, `internal/halaman/siswa_ujian.go`, `internal/halaman/halaman_test.go`, `internal/halaman/masuk_test.go` (bila ada), `docs/TODO.md`, `docs/HANDOFF.md`.
DILARANG: semua file kontrak, `internal/apisiswa/**`, `internal/tampilan/**`, `internal/auth/**`, `internal/sesi/**`, `internal/httpx/**`, template, CSS/JS, migrasi, `go.mod`/`go.sum`, `.env.example`.
Kriteria terima: tes 12 dan 13 gagal dulu (tempel), `gofmt -l cmd internal` kosong, `go vet ./...`, `go test -race -count=3 ./internal/halaman ./cmd/server`, `make check` dengan `TEST_DATABASE_DSN` dari `.env.example` (grep, jangan source) dan `CBT_WAJIB_DB=1`; keluaran asli ditempel; bukti mutasi e dan f; bukti browser. Sesudah lulus semua, AU-12b dan AU-12 di TODO boleh diusulkan [r].
