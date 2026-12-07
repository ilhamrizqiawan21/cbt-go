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
