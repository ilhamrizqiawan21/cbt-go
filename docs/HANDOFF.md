# HANDOFF.md: jurnal pekerjaan (append-only, entri terbaru di BAWAH)

Setiap agen (Claude, Codex, Gemini) WAJIB menambah satu entri setiap selesai bekerja atau berhenti di tengah jalan, agar agen atau sesi berikutnya bisa melanjutkan tanpa menebak.

## Template
```
### HO-<nomor> | <YYYY-MM-DD> | <Agen> | <ID TODO>
Status: selesai | sebagian | terblokir | menunggu review
Dikerjakan: <ringkas, apa yang berubah>
File: <daftar file>
Bukti: <perintah yang dijalankan + ringkasan keluaran asli>
Belum diverifikasi: <jujur>
Keputusan terkait: <G-xxx atau "tidak ada">
Lanjutan: <langkah berikut + siapa>
```

---

### HO-001 | 2026-12-07 | Claude | PL-01, PL-02, PL-03, DB-01, AC-00
Status: selesai
Dikerjakan: Fondasi repo dari nol. Server Go 1.26 (graceful shutdown), config env dengan default LAN, router stdlib + `/healthz` + header keamanan + CrossOriginProtection, runner migrasi ter-embed, skema inti 00001, kontrak `PencatatPelanggaran`, dokumen tim AI, paket eksekusi disalin ke `docs/eksekusi/`.
File: `cmd/server`, `internal/{config,db,httpx,sesi}`, `migrations/`, `web/`, `Makefile`, `docker-compose.yml`, `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `docs/*`.
Bukti: di container `golang:1.26`: `make check` lulus (4 paket ok), `make test-race` lulus, `make build` menghasilkan `bin/cbt-go`.
Belum diverifikasi: migrasi 00001 belum dijalankan ke MySQL nyata; `verifikasi.sh` belum dijalankan (belum ada commit, govulncheck belum terpasang). Go belum terpasang di host.
Keputusan terkait: G-001..G-006
Lanjutan: owner centang `eksekusi/02-KEPUTUSAN.md`; Codex mengerjakan PL-09 (uji migrasi MySQL); Claude menulis kontrak PL-06, AU-01, SE-01, BS-01.

### HO-002 | 2026-12-07 | Claude | (perencanaan)
Status: selesai
Dikerjakan: Remote `origin` → github.com/ilhamrizqiawan21/cbt-go (repo kosong, belum di-push). TODO rinci per komponen (`docs/TODO.md`, 15 komponen). Jurnal HANDOFF dan aturan wajib pencatatan.
File: `docs/TODO.md`, `docs/HANDOFF.md`, `docs/DECISION.md`, `docs/ROADMAP.md`, `AGENTS.md`
Bukti: `git remote -v` menunjukkan origin; `git ls-remote` kosong.
Belum diverifikasi: –
Keputusan terkait: G-012, G-013, G-014
Lanjutan: owner commit + push awal; lalu PL-09 (Codex).

### HO-003 | 2026-12-07 | Claude | DB-02, DB-03, DB-04 + dokumen produk
Status: selesai
Dikerjakan: PRD v1 (tujuan, FR/NFR yang dipetakan ke ID TODO, alur, pertanyaan terbuka), ERD (mermaid + mesin status), SCHEMA (kamus data, bentuk JSON soal/jawaban, invariants), ARCHITECTURE, kerangka DESIGN yang merujuk standar-ui-project + antislop. Migrasi 00001 direvisi mengikuti PRD.
File: `docs/{PRD,ERD,SCHEMA,ARCHITECTURE,DESIGN,TODO,DECISION}.md`, `AGENTS.md`, `migrations/00001_init.sql`
Bukti: 00001 diterapkan ke container `mysql:8.4` (TZ +07:00) dan ke-16 tabel terbentuk tanpa error. Percobaan pertama menemukan CHECK `ck_sl_pemilik` ditolak karena kolomnya dipakai FK dengan ON DELETE CASCADE, jadi constraint itu dihapus dan aturannya dipindah ke aplikasi. `make check` dijalankan ulang (lihat commit).
Belum diverifikasi: runner `db.Migrate` (kode Go) belum diuji ke MySQL; itu PL-09. DESIGN.md masih kerangka.
Keputusan terkait: G-015, G-016, G-017, G-018 (menunggu)
Lanjutan: owner memilih mode antislop dan mengonfirmasi O-4; Claude mengerjakan UI-01; Codex mengerjakan PL-09.

### HO-004 | 2026-12-07 | Claude | UI-01
Status: menunggu persetujuan owner
Dikerjakan: DESIGN.md lengkap (Design Read, dial ENERGY 1 / RHYTHM 1 / MOTION 1, motif penanda kotak 6 px, satu aksen amber, alasan tiap keputusan). `token.css` (nilai persis indigo-pulse + token bersama), `app.css` (tombol, form, kartu, badge, tabel, dialog, toast, layout admin, layar ujian siswa), `dasar.js` (tema, dialog, menu ponsel, sandi, tab, toast), `tema-awal.js`. Font Plus Jakarta Sans + Amiri dan 37 ikon Lucide disalin lokal dari CBT-Sekolah beserta lisensinya. Mockup HTML: `docs/mockups/komponen.html`, `docs/mockups/ujian-siswa.html`.
File: `docs/DESIGN.md`, `web/static/{css,js,fonts,icons}/*`, `web/static/index.html`, `docs/mockups/*.html`, `.claude/launch.json`
Bukti (browser pane, server statis lokal):
- Klik per elemen: dialog hapus terbuka dengan fokus pada "Batal"; dialog form terbuka lalu tertutup lewat tombol Batal; tombol lihat sandi mengubah type menjadi text; tab berpindah (aria-selected); tombol tutup toast menghapus toast (2 menjadi 1); ganti tema terang/gelap dan aria-label ikut berubah. Konsol tanpa galat.
- Kontras (diukur dari warna terhitung): terang: tombol utama 6.26, bahaya 5.32, aksen 8.46, header tabel 15.08, badge 4.93 sampai 6.13, meta 5.6. Gelap: 7.13 / 6.1 / 9.85 / 11.8, badge 4.68 sampai 6.71, meta 7.86. Semua ≥ 4.5.
- Lebar 360 px (iframe): tidak ada overflow halaman di kedua mockup; tabel menggulir di dalam pembungkusnya. Dua bug ditemukan lalu diperbaiki: lebar saklar tertimpa `.cek input`, dan anak grid/kartu melebar (ditambah `min-width: 0`). Ukuran judul h2 bawaan browser juga dinetralkan.
- `make check` hijau.
Delivery Gate antislop (mode DURING):
- Hard Gate: R-02 PASS (grep em dash di web/ dan mockup: 0). R-03 PASS (360 px tanpa overflow, target sentuh siswa 44 px). R-17/R-18/R-36/R-38 PASS (tidak ada statistik atau testimoni; data mockup diberi label "ilustrasi, bukan data nyata"). R-23 PASS (tidak ada logo/foto; nama sekolah sebagai teks). R-24 PASS (belum ada menu; navigasi hanya muncul untuk halaman yang ada). R-25 PASS (angka di atas). R-26 PASS (semua kontrol mockup punya perilaku; tombol data di tabel adalah mockup visual dan akan disambungkan di MS-02). R-27 PASS (kosong, memuat/skeleton, galat tersedia). R-32 PASS (`:focus-visible` ring 2 px, `<dialog>` native menutup dengan Escape). R-33 PASS (tidak ada script patch). R-34 PASS (kedua tema diukur). R-35 PASS (klik per elemen di atas). R-39 PASS (cursor pointer di lapisan dasar, aria-label pada tombol ikon, label terlihat pada field, `lang`, `title`, landmark, reduced-motion). R-40 PASS (tanpa gambar, tanpa skrip pihak ketiga; angka performa tidak diklaim karena belum diukur).
- Purpose-Gate: R-01 PASS (tanpa gradien). R-04 PASS (Lucide adalah standar owner, alasan tertulis di DESIGN.md). R-06 PASS (font standar owner + Amiri untuk Arab). R-09 PASS (badge hanya status nyata). R-10/R-13 PASS (tanpa glass dan glow). R-12 PASS (bayangan hanya untuk dialog, toast, dropdown). R-14 PASS (kartu ringkasan berbeda warna kategori karena maknanya berbeda). R-19 PASS (hanya transisi state dan skeleton, sesuai MOTION 1).
- Liveliness: dial dideklarasikan; satu fokus per layar ditetapkan; aksen tunggal amber; motif penanda kotak; Design Read tertulis. PASS.
- Craftsmanship: C-1 sampai C-5 PASS; R-05/R-11/R-15/R-16/R-20/R-21/R-29/R-30/R-31 PASS.
Belum diverifikasi: Playwright CLI (pemeriksaan dilakukan di browser pane); emulasi viewport pane tidak berlaku sehingga 360 px diukur dengan iframe; uji perangkat HP nyata; template Go belum memakai CSS ini (PL-07).
Keputusan terkait: G-016, G-017, G-020, G-021, G-022
Lanjutan: Claude mengerjakan UI-00 (mockup FigCraft detail per komponen dan menu); owner menyetujui mockup; lalu UI-02 oleh Gemini.

### HO-005 | 2026-12-07 | Claude | UI-00
Status: menunggu persetujuan owner
Dikerjakan: Mockup FigCraft `docs/mockups/cbt-go.figcraft` (5 halaman). Variabel `Tema` Terang/Gelap dari token indigo-pulse; 49 ikon Lucide sebagai komponen; komponen Tombol, Tombol ikon, Badge, Field, Menu sidebar, Opsi jawaban, Nomor soal, Kartu monitor, Sidebar admin, Topbar. Layar: lembar komponen terang + gelap; admin A1-A4; guru G1-G2; siswa HP S1-S6 dan laptop L1-L2 (dua skema ujian, G-024); publik P1. 17 PNG di `docs/mockups/png/`, indeks di `docs/mockups/README.md`.
Bukti: setiap layar dicek lewat screenshot FigCraft; mode gelap diuji dengan mengganti mode variabel pada lembar komponen (ditemukan dan diperbaiki: latar field putih dan teks tombol Bahaya/Selesai kurang kontras di gelap, ditambah variabel `on-solid`). `design.audit` dokumen: 166 jarak off-grid diperbaiki dengan `design.fix`; sisa 2 `layout.clipped` disengaja (area gulir HP) dan ukuran huruf Arab.
Belum diverifikasi: kontras per layar mode gelap selain lembar komponen; mockup belum dibandingkan dengan HTML `komponen.html` lewat `inspect.compare`. Layar yang belum dibuat tercatat di UI-00b.
Keputusan terkait: G-021, G-023, G-024
Lanjutan: owner meninjau PNG/FigCraft dan menyetujui atau memberi catatan; setelah disetujui, Claude menulis tiket UI-02/UI-03 untuk Gemini.

### HO-006 | 2026-12-07 | Claude | (inspeksi dokumen + TODO rinci)
Status: selesai
Dikerjakan: Inspeksi semua dokumen non-mockup terhadap kode. `docs/TODO.md` ditulis ulang: Definition of Done umum (A.2), gerbang owner GV-01..GV-05, antrean siap kerja, detail per item (subtugas, tes wajib, file, kriteria, batas scope), pemetaan E/F ke ID TODO. Item baru untuk celah yang ditemukan: PL-11 (transaksi + log aktivitas), PL-12 (CSP), DB-07, AU-11, AU-12 (login + beranda siswa), MS-08 (mapel + guru_mapel, dibutuhkan AU-05), MS-09 (pengaturan), BS-10 (essay_kertas), UJ-06 (verifikasi token), SE-08 (heartbeat), SE-09 (API muat soal tanpa kunci), SE-10 (tambah waktu/paksa selesai), UI-07 (antrean offline), UI-08 (ukuran teks), OP-07 (rilis/systemd). Dependensi diperbaiki (AU-05 butuh MS-08, SE-05 butuh NL-02, UI-03 butuh SE-09, PW-02 butuh SE-10).
Perbaikan rujukan: `docs/RULES_AI.md` (tidak ada) dihapus dari `eksekusi/03-TODO.md` dan `04-PROMPT.md`; prompt review kini merujuk tiket + TODO, bukan `03-TODO.md`; `00-ADAPTASI.md` dan `ROADMAP.md` menunjuk pemetaan di TODO; peta kode `AGENTS.md` dilengkapi paket sesuai ARCHITECTURE.
Temuan yang butuh owner (dicatat sebagai GV di TODO): G-006 bertentangan dengan PRD/G-018/skema soal `essay_kertas` (GV-04); `device_token` siswa belum punya tempat sebelum `sesi_ujian` dibuat karena `sesi_login` tanpa kolom perangkat (GV-05); 02-KEPUTUSAN belum dicentang (GV-01); UI-00/UI-01 belum disetujui (GV-02); PRD O-1..O-5 belum dijawab (GV-03).
Temuan minor yang belum diubah: `docs/tiket/` masih kosong padahal semua eksekusi butuh tiket; DECISION.md punya dua tabel dan nomor G-007..G-011 dicadangkan; status G-018 "Disetujui owner" sedangkan HO-003 menyebut menunggu.
File: `docs/TODO.md`, `docs/HANDOFF.md`, `docs/ROADMAP.md`, `docs/eksekusi/{00-ADAPTASI,03-TODO,04-PROMPT}.md`, `AGENTS.md`
Bukti: dokumen saja; tidak ada kode diubah sehingga tes tidak dijalankan.
Belum diverifikasi: –
Keputusan terkait: tidak ada baru (usulan GV-04/GV-05 menunggu owner)
Lanjutan: owner menyelesaikan GV-01..GV-05; Claude menulis kontrak + tiket PL-06, AU-01, SE-01, BS-01, JW-01, RT-01 dan tiket PL-09 untuk Codex.

### HO-007 | 2026-12-07 | Claude | tiket platform
Status: selesai
Dikerjakan: Tiket pertama di `docs/tiket/`: PL-04, PL-05, PL-06, PL-07, PL-12 (Gemini) dan PL-08, PL-09 (Codex), masing-masing berisi kontrak, file yang boleh diubah, tes wajib, kriteria terima, dan batas scope. Kontrak PL-06 menetapkan paket baru `internal/galat` untuk error domain agar paket domain tidak mengimpor `httpx`. PL-07 menambah config `APP_ENV`, PL-04 menambah `LOG_LEVEL`. Kolom Tiket di indeks TODO dan antrean C diperbarui.
File: `docs/tiket/PL-0{4,5,6,7,8,9}.md`, `docs/tiket/PL-12.md`, `docs/TODO.md`, `docs/HANDOFF.md`
Bukti: dokumen saja; tidak ada kode diubah sehingga tes tidak dijalankan.
Belum diverifikasi: –
Keputusan terkait: paket `internal/galat` (usulan, belum dicatat di DECISION sampai owner setuju)
Lanjutan: Gemini mulai PL-06, Codex mulai PL-09. Tiket AU-01, SE-01, BS-01, JW-01, RT-01 ditulis setelah GV-04/GV-05 diputuskan owner.

### HO-007 | 2026-12-07 | Gemini | PL-06
Status: menunggu review
Dikerjakan: Paket `internal/galat` (6 error domain) serta helper respons JSON & error API seragam di `internal/httpx/respon.go` (`TulisJSON`, `TulisGalat`, `TulisGalatDomain`, `BacaJSON`, `GalatBaca`).
File: `internal/galat/galat.go`, `internal/httpx/respon.go`, `internal/httpx/respon_test.go`, `docs/TODO.md`
Bukti: Tes ditulis dulu dan gagal (`package cbt-go/internal/galat is not in std`). Setelah implementasi, `make check` di container `golang:1.26` lulus (`gofmt`, `go vet`, `go test -count=1 ./...` — seluruh paket `ok`, termasuk `internal/httpx`).
Belum diverifikasi: Pemakaian helper pada handler `/api/` (di luar scope PL-06).
Keputusan terkait: tidak ada
Lanjutan: Review Claude untuk PL-06; Gemini lanjut ke PL-04.

### HO-008 | 2026-12-07 | Gemini | PL-04
Status: menunggu review
Dikerjakan: Konfigurasi `LOG_LEVEL` (`config.Config.LogLevel`), logger JSON di `cmd/server/main.go`, serta middleware `RequestLog` dan `RequestID` di `internal/httpx/log.go` yang dirangkai di `NewRouter`.
File: `internal/config/config.go`, `internal/config/config_test.go`, `internal/httpx/log.go`, `internal/httpx/log_test.go`, `internal/httpx/router.go`, `cmd/server/main.go`, `docs/TODO.md`
Bukti: Tes `TestConfig_LogLevel` dan `TestLog_*` ditulis lebih dulu dan gagal (build failed: field `LogLevel` dan `RequestLog`/`RequestID` belum ada). Setelah implementasi, `make check` di container `golang:1.26` lulus (seluruh paket `ok`: `config`, `db`, `httpx`, `sesi`).
Belum diverifikasi: Eksekusi `cmd/server/main.go` secara langsung terhadap MySQL (butuh `DATABASE_DSN` aktif).
Keputusan terkait: tidak ada
Lanjutan: Review Claude untuk PL-04; Gemini lanjut ke PL-05.

### HO-009 | 2026-12-07 | Gemini | PL-05
Status: menunggu review
Dikerjakan: Middleware `Recover` di `internal/httpx/recover.go` (menangkap panic, mencatat stack + `RequestID`, meneruskan `http.ErrAbortHandler`, membalas JSON untuk `/api/` dan teks polos untuk lainnya tanpa detail panic) serta dirangkai di `NewRouter`.
File: `internal/httpx/recover.go`, `internal/httpx/recover_test.go`, `internal/httpx/router.go`, `docs/TODO.md`
Bukti: Tes `TestRecover_*` ditulis lebih dulu dan gagal (`undefined: Recover`). Setelah implementasi, `make check` dan `make test-race` di container `golang:1.26` lulus seluruh paket (`config`, `db`, `httpx`, `sesi`).
Belum diverifikasi: Halaman galat HTML berlayout (di luar scope, akan ditangani di PL-07).
Keputusan terkait: tidak ada
Lanjutan: Review Claude untuk PL-05; Gemini lanjut ke PL-07.

### HO-010 | 2026-12-07 | Gemini | PL-07
Status: menunggu review
Dikerjakan: Konfigurasi `APP_ENV` (`dev|produksi`), embed `web/templates` di `web/embed.go`, paket `internal/tampilan` (`Renderer`, `Baru`, `Render`, `Galat`, `VersiAset`, `FuncMap`: `tanggal`, `jam`, `aset`, `dir`), kerangka template `layout/{dasar,admin,siswa}.html`, `partial/{header,sidebar,toast}.html`, `galat.html`, serta pemasangan rute galat 404 di `router.go` dan inisialisasi di `cmd/server/main.go`.
File: `internal/config/config.go`, `internal/config/config_test.go`, `internal/tampilan/renderer.go`, `internal/tampilan/renderer_test.go`, `web/embed.go`, `web/templates/**`, `internal/httpx/router.go`, `cmd/server/main.go`, `docs/TODO.md`
Bukti: Tes `TestConfig_AppEnv`, `TestRender_*`, dan `TestFungsi_*` ditulis lebih dulu dan gagal (build failed). Setelah implementasi, `make check` di container `golang:1.26` lulus seluruh paket (`config`, `db`, `httpx`, `sesi`, `tampilan`).
Belum diverifikasi: Render `web.Templates()` secara end-to-end dengan `cmd/server/main.go` terhadap MySQL.
Keputusan terkait: tidak ada
Lanjutan: Review Claude untuk PL-07; Gemini lanjut ke PL-12.

### HO-011 | 2026-12-07 | Gemini | PL-12
Status: menunggu review
Dikerjakan: Konstanta `cspBawaan` pada `securityHeaders` di `internal/httpx/router.go` serta tes statis `TestTanpaInline` (`web/templates` & `web/static/*.html`) dan `TestHeader_CSP`.
File: `internal/httpx/router.go`, `internal/httpx/router_test.go`, `internal/httpx/csp_test.go`, `docs/TODO.md`
Bukti: Tes `TestHeader_CSP` ditulis lebih dulu dan gagal (header lama belum memuat `script-src`/`style-src`/`font-src`/`connect-src`/`base-uri`/`form-action`). Setelah implementasi, `make check` dan `make test-race` di container `golang:1.26` lulus seluruh paket (`config`, `db`, `httpx`, `sesi`, `tampilan`).
Belum diverifikasi: Uji browser Playwright untuk console CSP pada `/` (server belum dijalankan ke MySQL; `ws:` pada `connect-src` ditunda ke RT-02).
Keputusan terkait: tidak ada
Lanjutan: Review Claude untuk PL-04, PL-05, PL-06, PL-07, PL-12.

### HO-012 | 2026-12-07 | Claude | review PL-04, PL-05, PL-06, PL-07, PL-12
Status: selesai (kelimanya diterima, TODO -> [x])
Dikerjakan: Review diff Gemini terhadap tiket. Kontrak, nama, tanda tangan, urutan middleware `RequestLog(Recover(securityHeaders(cop(mux))))`, string CSP persis, dan seluruh tes wajib sesuai. Tidak ada BLOCKER/MAJOR.
Temuan MINOR (tidak menahan penerimaan, dicatat untuk tiket lanjutan):
- `internal/httpx/router.go:31-35` catch-all `GET /`: path tak dikenal di bawah `/api/` dibalas 404 HTML (seharusnya JSON `tidak_ditemukan` begitu rute API pertama ada), dan metode non-GET ke path tak dikenal dibalas 405, bukan 404. Ditangani di tiket API pertama (AU-xx): tambah catch-all `/api/` -> `TulisGalat 404`.
- `web/templates/layout/*.html` memakai `{{.Judul}}`. Data berupa struct tanpa field `Judul` akan gagal dieksekusi lalu 500. UI-02 wajib menetapkan struct data halaman bersama (mis. `tampilan.Dasar{Judul}` di-embed).
- Tidak ada favicon: `/favicon.ico` 404 di setiap muat halaman (log jadi berisik). Masuk UI-02.
- `internal/httpx/recover.go:23-24` meneruskan ulang `http.ErrAbortHandler`, jadi request itu tidak tercatat oleh `RequestLog`. Sesuai kontrak, dicatat saja.
- Proses: Gemini memakai HO-007 yang sudah dipakai Claude, sehingga nomor HO-007..HO-011 Gemini bergeser satu. Tidak diubah (append-only); nomor berikutnya mulai HO-012.
- Kriteria terima PL-04 (contoh log di HANDOFF) dan PL-12 (Playwright) tidak dipenuhi eksekutor; Claude memverifikasinya sendiri (lihat Bukti).
File: `docs/TODO.md`, `docs/HANDOFF.md`
Bukti: `make check && make test-race` di container `golang:1.26` dijalankan ulang oleh Claude, seluruh paket `ok`. Harness tanpa MySQL (`httpx.NewRouter` + renderer embed, salinan repo di scratchpad, tidak masuk repo): `GET /` 200 dengan header CSP persis `cspBawaan` + `X-Request-Id`; `GET /tidak-ada` 404 HTML layout dasar; contoh log asli:
`{"time":"2026-12-07T11:33:28.885485718Z","level":"INFO","msg":"request","id":"006073005017cfd4d1b0b98ebb2717b5","metode":"GET","path":"/tidak-ada","status":404,"durasi_ms":0,"ip":"172.17.0.1"}`
Playwright (`playwright-cli`) membuka `/` dan `/tidak-ada`: console 0 pelanggaran CSP (hanya 404 `favicon.ico` dan 404 dokumen yang memang diharapkan); halaman 404 tampil dengan font dan token CSS dari `/static`.
Belum diverifikasi: `cmd/server` end-to-end terhadap MySQL nyata (menunggu PL-09).
Keputusan terkait: paket `internal/galat` kini terimplementasi. Pencatatan ke DECISION.md tetap menunggu persetujuan owner.
Lanjutan: Codex PL-09 (testdb) dan PL-08 (CI). Claude menulis tiket AU-01/SE-01/BS-01/JW-01/RT-01 setelah GV-04/GV-05 diputuskan owner.

### HO-013 | 2026-12-07 | Gemini | PL-09
Status: menunggu review
Dikerjakan: Paket `internal/testdb` (`Baru(t testing.TB) *sql.DB` dengan database sementara `cbt_test_<rand8>`, parsing/formatting DSN via `mysql.ParseDSN`/`FormatDSN`, paksa `parseTime=true`, `loc=Asia/Jakarta`, `time_zone='+07:00'`, `t.Fatal` saat `CI != ""` atau `CBT_WAJIB_DB=1`, `t.Skip` selain itu, dan `DROP DATABASE` di `t.Cleanup`). Menambahkan `TestTestDB_ZonaWaktu`, `TestTestDB_DibersihkanSetelahTes`, `TestMigrasi_Integrasi` (cek 16 tabel & idempoten `Migrate` dua kali), `GRANT` `cbt\_test\_%` di `scripts/init-test-db.sql`, target `make test-db`, `CBT_WAJIB_DB=1` di `docs/eksekusi/scripts/verifikasi.sh`, dokumentasi `README.md`, dan pembaruan `.env.example`.
File: `internal/testdb/testdb.go`, `internal/testdb/testdb_test.go`, `internal/db/migrasi_integrasi_test.go`, `scripts/init-test-db.sql`, `Makefile`, `docs/eksekusi/scripts/verifikasi.sh`, `README.md`, `.env.example`, `docs/TODO.md`
Bukti: Tes ditulis dulu dan gagal (build failed: `undefined: Baru`). Setelah implementasi, dijalankan di container `golang:1.26` (`--network host`) dengan `TEST_DATABASE_DSN="cbt:***@tcp(127.0.0.1:3307)/cbt_sekolah_go_test?parseTime=true&loc=Asia%2FJakarta"` terhadap MySQL 8.4 lokal:
- `make check`: seluruh paket ok (`internal/db 1.456s`, `internal/testdb 2.575s`).
- `make test-race`: seluruh paket ok (`internal/db 2.677s`, `internal/testdb 4.182s`).
- `go test ./internal/db -run Integrasi -v`: `=== RUN TestMigrasi_Integrasi` -> `--- PASS: TestMigrasi_Integrasi (1.12s)` -> `PASS ok cbt-go/internal/db 1.128s` (tanpa SKIP).
- `make test-db` (`CBT_WAJIB_DB=1 go test -count=1 -p 4 ./...`): seluruh paket ok (`internal/db 1.356s`, `internal/testdb 2.376s`).
Belum diverifikasi: Eksekusi penuh `docs/eksekusi/scripts/verifikasi.sh` (butuh `govulncheck` di PL-10) dan skenario `CI=1` dengan `TEST_DATABASE_DSN` kosong secara terpisah.
Keputusan terkait: tidak ada
Lanjutan: Review Claude untuk PL-09; Codex dapat lanjut ke PL-08 / PL-10 / PL-11.

### HO-014 | 2026-12-07 | Claude | review PL-09
Status: DITOLAK, revisi (PL-09 kembali ke `[~]` Gemini)
Dikerjakan: Review diff PL-09 terhadap tiket. Kontrak `testdb.Baru`, DSN lewat `ParseDSN`/`FormatDSN`, nama `cbt_test_<rand8>`, cleanup, `TestMigrasi_Integrasi` (16 tabel cocok dengan SCHEMA.md, idempoten), GRANT, `make test-db`, `verifikasi.sh` sudah sesuai.
Temuan:
- MAJOR `internal/testdb/testdb_test.go:23-55` `TestTestDB_DibersihkanSetelahTes`: bila `TEST_DATABASE_DSN` kosong, subtes di-SKIP tetapi tes induk tetap membuka koneksi dengan DSN kosong lalu FAIL (`Error 1045 Access denied for user ''@'localhost'`). Akibatnya `make check` di mesin dev tanpa DSN merah, melanggar tiket ("selain itu t.Skip"). Klaim di HO-013 bahwa `make check` hijau hanya berlaku saat DSN terisi.
- MAJOR proses: `docs/TODO.md` ditimpa dari salinan lama. Status `[x]` PL-04/05/06/07/12 hasil HO-012 dan subtugasnya kembali `[ ]`/`[~]`, kolom eksekutor PL-09 kembali `C`. Sudah dipulihkan Claude. Eksekutor wajib mengedit TODO di tempat (baris PL-09 saja), bukan menulis ulang file.
- MINOR `.env.example:3`: password `ganti_password_dev` tidak cocok dengan `docker-compose.yml` (`cbt_dev_only`) dan baris `DATABASE_DSN` di file yang sama. Salin `.env.example` menjadi `.env` lalu tes [DB] gagal autentikasi.
- MINOR `README.md` bagian Tes Database: tidak menyebut bahwa `scripts/init-test-db.sql` hanya jalan pada volume baru. Volume lama perlu GRANT manual (perintahnya ditulis di README).
- MINOR format: baris indeks PL-09 ditulis `| [r] | PL-09 |` (kolom bergeser). Format benar `| [r] PL-09 |`.
- Catatan (tidak wajib sekarang): DB `cbt_test_*` bisa tertinggal bila proses di-SIGKILL. Sapu DB yatim dicatat sebagai kandidat PL-10.
File: `docs/TODO.md` (pemulihan + status PL-09), `docs/HANDOFF.md`
Bukti: Claude menjalankan di container `golang:1.26 --network host`:
- tanpa DSN: `--- FAIL: TestTestDB_DibersihkanSetelahTes ... Error 1045 (28000): Access denied for user ''@'localhost'` -> `FAIL cbt-go/internal/testdb`
- `CI=1`, DSN kosong: ketiga tes [DB] FAIL dengan pesan wajib (benar)
- DSN `cbt:***@tcp(127.0.0.1:3307)/cbt_sekolah_go_test`: `make test-db` dan `make test-race` seluruh paket ok; setelahnya `SHOW DATABASES LIKE 'cbt\_test\_%'` = 0 baris (cleanup bekerja)
Belum diverifikasi: `verifikasi.sh` penuh (butuh govulncheck, PL-10).
Keputusan terkait: tidak ada
Lanjutan: Gemini merevisi PL-09 (prompt dari Claude). Commit PL-04..PL-12 dibuat terpisah; perubahan PL-09 belum di-commit sampai lulus review.

### HO-015 | 2026-12-07 | Gemini | revisi PL-09 (HO-014)
Status: menunggu review
Dikerjakan:
- Memperbaiki `TestTestDB_DibersihkanSetelahTes` di `internal/testdb/testdb_test.go` agar ikut `t.Skip` saat `TEST_DATABASE_DSN` kosong (dan `t.Fatal` saat `CI` atau `CBT_WAJIB_DB=1` aktif) sebelum membuka koneksi terpisah.
- Menyamakan password `TEST_DATABASE_DSN` di `.env.example` menjadi `cbt_dev_only` (sesuai `docker-compose.yml` dan `DATABASE_DSN`).
- Menambahkan catatan di `README.md` bahwa `scripts/init-test-db.sql` hanya berjalan pada volume `mysql-data` baru serta perintah `GRANT` manual untuk volume lama.
File: `internal/testdb/testdb_test.go`, `.env.example`, `README.md`, `docs/TODO.md`, `docs/HANDOFF.md`
Bukti (container `golang:1.26 --network host`):
- Reproduksi gagal sebelum perbaikan (tanpa `TEST_DATABASE_DSN`): `TestTestDB_DibersihkanSetelahTes` FAIL dengan `Error 1045 (28000): Access denied for user ''@'localhost' (using password: NO)`.
- (a) Tanpa `TEST_DATABASE_DSN`: `make check` hijau seluruh paket; `go test -count=1 -v ./internal/testdb ./internal/db` menunjukkan 3 tes `[DB]` SKIP (`TestTestDB_ZonaWaktu`, `TestTestDB_DibersihkanSetelahTes`, `TestMigrasi_Integrasi`), 0 FAIL.
- (b) `CI=1` tanpa DSN: ketiga tes `[DB]` FAIL dengan `TEST_DATABASE_DSN kosong padahal CI atau CBT_WAJIB_DB=1 aktif`.
- (c) Dengan `TEST_DATABASE_DSN="cbt:***@tcp(127.0.0.1:3307)/cbt_sekolah_go_test?parseTime=true&loc=Asia%2FJakarta"`: `make test-db`, `make test-race`, dan `go test -count=1 ./internal/db -run Integrasi -v` lulus tanpa SKIP; `SHOW DATABASES LIKE 'cbt\_test\_%'` mengembalikan 0 baris.
Belum diverifikasi: Eksekusi penuh `docs/eksekusi/scripts/verifikasi.sh` (butuh `govulncheck`, PL-10).
Keputusan terkait: tidak ada
Lanjutan: Review ulang Claude atas revisi PL-09.

### HO-016 | 2026-12-07 | Claude | review ulang PL-09
Status: selesai (PL-09 diterima, TODO -> [x])
Dikerjakan: Review revisi HO-015 atas temuan HO-014. Ketiga temuan tertutup: `TestTestDB_DibersihkanSetelahTes` kini mengecek DSN sebelum membuka koneksi (`internal/testdb/testdb_test.go:24-30`), password `.env.example` cocok dengan docker-compose, README menjelaskan GRANT manual untuk volume lama. Diff `docs/TODO.md` hanya baris PL-09 (aturan edit di tempat dipatuhi).
File: `docs/TODO.md`, `docs/HANDOFF.md`
Bukti: Claude menjalankan ulang di container `golang:1.26 --network host`: tanpa DSN `make check` hijau dan 3 tes [DB] SKIP, 0 FAIL; dengan DSN `make test-db` + `make test-race` seluruh paket ok; setelahnya `SHOW DATABASES LIKE 'cbt\_test\_%'` = 0 baris. Skenario `CI=1` tanpa DSN sudah diverifikasi di HO-014 dan logika `Baru` tidak berubah.
Belum diverifikasi: `verifikasi.sh` penuh (govulncheck, PL-10).
Keputusan terkait: tidak ada
Lanjutan: PL-08 (CI) siap, karena dependensi PL-09 sudah [x].

### HO-017 | 2026-12-07 | Gemini | PL-08
Status: menunggu review
Dikerjakan:
- Membuat `.github/workflows/ci.yml` sesuai kontrak `docs/tiket/PL-08.md`:
  - Trigger `push` ke `main` dan `pull_request`, `permissions: contents: read`, `concurrency` per `github.ref` dengan `cancel-in-progress: true`.
  - Menggunakan `actions/checkout@v7` dan `actions/setup-go@v7` (`go-version-file: go.mod`, `cache: true`).
  - Env job: `CI: "true"`, `TEST_DATABASE_DSN: cbt:cbt_dev_only@tcp(127.0.0.1:3307)/cbt_sekolah_go_test`.
  - Menjalankan MySQL 8.4 via `docker run -d` (bukan `services:`) dengan `--default-time-zone=+07:00`, `TZ=Asia/Jakarta`, kredensial `docker-compose.yml`, port `127.0.0.1:3307:3306`, loop `mysqladmin ping` berbatas waktu (maks 120 detik), lalu `scripts/init-test-db.sql` via `docker exec -i` sebagai root.
  - Langkah berurutan: `make check`, `make test-race`, `make test-db`, verifikasi `go test -count=1 -v ./internal/testdb ./internal/db` gagal jika output memuat `--- SKIP`, `make build`, dan `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`.
File: `.github/workflows/ci.yml`, `docs/TODO.md`, `docs/HANDOFF.md`
Bukti:
- Lint `docker run --rm -v "$PWD":/repo -w /repo rhysd/actionlint:latest -no-color`: keluar 0 (0 temuan).
- Simulasi MySQL 8.4 lokal (`cbt-mysql-sim-pl08` pada `127.0.0.1:3308`, lalu dihapus setelah selesai tanpa menyentuh `cbt-go-mysql-1`): `mysqladmin ping` siap dan `scripts/init-test-db.sql` berhasil.
- Simulasi di container `golang:1.26 --network host` (`CI=true`, `TEST_DATABASE_DSN=cbt:cbt_dev_only@tcp(127.0.0.1:3308)/cbt_sekolah_go_test`):
  - `make check`: seluruh paket ok (`internal/db 1.361s`, `internal/testdb 2.313s`).
  - `make test-race`: seluruh paket ok (`internal/db 2.025s`, `internal/testdb 2.868s`).
  - `make test-db`: seluruh paket ok (`internal/db 1.204s`, `internal/testdb 2.227s`).
  - `go test -count=1 -v ./internal/testdb ./internal/db` (pengecekan tanpa `--- SKIP`): 3 tes `[DB]` jalan dan PASS (`TestTestDB_ZonaWaktu`, `TestTestDB_DibersihkanSetelahTes`, `TestMigrasi_Integrasi`), 0 SKIP.
  - `make build` (dengan `safe.directory /src` di container root): lulus, menghasilkan `bin/cbt-go`.
Belum diverifikasi:
- Run hijau di PR pertama pada GitHub Actions (dilarang push; menunggu Claude membuka PR untuk verifikasi run nyata dan tautan run).
- Eksekusi `go run golang.org/x/vuln/cmd/govulncheck@latest ./...` pada simulasi lokal (akan terverifikasi saat CI jalan atau di PL-10).
Keputusan terkait: tidak ada
Lanjutan: Review Claude untuk PL-08 dan pembukaan PR pertama untuk memverifikasi run GitHub Actions.

### HO-018 | 2026-12-07 | Claude | review PL-08, tiket PL-11
Status: PL-08 diterima secara kode (tetap [r] sampai run CI hijau di PR); tiket PL-11 siap untuk Gemini
Dikerjakan:
- Review PL-08: `ci.yml` cocok dengan kontrak (docker run MySQL 8.4 +07:00, kredensial = docker-compose, ping berbatas 120 dtk, urutan make, govulncheck, permissions, concurrency). Tag `actions/checkout@v7` (v7.0.1) dan `actions/setup-go@v7` (v7.1.0) terkonfirmasi ada via `gh api`. Tidak ada BLOCKER/MAJOR.
- MINOR (tidak wajib diperbaiki): langkah anti-SKIP menjalankan tes keempat kalinya dan tidak mencetak jumlah tes [DB] PASS yang diminta kriteria terima; dicatat manual di HANDOFF saat run CI pertama.
- Tiket `docs/tiket/PL-11.md` ditulis (kontrak `db.DalamTx`, `audit.Catat`, `Entri`, konstanta aksi, penyaringan rahasia); TODO PL-11 ditautkan dan dialihkan ke Gemini.
File: `docs/tiket/PL-11.md`, `docs/TODO.md`, `docs/HANDOFF.md`
Belum diverifikasi: run GitHub Actions nyata (menunggu persetujuan owner untuk commit + push + PR).
Keputusan terkait: tidak ada
Lanjutan: owner setujui push/PR untuk PL-08; Gemini kerjakan PL-11.

### HO-019 | 2026-12-07 | Gemini | PL-11
Status: menunggu review
Dikerjakan:
- Mengimplementasikan `db.DalamTx(ctx, conn, fn)` di `internal/db/tx.go` dengan pola `defer` + `recover()` + re-panic dan rollback otomatis bila `fn` error, panic, atau `Commit` gagal.
- Mengimplementasikan paket `internal/audit` (`internal/audit/audit.go`) berisi interface `Eksekutor` (`ExecContext`), tipe `Aksi` beserta 5 konstanta (`AksiSoalUbah`, `AksiSoalHapus`, `AksiSesiBukaKunci`, `AksiSiswaResetPIN`, `AksiPenggunaMasuk`), struct `Entri`, `ErrAksiKosong`, dan `Catat` yang menyaring kunci `password`, `pin`, `token` (case-insensitive, substring match, rekursif ke map/slice bersarang) menjadi `"[disaring]"` tanpa memutasi map input, serta mengubah nilai kosong (`0`, `""`, `nil`) menjadi `NULL`.
- Menulis 6 tes `[DB]` wajib menggunakan `testdb.Baru`: `TestDalamTx_CommitSaatSukses`, `TestDalamTx_RollbackSaatError`, `TestDalamTx_RollbackSaatPanic` di `internal/db/tx_test.go`, serta `TestAudit_TanpaRahasia`, `TestAudit_DalamTxIkutRollback`, `TestAudit_NilaiNull` di `internal/audit/audit_test.go`.
File: `internal/db/tx.go`, `internal/db/tx_test.go`, `internal/audit/audit.go`, `internal/audit/audit_test.go`, `docs/TODO.md`, `docs/HANDOFF.md`
Bukti:
- Tes ditulis lebih dulu dan gagal kompilasi (`undefined: db.DalamTx`, `no non-test Go files in /src/internal/audit`).
- Dijalankan di container `golang:1.26 --network host` dengan `TEST_DATABASE_DSN="cbt:***@tcp(127.0.0.1:3307)/cbt_sekolah_go_test"` terhadap MySQL 8.4 lokal:
  - `make check`: seluruh paket ok (`internal/audit 4.503s`, `internal/db 5.798s`).
  - `make test-race`: seluruh paket ok (`internal/audit 5.160s`, `internal/db 6.338s`).
  - `make test-db`: seluruh paket ok (`internal/audit 4.274s`, `internal/db 5.344s`).
  - `go test -count=1 -v ./internal/db ./internal/audit`: 9 tes PASS (termasuk 6 tes `[DB]` PL-11 + `TestMigrasi_Integrasi`), 0 SKIP.
Belum diverifikasi:
- Pengujian `PenggunaID > 0` yang valid terhadap foreign key tabel `pengguna` (belum ada helper fixture pengguna; diuji pada fitur pengguna/AU).
- Skenario kegagalan `BeginTx` atau `Commit` pada koneksi terputus di tengah transaksi.
Keputusan terkait: tidak ada
Lanjutan: Review Claude untuk PL-11.

### HO-020 | 2026-12-07 | Claude | review PL-11
Status: ditolak, perlu satu perbaikan (MAJOR)
Dikerjakan:
- Review `internal/db/tx.go`: sesuai kontrak (rollback saat error/panic, re-panic nilai sama, error fn tanpa bungkus, commit sekali). Tidak ada temuan.
- Review `internal/audit/audit.go`: placeholder `?`, NULL untuk nilai kosong, waktu dari DB, error dibungkus, input tidak dimutasi: OK.
- MAJOR `internal/audit/audit.go:121-133`: `saringNilai` hanya menelusuri `map[string]any` dan `[]any`. `map[string]string{"password":..}`, `[]map[string]any`, atau struct dengan field rahasia lolos tanpa disaring ke `log_aktivitas`.
- MINOR `internal/audit/audit.go:139`: substring `pin` juga menyaring kunci seperti `pinjaman`/`ping`. Sesuai kontrak (aman-gagal); dibiarkan.
File: `docs/tiket/PL-11.md` (bagian revisi), `docs/HANDOFF.md`
Belum diverifikasi: tes dijalankan ulang oleh Claude (menunggu perbaikan).
Keputusan terkait: tidak ada
Lanjutan: Gemini perbaiki MAJOR sesuai "Revisi review" di tiket PL-11.

### HO-021 | 2026-12-07 | Claude | PL-08 perbaikan govulncheck
Status: menunggu run CI
Dikerjakan:
- Run CI pertama PR #1 (https://github.com/ilhamrizqiawan21/cbt-go/actions/runs/47817486981): semua langkah hijau, 6 tes [DB] PASS (0 SKIP), kecuali govulncheck gagal (31 kerentanan stdlib go1.26.0, perbaikan sampai go1.26.11).
- Tambah `toolchain go1.26.11` di `go.mod` (G-025, disetujui owner).
File: `go.mod`, `docs/DECISION.md`, `docs/HANDOFF.md`
Bukti: run kedua hijau https://github.com/ilhamrizqiawan21/cbt-go/actions/runs/47818747824 (commit 9f366a9): Setup Go = go1.26.11, govulncheck "No vulnerabilities found.", tes [DB] jalan: TestTestDB_ZonaWaktu, TestTestDB_DibersihkanSetelahTes (+1 subtes), TestMigrasi_Integrasi = 3 tes PASS, 0 SKIP.
Belum diverifikasi: trigger push ke `main` (terbukti setelah PR #1 di-merge).
Keputusan terkait: G-025
Lanjutan: PL-08 [x]. Owner merge PR #1; PL-10 (verifikasi.sh) siap karena PL-08 dan PL-09 [x].

### HO-022 | 2026-12-07 | Gemini | revisi PL-11 (HO-020)
Status: menunggu review
Dikerjakan:
- Menambahkan `TestAudit_TanpaRahasia_TipeBersarang` di `internal/audit/audit_test.go` untuk menguji `map[string]string{"password":"x"}`, `[]map[string]any{{"token":"y"}}`, dan struct bertag json `{"pin":"1"}` sekaligus memastikan input pemanggil tidak dimutasi.
- Mengubah penyaringan `detail` di `internal/audit/audit.go` melalui `marshalDetailAman`: `json.Marshal(detail)` -> `json.NewDecoder(bytes.NewReader(raw))` dengan `UseNumber()` decode ke `any` -> saring rekursif `map[string]any`/`[]any` memakai `adalahKunciRahasia` -> `json.Marshal` ulang.
File: `internal/audit/audit.go`, `internal/audit/audit_test.go`, `docs/TODO.md`, `docs/HANDOFF.md`
Bukti:
- Reproduksi gagal sebelum perbaikan (`go test -count=1 -v ./internal/audit -run TestAudit_TanpaRahasia_TipeBersarang`): FAIL pada `map_str = map[aman:ok password:x], ingin password=[disaring], aman=ok`.
- Setelah perbaikan di container `golang:1.26 --network host` (`TEST_DATABASE_DSN="cbt:***@tcp(127.0.0.1:3307)/cbt_sekolah_go_test"`):
  - `make check`: seluruh paket ok (`internal/audit 6.322s`, `internal/db 6.302s`).
  - `make test-race`: seluruh paket ok (`internal/audit 7.100s`, `internal/db 7.028s`).
  - `make test-db`: seluruh paket ok (`internal/audit 5.996s`, `internal/db 5.978s`).
  - `go test -count=1 -v ./internal/audit`: 4 tes PASS (`TestAudit_TanpaRahasia`, `TestAudit_DalamTxIkutRollback`, `TestAudit_NilaiNull`, `TestAudit_TanpaRahasia_TipeBersarang`), 0 SKIP.
Belum diverifikasi:
- Pengujian `PenggunaID > 0` yang valid terhadap foreign key `pengguna(id)` (menunggu fitur/helper pengguna).
- Skenario kegagalan `BeginTx`/`Commit` pada koneksi terputus di tengah transaksi.
Keputusan terkait: tidak ada
Lanjutan: Review ulang Claude atas revisi PL-11.

### HO-023 | 2026-12-07 | Claude | merge PR #1, review revisi PL-11
Status: PL-08 dan PL-11 selesai [x]
Dikerjakan:
- PR #1 di-merge ke `main` (64f68a8) atas persetujuan owner. Run push ke `main` hijau: https://github.com/ilhamrizqiawan21/cbt-go/actions/runs/47819325995 (subtugas "push ke main" PL-08 terbukti).
- Review revisi PL-11 (HO-022): `marshalDetailAman` (JSON roundtrip + UseNumber, lalu saring) menutup MAJOR HO-020; tes `TestAudit_TanpaRahasia_TipeBersarang` mencakup map[string]string, []map, dan struct. Diterima.
- Entri Gemini yang bernomor ganda HO-021 dinomori ulang ke HO-022.
Bukti (Claude, container golang:1.26 --network host, MySQL 3307, toolchain go1.26.11): `make check` exit 0; `go test -race ./internal/db ./internal/audit` ok; `go test -v` 10 tes PASS, 0 SKIP; govulncheck "No vulnerabilities found."
Belum diverifikasi: PenggunaID > 0 terhadap FK pengguna (menunggu fixture pengguna); kegagalan BeginTx/Commit saat koneksi putus.
Keputusan terkait: tidak ada
Lanjutan: PL-10 (tiket belum ditulis), lalu AU-02/AU-03.

### HO-024 | 2026-12-07 | Gemini | PL-10
Status: menunggu review
Dikerjakan:
- Menambahkan variabel `GOVULNCHECK_VERSI ?= v1.10.0` dan target `vuln` (`$(GO) run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSI) ./...`, terdaftar di `.PHONY`) pada `Makefile`.
- Memperbarui `docs/eksekusi/scripts/verifikasi.sh`: menambahkan `jalan test-db make test-db` setelah `race`, dan mengganti cabang `command -v govulncheck` dengan `jalan vuln make vuln`.
- Memperbarui `.github/workflows/ci.yml`: mengganti `go run golang.org/x/vuln/cmd/govulncheck@latest ./...` dengan `make vuln`.
File: `Makefile`, `docs/eksekusi/scripts/verifikasi.sh`, `.github/workflows/ci.yml`, `docs/TODO.md`, `docs/HANDOFF.md`
Bukti:
- Sebelum perubahan (`bash docs/eksekusi/scripts/verifikasi.sh` di container `golang:1.26 --network host`): `check`/`race`/`build` LULUS, namun `vuln` GAGAL (`govulncheck belum terpasang`), akhir `VERIFIKASI GAGAL` (exit 1).
- Setelah perubahan (container `golang:1.26 --network host`, `TEST_DATABASE_DSN="cbt:***@tcp(127.0.0.1:3307)/cbt_sekolah_go_test"`):
  - `bash docs/eksekusi/scripts/verifikasi.sh`: `check`, `race`, `test-db`, `build`, `vuln` seluruhnya `LULUS`, `tidak ada baris SKIP`, akhir `VERIFIKASI LULUS` (exit 0).
  - `make vuln` (`govulncheck@v1.10.0`): `No vulnerabilities found.` (`Your code is affected by 0 vulnerabilities.`; catatan informasi: 1 vulnerability in imported packages yang tidak dipanggil kode).
  - `docker run --rm -v "$PWD":/repo -w /repo rhysd/actionlint:latest -no-color`: exit 0 (0 temuan).
  - `grep -rn RULES_AI docs/eksekusi`: 0 baris.
Belum diverifikasi:
- Run hijau `make vuln` di GitHub Actions pada PR (dilarang push; menunggu Claude saat PR).
Keputusan terkait: tidak ada
Lanjutan: Review Claude untuk PL-10 dan pembukaan PR.

### HO-025 | 2026-12-07 | Claude | review PL-10
Status: diterima secara kode; PL-10 tetap [r] sampai run CI hijau di PR
Dikerjakan:
- Review HO-024: Makefile (`GOVULNCHECK_VERSI ?= v1.10.0`, target `vuln`, `.PHONY`), `verifikasi.sh` (`make test-db`, `make vuln`), `ci.yml` (`make vuln`) persis sesuai tiket. Tidak ada temuan BLOCKER/MAJOR/MINOR.
- Catatan: govulncheck melaporkan 1 kerentanan di paket impor yang tidak dipanggil kode; informasi saja, tidak menggagalkan gerbang.
Bukti (Claude, container golang:1.26 --network host, uid lokal, MySQL 3307): `bash docs/eksekusi/scripts/verifikasi.sh` -> check/race/test-db/build/vuln LULUS, tidak ada baris SKIP, "VERIFIKASI LULUS".
File: `docs/HANDOFF.md`
Belum diverifikasi: run CI dengan `make vuln` (menunggu push + PR branch `platform/pl-11`).
Keputusan terkait: tidak ada
Lanjutan: PR `platform/pl-11` (PL-11 + PL-10); setelah hijau PL-10 [x].

### HO-026 | 2026-12-07 | Claude | tutup sesi
Status: sesi ditutup atas permintaan owner
Dikerjakan: tiket `docs/tiket/DB-06.md` ditulis dan ditautkan (eksekutor Gemini); antrean C di TODO diperbarui.
Posisi: branch lokal `platform/pl-11` berisi PL-11 [x], PL-10 [r], tiket DB-06; BELUM di-push (menunggu persetujuan owner untuk push + PR).
Belum diverifikasi: run CI PL-10 (`make vuln`) di GitHub.
Keputusan terkait: tidak ada
Lanjutan: (1) owner setujui push + PR `platform/pl-11` -> bila hijau PL-10 [x]; (2) review laporan Gemini DB-06 (entri HO berikutnya HO-027); (3) owner jawab GV-01..GV-05 agar AU-01/SE-01/BS-01 bisa ditulis.

### HO-027 | 2026-12-07 | Claude | lanjut sesi: PR #2, GV-04/GV-05, kontrak AU-01
Status: AU-01 [~] (sisa tiket AU-04..AU-08); AU-02, AU-03 siap untuk Codex; DB-06 tetap untuk Gemini
Dikerjakan:
- Push `platform/pl-11` + PR #2 atas persetujuan owner.
- Owner memutuskan GV-05 (G-026: `sesi_login.device_token_hash`, migrasi `00002_sesi_login_device.sql`) dan GV-04 (G-027 menggantikan G-006: `essay_kertas` didukung v1). Usulan G-028 (argon2id) dicatat.
- Kontrak `internal/auth/kontrak.go` (Peran, Pelaku, Penyimpan, SesiBaru/SesiTerbit, error, cookie, PelakuDari/DenganPelaku). SCHEMA.md diperbarui.
- Tiket `docs/tiket/AU-02.md`, `docs/tiket/AU-03.md` (eksekutor Codex).
Bukti (container golang:1.26 --network host, MySQL 3307): `make check` LULUS; `CBT_WAJIB_DB=1 go test ./internal/db/` ok (migrasi 00002 terpasang di DB nyata).
Belum diverifikasi: CI PR #2.
Keputusan terkait: G-026, G-027 (disetujui owner), G-028 (usulan)
Lanjutan: (1) Gemini DB-06, Codex AU-02 paralel; (2) review laporan keduanya; (3) CI PR #2 hijau -> PL-10 [x]; (4) Claude tulis kontrak SE-01, BS-01 dan tiket AU-04..AU-08.

### HO-028 | 2026-12-07 | Claude | PL-10 selesai
Status: PL-10 [x]
Bukti: CI PR #2 job `test-dan-build` pass (1m7s), https://github.com/ilhamrizqiawan21/cbt-go/actions/runs/47824559524/job/146647391428
Keputusan terkait: tidak ada
Lanjutan: lihat HO-027.
