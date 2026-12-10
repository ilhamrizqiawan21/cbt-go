# TODO cbt-go per komponen

Satu-satunya acuan kerja (G-013, G-078): urutan di bagian C, spesifikasi di bagian E. Tidak ada tiket terpisah lagi; `docs/tiket/` hanya arsip item lama. `ROADMAP.md` hanya ringkasan fase. Temuan asal ada di `eksekusi/01-TEMUAN.md`.
Setiap item terbuka di bagian E memuat: subtugas (checkbox), tes wajib, file yang boleh diubah, dan di luar scope. Item tanpa rincian itu dilengkapi Claude lebih dulu, sebelum kode ditulis. Item tanpa subtugas yang dicentang belum boleh ditandai `[r]`.

---

## A. Cara memakai file ini

### A.1 Alur mengambil item
1. Ambil item TERATAS yang belum selesai di bagian C (antrean kerja). Jangan memilih sendiri dari bagian E.
2. Baca rincian item di bagian E. Bila subtugas, tes wajib, atau daftar file belum ada, lengkapi dulu di file ini (bukan tiket), termasuk kontrak kode di file `*_kontrak.go` bila perlu.
3. Ubah status ke `[~]` di tabel bagian E (satu-satunya tempat status).
4. Tes ditulis dulu dan dibuktikan gagal, lalu implementasi. Centang subtugas satu per satu di file ini.
5. Selesai: status `[r]`, isi entri `HANDOFF.md` (bukti asli + DoD A.2).
6. Review terpisah dengan "Prompt review" `eksekusi/04-PROMPT.md` (BLOCKER/MAJOR/MINOR, file:baris). LULUS -> `[x]`, commit, perbarui bagian C. REVISI -> kembali ke langkah 4 (maksimal 2 putaran).

### A.2 Definition of Done (berlaku untuk SEMUA item kode)
Salin daftar ini ke laporan dan centang. Satu baris kosong = item belum selesai.
- [ ] Tes ditulis lebih dulu dan bukti gagal ditempel di laporan
- [ ] `make check` hijau (keluaran asli ditempel)
- [ ] `make test-race` hijau bila item bertanda ⚡ atau menyentuh `internal/sesi`, `internal/realtime`, goroutine, atau `FOR UPDATE`
- [ ] Semua query memakai `?`, error dibungkus `fmt.Errorf("konteks: %w", err)`, tidak ada error ditelan
- [ ] Transisi status memakai `WHERE status=<asal>` + cek `RowsAffected`; event realtime dikirim SESUDAH commit
- [ ] Waktu dari `NOW()` database, bukan `time.Now()`, untuk keputusan bisnis
- [ ] Otorisasi dicek di lapisan domain (guru hanya mapel miliknya), bukan hanya di router
- [ ] Aksi admin/guru yang mengubah data menulis `log_aktivitas` (setelah PL-11 ada), tanpa password/PIN/token
- [ ] Tidak ada file di luar daftar "File boleh diubah" item (bagian E) yang berubah; tidak ada refactor di luar scope
- [ ] Tidak ada dependensi baru di `go.mod` tanpa baris DECISION
- [ ] Entri `HANDOFF.md` ditulis, termasuk "Belum diverifikasi" yang jujur

Tambahan untuk item UI (lapisan **[UI]**):
- [ ] Mengikuti mockup yang disetujui (`docs/mockups/`) dan `docs/DESIGN.md`; token dari `web/static/css/token.css`, tanpa warna baru
- [ ] State kosong, memuat (skeleton), dan galat tersedia untuk setiap tampilan data
- [ ] Playwright: 360 px dan 1280 px, tema terang dan gelap, navigasi keyboard, klik per elemen; screenshot dilampirkan
- [ ] Kontras AA diukur kedua tema; target sentuh siswa ≥ 44 px; tanpa overflow horizontal di 360 px
- [ ] Copy bahasa Indonesia, tanpa em dash, tanpa kata `contoh`/`dummy`/`sample`
- [ ] Laporan Delivery Gate antislop (PASS/FAIL per aturan) di HANDOFF
- [ ] Tanpa inline script/style (CSP), aset lokal saja

### A.3 Legenda
- Status: `[ ]` belum, `[~]` dikerjakan (agen + tanggal), `[r]` menunggu review, `[x]` selesai (review LULUS), `[-]` batal (alasan di DECISION), `[!]` terblokir (alasan di HANDOFF).
- Eks: **Cx** Codex eksekusi + Claude review (sejak G-091), **Cl** Claude (eksekutor kode G-078..G-090), **U** User/owner. **G** Gemini dan **C** Codex di item lama yang sudah selesai adalah riwayat.
- Pri: **P0** wajib untuk ujian pertama, **P1** penting, **P2** setelah G3 dan hanya bila dicentang owner.
- ⚡ = wajib `make test-race`. **[UI]** = punya halaman/JS, berlaku DoD UI. **[DB]** = butuh MySQL nyata (helper `testdb` dari PL-09).
- `Gerbang` = keputusan owner yang harus ada lebih dulu (lihat bagian B).

---

## B. Gerbang owner (memblokir pekerjaan)
| ID | Keputusan yang ditunggu | Memblokir | Status |
|---|---|---|---|
| GV-01 | Centang G-031..G-035 di `eksekusi/02-KEPUTUSAN.md` (dicatat sebagai G-007..G-011) | AC-02 (G-033 rute baru), BS-07 (G-034), OP-02 (G-032), semua P2 (G-035) | [x] G-007..G-011 |
| GV-02 | Setujui lembar komponen UI-01 dan mockup UI-00 | UI-02, UI-03, semua item [UI] | [x] G-055 |
| GV-03 | Jawab pertanyaan terbuka PRD §9 (O-1, O-2, O-3, O-5) | AU-06 (O-3 PIN), UJ-01 (O-2), UI-04 (O-1), LP-03 (O-5) | [x] G-030 |
| GV-04 | Konflik G-006 vs PRD: G-006 menyatakan essay belum didukung, PRD v1 + G-018 + skema memuat `essay_kertas`. Usulan Claude: entri baru "menggantikan G-006: `essay_kertas` didukung di v1, essay diketik (B2) tetap tidak" | BS-01, BS-10, NL-01, NL-04 | [x] G-027 |
| GV-05 | Lokasi `device_token` sebelum `sesi_ujian` ada. `sesi_login` tidak punya kolom token perangkat, sedangkan `sesi_ujian` baru dibuat saat mulai. Claude memutuskan di kontrak AU-01/SE-01 (opsi: buat `sesi_ujian` saat login, atau migrasi 00002 menambah kolom ke `sesi_login`) lalu minta persetujuan | AU-06, SE-02, RT-02 | [x] G-026 |

---

## C. Antrean kerja (SATU-SATUNYA urutan kerja; disusun ulang per skema HO-190, G-073)
Aturan antrean:
- Urutan mengikuti tabel di `migrations/00001_init.sql`, dari induk ke turunan (G-073, permintaan owner): satu tabel dianggap tuntas bila domain, halaman, dan tesnya `[x]`; baru pindah ke tabel berikutnya. Sesudah semua tabel: laporan, pemasangan, uji.
- Satu item sekaligus (G-078). Baris berikutnya baru dimulai setelah baris di atasnya `[x]`, kecuali kolom Catatan menyebut boleh paralel (pekerjaan owner).
- Kolom Status: `rinci siap` = bagian E lengkap, boleh langsung dikerjakan; `perlu rinci` = Claude melengkapi bagian E dulu (langkah A.1 no. 2).
- Bagian ini diperbarui setiap review LULUS: baris `[x]` dihapus dari tabel dan dicatat di "Selesai terakhir".
- Item baru (temuan review/audit) masuk antrean di posisi tabelnya, ditetapkan Claude, bukan langsung dikerjakan.
- Status item hanya dicatat di tabel bagian E (kolom pertama). Judul `####` di bagian E tidak memuat status; riwayat pekerjaan ada di baris `Riwayat:`.

### C.1 Peta skema (P0)
| Urut | Tabel | Domain | Halaman/klien | Sisa P0 |
|---|---|---|---|---|
| 1 | `pengguna` | AU-02/03/09, MS-06 [x] | login AU-04, `/admin/guru` [x] | – |
| 2 | `kelas` | MS-01a [x] | `/admin/kelas` [x] | – |
| 3 | `siswa` | MS-02a, MS-03a [x] | `/admin/siswa`, impor MS-03b [x] | MS-05 kartu login (G-075) |
| 4 | `mapel`, `guru_mapel` | MS-08a [x] | `/admin/mapel` [x] | – |
| 5 | `sesi_login` | AU-03, AU-11 [x] | – | – |
| 6 | `ujian`, `ujian_kelas` | UJ-01..02, UJ-06 [x] | `/admin/ujian`, `/guru/ujian` [x] | – |
| 7 | `soal` | BS-01, BS-02a, BS-02b, BS-03, BS-07, BS-10 [x] | `/admin` dan `/guru` `/ujian/{id}/soal` PG, menjodohkan, essay kertas (BS-02b, BS-03, BS-10) [x] | – (P1: BS-04, BS-05, BS-06b) |
| 8 | `sesi_ujian` | SE-02..SE-10 [x] | halaman ujian UI-03/04, monitor PW-01/02 [x] | – |
| 9 | `jawaban` | JW-01..05 [x] | antrean offline UI-07 [x] | – |
| 10 | `nilai_essay` | NL-01/02, NL-04a [x] | papan nilai NL-04b, impor NL-04c [x] | – |
| 11 | `pelanggaran` | AC-00..02 [x] | klien lapor AC-03 [x], pemicu AC-04/05 [x], layar penuh AC-06 [x] | – (uji perangkat nyata AC-07) |
| 12 | `buka_kunci` | SE-06 [x] | PW-02 [x] | – |
| 13 | `log_aktivitas` | PL-11 [x] | (LP-04, P1) | – |
| 14 | `pengaturan` | DB-04 [x] | belum | MS-09 nama + kop (dimajukan G-075 karena kartu login butuh nama sekolah) |

### C.2 Antrean
| No | Tabel/fase | ID | Eks | Status | Catatan |
|---|---|---|---|---|---|
| 20 | Pemantauan | PW-05 ujian berlangsung lintas ujian | Cl | `[r]` HO-263, menunggu review | G-095. Memakai ulang agregat monitor; membuat grup sidebar "Pemantauan". Prioritas owner (G-101): dikerjakan paling dulu; menu "Ujian berlangsung" masuk sidebar bersama halamannya |
| 21 | Pemantauan | PW-06 daftar pelanggaran | Cl | `[r]` HO-263, menunggu review | G-095. Prioritas owner (G-101): log kecurangan; menu "Pelanggaran" masuk sidebar bersama halamannya |
| 23 | Pemantauan | LP-05 hasil dan rekap lintas ujian, PW-04 berita acara | Cl | `[r]` HO-263, menunggu review | G-095. LP-05 rinci siap; PW-04 dirinci saat dimulai. Prioritas owner (G-101): menu "Hasil & rekap" (laporan) masuk sidebar bersama halamannya; PW-04 menyusul setelah LP-05 |
| 18 | Pemasangan | OP-03 backup + uji restore | Cx | rinci siap | Rincian G-093 di bagian E |
| 19 | Pemantauan | LP-04 log aktivitas + AU-14 catat login | Cl | selesai | G-095. Admin saja; datanya sudah ada |
| 19a | Menu CRUD | UI-10a komponen tabel CRUD bersama | Cl | `[r]` HO-255, menunggu review | G-097. Sticky header, elipsis, angka rata kanan, partial toast + dialog hapus, tautan antarhalaman |
| 19b | Menu CRUD | UI-10b cari, filter, paginasi, urut (Ujian, Guru, Mapel, Kelas) | Cl | `[r]` HO-258 (G-098), menunggu review | G-097. Siswa jadi acuan; butuh UI-10a |
| 19c | Menu CRUD | UI-10c hub ujian (detail + tab), baris ujian 3 aksi | Cl | `[r]` HO-259, menunggu review | G-097. Butuh UI-10a; berlaku admin dan guru |
| 19d | Menu CRUD | UI-10d audit akhir menu CRUD | Cl | `[r]` HO-260, HO-261, menunggu review | G-097. Playwright 360/1280 terang/gelap + antislop + keyboard + kontras; menutup "hasil proper" |
| 19e | Menu CRUD | UI-10e sisa audit menu CRUD (dipecah dari UI-10d) | Cl | `[r]` HO-261, menunggu review | G-100. Fokus Esc, urutan Tab, kontras AA, antislop-ui + Delivery Gate, hub ujian dan `/guru/*`, dialog POST Mapel/Kelas/Ujian di browser |
| 22 | Pemantauan | PW-07 sesi dan perangkat (baca saja) | Cl | rinci siap | G-095. Paksa keluar ditunda sampai owner setuju |
| 24 | Pemantauan | PW-08 kesehatan sistem | Cl | perlu rinci | G-095. Butuh keluaran OP-03 (lokasi backup) |
| 24b | Sistem | AU-15 akun admin (daftar, tambah, reset sandi, nonaktif) | Cl | perlu rinci | Usulan menu admin lengkap. Menu "Akun admin" `/admin/akun` di grup Sistem ditambah saat item ini dikerjakan. Kartu login sudah masuk sidebar (grup Data master) |
| 25 | Pemasangan | OP-06 panduan hari H | Cl | belum | |
| 26 | Pemasangan | OP-01 memtest, OP-05 jaringan per area | U | belum | Owner; boleh paralel kapan saja |
| 27 | Uji | QA-01 alat uji beban | Cl | perlu rinci | |
| 28 | Uji | QA-05 review keamanan menyeluruh | Cl | belum | |
| 29 | Uji | QA-04 suite E2E Playwright | Cl | perlu rinci | |
| 30 | Uji | QA-02 beban LAN, QA-03 gangguan | U+Cl | belum | Butuh OP-05 |
| 31 | Uji | AC-07 uji perangkat nyata, QA-06 gladi | U | belum | Keputusan jalan/tidak |
| 32 | Uji | DB-07 bekukan migrasi 00001 | Cl | belum | Sesudah dipasang di server pertama |

Sesudah P0, putaran kedua dengan urutan tabel yang sama (P1): `pengguna` AU-10; `siswa` MS-04; `ujian` UJ-03; `soal` BS-04, BS-05, BS-06b; `sesi_ujian` SE-07; `jawaban` UI-09; `buka_kunci` PW-04; `log_aktivitas` LP-04; `pengaturan` MS-09b logo; laporan LP-03; pemasangan OP-04; lintas UI-05, UI-00b. P2 (hanya bila dicentang owner): MS-07, BS-08, BS-09, UJ-05, NL-03, PW-03.

Selesai terakhir: OP-07 rilis + systemd (Codex HO-248/HO-250, review HO-249/HO-251), OP-02 `docs/DEPLOYMENT.md` (Codex HO-244/HO-246, review HO-245/HO-247), LP-02 ekspor XLSX/CSV (HO-242, review HO-243), LP-01 rekap nilai (HO-240, review HO-241), AC-06 layar penuh laptop (HO-238, review HO-239), AC-04 + AC-05 pemicu fokus dan input (HO-236, review HO-237), AC-03 klien lapor pelanggaran (HO-234, review HO-235), NL-04a/b/c nilai essay (HO-228 s.d. HO-233), UJ-01b + UJ-02b (HO-202, review HO-203), MS-05 (HO-200, review HO-201), MS-09 (HO-198, review HO-199), MS-03b (HO-195), MS-08b (HO-189), MS-06 (HO-184), PW-02 (HO-179), PW-01 (HO-174, `13308ef`), AU-13 (HO-168), RT-02 (HO-166), UI-03 + UI-04 + UI-07 (HO-163).

Riwayat antrean lama (sampai HO-098) ada di git history file ini.

---

## D. Indeks
Kolom Rujukan di bagian E: tiket arsip (item lama), keputusan, dan nomor HANDOFF. Detail tiap item ada di bagian E.

| Komponen | Item |
|---|---|
| 0 Platform | PL-01..PL-12 |
| 1 Database | DB-01..DB-07 |
| 2 Auth | AU-01..AU-14 |
| 3 Master | MS-01..MS-09 |
| 4 Bank soal | BS-01..BS-10 |
| 5 Ujian | UJ-01..UJ-06 |
| 6 Sesi | SE-01..SE-10 |
| 7 Jawaban | JW-01..JW-05 |
| 8 Penilaian | NL-01..NL-04 |
| 9 Anti-cheat | AC-00..AC-07 |
| 10 Realtime | RT-01..RT-05 |
| 11 Monitor | PW-01..PW-08 |
| 12 Antarmuka | UI-00..UI-09 |
| 13 Laporan | LP-01..LP-05 |
| 14 Operasional | OP-01..OP-07 |
| 15 QA | QA-01..QA-06 |

---

## E. Detail per komponen

### 0. Platform dan fondasi (`cmd/server`, `internal/httpx`, `internal/db`)
| ID | Tugas | Eks | Dep | Pri | Rujukan |
|---|---|---|---|---|---|
| [x] PL-01 | Skeleton Go, config env, graceful shutdown | Cl | – | P0 | – |
| [x] PL-02 | Router stdlib, `/healthz`, header keamanan, CrossOriginProtection | Cl | PL-01 | P0 | – |
| [x] PL-03 | Runner migrasi ter-embed + `schema_migrations` | Cl | PL-01 | P0 | – |
| [x] PL-04 | Logger terstruktur + middleware request log | G | PL-02 | P1 | [PL-04](tiket/PL-04.md) |
| [x] PL-05 | Middleware recover panic | G | PL-02 | P0 | [PL-05](tiket/PL-05.md) |
| [x] PL-06 | Helper respons JSON + error API seragam | Cl→G | PL-02 | P0 | [PL-06](tiket/PL-06.md) |
| [x] PL-07 | Renderer `html/template` | G | PL-02 | P0 | [PL-07](tiket/PL-07.md) |
| [x] PL-08 | CI GitHub Actions | G | – | P1 | [PL-08](tiket/PL-08.md) |
| [x] PL-09 | Uji migrasi MySQL nyata + helper `testdb` [DB] | G | PL-03 | P0 | [PL-09](tiket/PL-09.md) |
| [x] PL-10 | `govulncheck` + `verifikasi.sh` lulus | G | PL-08, PL-09 | P0 | [PL-10](tiket/PL-10.md) |
| [x] PL-11 | Helper transaksi `db.DalamTx` + pencatat `log_aktivitas` [DB] | Cl→G | PL-09 | P0 | [PL-11](tiket/PL-11.md) |
| [x] PL-12 | Header CSP ketat + uji tanpa inline script | G | PL-02, PL-07 | P0 | [PL-12](tiket/PL-12.md) |
| [x] PL-13 | Penghitung statement SQL untuk tes anti N+1 (`testdb.BaruHitung`) [DB] | C | PL-09 | P1 | [PL-13](tiket/PL-13.md), G-050, HO-095, HO-113, review HO-114 |
| [x] PL-14 | Tes anti N+1 memakai hitungan: impor, salin, muat, tambah waktu [DB] | G | PL-13 | P1 | [PL-14](tiket/PL-14.md), G-050, HO-110, HO-115, review HO-116 |
| [x] PL-15 | Pasang autofinalize + shutdown menunggu pekerja, galat 403 HTML staf, Sesi tanpa `/static/` | G | SE-05, UI-02 | P0 | [PL-15](tiket/PL-15.md), G-058, HO-133 , review HO-136 |

#### PL-04 Logger dan request log
- [x] `log/slog` JSON ke stdout, level dari config (`LOG_LEVEL`, bawaan `info`)
- [x] Middleware: request id (header `X-Request-Id` bila ada, selain itu acak), metode, path tanpa query, status, durasi ms, IP
- [x] Tidak pernah mencatat body, cookie, header `Authorization`, query string, atau field `password`/`pin`/`token`
- [x] Request id diteruskan lewat `context` agar bisa dipakai log domain
- Tes: `TestLog_TidakMemuatRahasia` (request berisi password, cookie, `?token=`), `TestLog_StatusDanDurasi`
- File: `internal/httpx/log.go`, `log_test.go`, `internal/config` (field baru), `cmd/server/main.go`
- Terima: keluaran log tes diperiksa string per string, tidak ada nilai rahasia
- Bukan scope: rotasi file log, log ke DB (itu LP-04)

#### PL-05 Recover panic
- [x] Middleware paling luar menangkap panic, mencatat stack + request id, membalas 500
- [x] Respons JSON untuk path `/api/`, HTML halaman galat untuk lainnya (pakai PL-06/PL-07 bila sudah ada, selain itu teks polos)
- [x] Tidak membocorkan pesan panic ke klien
- [x] `http.ErrAbortHandler` diteruskan (tidak ditangani sebagai panic biasa)
- Tes: `TestRecover_Panic500`, `TestRecover_ServerTetapHidup` (request kedua setelah panic = 200), `TestRecover_TanpaDetailKeKlien`
- File: `internal/httpx/recover.go`, `recover_test.go`, `router.go`

#### PL-06 Respons JSON dan error API (kontrak Claude)
- [x] (Cl) Tulis `internal/httpx/respon.go`: `TulisJSON(w, status, v)`, `TulisGalat(w, status, kode, pesan)`, bentuk `{"error":{"kode":"...","pesan":"..."}}`
- [x] (Cl) Tabel pemetaan error domain ke HTTP: `ErrTidakDitemukan`→404, `ErrTerlarang`→403, `ErrTidakValid`→400, `ErrKonflik`→409, `ErrSesiTidakAktif`→403, `ErrTokenLama`→409, lainnya 500 tanpa detail
- [x] (Cl) Helper baca body: `BacaJSON(r, &v, batasByte)` menolak field asing, body > batas (413), content-type salah (415)
- [x] (G) Implementasi + tes
- Tes: `TestTulisGalat_Bentuk`, `TestPetaGalat_Tabel`, `TestBacaJSON_TerlaluBesar413`, `_FieldAsing400`
- Terima: kode galat (string) didaftar sebagai konstanta, dipakai klien JS

#### PL-07 Renderer template
- [x] `web/templates/` ter-embed; layout `dasar`, `admin`, `siswa`; partial header, sidebar, toast
- [x] Cache template saat `APP_ENV=produksi`, parse ulang per request saat dev
- [x] Fungsi template minimal: format tanggal Indonesia, `dir` RTL, aset dengan versi (cache busting)
- [x] Halaman galat 404/500 memakai layout
- Tes: `TestRender_EscapeXSS` (`<script>` di data jadi teks), `TestRender_LayoutAdmin`, `TestRender_TemplateTidakAda500`
- File: `internal/httpx/render.go` (atau `internal/tampilan/`), `web/templates/*`, `web/embed.go`

#### PL-08 CI GitHub Actions
- [x] Workflow `.github/workflows/ci.yml`: Go 1.26, cache modul, `make check`, `make test-race`, `make build`, `govulncheck`
- [x] Service MySQL 8.4 dengan TZ Asia/Jakarta agar tes [DB] jalan, bukan SKIP
- [x] Jalan pada push ke `main` dan PR
- Terima: workflow hijau di PR pertama, tautan run di HANDOFF

#### PL-09 Uji migrasi MySQL dan helper `testdb`
- [x] Paket `internal/testdb`: buka `cbt_sekolah_go_test` dari env `TEST_DATABASE_DSN`, buat skema bersih per paket (database sementara atau drop/migrate), tutup di `t.Cleanup`
- [x] Bila env kosong: tes [DB] **gagal** di CI dan di `verifikasi.sh` (bukan SKIP diam-diam). Lokal boleh SKIP dengan pesan jelas
- [x] `TestMigrasi_Integrasi`: 00001 jalan, 16 tabel ada, jalan ulang idempoten (tidak dobel di `schema_migrations`)
- [x] Session `time_zone='+07:00'` dan `parseTime=true&loc=Asia%2FJakarta` di DSN
- [x] Target `make test-db` dan dokumentasi di README
- Terima: `go test ./internal/db -run Integrasi -v` lulus, tidak ada baris SKIP

#### PL-10 Gerbang verifikasi
- [x] `govulncheck` terpasang di dev dan CI
- [x] `bash docs/eksekusi/scripts/verifikasi.sh` tercetak "VERIFIKASI LULUS"
- [x] Perbaiki referensi `docs/RULES_AI.md` di `eksekusi/03-TODO.md`/`04-PROMPT.md` bila belum (lihat HO-006)

#### PL-11 Transaksi dan log aktivitas
- [x] (Cl) Kontrak `db.DalamTx(ctx, db, func(tx *sql.Tx) error) error`: rollback saat error/panic, commit sekali
- [x] (Cl) Kontrak `audit.Catat(ctx, exec, PenggunaID, aksi, detail map)`: daftar konstanta aksi (`soal.ubah`, `sesi.buka_kunci`, `siswa.reset_pin`, ...)
- [x] (G) Implementasi; detail difilter dari kunci `password`, `pin`, `token`
- Tes [DB]: `TestDalamTx_RollbackSaatError`, `_RollbackSaatPanic`, `TestAudit_TanpaRahasia`

#### PL-12 CSP
- [x] Header `Content-Security-Policy: default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'`
- [x] Pindahkan inline script/style yang ada (mis. `tema-awal.js` sudah file terpisah, periksa `index.html`)
- [-] `connect-src` mengizinkan `ws:` origin sendiri setelah RT-02 (batal G-066: tanpa WebSocket; `connect-src 'self'` cukup untuk polling)
- Tes: `TestHeader_CSP`, grep `<script>` tanpa `src` di `web/templates` = 0


#### PL-13 Penghitung statement (anti N+1)
Riwayat: Codex HO-113; review HO-114.
- [x] `db.OpenConnector` (perilaku `db.Open` tetap)
- [x] `testdb.BaruHitung` + `Hitung.Ukur`/`Jumlah` sesuai kontrak `hitung_kontrak.go`
- [x] Tes kalibrasi angka persis (args/tanpa args, tx, prepared, galat duplikat, paralel)
- [x] Lanjutan dipindah ke PL-14 (Gemini)
- Tes: `TestHitung_*` di `internal/testdb`

#### PL-14 Tes anti N+1 berbasis hitungan
Riwayat: Gemini HO-115; review HO-116.
- [x] `TestImpor_KueriTidakNPlusSatu`: 10 baris == 500 baris, patokan waktu dihapus
- [x] `TestSalin_KueriTetap`: 1 soal == 50 soal (admin, guru)
- [x] `TestMuat_KueriTetap`: 5 soal == 50 soal (+ keluar_paksa)
- [x] `TestTambahWaktu_KueriTetap`: 1 sesi == 30 sesi (admin, guru)
- [x] MINOR HO-109: `TestMuat_AcakOpsiAktif` memanggil `sesi.AcakOpsiPG`/`AcakKanan`
- Tes: uji mutasi N+1 per tes, diff kode produksi kosong
---

### 1. Database dan skema
| ID | Tugas | Eks | Dep | Pri | Rujukan |
|---|---|---|---|---|---|
| [x] DB-01 | Skema inti 00001 | Cl | PL-03 | P0 | – |
| [x] DB-02 | ERD, SCHEMA, revisi 00001 sesuai PRD | Cl | DB-01 | P1 | – |
| [x] DB-03 | Tabel `sesi_login` | Cl | – | P0 | – |
| [x] DB-04 | Tabel `pengaturan` | Cl | – | P1 | – |
| [x] DB-05 | Aturan repository per paket (pedoman, bukan kode) | Cl | DB-01 | P0 | `ARCHITECTURE.md` "Akses data" (HO-190) |
| [x] DB-06 | Uji zona waktu app vs DB [DB] | G | PL-09 | P0 | [DB-06](tiket/DB-06.md) |
| [ ] DB-07 | Bekukan 00001: tandai di SCHEMA setelah dipasang di server pertama | Cl | OP-02 | P0 | – |

#### DB-05 Pedoman repository
Riwayat: Claude HO-190.
- [x] Bagian "Akses data (DB-05)" di `ARCHITECTURE.md`, ditulis dari pola yang SUDAH dipakai kode (layanan per paket memegang `*sql.DB`, `db.DalamTx` + audit satu tx, FOR UPDATE, `NOW()` DB, terjemahan 1062/1451, tanpa ORM). Rencana awal "satu `repo.go` per paket + `db.Eksekutor`" dibatalkan karena tidak pernah dipakai kode.
- [x] Larangan N+1: satu query JOIN atau satu `IN (?)` tambahan; dibuktikan `testdb.BaruHitung`
- [x] Paginasi: `LIMIT ? OFFSET ?`, ukuran tetap dari konstanta paket, maksimum 200; daftar kecil berbatas boleh tanpa paginasi dengan alasan di tiket
- Terima: setiap tiket domain merujuk pedoman ini

#### DB-06 Zona waktu
- [x] Tes [DB] membandingkan `SELECT NOW()` dengan `time.Now().In(Asia/Jakarta)` (selisih < 2 detik)
- [x] Tes `DATETIME` dibaca kembali dengan lokasi Asia/Jakarta, bukan UTC
- [x] Server menolak start bila `@@session.time_zone` bukan +07:00 (log jelas)

---

### 2. Autentikasi dan otorisasi (`internal/auth`)
| ID | Tugas | Eks | Dep | Pri | Rujukan |
|---|---|---|---|---|---|
| [x] AU-01 | Kontrak auth (+ keputusan GV-05) | Cl | – | P0 | `internal/auth/kontrak.go` (dirapikan HO-177) |
| [x] AU-02 | Hash password/PIN | C | AU-01 | P0 | [AU-02](tiket/AU-02.md) |
| [x] AU-03 | Sesi login DB + cookie ⚡ [DB] | C | AU-02, PL-09 | P0 | [AU-03](tiket/AU-03.md) |
| [x] AU-04 | Login/logout admin & guru [UI] | G | AU-03, PL-07, UI-02 | P0 | digabung ke [UI-02](tiket/UI-02.md) (+ AU-08b staf), HO-124, HO-129, review HO-131 |
| [x] AU-05 | Middleware peran + kepemilikan guru↔mapel | G | AU-03, MS-08a | P0 | [AU-05](tiket/AU-05.md) |
| [x] AU-06 | Login siswa + `device_token` + takeover ⚡ [DB] | C | AU-03, SE-01 | P0 | [AU-06](tiket/AU-06.md) (domain; rute HTTP di AU-12; konflik HO-052 diselesaikan HO-053) |
| [x] AU-07 | `device_type` dari User-Agent (A7) | G | AU-06 | P0 | [AU-07](tiket/AU-07.md) |
| [x] AU-08 | Rate limit login sadar NAT ⚡ | G | AU-06 | P0 | AU-08a [x] ([tiket](tiket/AU-08a.md), HO-088, review HO-090, G-048); AU-08b staf di AU-04, siswa di AU-12b (review HO-156) |
| [x] AU-09 | CLI `cbt-go admin buat` | G | AU-02 | P0 | [AU-09](tiket/AU-09.md) |
| [x] AU-10 | Ganti password sendiri, reset oleh admin [UI] | C | AU-05 | P1 | Codex 2026-12-10, arahan langsung owner, G-081 |
| [x] AU-11 | Job bersih `sesi_login` kedaluwarsa | G | AU-03 | P1 | [AU-11](tiket/AU-11.md) |
| [x] AU-12 | Halaman login siswa + beranda siswa + rute `POST /siswa/login` [UI] | G/C | AU-06, UJ-06, UI-02 | P0 | dipecah G-062: AU-12a [x] (HO-142, Revisi 1 HO-144; review HO-143, HO-148) API JSON siswa (C, [tiket](tiket/AU-12a.md)); AU-12b [x] langkah A+B (Gemini HO-147, review HO-148), putaran 2 (Gemini HO-155, review HO-156: langkah C pemasangan apisiswa + D1 GET / per peran + D2 zona WIB; G-064, HO-150); login + beranda + mulai + pemasangan main.go (G, [tiket](tiket/AU-12b.md), G-063) |
| [x] AU-13 | Kunci login per (akun, IP) + buka kunci lewat reset PIN ⚡ [DB] | G | AU-08a, AU-12b, MS-02b | P0 | [AU-13](tiket/AU-13.md) (G-068; HO-167, review HO-168 LULUS) |
| [x] AU-14 | Catat kejadian login/logout ke `log_aktivitas` [DB] | Cl | AU-03, PL-11 | P1 | G-095 |

#### AU-01 Kontrak auth (Claude)
- [x] `internal/auth/kontrak.go`: tipe `Peran` (`admin`, `guru`, `siswa`), `Pelaku{ID, Peran, Nama}`, interface `Penyimpan` (buat/cari/hapus sesi), error `ErrKredensialSalah`, `ErrAkunNonaktif`, `ErrSesiKedaluwarsa`, `ErrTerlaluBanyakPercobaan`
- [x] Nama cookie (`cbt_sesi`), umur sesi (admin/guru 12 jam, siswa sampai akhir hari), helper `PelakuDari(ctx)`
- [x] Putuskan GV-05 dan tulis di tiket + usulan DECISION (G-026, migrasi 00002)
- [x] Tiket AU-02..AU-13 ditulis (lihat kolom Tiket); AU-10 (P1) ditulis saat dijadwalkan

#### AU-02 Hash
Riwayat: Codex 2026-12-07, review HO-036.
- [x] argon2id (parameter tertulis di DECISION) atau bcrypt cost ≥ 12; pilih satu, catat alasan
- [x] `Hash(plain)`, `Cocok(hash, plain)` waktu konstan; PIN siswa memakai fungsi yang sama
- [x] Ukur waktu hash di laptop server: login 450 siswa serentak tidak boleh > 30 detik total CPU; catat angka
- Tes: `TestHash_Cocok`, `_Salah`, `_HashBerbedaTiapPanggil`, benchmark

#### AU-03 Sesi login
Riwayat: Codex 2026-12-07, HO-037.
- [x] Token 32 byte `crypto/rand`, disimpan SHA-256 hex di `sesi_login.token_hash`
- [x] Cookie HttpOnly, SameSite=Lax, Path=/, `Secure` dari config, tanpa `Domain`
- [x] Login merotasi token (hapus sesi lama milik browser itu); logout menghapus baris + cookie
- [x] Middleware membaca cookie → `Pelaku` di context; kedaluwarsa dicek dengan `NOW()` DB
- Tes [DB]: `TestSesi_FlagCookie`, `_Kedaluwarsa401`, `_LogoutMenghapus`, `_RestartServerTetapLogin` (buat ulang handler, sesi tetap sah)

#### AU-04 Login admin/guru [UI]
Riwayat: Gemini HO-124, review HO-128, Revisi 1 HO-129, review HO-131 LULUS.
- [x] `GET/POST /login`, `POST /logout`; redirect ke `/admin` atau `/guru` sesuai peran
- [x] Pesan galat tunggal "Username atau kata sandi salah" (tidak membedakan akun ada/tidak)
- [x] Akun `aktif=false` ditolak dengan pesan sama
- [x] Halaman sesuai mockup P1
- Tes: httptest 200/302/401, Playwright login sukses + gagal + logout

#### AU-05 Otorisasi
Riwayat: Gemini HO-054, review HO-055.
- [x] `WajibPeran(peran...)` membalas 401 (belum login: redirect `/login` untuk HTML) atau 403
- [x] Fungsi domain `BolehKelolaMapel(ctx, pelaku, mapelID)`; admin selalu boleh
- [x] Siap dipakai BS, UJ, NL (dipasang di tiket fitur masing-masing); tes IDOR: guru A meminta ujian/soal/nilai milik mapel guru B = 403/404 (`BolehKelolaUjian` + `TestBolehKelolaUjian_IDOR` selesai; pemasangan di BS/UJ/NL pada tiket masing-masing)
- Tes: tabel peran × rute

#### AU-06 Login siswa + device token
Riwayat: Codex HO-057, review HO-059.
- [x] `MasukSiswa` NIS + PIN 6 digit; siswa `aktif=false` ditolak (rute `POST /siswa/login` dipasang di AU-12)
- [x] Terbitkan `device_token` acak, hash di `sesi_login.device_token_hash` (G-026); tanpa cookie kedua, `Cari` mengisi `Pelaku.DeviceHash` (G-038)
- [x] Login di perangkat baru: `sesi_ujian.device_token` sesi aktif diganti di transaksi login, `SesiTerbit.DiambilAlih` terisi; event `diambil_alih` di RT-02
- [x] Takeover tidak menyentuh sesi `selesai`/`belum_mulai` (larangan masuk ulang sesi selesai = SE-02 `ErrSudahSelesai`)
- Tes [DB] ⚡: daftar lengkap di tiket AU-06

#### AU-07 Deteksi perangkat
- [x] Fungsi murni `JenisPerangkat(userAgent) (hp|laptop)`; klaim `hp` dari UA desktop menjadi `laptop` (diimplementasikan sebagai `perangkat.Jenis` sesuai kontrak)
- [x] Tabel UA nyata: Exambro Android, Chrome Android, SEB Windows, SEB macOS, Chrome Windows, iPad
- [x] Disimpan di `sesi_ujian.device_type` saat mulai/takeover
- Tes: tabel minimal 8 UA. Catatan di kode: UA bisa dipalsukan, ini penghalang ringan

#### AU-08 Rate limit
- [x] Per akun: 5 gagal / 5 menit lalu tunda 5 menit; per IP: ambang tinggi (≥ 600/menit) karena NAT
- [x] In-memory dengan pembersihan berkala, aman paralel
- [x] Respons 429 + pesan Indonesia; login sukses mereset hitungan akun (reset & `GalatTunggu` di AU-08a; HTTP 429 + `Retry-After`: staf `halaman/masuk.go`, siswa `halaman/siswa_masuk.go`)
- Tes ⚡: `TestRateLimit_450SiswaSatuIP`, `_BruteForceSatuAkun`, `_Paralel`

#### AU-09 CLI admin
- [x] `cbt-go admin buat --username x`; password dibaca dari stdin tanpa echo, konfirmasi dua kali
- [x] Menolak username yang sudah ada; tidak ada akun bawaan di migrasi
- Tes: fungsi inti dipisah dari IO

#### AU-10 Ganti/reset password [UI]
- [x] Pengguna mengganti sandi sendiri (sandi lama wajib); semua sesi lain dihapus
- [x] Admin mereset sandi guru/admin lain; tercatat `log_aktivitas`
- [x] Panjang minimal 8

Persiapan Codex 2026-12-10 atas permintaan langsung owner: AU-10 didahulukan dari antrean P0. Rincian disetujui owner dalam sesi 2026-12-10; Codex mengeksekusi atas arahan langsung owner. Implementasi dan verifikasi selesai; review Claude LULUS (HO-211); bukti eksekusi HO-205, verifikasi lanjutan HO-210.

Temuan awal:
- Reset sandi guru sudah ada di MS-06 (`master.ResetSandiGuru`, `/admin/guru`): sandi acak tampil sekali, sesi dihapus dalam transaksi, audit ditulis, pembatas login dibuka sesudah sukses. Pertahankan alur ini.
- G-071 dan `internal/master/guru_kontrak.go` sengaja membatasi pengelolaan guru pada peran guru. Reset admin lain tidak boleh dilakukan dengan memperluas query MS-06 diam-diam.
- Saat inspeksi awal belum ada kontrak ganti sandi sendiri, kontrak reset admin, atau rancangan letak UI AU-10; ditambahkan dalam eksekusi ini.

Implementasi disetujui owner (G-081):
- [x] Kontrak baru `internal/auth/sandi_kontrak.go`: layanan sandi staf (admin/guru), ganti sendiri memakai pelaku + sesi aktif + sandi lama + sandi baru; reset admin lain hanya oleh admin, menolak target diri sendiri. PIN siswa tetap di alur siswa.
- [x] Sandi baru 8..256 byte, tanpa trim, mengikuti batas MS-06/AU-04. UI memiliki konfirmasi sandi baru; sandi tidak diisi ulang saat galat.
- [x] Ganti sendiri: verifikasi sandi lama dan sesi di domain; hash baru dihitung sebelum transaksi; cek ulang hash/identitas saat mengunci pengguna agar perubahan serentak tidak menimpa hasil lain; simpan hash, hapus sesi lain dengan pengecualian sesi aktif, audit tanpa sandi/hash/token dalam transaksi yang sama.
- [x] Reset admin lain: verifikasi peran pelaku dari DB, target peran admin dan berbeda dari pelaku; bangkitkan sandi acak, simpan hash dan hapus seluruh sesi target bersama audit dalam transaksi. Tampilkan sandi sekali dengan `Cache-Control: no-store`, buka pembatas login sesudah commit, mengikuti pola reset guru.
- [x] UI ganti sendiri: `GET/POST /akun/sandi`, tautan "Ganti kata sandi" di header staf, komponen form dan token yang ada. UI reset admin: `GET/POST /admin/reset-sandi`, target username admin, dialog konfirmasi dan hasil sekali tampil. Tidak menambah CRUD admin, navigasi sidebar, token, atau dependensi. CSS header hanya diperbaiki bila verifikasi ponsel membuktikan overflow.
- [x] Wiring melalui interface halaman dan `cmd/server`, tanpa handler mengakses SQL.

Tes wajib (ditulis gagal sebelum implementasi):
- [x] MySQL nyata: sandi lama salah tidak mengubah hash/sesi/audit; sukses mempertahankan hanya sesi aktif; sandi baru dipakai login dan sandi lama ditolak; batas 7/8/256/257 byte.
- [x] Otorisasi domain: siswa/guru tidak dapat reset admin; pelaku tidak ada/nonaktif/peran palsu ditolak; reset diri sendiri, username tidak ada, dan target guru pada jalur admin ditolak tanpa mutasi.
- [x] Sesi kedaluwarsa/tidak cocok ditolak; reset admin membatalkan seluruh sesi target; audit bebas rahasia; kegagalan audit membatalkan perubahan; perubahan sandi serentak tidak saling menimpa dari hash lama.
- [x] HTTP: akses anonim/peran salah, validasi dan konfirmasi, galat domain, no-store, escape HTML, rahasia tidak muncul di URL/redirect atau form galat, pembatas hanya dibuka setelah sukses.
- [x] Mutasi: hapus pengecualian sesi aktif, hilangkan pemeriksaan peran domain, atau hilangkan pengecekan sandi lama harus membuat tes gagal.
- [x] `CBT_WAJIB_DB=1 make check`, `make test-race`, Playwright 360/390 dan 1280 px di kedua tema, keyboard, validasi/sukses/galat, kontras AA dan Delivery Gate antislop.

File boleh diubah (G-081): `internal/auth/sandi{,_kontrak,_test}.go`, `internal/halaman/sandi{,_test}.go`, `internal/halaman/{kontrak,pasang,halaman_test}.go`, `internal/audit/{audit,audit_test}.go`, `cmd/server/{main,main_test}.go`, `web/templates/halaman/{sandi,reset-sandi}.html`, `web/templates/partial/header.html`, `web/static/css/app.css` (hanya penyusutan breadcrumb header agar tautan AU-10 tidak menyebabkan overflow ponsel), `docs/{TODO,HANDOFF,DECISION}.md`.
Di luar scope: migrasi, perubahan kontrak MS-06, reset PIN siswa, CRUD admin, wajib ganti sandi saat login pertama, dependensi baru, refactor domain lain, commit/push.

#### AU-11 Bersih sesi login
- [x] Ticker 1 jam: `DELETE FROM sesi_login WHERE kedaluwarsa < NOW() LIMIT 1000` berulang
- [x] Berhenti rapi saat shutdown (context)

#### AU-12a API JSON siswa
Riwayat: Codex HO-142, Revisi 1 HO-144, review HO-148.
- [x] Revisi 1: lima pola bermetode langsung tanpa catch-all; tes router lengkap dengan halaman/renderer membuktikan panic sebelum perbaikan dan lulus setelahnya
- [x] Lima rute muat, jawaban, selesai, detak, pelanggaran melalui LayananSesi; auth siswa dan perangkat dari Pelaku
- [x] Batas body jawaban 256 KB, pelanggaran 1 KB, validasi ID/body dan no-store
- [x] Kode waktu_habis/sudah_selesai sebelum sentinel induk; dokumentasi API diperbarui
- [x] Tes 1-11, mutasi a-d, dan race tiga putaran apisiswa/httpx (bukti HO-142)
- Pemasangan main.go, login siswa, beranda, dan mulai ujian tetap AU-12b

#### AU-12 Login siswa + beranda siswa [UI]
Riwayat: AU-12b A+B Gemini HO-147, review HO-148; putaran 2 Gemini HO-155, review HO-156.
- [x] Halaman login siswa (NIS, PIN) sesuai mockup HP dan laptop
- [x] Beranda: daftar ujian kelasnya yang terbuka sekarang (jam DB), status per ujian, input token bila diwajibkan (UJ-06), tombol "Mulai"
- [x] Ujian di luar jendela tampil dengan jam mulai, tombol nonaktif
- [x] Tes: Playwright HP 360 px dan laptop 1280 px
- [x] Putaran 2: pasang `apisiswa.Pasang` di `cmd/server/main.go` (instance `layananSesi` sama) + `GET /` per peran (`tanganiRoot`) + `zonaWIB` sekali per paket (`HO-151`)

#### AU-14 Catat login dan logout
Dirinci Claude (G-095). Riwayat: HO-252. Pencatatan di pembungkus `MasukStafTerbatas`/`MasukSiswaTerbatas` (`internal/auth/aktivitas.go`), `SesiTerbit.AkunID` baru; logout di `tanganiLogoutPost` lewat `Deps.Aktivitas`. Sumber data untuk layar LP-04 dan PW-07; tanpa migrasi.
- [x] Konstanta di `internal/audit/audit.go`: `AksiLoginBerhasil` = `login.berhasil`, `AksiLoginGagal` = `login.gagal`, `AksiLoginTerkunci` = `login.terkunci` (dicatat SEKALI, pada kegagalan yang memicu kunci; percobaan selama terkunci tidak dicatat agar log tidak dibanjiri), `AksiLogout` = `logout`. Berhasil: objek `pengguna`/`siswa` + id, detail `{peran}`. Gagal/terkunci: tanpa id akun, detail `{peran: staf|siswa, alasan: kredensial|nonaktif}`. Logout: objek + id. IP di kolom `ip`.
- [x] Dicatat di jalur login staf (`/login`), login siswa (`/siswa/login`), dan logout; satu baris per kejadian, dicatat sesudah keputusan (bukan sebelum validasi).
- [x] Privasi: login gagal TIDAK menyimpan username/NIS yang diketik (bisa berisi PIN salah ketik atau akun fiktif); hanya IP, peran, dan alasan (tanpa id akun, agar tidak membocorkan keberadaan akun). Tidak pernah menyimpan sandi, PIN, atau token (disaring `audit.saringMap`).
- [x] Kegagalan menulis log tidak menggagalkan login (catat galat ke logger); tidak menambah latensi berarti (satu INSERT).
- Tes wajib (bukti gagal dulu) [DB]: (1) login staf benar -> satu baris `login.berhasil` dengan `pengguna_id`; (2) sandi salah -> `login.gagal`, `detail` dan seluruh baris tidak memuat string sandi/username yang diketik; (3) kunci AU-13 -> `login.terkunci`; (4) login siswa berhasil/gagal sama, tanpa NIS di detail; (5) logout -> `logout`; (6) galat penulisan log tidak mengubah status respons login.
- File boleh diubah: `internal/audit/audit.go` (+ tes), `internal/halaman/` (handler login/logout + tes), `internal/auth/` hanya bila hook kejadian dibutuhkan, `docs/`.
- Di luar scope: layar log (LP-04), rotasi/hapus log lama, peringatan brute force, geolokasi IP.

---

### 3. Data master (`internal/master`)
Setiap item CRUD mencakup: repository + handler + halaman [UI] + log aktivitas + tes. Jangan kirim backend tanpa halaman kecuali rincian item menyatakan lain.

| ID | Tugas | Eks | Dep | Pri | Rujukan |
|---|---|---|---|---|---|
| [x] MS-01 | CRUD kelas [UI] [DB] | G | AU-05 | P0 | MS-01a [x] ([tiket](tiket/MS-01a.md), HO-065, review HO-068); MS-01b [x] [tiket](tiket/MS-01b.md), G-060, HO-138 |
| [x] MS-02 | CRUD siswa, filter, cari, paginasi [UI] [DB] | G | MS-01 | P0 | MS-02a [x] ([tiket](tiket/MS-02a.md), HO-072, review HO-073); MS-02b [x] [tiket](tiket/MS-02b.md), G-061, HO-141, review HO-145 |
| [x] MS-03 | Impor siswa CSV/XLSX [UI] [DB] | G | MS-02 | P0 | MS-03a [x] ([tiket](tiket/MS-03a.md), HO-091, HO-093, HO-097, review HO-092, HO-094, HO-098, G-049); MS-03b [tiket](tiket/MS-03b.md) (G-074; HO-192, review HO-195) |
| [x] MS-04 | Aksi massal siswa [UI] [DB] | Cl | MS-02 | P1 | Codex HO-206, review Claude HO-207 LULUS (G-073) |
| [x] MS-05 | Cetak kartu login siswa [UI] [DB] | Cl | MS-03b, MS-09 | P0 | – (naik P0 G-075) |
| [x] MS-06 | CRUD guru oleh admin [UI] [DB] | G | AU-05 | P0 | [MS-06](tiket/MS-06.md) (G-071; HO-181, Revisi 1 HO-183; review HO-184) |
| [ ] MS-07 | Tahun ajaran dan kenaikan kelas (B4) | Cl | GV-01 | P2 | Dibekukan G-011 (B4) sampai G3 |
| [x] MS-08 | CRUD mapel + penugasan guru↔mapel [UI] [DB] | G | AU-03 | P0 | MS-08a [tiket](tiket/MS-08a.md) (domain [x] HO-050, G-031); MS-08b [tiket](tiket/MS-08b.md) (G-072; HO-186, Revisi 1 HO-188; review HO-189) |
| [x] MS-09 | Pengaturan sekolah: nama + kop (P0, G-075); logo = MS-09b (P1, butuh BS-04) [UI] [DB] | Cl | AU-05 | P0 | G-076, G-078 |

#### MS-01 Kelas
Riwayat: MS-01a Gemini HO-065, review HO-068; MS-01b Gemini HO-138, review HO-139.
- [x] Field: nama (unik), tingkat 7/8/9
- [x] Hapus ditolak (409, pesan jelas) bila kelas punya siswa atau ditugaskan ke ujian
- Tes: CRUD, nama duplikat 409, hapus kelas berisi 409

#### MS-02 Siswa
Riwayat: MS-02a Gemini HO-072, review HO-073; MS-02b Gemini HO-141, review HO-145.
- [x] Field: NIS (unik), nama, kelas, PIN (diset admin atau dibangkitkan 6 digit), aktif
- [x] Daftar: filter kelas, cari nama/NIS, paginasi 50, satu query (tanpa N+1)
- [x] Siswa yang punya `sesi_ujian` tidak bisa dihapus, hanya dinonaktifkan
- [x] PIN tidak pernah ditampilkan ulang setelah disimpan (kecuali di cetak kartu saat dibangkitkan)
- Tes: CRUD, NIS duplikat, hapus siswa bersesi 409, cari

#### MS-03 Impor siswa
Riwayat: MS-03a Gemini HO-091/093/097, review HO-092/094/098; MS-03b Gemini HO-192, review HO-195 LULUS.
- [x] Template CSV dan XLSX bisa diunduh dari halaman (`TulisTemplateImpor` selesai di MS-03a; halaman/rute unduh di MS-03b)
- [x] Halaman `/admin/siswa/impor`: unggah -> pratinjau (baris ditahan di memori, G-074) -> simpan -> PIN tampil sekali (MS-03b)
- [x] Validasi per baris (NIS kosong/duplikat di file/duplikat di DB, kelas tidak ada); laporan galat per baris
- [x] Mode "pratinjau lalu simpan"; simpan dalam satu transaksi (semua atau tidak)
- [x] Batas ukuran file 5 MB, maks 2000 baris
- [x] Dependensi XLSX dicatat di DECISION (`G-049`, `github.com/xuri/excelize/v2 v2.11.1`)
- Tes: file rusak, NIS duplikat, kelas tidak ada, 2001 baris ditolak

#### MS-04 Aksi massal [x]
PRD FR-17 (Should). Dep MS-02b.
- Status eksekusi: [x] Review Claude HO-207 LULUS (commit d58373f). Sisa: Playwright visual hasil reset PIN berbasis partial kartu belum diulang.
- [x] Domain `master`: `AksiMassalSiswa(ctx, pelakuID, ids []uint64, aksi, kelasID)` dengan aksi `aktifkan | nonaktifkan | pindah_kelas | reset_pin`; maks 50 id (satu halaman daftar); satu `db.DalamTx`, satu baris audit (`siswa.massal`, detail aksi + jumlah + id); satu id tidak ada -> seluruh aksi ditolak tanpa perubahan
- [x] `nonaktifkan` ditolak untuk SELURUH aksi bila ada siswa terpilih yang sesinya `sedang_ujian`/`terkunci` (siswa nonaktif tidak bisa login lagi dan kehilangan ujiannya); galat menyebut nama siswa itu
- [x] `nonaktifkan` dan `reset_pin` menghapus `sesi_login` siswa terpilih di tx yang sama (pola `ResetPIN`); `reset_pin` juga `PembatasMasuk.BukaSiswa` per NIS sesudah commit
- [x] `reset_pin`: PIN baru dibangkitkan, hash sebelum tx (pola `SimpanImpor`, pekerja paralel), tampil SEKALI sebagai tabel hasil (pola hasil impor MS-03b, no-store) dan dapat dicetak memakai komponen kartu MS-05
- [x] Halaman `/admin/siswa`: checkbox per baris + "pilih semua di halaman ini", bilah aksi muncul bila ada pilihan, dialog konfirmasi menyebut jumlah; `pindah_kelas` memilih kelas tujuan; pilihan dipertahankan saat galat
- [x] Tes: [DB] tiap aksi, batas 50, id asing -> tolak semua, nonaktif saat ujian/keluar paksa -> tolak, kelas tujuan asing -> tolak, rollback audit, audit satu baris, tanpa N+1 (`testdb.BaruHitung`); halaman: PIN hanya di respons hasil dan galat dipetakan 400/404/409
- File boleh diubah: `internal/master/siswa_massal.go`, `internal/master/siswa_massal_test.go`, `internal/audit/audit.go`, `internal/halaman/{kontrak,pasang,siswa,siswa_test}.go`, `web/templates/halaman/siswa.html`, `web/templates/layout/admin.html`, `web/static/{css/app.css,js/siswa.js}`, `docs/{TODO,HANDOFF}.md`
- Di luar scope: migrasi, perubahan PIN per siswa yang sudah ada, kartu login MS-05, route API, dependensi baru, dan perubahan navigasi selain kontrol aksi pada halaman siswa.

#### MS-05 Kartu login
PRD FR-17 (Should, naik P0 oleh G-075). Rancangan: G-079. Dep MS-03b `[x]`, MS-09 `[x]` (nama sekolah dari `d.Sekolah.Nama()`). MS-04 (reset PIN massal, P1) sudah memakai komponen kartu yang sama untuk hasil reset; sumber 1 tetap hasil impor.
Pola acuan: `halaman/impor.go` (hasil sekali tampil, no-store), `master/siswa.go` `ResetPIN` (hash sebelum tx, hapus `sesi_login`), `master/impor.go` `hashPINParalel`, `halaman/siswa.go` (`Pembatas.BukaSiswa` sesudah commit).
Rancangan:
- Kartu = komponen template `partial/kartu-login.html` (`{{define "kartu-login"}}`): nama sekolah, nama siswa, NIS, kelas, PIN, "Alamat: `<host>/siswa/login`" (host dari `r.Host`, tanpa skema). Lembar = `.lembar` berisi maksimal 8 kartu (grid 2 x 4, A4); `page-break-after` per lembar.
- Tanpa route baru untuk sumber 1 dan tanpa PIN di URL: halaman hasil impor memuat kartu di respons yang sama (disembunyikan di layar, `hidden`), tombol "Cetak kartu" (file JS statis `web/static/js/kartu.js`, tanpa inline) menambah `cetak-kartu` ke `<body>` lalu `window.print()`; `@media print` menyembunyikan sidebar/header/tabel dan hanya menampilkan `.lembar` bila `body.cetak-kartu`; tanpa kelas itu cetak biasa tetap mencetak tabel (perilaku MS-03b).
- Sumber 2 cetak ulang per kelas: `GET /admin/siswa/kartu?kelas={id}` = halaman konfirmasi (tanpa PIN): nama kelas, jumlah siswa aktif, peringatan "PIN lama siswa kelas ini tidak berlaku. Siswa yang sedang masuk akan keluar."; `POST /admin/siswa/kartu` (`kelas_id`) = jalankan lalu render lembar kartu langsung di respons (no-store, bukan redirect, agar PIN tidak masuk URL/sesi). Tautan masuk: tombol "Cetak kartu kelas" di bilah alat `/admin/siswa` bila filter kelas dipilih.
- Domain `master`: `BangkitkanPINKelas(ctx, pelakuID, kelasID) ([]SiswaTerimpor, error)`: kelas tidak ada -> `ErrKelasTidakAda`; tanpa siswa aktif -> `ErrKelasTanpaSiswa` (400, kontrak baru, `galat.ErrTidakValid`); ada sesi `sedang_ujian`/`keluar_paksa` milik siswa aktif kelas itu -> `ErrPINKelasSedangUjian` (409, `galat.ErrKonflik`, pesan memuat jumlah). PIN dibangkitkan dan di-hash paralel (`hashPINParalel`) SEBELUM tx; satu `db.DalamTx`: kunci siswa kelas (`FOR UPDATE`), cek sesi, UPDATE `pin_hash` per siswa, `DELETE FROM sesi_login WHERE siswa_id IN (...)`, satu audit `siswa.kartu_ulang` (objek `kelas`, detail `{jumlah}`; tanpa PIN/NIS). Maks siswa per kelas mengikuti `MaksBarisImpor` (2000). `Pembatas.BukaSiswa(nis)` per siswa SESUDAH commit.
- Tiga MINOR HO-195 ikut di sini: (1) sel NIS dan PIN di tabel hasil impor `white-space: nowrap`; (2) teks dekat tombol simpan impor "Menyimpan banyak siswa bisa memakan waktu hingga 1 menit."; (3) hapus tombol "Kembali ke daftar siswa" (`tombol-hantu`) dari kepala halaman impor atau pindah ke bilah alat.
- Subtugas:
- [x] Domain `master/kartu.go` + `kartu_kontrak.go` (galat baru), `audit.AksiSiswaKartuUlang`
- [x] Partial `kartu-login.html` + CSS `.lembar`/`.kartu-login`/`@media print` di `app.css` (token yang ada, tanpa warna baru; potong-garis tipis antar kartu)
- [x] Halaman hasil impor: kartu + tombol "Cetak kartu" + `kartu.js`; tiga MINOR HO-195
- [x] Rute `GET/POST /admin/siswa/kartu` (`hanyaAdmin`), konfirmasi, lembar, galat inline (409/400), no-store; tombol di `/admin/siswa`
- Tes wajib (tulis dulu, tunjukkan gagal):
  1. [DB] `BangkitkanPINKelas`: tiap siswa aktif kelas dapat PIN 6 digit baru yang lolos `auth.Verifikasi`, hash lama tidak lagi berlaku, siswa nonaktif dan kelas lain tidak berubah, `sesi_login` mereka terhapus
  2. [DB] ditolak (`ErrPINKelasSedangUjian`, DB tidak berubah) bila satu siswa `sedang_ujian` atau `keluar_paksa`; `selesai`/`belum_mulai` tidak menghalangi
  3. [DB] kelas tidak ada -> `ErrKelasTidakAda`; kelas tanpa siswa aktif -> `ErrKelasTanpaSiswa`
  4. [DB] satu baris `log_aktivitas` `siswa.kartu_ulang`, detail tanpa PIN/NIS; tanpa N+1 (`testdb.BaruHitung`, jumlah query tetap untuk 3 dan 30 siswa)
  5. Halaman: 16 siswa -> 2 `.lembar`, 8 kartu pertama; 17 -> 3; nama/NIS/kelas ter-escape; alamat memuat host request
  6. Halaman: tanpa login 303, guru/siswa 403 (GET+POST); POST respons `Cache-Control: no-store`; PIN tidak ada di `Location`/URL; GET konfirmasi tidak memuat PIN dan tidak memanggil domain tulis
  7. Halaman: 409 menampilkan pesan inline dan TIDAK mengubah apa pun; `Pembatas.BukaSiswa` dipanggil per NIS hanya saat sukses
  8. Hasil impor: memuat `.lembar`, tombol "Cetak kartu", `kartu.js` ber-`defer`; tidak ada `<script>` inline
- Mutasi (tempel, kembalikan): hash tidak diganti (PIN lama tetap berlaku) -> tes 1 FAIL; cek sesi dilewati -> tes 2 FAIL; 9 kartu per lembar -> tes 5 FAIL
- Playwright (DB `cbt_test_ms05`, dihapus sesudahnya): impor 10 siswa -> "Cetak kartu" -> `playwright-cli pdf` A4: 2 halaman (8 + 2 kartu), kartu tidak terpotong; cetak ulang kelas lewat dialog konfirmasi, PIN lama gagal login siswa dan PIN baru berhasil; tolak saat ada sesi berjalan; 360/1280 px terang/gelap tanpa overflow; keyboard sampai tombol cetak; screenshot + PDF
- File boleh diubah: `internal/master/kartu{,_kontrak,_test}.go`, `internal/audit/audit.go` (+ tes bila ada), `internal/halaman/{kartu,impor,siswa,pasang}{,_test}.go`, `web/templates/partial/kartu-login.html`, `web/templates/halaman/{kartu,impor,siswa}.html`, `web/templates/layout/admin.html` (hanya bila `<script>` kartu.js perlu slot), `web/static/css/app.css`, `web/static/js/kartu.js`, `cmd/server/main_test.go`, `docs/{TODO,HANDOFF,DECISION}.md`
- Di luar scope: logo di kartu (MS-09b), reset PIN massal dan kartu darinya (MS-04), kartu per siswa terpilih, kode QR/barcode, kustomisasi ukuran kartu, cetak token ujian

#### MS-06 Guru
Riwayat: Gemini HO-181, Revisi 1 HO-183; review HO-182, HO-184 LULUS.
- [x] Domain `master/guru.go`: buat (sandi diisi atau dibangkitkan, tampil sekali), ubah, nonaktif (keluar paksa), reset sandi (+ buka kunci login staf), hapus bila tidak dirujuk
- [x] Halaman `/admin/guru` + menu "Guru"; wajib ganti sandi saat login pertama DIPUTUSKAN tidak di v1 (G-071; ganti sandi sendiri di AU-10)
- [x] Tes Go [DB] + halaman + Playwright 14-19 (tiket)

#### MS-08 Mapel dan guru_mapel
Riwayat: MS-08a HO-050; MS-08b Gemini HO-186, Revisi 1 HO-188, review HO-189.
- [x] CRUD mapel (kode unik, nama): domain MS-08a
- [x] Halaman mapel + penugasan guru ke mapel (MS-08b): [tiket](tiket/MS-08b.md), G-072, laporan HO-186
- [x] Penugasan guru ke mapel (banyak ke banyak); dipakai AU-05
- [x] Tes: hapus mapel yang punya ujian ditolak (`TestMapel_HapusDipakaiUjian`)

#### MS-09 Pengaturan sekolah (nama + kop)
PRD O-5. Keputusan G-075 (P0), G-076 (rancangan). Logo = MS-09b (P1, sesudah BS-04), bukan bagian ini. Laporan: HO-198.
Kontrak (JANGAN diubah): `internal/master/pengaturan_kontrak.go`, `internal/tampilan/sekolah_kontrak.go`, `audit.AksiPengaturanUbah`, `internal/halaman/kontrak.go` (`PengelolaPengaturan`, `SumberSekolah`, `Deps.Pengaturan`/`Deps.Sekolah`, bagian "Rute MS-09 pengaturan sekolah"). Pola acuan: domain `master/mapel.go` (tx + audit), halaman `halaman/mapel.go` (form + toast `?pesan=`).
- [x] Domain `master/pengaturan.go`: `AmbilPengaturan` SATU query `WHERE kunci IN (?, ?)`, baris tidak ada -> bawaan ("CBT Sekolah", kop kosong), tanpa menulis. `UbahPengaturan`: TrimSpace, kop CRLF/CR -> LF, validasi rune (nama 1..150, kop 0..500) tanpa query -> `ErrInputPengaturan`; satu `db.DalamTx`: upsert dua kunci + `audit.Catat` objek `pengaturan`, detail `{nama_sekolah, panjang_kop}` (isi kop tidak dicatat)
- [x] Renderer: fungsi template `namaSekolah` membaca sumber SAAT eksekusi (`atomic.Pointer`/RWMutex milik `Renderer`); `buatFuncMap` kini fungsi bebas, jadi funcMap harus menutup `r`, termasuk parse ulang dev mode. Sebelum dipasang / f nil -> "CBT Sekolah" (hindari siklus impor)
- [x] `halaman/sekolah.go`: `BaruSumberSekolah`, `Ambil` (salinan), `Nama`, `Simpan` dengan `atomic.Pointer`
- [x] Halaman `GET/POST /admin/pengaturan` (`halaman/pengaturan.go` + `pengaturan.html`): form di `.kartu`, `.field`/`.label`/`.input`/`.textarea`, petunjuk `.meta`, teks dan pesan galat persis kontrak; nilai awal dari `Sekolah` (tanpa query); validasi handler memakai normalisasi yang SAMA dengan domain; sukses -> `Sekolah.Simpan` sesudah `UbahPengaturan` berhasil, 303 `?pesan=pengaturan-disimpan` -> toast "Pengaturan disimpan"
- [x] Menu admin item terakhir "Pengaturan" (`/admin/pengaturan`, `i-settings`); dua rute `hanyaAdmin` di `pasang.go`
- [x] Semua literal "CBT Sekolah" diganti: `partial/sidebar.html:6`, `layout/admin.html:6`, `layout/dasar.html:6`, `layout/siswa.html:6,17`, `halaman/login.html:6`, `halaman/siswa-login.html:6` -> `{{namaSekolah}}`; `beranda.go:59`, `monitor.go:84` -> `d.Sekolah.Nama()` (nil -> bawaan). Sesudahnya `grep -rn 'CBT Sekolah' web internal cmd` hanya menyisakan kontrak, konstanta bawaan, dan tes
- [x] `cmd/server/main.go`: `AmbilPengaturan` saat start (galat -> server tidak start; migrasi sudah jalan di `siapkanDB`), `BaruSumberSekolah`, `rend.AturSumberNamaSekolah(sekolah.Nama)`, isi `Deps.Pengaturan`/`Deps.Sekolah`
- Tes wajib (tulis dulu, tunjukkan gagal):
  1. [DB] tabel kosong -> bawaan, tabel tetap 0 baris
  2. [DB] ubah -> ambil nilai baru; ubah kedua tetap 2 baris; satu `log_aktivitas` `pengaturan.ubah` per ubah, detail tanpa isi kop
  3. [DB] normalisasi tepi spasi; kop `"a\r\nb\rc"` -> `"a\nb\nc"`
  4. [DB] batas rune multibyte: nama 150 ok / 151 ditolak, kosong atau spasi ditolak, kop 500 ok / 501 ditolak; `errors.Is` `ErrInputPengaturan` dan `galat.ErrTidakValid`; DB tidak berubah
  5. Renderer: bawaan tanpa sumber; sumber dipasang -> nilai sumber; nilai sumber berubah -> render berikut ikut berubah tanpa Renderer baru; `-race` 20 goroutine
  6. `SumberSekolah`: Simpan/Ambil/Nama; mengubah hasil Ambil tidak mengubah sumber; `-race`
  7. Handler: tanpa login 303 `/login`, guru/siswa 403 (GET+POST); GET tanpa memanggil `AmbilPengaturan`, `maxlength` 150/500, kedua petunjuk, menu aktif
  8. Handler: POST sah -> pelaku admin, `Sekolah.Nama()` berubah, 303 + toast; nama kosong/151 rune/kop 501 rune -> 400 pesan inline, nilai dipertahankan (ter-escape), domain tidak dipanggil; kop 500 rune ber-CRLF diterima; galat domain lain -> 500 dan `Sekolah` tidak berubah
  9. Layout: sesudah Simpan "SMP Uji Nusantara", halaman admin (judul tab + sidebar), login staf, login siswa, remah beranda memuat nama itu dan tidak memuat "CBT Sekolah"
  10. `cmd/server`: `GET /admin/pengaturan` tanpa login -> 303 `/login`
- Mutasi (tempel, kembalikan): `namaSekolah` dibaca saat parse -> tes 5/9 FAIL; `Simpan` sebelum domain sukses -> tes 8 FAIL; hitung byte bukan rune -> tes 4/8 FAIL
- Playwright (DB `cbt_test_ms09`, dihapus sesudahnya): ubah nama + kop dua baris -> toast; judul tab, sidebar, `/login`, `/siswa/login` berubah tanpa restart; muat ulang -> kop utuh; restart server -> nama tetap; nama 151 karakter (hapus `maxlength`) -> pesan inline; 360/1280 px terang/gelap tanpa overflow, Tab sampai tombol simpan dengan fokus terlihat; screenshot
- File boleh diubah: `internal/master/pengaturan{,_test}.go`, `internal/tampilan/renderer.go` + tesnya, `internal/halaman/{sekolah,pengaturan}{,_test}.go`, `internal/halaman/{menu,pasang,beranda,monitor}.go` (+ tes yang meng-assert remah), `web/templates/halaman/pengaturan.html`, `web/templates/layout/{admin,dasar,siswa}.html`, `web/templates/partial/sidebar.html`, `web/templates/halaman/{login,siswa-login}.html`, `cmd/server/main{,_test}.go`, `docs/TODO.md`, `docs/HANDOFF.md`
- Di luar scope: logo (MS-09b), menampilkan kop di laporan (LP-01/LP-03), kartu login (MS-05), kunci pengaturan lain, CSS baru (komponen sudah ada; bila kurang, berhenti dan catat)

---

### 4. Bank soal (`internal/bank`)
| ID | Tugas | Eks | Dep | Pri | Rujukan |
|---|---|---|---|---|---|
| [x] BS-01 | Kontrak JSON `opsi`/`kunci` per tipe + validator | Cl→C | GV-04 | P0 | [BS-01](tiket/BS-01.md) |
| [x] BS-02 | CRUD soal PG [UI] [DB] | Cl | BS-01, UJ-01 | P0 | BS-02a [x] ([tiket](tiket/BS-02a.md), HO-077, review HO-080); BS-02b [x] (HO-208, review HO-209) |
| [x] BS-03 | Soal menjodohkan [UI] | Cl | BS-02 | P0 | HO-212, review HO-213 |
| [ ] BS-04 | Gambar soal: upload aman | Cl | BS-02 | P1 | Rincian di bawah (`#### BS-04`); status `perlu rinci`; hapus berkas hanya bila tidak dirujuk soal lain (G-051); membuka MS-09b logo |
| [ ] BS-05 | Impor soal DOCX/XLSX [UI] | Cl | BS-02 | P1 | Rincian di bawah (`#### BS-05`); status `perlu rinci`; tunduk pada BS-07; pola impor siswa MS-03b |
| [~] BS-06 | Salin soal antarujian | Cl | BS-02 | P1 | BS-06a [x] ([tiket](tiket/BS-06a.md), HO-100, review HO-102, G-051); BS-06b UI belum (P1, status `perlu rinci`, rincian di `#### BS-06`) |
| [x] BS-07 | Kunci soal saat sesi berjalan + hitung ulang ⚡ [DB] | Cl | BS-02, NL-02, GV-01 | P0 | HO-218, review HO-219 (G-082) |
| [ ] BS-08 | Opsi E, gambar opsi, Benar/Salah (B3) | Cl | GV-01 | P2 | Dibekukan G-011 (B3 tidak dicentang owner); tanpa rincian sampai dicentang |
| [ ] BS-09 | Essay diketik (B2) | Cl | GV-01 | P2 | Dibekukan G-011 dan G-027 (B2 tidak didukung v1); tanpa rincian sampai dicentang |
| [x] BS-10 | Soal `essay_kertas` [UI] | Cl | BS-02, GV-04 | P0 | HO-214, review HO-215 |

#### BS-01 Kontrak (Claude), implementasi Codex
Riwayat: HO-042, HO-045, review HO-049.
- [x] `internal/bank/tipe.go`: tipe Go untuk `opsi`/`kunci` pg, menjodohkan, essay_kertas sesuai SCHEMA
- [x] `Validasi(tipe, opsi, kunci) error`: pg tepat A–D, kunci salah satu id; menjodohkan 1..50 pasangan, teks ≤ 500, kunci memetakan setiap kiri ke kanan yang ada; essay_kertas opsi dan kunci null
- [x] `ValidasiJawaban(tipe, opsi, isi)` untuk JW-03 (dipakai bersama, satu jalur)
- [x] `TanpaKunci(soal)` untuk respons ke siswa
- [x] Tes tabel lengkap untuk setiap aturan

#### BS-02 Soal PG
Riwayat: BS-02a Gemini HO-077, review HO-080. BS-02b dikerjakan Codex (HO-208), review Claude LULUS (HO-209).
- [x] Halaman daftar soal per ujian + form soal PG dengan pratinjau (BS-02b)
- [x] Rute admin/guru memakai `PengelolaSoal`; akses ujian tetap diperiksa domain, bukan handler
- [x] Daftar menampilkan soal semua tipe yang sudah ada; editor PG di item ini, menjodohkan di BS-03, essay kertas di BS-10
- [x] Form PG memvalidasi pertanyaan, arah teks, bobot, empat opsi A-D, dan kunci; galat tampil inline tanpa menghapus isian
- [x] Pratinjau langsung memakai JS statis, escape teks lewat DOM, dan mengikuti arah teks serta kunci yang dipilih
- [x] Aksi hapus memakai dialog konfirmasi; urutan dapat digeser naik/turun dan merapat lewat domain
- [x] State kosong, galat server, fokus keyboard, tema terang/gelap, dan layout 360/390/1280 px diverifikasi
- Tes wajib: handler GET anonim/peran salah, daftar kosong/berisi/escape XSS, tambah/ubah PG, validasi form, hapus dengan konfirmasi, urut, galat domain, dan IDOR guru
- File boleh diubah: `internal/halaman/{kontrak,pasang,soal,soal_test}.go`, `cmd/server/main.go`, `web/templates/halaman/soal.html`, `web/templates/layout/admin.html`, `web/static/{css/app.css,js/soal.js}`, `docs/{TODO,HANDOFF}.md`
- Di luar scope: menjodohkan (BS-03), essay kertas (BS-10), gambar (BS-04), impor/salin soal (BS-05/BS-06b), migrasi, dependensi baru, dan perubahan domain `internal/bank`
- [x] Domain 3 tipe (`pg`, `menjodohkan`, `essay_kertas`), urutan, bobot desimal (BS-02a; form/pratinjau UI di BS-02b)
- [x] Ubah urutan (`AturUrutan`, `Hapus` merapatkan urutan)
- [x] Guru hanya pada ujian mapelnya (AU-05)
- [x] Sanitasi: teks disimpan polos; render selalu escape (tanpa HTML dari guru di v1)

#### BS-03 Menjodohkan
Rincian sesi ini: memperluas halaman bank soal BS-02b tanpa mengubah kontrak/domain `internal/bank`. Implementasi HO-212, review Claude LULUS (HO-213).
- [x] Rute admin/guru tetap memakai halaman `/ujian/{id}/soal`; tambah menjodohkan dibuka lewat `?tambah=1&tipe=menjodohkan`, ubah lewat `?ubah={soalID}` hanya untuk soal bertipe `menjodohkan` yang ada di ujian URL.
- [x] Daftar menampilkan ringkasan pasangan kiri/kanan untuk soal menjodohkan, tetap escape teks, dan menampilkan aksi ubah/hapus/urut yang nyata.
- [x] Editor memuat pertanyaan, arah teks, dan bobot yang sama dengan PG; pasangan kiri minimal 1 maksimal 50, kanan minimal 1 maksimal 50, kanan boleh lebih banyak dari kiri sebagai pengecoh.
- [x] Setiap item memiliki ID huruf kecil/angka 1 sampai 8 dan teks maksimal 500 rune; galat per baris tampil inline tanpa menghapus input.
- [x] Kunci memilih satu ID kanan untuk setiap baris kiri; semua ID kiri wajib memiliki kunci dan setiap kunci harus merujuk ID kanan yang ada.
- [x] Tambah/hapus baris kiri dan kanan memakai JavaScript statis tanpa inline script; kontrol minimum memiliki label, state fokus, dan target sentuh yang layak.
- [x] Pratinjau langsung menampilkan pertanyaan, baris kiri, dan pilihan kanan terpilih; teks masuk ke DOM sebagai text-only dan mengikuti arah teks.
- [x] State kosong, galat validasi/domain, dialog hapus, fokus keyboard, tema terang/gelap, dan layout 390/1280 px diverifikasi.
- [x] Tes wajib: handler akses anonim/peran salah, daftar kosong/berisi/escape XSS, tambah/ubah menjodohkan, validasi jumlah/ID/teks/kunci, kanan sebagai pengecoh, soal non-menjodohkan/soal luar ujian ditolak tanpa domain ubah, hapus/urut, galat domain, dan IDOR guru.
- [x] File boleh diubah: `internal/halaman/{soal,soal_test}.go`, `web/templates/halaman/soal.html`, `web/static/{css/app.css,js/soal.js}`, `docs/{TODO,HANDOFF}.md`.
- [x] Di luar scope: perubahan `internal/bank`, migrasi, gambar, impor/salin soal, essay kertas, perubahan domain penilaian/jawaban, dependensi baru, dan perubahan navigasi di luar halaman bank soal.

#### BS-04 Gambar
Status antrean: `perlu rinci` -> rinci siap kecuali satu pertanyaan owner (webp). Kolom `soal.gambar` sudah ada (path relatif, SCHEMA); `MasukanSoal` belum memuatnya.
- [ ] Paket baru `internal/gambar`: `Simpan(ctx, io.Reader) (path string, err)` dan `Buka(path)`. Baca maks 2 MiB + 1 byte (lebih -> `ErrInputSoal`/400); jenis dari isi file lewat `http.DetectContentType`, bukan nama atau header klien; jpeg dan png memakai stdlib (`image/jpeg`, `image/png`).
- [ ] Decode lalu encode ulang (membuang EXIF/metadata dan payload tersisip); sisi terpanjang dibatasi lebar maks 1200 px dengan perbandingan tetap; batas dimensi decode (mis. 8000 x 8000) dicek lewat `image.DecodeConfig` SEBELUM decode penuh agar bom dekompresi ditolak.
- [ ] Nama file acak 128 bit hex + ekstensi sesuai jenis terdeteksi; direktori unggahan dari config baru `UPLOAD_DIR` (bawaan `./data/unggahan`, di luar `web/`, izin 0750), path soal disimpan relatif; tolak path dengan `..` atau absolut saat `Buka`.
- [ ] Rute baca `GET /media/soal/{nama}`: hanya pelaku masuk (staf, atau siswa dengan sesi sah), `Content-Type` tetap sesuai ekstensi, `X-Content-Type-Options: nosniff`, `Cache-Control: private, max-age=3600`; tidak pernah menyajikan berkas lain di luar direktori.
- [ ] Domain: `bank.MasukanSoal` menambah `Gambar string` (path atau kosong); `LayananSoal.Hapus`/`Ubah` menghapus berkas hanya bila tidak ada soal lain yang merujuk path itu (G-051; hitung dalam transaksi, hapus berkas setelah commit); `Salin` memakai path yang sama tanpa menggandakan berkas.
- [ ] Form soal: input berkas opsional (PG, menjodohkan, essay kertas), pratinjau gambar, tombol hapus gambar, teks alternatif tidak diperlukan v1; renderer siswa menampilkan gambar dengan `alt=""` dekoratif bila tanpa keterangan dan tidak melebihi lebar kolom di 360 px.
- Tes wajib: `.php` bernama `.png` ditolak; 3 MB ditolak; GIF/SVG ditolak; png valid lolos dan hasil encode ulang tidak memuat metadata uji; dimensi raksasa ditolak tanpa lonjakan memori; lebar 3000 px menjadi 1200 px; path traversal di `Buka` ditolak; hapus soal tidak menghapus berkas yang masih dirujuk soal lain; anonim 401/403 pada rute media; IDOR guru lain pada unggah; tes browser 360/1280 px terang/gelap.
- File boleh diubah: `internal/gambar/` (baru), `internal/bank/{soal,soal_test,salin,salin_test}.go`, `internal/config/`, `internal/halaman/{soal,soal_test,pasang,kontrak}.go`, `internal/apisiswa/` (hanya menyertakan path gambar pada soal), `web/templates/halaman/soal.html` dan template sesi siswa, `web/static/{css/app.css,js/soal.js,js/ujian.js}`, `cmd/server/main.go`, `.env.example`, `docs/{TODO,HANDOFF,API,SCHEMA}.md`.
- Di luar scope: gambar pada opsi (BS-08), logo sekolah (MS-09b, memakai paket ini setelah BS-04 selesai), editor gambar/crop, CDN, dependensi baru tanpa persetujuan.
- Pertanyaan owner: webp membutuhkan `golang.org/x/image` (dependensi baru). Usulan Claude: v1 jpeg + png saja, webp dibuka bila owner menyetujui dependensi.

#### BS-05 Impor soal
Status antrean: `perlu rinci` -> rinci siap kecuali satu pertanyaan owner (DOCX). Pola mengikuti impor siswa MS-03b (`internal/master/impor*.go`, `internal/halaman/impor.go`); `excelize` sudah ada di `go.mod`.
- [ ] Format: XLSX dan CSV (UTF-8, `;` atau `,` terdeteksi). Satu baris = satu soal. Kolom: `tipe` (pg | menjodohkan | essay_kertas), `pertanyaan`, `arah` (ltr | rtl, kosong = ltr), `bobot` (kosong = 2; koma atau titik desimal), `A`,`B`,`C`,`D`, `kunci`, `pasangan`, `pengecoh`.
- [ ] pg: A-D wajib terisi, `kunci` salah satu huruf. menjodohkan: `pasangan` berisi satu pasangan per baris sel dengan format `kiri => kanan`, `pengecoh` satu teks kanan tambahan per baris sel; ID item dibuat otomatis (k1.., n1..) lalu divalidasi `bank.Validasi`. essay_kertas: kolom opsi/kunci harus kosong.
- [ ] Alur dua langkah: unggah -> pratinjau (tabel baris dengan galat per baris dan nomor baris, jumlah sah/gagal) -> simpan. Simpan hanya bila SEMUA baris sah; satu transaksi, tunduk pada BS-07 (`kunciUjianDanCekBerjalan`, hitung ulang bila ada sesi selesai), satu audit `soal.impor` (jumlah, format; tanpa isi soal).
- [ ] Batas: berkas maks 1 MiB, maks 200 baris data dan total soal ujian maks `MaksSoalPerUjian`; sel diperlakukan teks polos (rumus `=`/`@` tidak dievaluasi dan tidak ditulis ulang), teks dipangkas `TrimSpace`; pratinjau di-escape.
- [ ] Domain: `LayananSoal.Impor(ctx, p, ujianID, []MasukanSoal)` (atomik, validasi lewat jalur yang sama dengan `Buat`) dan pembaca berkas di `internal/bank/impor_baca.go`; template `GET .../soal/impor/template.xlsx` dan `template.csv` berisi satu contoh baris tiap tipe.
- [ ] Rute: `GET/POST {/admin|/guru}/ujian/{id}/soal/impor`, `POST .../impor/simpan`, tombol "Impor soal" di halaman bank soal. Data pratinjau dibawa tanpa menyimpan berkas di disk (token sesi/hidden field bertanda tangan seperti MS-03b).
- Tes wajib: tiap tipe sah; kunci di luar A-D; pasangan tanpa `=>`; ID/teks > batas; baris campur sah dan gagal -> tidak ada yang tersimpan; > 200 baris; > 1 MiB; ujian berjalan 409; guru lain 403; rumus injeksi tidak dieksekusi; ujian dengan sesi selesai memicu hitung ulang; template dapat diunggah balik tanpa galat; Playwright 360/1280 px.
- File boleh diubah: `internal/bank/` (baru `impor.go`, `impor_baca.go`, tes), `internal/halaman/{soal_impor,soal_impor_test,pasang,kontrak}.go`, `internal/audit/audit.go` (tambah `AksiSoalImpor`), `web/templates/halaman/{soal,soal-impor}.html`, `web/static/css/app.css`, `cmd/server/main.go`, `docs/{TODO,HANDOFF}.md`.
- Di luar scope: gambar pada impor (BS-04 lebih dulu), opsi E (BS-08), essay diketik (BS-09), ekspor soal, migrasi, dependensi baru.
- Pertanyaan owner: DOCX. Struktur bebas (tabel, gambar, numbering otomatis) membuat penguraian rapuh dan butuh parser XML sendiri. Usulan Claude: v1 XLSX + CSV saja, DOCX ditunda; butuh persetujuan owner karena mengurangi cakupan "DOCX/XLSX" di PRD.

#### BS-06 Salin soal
BS-06a domain `[x]` (HO-100, review HO-102, G-051). Sisa BS-06b = pemilih soal, status `perlu rinci` -> rinci siap.
- [ ] Rute `GET {/admin|/guru}/ujian/{id}/soal/salin` (pilih ujian asal satu mapel dengan tujuan, daftar soal asal dengan centang, pratinjau ringkas) dan `POST` yang memanggil `LayananSoal.Salin`; tujuan = `{id}` di URL.
- [ ] Daftar ujian asal hanya ujian yang bisa dikelola pelaku (guru: mapel yang diampu) dan satu mapel dengan tujuan; ujian asal boleh sedang berjalan.
- [ ] Galat domain dipetakan ke pesan Indonesia: `ErrSalinBedaMapel`, `ErrSoalTerkunci` (409), melebihi `MaksSoalPerUjian`, tidak ada soal dipilih; isian centang tidak hilang.
- [ ] Sesudah sukses: kembali ke daftar soal dengan pesan jumlah soal tersalin.
- Tes wajib: anonim/peran salah, IDOR guru lain pada asal dan tujuan, beda mapel, tujuan sedang berjalan, tanpa pilihan, > 200 soal, sukses menyalin urutan di akhir, escape XSS, Playwright 360/1280 px.
- File boleh diubah: `internal/halaman/{soal_salin,soal_salin_test,pasang,kontrak}.go`, `web/templates/halaman/{soal,soal-salin}.html`, `web/static/{css/app.css,js/soal.js}`, `cmd/server/main.go` bila perlu, `docs/{TODO,HANDOFF}.md`.
- Di luar scope: perubahan `internal/bank` (kecuali menambah metode baca daftar ujian asal bila belum ada, dicatat di HANDOFF), gambar (BS-04), impor (BS-05).

#### BS-07 Kunci soal
Rincian HO-216 disetujui Claude dengan perubahan (G-082): `Mulai` TIDAK diubah, hitung ulang tidak dilakukan untuk `AturUrutan`, seam berupa fungsi terinjeksi fail-closed. Implementasi HO-218, review Claude LULUS (HO-219).
- [x] Dalam satu transaksi: `SELECT ... FROM ujian WHERE id=? FOR UPDATE`, cek ada `sesi_ujian` `sedang_ujian` → 409 (BS-02a)
- [x] Berlaku untuk tambah, ubah, hapus, ubah urutan, admin dan guru (BS-02a; impor/salin saat BS-05/BS-06)
- [x] `Mulai` (SE-02) TIDAK diubah: ia sudah membaca baris `ujian` dengan `FOR SHARE` (`internal/sesi/mulai.go`), yang berbenturan dengan `FOR UPDATE` bank, sehingga mutasi dan mulai sesi sudah terserialisasi. Jangan menaikkannya ke `FOR UPDATE`: ratusan siswa memulai ujian bersamaan dan akan antre pada satu baris. Subtugas ini dibuktikan hanya oleh tes balapan (tes 2), tanpa perubahan kode `mulai.go`. Urutan kunci tetap `siswa -> ujian -> sesi`; bank memakai `ujian -> sesi` (konsisten). Audit jalur penilaian tidak menemukan jalur yang mengunci `sesi_ujian` setelah lebih dulu mengunci `ujian` secara terbalik.
- [x] Seam (keputusan G-082): `penilaian` menambah `HitungUlangUjianTx(ctx, tx *sql.Tx, ujianID uint64) (int, error)` berisi isi transaksi `HitungUlangUjian` saat ini; `HitungUlangUjian(ctx, conn, ujianID)` menjadi pembungkus `db.DalamTx` di atasnya, perilaku dan tes lamanya tidak berubah. `bank` mendefinisikan `type PenghitungUlang func(ctx context.Context, tx *sql.Tx, ujianID uint64) error` dan metode `(*LayananSoal).DenganPenghitungUlang(PenghitungUlang) *LayananSoal`; `BaruLayananSoal(conn, akses)` TIDAK berubah tanda tangan. `cmd/server/main.go` memasang adaptor ke `penilaian.HitungUlangUjianTx`. `bank` tidak mengimpor `penilaian`. Fail-closed: bila penghitung `nil` dan ujian memiliki sesi `selesai`, mutasi mengembalikan galat jelas (`ErrPenghitungTidakAda`, dibungkus dengan `%w`) dan rollback; ujian tanpa sesi selesai tidak memerlukan penghitung.
- [x] Hitung ulang atomik: setelah mutasi sah pada ujian yang memiliki sesi `status='selesai'`, panggil penghitung dalam transaksi mutasi yang sama, sesudah perubahan soal dan audit, sebelum commit. Sesi `belum_mulai`, `sedang_ujian`, dan `keluar_paksa` tidak disentuh. Bila penghitung gagal (termasuk `ErrKunciRusak`), soal, nilai, dan audit rollback bersama.
- [x] Cakupan: `Buat`, `Ubah`, `Hapus`, dan `Salin` (ujian tujuan saja; sumber tidak berubah dan tidak dihitung ulang). `AturUrutan` dikecualikan: urutan tidak memengaruhi skor, jadi menulis ulang nilai ratusan sesi tidak ada gunanya; tes membuktikan `AturUrutan` tidak memanggil penghitung.
- Tes wajib ⚡ [DB], dengan DSN uji aktif:
  1. Pertahankan `TestSoal_DitolakSaatUjianBerjalan`: `sedang_ujian` dan `keluar_paksa` menolak semua mutasi, data/audit tetap; `selesai` tetap boleh.
  2. `TestSoal_ParalelMulaiDanUbah`: jalankan `Mulai` dan satu mutasi soal pada ujian yang sama berulang (minimal 20 putaran); tidak ada deadlock/1213, tepat satu hasil sah sesuai urutan commit, dan tidak ada soal yang berubah setelah status berjalan.
  3. `TestSoal_HitungUlangSetelahUbah`: seed PG, menjodohkan, dan `essay_kertas` pada sesi selesai; ubah kunci/bobot lalu verifikasi `skor_otomatis`, `skor_essay`, `nilai_akhir`, dan `status_koreksi`. Pastikan sesi berjalan tidak disentuh dan ujian tanpa sesi selesai tidak menulis nilai.
  4. Uji tabel jalur `Buat`, `Ubah`, `Hapus`, dan `Salin` memanggil penghitung pada ujian tujuan (sumber salin tidak berubah); `AturUrutan` tidak memanggilnya. Tambah uji fail-closed: penghitung `nil` + ujian punya sesi selesai -> galat dan tanpa perubahan; penghitung `nil` + tanpa sesi selesai -> sukses.
  5. `TestSoal_HitungUlangGagalRollback`: penghitung terinjeksi mengembalikan galat; soal, audit, dan nilai sesi tetap seperti sebelum transaksi.
  6. Jalankan tes penilaian yang memastikan jalur tx-aware identik dengan `HitungUlangUjian` lama dan tidak menambah query baca di dalam loop/N+1.
- File boleh diubah: `internal/bank/soal.go`, `internal/bank/soal_test.go`, `internal/bank/salin.go`, `internal/bank/salin_test.go`, `internal/sesi/mulai_test.go` (hanya tes balapan; `mulai.go` tidak diubah), `internal/penilaian/simpan.go`, `internal/penilaian/simpan_test.go`, `cmd/server/main.go`, `docs/TODO.md`, `docs/HANDOFF.md`, dan `docs/tiket/NL-02.md` untuk kontrak tx-aware. Jika perlu mengubah file kontrak lain, berhenti dan minta persetujuan.
- Di luar scope: perubahan aturan skor, input nilai essay NL-04, status/transisi sesi selain lock order yang diperlukan, event realtime, UI/JavaScript, gambar/impor baru, migrasi/skema, dependensi baru, perubahan `internal/db`/`internal/testdb`, dan refactor arsitektur penilaian yang tidak diperlukan seam transaksi.

#### BS-08 Opsi E, gambar opsi, Benar/Salah (B3)
Dibekukan G-011 (P2, hanya bila owner mencentang B3). Rincian disiapkan agar tidak ada lubang bila dicentang; tidak boleh dikerjakan sebelum itu.
- [ ] Skema: ubah `soal.opsi` bentuk JSON (opsi E opsional, `gambar` per opsi) dan ENUM `tipe` menambah `benar_salah` lewat migrasi baru `0000N_*.sql` (bukan menyunting 00001 karena DB-07 membekukannya setelah dipasang); kontrak di `docs/SCHEMA.md` dan `internal/bank/tipe.go`, `Validasi`, `ValidasiJawaban`, `TanpaKunci` diperbarui satu jalur.
- [ ] pg: A-D tetap wajib, E opsional (jika ada, kunci boleh E); `IDOpsiPG` menjadi A-E bersyarat; skor `penilaian.Hitung` tidak berubah (benar = bobot).
- [ ] benar_salah: dua opsi tetap `B`/`S` (label "Benar"/"Salah"), kunci salah satu, skor sama dengan pg; editor, pratinjau, renderer siswa dan impor (BS-05) diperluas.
- [ ] Gambar opsi memakai `internal/gambar` BS-04 (wajib selesai lebih dulu); aturan hapus berkas rujukan diperluas ke opsi.
- Tes wajib: validator tiap bentuk baru, pg 4 opsi lama tetap sah (regresi), skor benar_salah, migrasi naik pada DB berisi, tampilan siswa 360 px, impor memuat E.
- File boleh diubah: `migrations/` (baru), `internal/bank/`, `internal/penilaian/skor.go` hanya bila perlu tipe baru, `internal/halaman/soal*.go`, `web/templates/halaman/soal.html`, template sesi siswa, `web/static/js/{soal,ujian}.js`, `docs/{SCHEMA,API,TODO,HANDOFF}.md`.
- Di luar scope: opsi lebih dari lima, jawaban ganda, pembobotan per opsi, essay diketik (BS-09).

#### BS-09 Essay diketik (B2)
Dibekukan G-011 dan G-027 (v1 hanya `essay_kertas`; P2 bila owner mencentang B2).
- [ ] Skema: tipe `essay_diketik` pada ENUM lewat migrasi baru; `jawaban.isi` memuat `{"teks":"..."}` (maks 20000 rune, `ValidasiJawaban`); tanpa kunci/opsi.
- [ ] Klien siswa: textarea dengan simpan otomatis lewat antrean offline UI-07 yang sama, hitung karakter, `dir` mengikuti `arah_teks`; kontrak sinkron JW-01 tidak berubah selain isi.
- [ ] Penilaian: `Hitung` memperlakukannya seperti essay kertas (menunggu_essay sampai dinilai NL-04); NL-04b menampilkan jawaban siswa di sel nilai (teks di-escape, dapat dilipat).
- [ ] Anti-plagiat/analitik di luar scope; tidak ada penilaian otomatis.
- Tes wajib: validasi jawaban (panjang, tipe), simpan dan pulih saat reload, antrean offline, tampilan guru ter-escape, skor tidak otomatis, migrasi.
- File boleh diubah: `migrations/` (baru), `internal/bank/`, `internal/sesi/` (hanya validasi jawaban), `internal/penilaian/`, `internal/halaman/{soal,nilai_essay}*.go`, `web/templates/`, `web/static/js/{ujian,soal}.js`, `docs/{SCHEMA,API,TODO,HANDOFF}.md`.
- Di luar scope: penilaian otomatis teks, pemeriksa ejaan, lampiran berkas.

#### BS-10 Essay kertas
Rincian sesi ini: menambahkan editor `essay_kertas` pada halaman bank soal BS-02b tanpa mengubah kontrak/domain `internal/bank` atau alur penilaian NL-04. Implementasi HO-214, review Claude LULUS (HO-215).
- [x] Rute admin/guru tetap memakai halaman `/ujian/{id}/soal`; tambah essay kertas dibuka lewat `?tambah=1&tipe=essay_kertas`, ubah lewat `?ubah={soalID}` hanya untuk soal bertipe `essay_kertas` yang ada di ujian URL.
- [x] Daftar menampilkan label `Essay kertas`, pertanyaan ter-escape, bobot, serta aksi ubah/hapus/urut yang nyata.
- [x] Editor essay kertas memuat pertanyaan, arah teks, dan bobot; tidak menampilkan pilihan atau kunci jawaban; penyimpanan mengirim `opsi` dan `kunci` null melalui kontrak domain.
- [x] Preview menampilkan pertanyaan dan keterangan bahwa jawaban ditulis di lembar jawaban kertas, memakai DOM text-only dan arah teks.
- [x] Renderer siswa tetap menampilkan pertanyaan tanpa input jawaban, teks "Jawab soal ini di lembar jawaban kertas", tidak menghitung essay sebagai soal belum dijawab, dan tidak mengirim jawaban essay.
- [x] State kosong, validasi/domain error, dialog hapus, fokus keyboard, tema terang/gelap, dan layout 390/1280 px diverifikasi.
- Tes wajib: handler akses anonim/peran salah, daftar kosong/berisi/escape XSS, tambah/ubah essay kertas, validasi pertanyaan/arah/bobot, `opsi/kunci` null, tipe selain essay atau soal luar ujian ditolak tanpa domain ubah, hapus/urut, galat domain, IDOR guru, dan renderer siswa tanpa input jawaban.
- File boleh diubah: `internal/halaman/{soal,soal_test}.go`, `web/templates/halaman/soal.html`, `web/static/{css/app.css,js/soal.js}`, `docs/{TODO,HANDOFF}.md`. `web/static/js/ujian.js` hanya bila verifikasi menemukan perilaku essay siswa yang belum sesuai.
- Di luar scope: perubahan `internal/bank`, migrasi, gambar, impor/salin soal, essay diketik B2, input/impor nilai NL-04, perubahan kontrak penilaian/jawaban, dependensi baru, dan navigasi di luar halaman bank soal.

---

### 5. Manajemen ujian (`internal/ujian`)
| ID | Tugas | Eks | Dep | Pri | Rujukan |
|---|---|---|---|---|---|
| [x] UJ-01 | CRUD ujian [UI] [DB] | Cl | AU-05, MS-08 | P0 | UJ-01a [x] ([tiket](tiket/UJ-01a.md), HO-061, review HO-063); UJ-01b [x] (HO-202, HO-203) |
| [x] UJ-02 | Penugasan kelas ke ujian [UI] | Cl | UJ-01, MS-01 | P0 | UJ-02a [x] ([tiket](tiket/UJ-02a.md), HO-066, review HO-068); UJ-02b [x] (HO-202, HO-203) |
| [ ] UJ-03 | Pratinjau ujian sebagai siswa [UI] | Cl | UJ-01, BS-02, UI-03 | P1 | – |
| [x] UJ-04 | Keputusan token ujian/PIN ruang | Cl | – | P1 | G-041; dibuat di UJ-01a |
| [ ] UJ-05 | Susulan per siswa (B6) | Cl | SE-02, GV-01 | P2 | – |
| [x] UJ-06 | Verifikasi token ujian saat mulai | G | UJ-04, UJ-01 | P0 | [UJ-06](tiket/UJ-06.md) (pembatasan 5 salah/menit, G-044, HO-078, review HO-081; perbandingan sudah di SE-02) |

#### UJ-01 Ujian
Riwayat: UJ-01a Gemini HO-061, review HO-063. UJ-01b (halaman) belum.
- [x] Halaman daftar ujian + form buat/ubah/hapus (UJ-01b)
- [x] Field: judul, mapel, jadwal mulai/selesai, durasi menit, batas pelanggaran (bawaan sesuai O-2), acak soal, acak opsi, token opsional
- [x] Validasi: selesai > mulai, durasi 1..480, batas pelanggaran 1..20
- [x] Ubah jadwal/durasi saat ada sesi berjalan: ditolak 409 (sama dengan BS-07)
- [x] Hapus hanya bila belum ada sesi
- Tes: validasi tabel, IDOR guru lain

#### UJ-02 Penugasan kelas
Riwayat: UJ-02a Gemini HO-066, review HO-068. UJ-02b (halaman) belum.
- [x] Pilih kelas di halaman ujian (UJ-02b)
- [x] Pilih banyak kelas (domain `AturKelas`/`KelasUjian` selesai; beranda siswa di AU-12)
- [x] Mencabut kelas yang siswanya sudah punya sesi ditolak

#### UJ-01b + UJ-02b Halaman ujian dan pilih kelas
Rancangan: G-080. Domain UJ-01a/UJ-02a `[x]` tidak diubah (`internal/ujian`). Pola acuan: `halaman/mapel.go` + `mapel.html` (tabel + dialog lewat query `?tambah=1`/`?ubah=ID`, galat inline, toast `?pesan=`), `halaman/monitor.go` (satu handler untuk dua awalan peran).
Rancangan:
- Rute dua peran, handler sama dengan parameter awalan (`/admin` atau `/guru`, `hanyaAdmin`/`hanyaGuru`): `GET {awal}/ujian` (daftar + dialog), `POST {awal}/ujian` (buat), `POST {awal}/ujian/{id}` (ubah), `POST {awal}/ujian/{id}/kelas` (atur kelas), `POST {awal}/ujian/{id}/token` (`aksi=terbit|matikan`), `POST {awal}/ujian/{id}/hapus`. Menu "Ujian" ditambahkan untuk admin (sebelum Pengaturan) dan guru (sesudah Beranda), ikon `i-file-text`. Otorisasi tetap di domain (`akses`), guru lain -> 403 halaman galat.
- Daftar: tabel judul, mapel, jadwal (`tanggal` + `jam`), durasi, kelas (nama dipisah koma, "Belum ada" bila kosong), token (monospace, "-" bila mati), lencana status (Belum mulai / Berlangsung / Selesai, dari `d.Jam()`, hanya tampilan), aksi Pantau (`{awal}/ujian/{id}/monitor`), Ubah, Kelas, Token, Hapus. State kosong ("Belum ada ujian") dan galat (500).
- Form buat/ubah (dialog): judul (maxlength 200), mapel (select: admin semua mapel, guru hanya `MapelGuru`), mulai dan selesai (`datetime-local`, dibaca di zona Asia/Jakarta), durasi menit (1..480), batas pelanggaran (1..20, bawaan 3), acak soal, acak opsi. Validasi handler memakai konstanta `ujian.*`; pesan galat domain dipetakan: `ErrInputUjian` 400 inline, `ErrUjianBerjalan` 409 "Ada siswa yang sedang mengerjakan. Jadwal dan aturan tidak bisa diubah; judul masih bisa.", `ErrUjianDipakai` 409 ("Ujian sudah punya sesi siswa, tidak bisa dihapus." / kelas dicabut), `ErrUjianTidakAda` 404, `akses.ErrTidakBerwenang` 403.
- Dialog kelas (UJ-02b): checklist semua kelas (`DaftarKelas`), terpilih dari `KelasUjian`; simpan -> `AturKelas`; konflik 409 menampilkan pesan dan dialog tetap terbuka.
- Dialog token: tombol "Terbitkan token baru" (mengganti token lama, siswa yang belum mulai memakai token baru) dan "Matikan token"; token tampil di daftar dan dialog.
- Subtugas:
- [x] Antarmuka `PengelolaUjian` + `Deps.KelolaUjian` di `kontrak.go`; `PengelolaMapel` mendapat `MapelGuru` (palsu tes ikut)
- [x] `halaman/ujian.go` (daftar, buat, ubah, kelas, token, hapus) + `web/templates/halaman/ujian.html`
- [x] Menu admin/guru + rute di `pasang.go` + wiring `main.go`
- [x] Parser `datetime-local` WIB + fungsi tampil jadwal (tanpa `time.Now()` untuk keputusan bisnis)
- Tes wajib (tulis dulu, tunjukkan gagal), semua dengan palsu `PengelolaUjian`:
  1. Akses: tanpa login 303, siswa 403, guru ke `/admin/ujian` 403 dan admin ke `/guru/ujian` 403 (semua metode)
  2. Daftar: kolom, kelas "Belum ada", token, lencana status dari `Jam` terinjeksi (3 keadaan), kosong, galat daftar 500, escape judul
  3. Buat: sukses 303 toast, pelaku benar, jadwal terbaca sebagai WIB (`09:00` -> `Mulai` 09:00 +07), galat validasi inline 400 dengan isian dipertahankan, selesai <= mulai, durasi di luar 1..480; mapel di luar daftar guru ditolak domain -> 403
  4. Ubah: 409 berjalan pesan khusus; 404; sukses 303
  5. Kelas: simpan -> `AturKelas` menerima id unik; id bukan angka -> 400; 409 dialog tetap terbuka dengan pesan
  6. Token: terbit/matikan memanggil `AturToken(aktif)`; aksi tak dikenal 400
  7. Hapus: 409 dipakai pesan; sukses 303
  8. Menu: admin 7 item, guru 2 item, item aktif benar di `/admin/ujian/...` dan `/guru/ujian/...`
  9. `cmd/server`: `GET /admin/ujian` dan `/guru/ujian` tanpa login -> 303 `/login`
- Mutasi: zona waktu UTC bukan WIB -> tes 3 FAIL; lencana memakai `time.Now()` -> tes 2 FAIL; hapus cek peran awalan -> tes 1 FAIL
- Playwright (DB `cbt_test_uj01`, dihapus sesudahnya): admin buat mapel + kelas, buat ujian lewat dialog (jadwal WIB), pilih dua kelas, terbitkan token, ubah, hapus; guru pengampu melihat hanya ujian mapelnya dan tidak melihat mapel lain di select; 360/1280 px terang/gelap tanpa overflow, keyboard sampai tombol simpan; screenshot
- File boleh diubah: `internal/halaman/{ujian,kontrak,menu,pasang}{,_test}.go`, `internal/halaman/mapel_test.go` (palsu `MapelGuru`), `internal/ujian/kelas{,_test}.go` (tambahan `DaftarKelasUjian`, tanpa mengubah fungsi lama), `web/templates/halaman/ujian.html`, `cmd/server/{main,main_test}.go`, `docs/{TODO,HANDOFF,DECISION}.md`, `internal/halaman/halaman_test.go` (jumlah menu)
- Di luar scope: soal dan bank (BS-02b), pratinjau siswa (UJ-03), susulan, hasil/nilai, ubah domain `internal/ujian`, CSS baru (bila kurang, berhenti dan catat)

#### UJ-03 Pratinjau
- [ ] Guru/admin melihat layar ujian siswa tanpa membuat sesi, tanpa kunci terlihat di HTML

#### UJ-04 Token ujian (keputusan)
- [x] Putuskan: token per ujian tetap, 6 karakter tanpa karakter mirip (G-041)
- [x] Catat di DECISION; pembuatan token di UJ-01a, tiket UJ-06 menyusul

#### UJ-06 Verifikasi token
Riwayat: Gemini 2026-12-08, HO-078, review HO-081; handler HTTP/UI di AU-12.
- [x] Token salah 5 kali per siswa = jeda 1 menit (`batas.Pembatas` + `sesi.MulaiTerbatas` + 429 `httpx`); perbandingan tidak peka huruf besar/kecil (sudah di SE-02)
- [x] Token hanya diminta sebelum mulai, tidak saat lanjut sesi (sudah di SE-02)

---

### 6. Sesi ujian siswa (`internal/sesi`): zona Codex
| ID | Tugas | Eks | Dep | Pri | Rujukan |
|---|---|---|---|---|---|
| [x] SE-01 | Kontrak siklus status (+ GV-05) | Cl | – | P0 | `internal/sesi/layanan.go` (HO-051) |
| [x] SE-02 | Mulai sesi idempoten ⚡ [DB] | C | SE-01, AU-06, UJ-02 | P0 | [SE-02](tiket/SE-02.md) |
| [x] SE-03 | Acak soal/opsi deterministik + TransisiSah | C | SE-01 | P0 | [SE-03](tiket/SE-03.md) |
| [x] SE-04 | Selesai manual ⚡ [DB] | C | SE-02 | P0 | [SE-04](tiket/SE-04.md), HO-101, review HO-103 |
| [x] SE-05 | Autofinalize aman paralel ⚡ [DB] | C | SE-04, NL-02 | P0 | [SE-05](tiket/SE-05.md), G-057, HO-127, review HO-131 (pemasangan main.go: PL-15) |
| [x] SE-06 | Buka kunci oleh pengawas ⚡ [DB] | C | AC-01 | P0 | [SE-06](tiket/SE-06.md), G-059, HO-135, review HO-139 |
| [ ] SE-07 | Reset sesi siswa oleh admin [UI] | Cl | SE-02 | P1 | – |
| [x] SE-08 | Heartbeat `terakhir_aktif` [DB] | C | SE-02 | P0 | [SE-08](tiket/SE-08.md), HO-101, review HO-103 |
| [x] SE-09 | API muat soal sesi (tanpa kunci, terurut seed) [DB] | G | SE-02, SE-03, BS-01 | P0 | [SE-09](tiket/SE-09.md) (domain, HO-105, HO-107, review HO-106, HO-109, G-053; handler bersama AU-12) |
| [x] SE-10 | Tambah waktu + paksa selesai (domain) ⚡ [DB] | C | SE-04 | P0 | [SE-10](tiket/SE-10.md) (HO-108, review HO-110, G-052; event RT-04/RT-05) |

#### SE-01 Kontrak
Riwayat: Claude, HO-051.
- [x] `internal/sesi/status.go`: konstanta status, `cara_selesai`, tabel transisi (isi `TransisiSah` di SE-03, G-040)
- [x] Interface `Layanan`: `Mulai`, `Muat`, `Selesai`, `BukaKunci`, `TambahWaktu`, `PaksaSelesai`, `Detak`; error `ErrDiLuarJadwal`, `ErrSudahSelesai`, `ErrTokenLama`, `ErrSesiTidakAktif`
- [x] Rumus `batas_waktu = LEAST(mulai_pada + durasi + tambahan, susulan_selesai/ujian.selesai?)`: putuskan apakah durasi dipotong jadwal selesai ujian, tulis di SCHEMA → G-036, SCHEMA diperbarui
- [x] Tiket SE-02..SE-06 dan SE-08..SE-10 ditulis; SE-07 (P1) ditulis saat dijadwalkan

#### SE-02 Mulai sesi
Riwayat: HO-079, revisi 2 HO-084, review HO-086.
- [x] Cek: siswa di kelas yang ditugaskan, `NOW()` dalam jendela ujian, token ujian (UJ-06)
- [x] `INSERT ... ON DUPLICATE KEY` / `SELECT FOR UPDATE`: mulai kedua kali mengembalikan sesi yang sama, `batas_waktu` tidak berubah
- [x] Set `mulai_pada=NOW()`, `batas_waktu`, `seed_acak` (sekali), `device_token`, `device_type`
- [x] Respons: sisa detik dihitung DB (`TIMESTAMPDIFF`), bukan jam klien
- [x] Revisi HO-082/G-045: `belum_mulai` menerima token baris NULL/lama hanya dengan login terbaru, lalu UPDATE mengikat `device_token=p.DeviceHash`; cek token baris tetap untuk sesi aktif
- [x] Tes regresi: susulan dengan NULL, token baris lama diganti, login lama ditolak tanpa mengubah sesi pending; bukti gagal sebelum perbaikan dan race `TestMulai` lima kali
- Tes ⚡: `TestMulai_DuaKaliTidakResetTimer`, `_ParalelSatuSesi`, `_DiLuarJadwal`, `_KelasLain (404)`

#### SE-03 Acak
Riwayat: Codex HO-056, review HO-059.
- [x] Fungsi murni `UrutkanSoal(seed uint64, idSoal []uint64, acak bool) []uint64` dan `AcakOpsiPG`; PCG seed/salt sesuai tiket SE-03, input disalin
- [x] Menjodohkan: `AcakKanan` mengacak sisi kanan saja, kedua slice disalin
- [x] `TransisiSah` dan `CaraSah` mengikuti seluruh tabel `status.go`, termasuk penolakan nilai asing
- Tes: urutan stabil, berbeda antarseed/soalID, permutasi lengkap, input tidak dimutasi, acak=false, kosong/nil, golden seed 42

#### SE-04 Selesai manual
Riwayat: Codex HO-101, review HO-103 LULUS.
- [x] Hanya dari `sedang_ujian`, pemilik dan token dicek; set `selesai`, `selesai_pada`, cara `siswa` atau `waktu_habis` sesuai G-047; hitung nilai (NL-02) dalam transaksi yang sama
- [x] Kontrak urutan batch terakhir ditetapkan di tiket SE-04: JW-02/AU-12 menyinkronkan jawaban lalu memanggil Selesai; integrasi handler di luar scope, belum diverifikasi
- Tes ⚡: dua kali selesai paralel = satu nilai, token lama 409

#### SE-05 Autofinalize
- [x] Ticker 30 detik: `sedang_ujian` dengan `batas_waktu < NOW() - 30 detik` (grace G-054) → `waktu_habis`; `keluar_paksa` dengan syarat waktu sama → `autofinalize_kunci`
- [x] `FOR UPDATE SKIP LOCKED` lewat PK urut id, batch 100, nilai dihitung (`penilaian.HitungBanyak`), Info dikembalikan untuk event setelah commit
- [x] Berhenti rapi saat shutdown
- Tes ⚡: `TestAutofinalize_DuaWorkerTidakDobel`, `_TidakTersentuh`

#### SE-06 Buka kunci
- [x] `keluar_paksa` → `sedang_ujian`, insert `buka_kunci`, hitungan pelanggaran mulai dari titik itu
- [x] Sisa waktu: TIDAK dikembalikan (G-059); waktu habis saat terkunci -> ErrWaktuHabis, pengawas tambah waktu dulu
- Tes: `TestPelanggaran_SetelahBukaKunciHitungUlang`

#### SE-07 Reset sesi
- [ ] Admin menghapus sesi siswa (jawaban ikut) dengan dialog konfirmasi ketik NIS; log aktivitas
- [ ] Hanya untuk sesi yang bukan `sedang_ujian`, atau putuskan saat merinci item

#### SE-08 Detak
Riwayat: Codex HO-101, review HO-103 LULUS.
- [x] Domain Detak memperbarui `terakhir_aktif` maks sekali per 15 detik per sesi (hemat tulis); integrasi sinkron jawaban/WS ping di JW-02/RT-02, di luar scope
- [x] Kontrak monitor online bila `terakhir_aktif > NOW() - 2*JedaDetak` (30 detik) tersedia di layanan.go; implementasi monitor di PW-01, di luar scope (ambang diubah ke 3*JedaDetak di PW-01, HO-166/G-069)

#### SE-09 Muat soal
Riwayat: Gemini HO-105, Revisi 1 HO-107; review HO-106, HO-109.
- [x] Domain `Muat`: soal terurut seed, opsi teracak, **tanpa kunci**, jawaban tersimpan + versinya, sisa detik (handler `GET /api/sesi/{id}/soal` di AU-12)
- [-] Respons dicache di klien untuk lanjut offline: dipindah ke UI-09 (UI-07 hanya antrean jawaban); ukuran 50 soal PG 12.630 byte
- Tes: JSON respons tidak memuat field `kunci` maupun `bobot` (cek string), urutan sama di dua panggilan (`muat_test.go`)

#### SE-10 Tambah waktu dan paksa selesai
Riwayat: Codex HO-108; review HO-110. Aksi dari monitor di PW-02 (RT-04/RT-05 batal, G-066).
- [x] `TambahWaktu(sesi, menit)` menaikkan `tambahan_menit` dan `batas_waktu` dalam transaksi; bisa per siswa atau per ujian
- [x] `PaksaSelesai` → `selesai`, `cara_selesai='paksa_pengawas'`, nilai dihitung
- [x] Kontrak event ke siswa setelah commit: Info dikembalikan sesudah commit untuk pemanggil RT-04/RT-05 (integrasi event di luar scope, belum diverifikasi); log aktivitas di tx yang sama

---

### 7. Jawaban dan sinkronisasi (`internal/sesi`)
| ID | Tugas | Eks | Dep | Pri | Rujukan |
|---|---|---|---|---|---|
| [x] JW-01 | Kontrak API sinkron jawaban | Cl | BS-01 | P0 | `internal/sesi/sinkron_kontrak.go`, [API](API.md), G-054 |
| [x] JW-02 | Endpoint sinkron berversi ⚡ [DB] | C | JW-01, SE-02 | P0 | [JW-02](tiket/JW-02.md) (domain + JW-03 + domain JW-04, G-054; handler AU-12) |
| [x] JW-03 | Validasi per tipe, respons per item (A8) | C | JW-02 | P0 | digabung ke [JW-02](tiket/JW-02.md) |
| [x] JW-04 | Batas body dan jumlah item | C | JW-02 | P0 | item/isi [x] di [JW-02](tiket/JW-02.md); body 256 KB di [AU-12a](tiket/AU-12a.md) |
| [x] JW-05 | Tes kehilangan saat restart [DB] | C | JW-02 | P0 | [JW-05](tiket/JW-05.md) (G-065) |

#### JW-01 Kontrak
Riwayat: Claude, G-054.
- [x] `POST /api/sesi/{id}/jawaban` body `{"item":[{"soal_id":1,"isi":"B","versi":7}]}`
- [x] Respons `{"ack":[{"soal_id":1,"versi":7,"status":"ok|basi|tidak_sah"}],"sesi":{Info}}` (sisa_detik dan status di `sesi`)
- [x] Aturan klien: hapus dari antrean bila `ok`, `basi`, atau `tidak_sah` (agar antrean tidak macet); tampilkan peringatan untuk `tidak_sah`
- [x] Kode galat level request: 400, 401, 403 (terkunci/belum mulai, waktu habis), 404, 409 (token lama, sudah selesai), 413
- [x] Dokumen di `docs/API.md` (baru)

#### JW-02 Sinkron
- [x] Revisi 1 (HO-120): PG sah dengan panjang tepat 30 KB diterima, lebih satu byte ditolak; bukti mutasi ukuran ditempel
- [x] Revisi 1: predikat dasar item satu helper; mutasi a-d dijalankan ulang sesudah refactor
- [x] Cek sesi: status, token, `NOW() <= batas_waktu + 30 detik` (grace, G-054), baris sesi FOR UPDATE
- [x] Upsert `ON DUPLICATE KEY UPDATE isi=IF(VALUES(versi)>versi, ...)` atau setara, satu query per batch
- Tes ⚡: 11 tes di tiket JW-02 (urutan terbalik, penolakan, grace, paralel, paralel dengan Selesai, hitungan statement)

#### JW-03 Validasi
- [x] Memakai `bank.ValidasiJawaban` (satu jalur); soal dari ujian lain = `tidak_sah`; essay_kertas non-null = `tidak_sah`, null diterima (G-054)
- Tes: tabel per tipe, satu item rusak tidak menggagalkan item lain

#### JW-04 Batas
- [x] Domain: maks 100 item per batch → ErrInputTidakSah; `isi` maks 30 KB per item → AckTidakSah (JW-02, menunggu review)
- [x] Handler: body maks 256 KB → 413 (AU-12a [r], HO-142)
- Tes domain: `TestSinkron_Penolakan`, `TestSinkron_ValidasiPerItem`; tes 413 `TestAPI_JawabanBody` (AU-12a)

#### JW-05 Tes kehilangan
Riwayat: Codex HO-157, review HO-158.
- [x] Tes integrasi: kirim 1000 jawaban ber-ACK, tutup dan buka ulang koneksi DB/handler, semua ada dengan versi benar
- [x] `testdb.BaruDSN` + tes
- [x] Tes 1 restart bersih, tes 2 server diputus, tes 3 koneksi DB dibunuh (tiket)
- [x] Bukti mutasi a-c

---

### 8. Penilaian (`internal/penilaian`)
| ID | Tugas | Eks | Dep | Pri | Rujukan |
|---|---|---|---|---|---|
| [x] NL-01 | Fungsi murni skor PG + menjodohkan (G-018) | C | BS-01 | P0 | [NL-01](tiket/NL-01.md) |
| [x] NL-02 | Simpan nilai + hitung ulang massal ⚡ [DB] | C | NL-01, SE-01 | P0 | [NL-02](tiket/NL-02.md) |
| [ ] NL-03 | Analisis butir soal | Cl | NL-02 | P2 | – |
| [x] NL-04 | Input nilai essay (form + impor) [UI] [DB] | Cl | NL-02, BS-10 | P0 | NL-04a HO-228/229, NL-04b HO-230/231, NL-04c HO-232/233 |

#### NL-01 Skor
Riwayat: Codex HO-058/HO-062, review HO-063.
- [x] PG: benar = bobot, salah/kosong = 0; menjodohkan: bobot hanya bila semua pasangan benar
- [x] `NilaiAkhir(total, maks) = round(total/maks*100)`; maks 0 → 0; pembulatan setengah ke atas (tulis di tes)
- Tes tabel: semua kasus PRD §5 termasuk menjodohkan satu salah = 0

#### NL-02 Simpan dan hitung ulang
Riwayat: Codex HO-067, review HO-068.
- [x] `HitungSesi(tx, sesiID)` mengisi `skor_otomatis`, `skor_essay`, `nilai_akhir`, `status_koreksi` (menunggu_essay bila ada essay belum dinilai)
- [x] `HitungUlangUjian(ujianID)` untuk semua sesi `selesai`: query jawaban sekali per ujian (tanpa N+1), batch update
- Tes ⚡: 450 sesi dihitung < 5 detik di [DB]

#### NL-04 Nilai essay
Dipecah Claude (G-073/G-078, keputusan teknis) menjadi tiga bagian berurutan; satu tabel `nilai_essay` dianggap tuntas bila ketiganya `[x]`.
- [x] NL-04a domain `penilaian.LayananEssay` (`Papan`, `Simpan`): HO-228, review HO-229. Skor 0..bobot per sel, `nil` mengosongkan, atomik (satu masukan tidak sah membatalkan semua), hanya sesi `selesai` dan soal `essay_kertas` milik ujian itu, kunci ujian lalu sesi berurutan id (sama dengan `bank`), hitung ulang lewat `HitungBanyak` sehingga `status_koreksi=final` otomatis saat semua essay terisi, audit `nilai.essay` satu baris per simpan tanpa NIS/nama.
- [x] NL-04b halaman (HO-230, review HO-231) `GET/POST {/admin|/guru}/ujian/{id}/nilai-essay`: tabel siswa x soal essay, input angka (`inputmode=decimal`, koma/titik), tampil bobot per kolom, status koreksi per baris, simpan satu form. Tes wajib: IDOR guru lain 403, skor > bobot menampilkan galat Indonesia tanpa kehilangan isian, CSRF. UI: Playwright 360/1280 px terang/gelap memakai `scripts/fixture-sesi.go` (perlu soal essay + sesi selesai di fixture). Tautan dari daftar ujian. File boleh diubah: `internal/halaman/` (baru `nilai_essay.go` + tes, `pasang.go`, `kontrak.go` hanya menambah antarmuka), `web/templates/`, `web/static/css/app.css`, `scripts/fixture-sesi.go`, `cmd/server/main.go` (pemasangan).
- [x] NL-04c impor (HO-232, review HO-233) XLSX/CSV: template (NIS, nama, kolom per soal essay), pratinjau + validasi skor <= bobot sebelum simpan (pola impor siswa MS-03b), memanggil `Simpan`. Tes wajib: skor > bobot, NIS tidak ada di ujian, IDOR.
- Di luar scope seluruh NL-04: nilai essay diketik siswa (B2), perubahan aturan skor, migrasi.

---

### 9. Anti-cheat (`internal/sesi` + `web/static/js`)
| ID | Tugas | Eks | Dep | Pri | Rujukan |
|---|---|---|---|---|---|
| [x] AC-00 | Kontrak `PencatatPelanggaran` | Cl | – | P0 | – |
| [x] AC-01 | Implementasi `Catat` (A1, A2, A5) ⚡ [DB] | C | AC-00, PL-09, SE-02 | P0 | [AC-01](tiket/AC-01.md), G-059, HO-135, review HO-139 |
| [x] AC-02 | `POST /api/sesi/{id}/pelanggaran` (A4) | C | AC-01, GV-01 | P0 | digabung ke [AU-12a](tiket/AU-12a.md) (G-062: `POST /api/sesi/{id}/pelanggaran`) |
| [x] AC-03 | Klien `laporkanPelanggaran` HTTP → antrean (G-066) | Cl | AC-02, UI-03 | P0 | G-066, G-086, HO-234, review HO-235 |
| [x] AC-04 | visibilitychange + blur (A6) | Cl | AC-03 | P0 | G-087, HO-236, review HO-237 |
| [x] AC-05 | contextmenu, keydown, drag/drop (A3) | Cl | AC-03 | P0 | G-087, HO-236, review HO-237 |
| [x] AC-06 | Fullscreen wajib laptop, abaikan HP | Cl | AC-03, AU-07 | P0 | G-088, HO-238, review HO-239 |
| [ ] AC-07 | Uji manual perangkat nyata | U | AC-04, AC-05, AC-06 | P0 | – |

#### AC-01 Catat
- [x] Ikuti aturan 1-11 di komentar `internal/sesi/pelanggaran.go` persis (kontrak direvisi G-059)
- [x] Tujuh tes wajib (E1.1): `TestPelanggaran_SesiSelesaiTidakBerubah`, `_TokenLamaDitolak`, `_DuplikatDalam3Detik`, `_BatasMengunci`, `_ParalelHanyaSekaliPerJeda`, `_HPAbaikanFullscreen`, `_SetelahBukaKunciHitungUlang`
- [x] Hitungan setelah `buka_kunci` terakhir (SCHEMA)

#### AC-02 Endpoint
- [x] Bentuk JSON: TIDAK meniru wire Node (G-062); perilaku A1/A2/A5 sama; rute `POST /api/sesi/{id}/pelanggaran`, ditulis di `docs/API.md` (AU-12a)
- Tes httptest: 200, 400 jenis tidak sah, 401, 403 terkunci/selesai, 409 token lama

#### AC-03 Klien
Dirinci Claude (G-086). AC-03 hanya jalur pelaporan; pemicu (pindah tab, salin, layar penuh) dipasang AC-04..06 dengan memanggil `pelapor.lapor(jenis)`.
- [x] Modul baru `web/static/js/pelanggaran.js` dengan pola `antrean.js`: `window.CBT_PELANGGARAN(sesiId, opsi)` mengembalikan `{lapor, kirimAntrean, kosongkan, jumlah}`. `opsi`: `kirim(jenis)` (Promise `{ok,status,body}`, diisi `kirimJSON` dari `ujian.js`), `bolehLapor()`, `onHasil(body)`, `onGalat(status, body)` (true bila sudah ditangani), `onGagalJaringan()`. Tidak ada fungsi `laporkanPelanggaran` global; dirangkai di `ujian.js` dan dimuat lewat `<script defer>` sebelum `ujian.js`.
- [x] `lapor(jenis)`: jenis di luar `pindah_tab`, `blur`, `keluar_fullscreen`, `copy_paste` diabaikan tanpa request (contextmenu tidak pernah dikirim). No-op bila `bolehLapor()` false: soal belum tampil, terkunci, diambil alih, waktu habis, atau selesai. Jenis sama dalam 3 detik di jam klien tidak diantre (cermin `sesi.JedaDedup`). Item `{jenis, t}` masuk antrean lalu `kirimAntrean()`.
- [x] Antrean di `localStorage` kunci `cbt:pelanggaran:{sesiId}`, dibaca ulang setiap operasi agar bertahan saat muat ulang; bila storage gagal, memakai memori. Maks 20 item (`ujian.MaksBatasPelanggaran`), item ke-21 dibuang.
- [x] `kirimAntrean()`: satu request berjalan sekaligus, item terdepan dulu, jeda antar item >= 3,1 detik agar dedup server 3 detik tidak menggabungkan pelanggaran yang menumpuk saat offline. Item dihapus sesudah 200 (termasuk `diabaikan:true`) atau galat 4xx; tetap di antrean bila gagal jaringan atau 5xx, lalu coba lagi dengan backoff 2..30 detik. Dipicu juga oleh event `online`, oleh `setOffline(false)` di `ujian.js`, dan sekali saat halaman dimuat sesudah soal tampil.
- [x] Respons 200 `status:"keluar_paksa"`: kosongkan antrean, `tampilTerkunci()`. 200 `sedang_ujian` dengan `diabaikan:false`: toast peringatan `role="alert"`: **"Pelanggaran ke-{n} dari {batas} tercatat. Pada pelanggaran ke-{batas} ujian dikunci."** (n = `pelanggaran`). `diabaikan:true`: tanpa pesan. 200 `selesai`: alur terkirim yang ada.
- [x] Galat lewat `prosesGalatHTTP` yang ada (401, 409 `token_lama`/`sudah_selesai`, 403 `waktu_habis`). 403 `sesi_tidak_aktif`: kosongkan antrean lalu `muatSoal()` (menampilkan layar terkunci bila memang terkunci). Antrean juga dikosongkan saat `tampilTerkunci`, `tampilDiambilAlih`, dan `pindahKeTerkirim`, agar pelanggaran lama tidak terhitung lagi sesudah buka kunci.
- [x] Tes Go ringan (`internal/tampilan`): `siswa-sesi.html` memuat `js/pelanggaran.js` ber-`defer` sebelum `ujian.js`; `TestAnggaranAset_HalamanSiswa` tetap lulus (< 51.200 byte).
- [x] Playwright memakai `scripts/fixture-sesi.go` (batas 3). Pemicu lewat `page.evaluate`: membuat instance `CBT_PELANGGARAN` sendiri ber-sesi sama untuk tes modul, atau mengisi kunci antrean lalu memicu event `online` untuk tes rangkaian `ujian.js`. Skenario wajib: (1) online, satu laporan menghasilkan satu baris dan toast ke-1 dari 3; (2) konteks offline, dua laporan beda waktu 3+ detik masuk antrean dan 0 request sampai online, lalu tepat 2 request POST dan hitungan monitor naik 2 (tidak dobel, tidak digabung dedup); (3) muat ulang saat antrean berisi, antrean terkirim sesudah soal tampil; (4) laporan ke-3 menampilkan layar terkunci tanpa menunggu polling 5 detik dan antrean kosong; (5) jenis `contextmenu` tidak membuat request. Tangkapan 360/1280 px terang/gelap untuk toast peringatan.
- File boleh diubah: `web/static/js/pelanggaran.js` (baru), `web/static/js/ujian.js`, `web/templates/halaman/siswa-sesi.html`, `web/static/css/app.css` (hanya varian toast peringatan bila perlu), `internal/tampilan/` (tes), `docs/API.md` (baris siklus klien pelanggaran).
- Di luar scope: listener `visibilitychange`/`blur`/`keydown`/`contextmenu`/`drag`/layar penuh (AC-04..06), perubahan API/domain/migrasi (termasuk waktu kejadian dari klien), WebSocket/SSE, Service Worker.

#### AC-04 Fokus
Dirinci Claude (G-087), dikerjakan bersama AC-05. Pemicu di `web/static/js/pelanggaran.js` sebagai `window.CBT_PEMICU_PELANGGARAN(lapor, opsi)` -> `{lepas}`; `opsi.aktif()` (= `bolehLapor` di `ujian.js`), `opsi.beriTahu(pesan)` (toast biasa), `opsi.kembali()` (dipanggil saat halaman terlihat/fokus lagi, diisi `pelapor.kirimAntrean`). Dirangkai di `ujian.js` sesudah `pelapor` dibuat.
- [x] `visibilitychange` dengan `document.hidden` = `pindah_tab`, segera. `blur` jendela = jenis `blur` (bukan `pindah_tab`, agar log membedakan ganti jendela/layar terbagi dari ganti tab) sesudah debounce 400 ms, dibatalkan bila `focus` datang sebelum 400 ms.
- [x] Cooldown 2 detik bersama untuk `pindah_tab` dan `blur`: satu insiden (blur lalu hidden atau sebaliknya) = satu laporan. Cooldown hanya diperbarui bila `aktif()` true. Di luar ujian (soal belum tampil, terkunci, diambil alih, waktu habis, selesai) tidak ada laporan.
- [x] `<dialog>` milik aplikasi (konfirmasi selesai) TIDAK dikecualikan: dialog di halaman tidak memicu `blur` jendela, dan pengecualian membuka celah (buka dialog lalu pindah aplikasi). Revisi atas rencana awal "bukan saat dialog terbuka".

#### AC-05 Input
- [x] `contextmenu` hanya `preventDefault`, TIDAK dihitung (tekan lama di HP).
- [x] Dihitung `copy_paste` + `preventDefault`: `keydown` Ctrl/Cmd+C/V/X/P tanpa Shift, serta event `copy`, `cut`, `paste` (menangkap menu browser dan "Salin" dari tekan lama di HP). Tidak ada toast tambahan; umpan balik dari toast peringatan AC-03.
- [x] Dicegah tanpa dihitung, dengan toast "Pintasan ini dinonaktifkan selama ujian.": F12, Ctrl/Cmd+Shift+I/J/C, Ctrl/Cmd+U/S, Ctrl/Cmd+A. Dicegah diam tanpa dihitung: `dragstart`, `drop`. PrintScreen tidak dideteksi (browser tidak bisa mencegah tangkapan layar; di Windows hanya `keyup`).
- [x] Pencegahan berlaku selama halaman ujian terbuka; pelaporan tetap disaring `aktif()` dan dedup 3 detik AC-03.
- [x] Tabel perbedaan dengan `~/Projects/CBT-Sekolah/public/js/ujian.js` (baris 683-985) di entri HANDOFF.
- Tes: `TestAnggaranAset_HalamanSiswa` tetap < 51.200 byte. Playwright memakai `scripts/fixture-sesi.go` (batas 3), event disimulasikan lewat `page.evaluate` (`dispatchEvent`, `document.hidden` ditimpa `Object.defineProperty`), request dihitung dengan membungkus `fetch` (diteruskan ke server). Wajib (bukti gagal sebelum implementasi untuk 2-4): (1) `contextmenu`, Ctrl+A, F12, Ctrl+U, `dragstart`, `drop`, blur lalu focus < 400 ms: semua `defaultPrevented` sesuai daftar, 0 POST; (2) hidden + blur bersamaan: tepat 1 POST `pindah_tab`, toast ke-1; (3) sesudah 2 detik, blur saja > 400 ms: 1 POST `blur`, toast ke-2; (4) Ctrl+C: 1 POST `copy_paste`, layar terkunci; (5) muat ulang fixture baru 360 px: event `copy` lalu `paste` < 3 detik: 1 POST `copy_paste`. Tangkapan 360/1280 terang/gelap untuk toast "Pintasan ini dinonaktifkan".
- File boleh diubah: `web/static/js/pelanggaran.js`, `web/static/js/ujian.js` (rangkaian saja), `docs/API.md` (baris pemicu bila perlu), `docs/TODO.md`, `docs/HANDOFF.md`, `docs/DECISION.md`.
- Di luar scope: layar penuh (AC-06), perubahan API/domain/migrasi, deteksi PrintScreen/perekam layar, blokir seleksi teks lewat CSS, runner tes JS (QA-04).

#### AC-06 Fullscreen
Dirinci Claude (G-088). Jenis perangkat dari `data-perangkat` halaman (server, AU-07); klien tidak menebak dari UA. Server tetap mengabaikan `keluar_fullscreen` untuk HP (G-024).
- [x] `pasangPemicu` di `pelanggaran.js` menerima `opsi.layarPenuh(keadaan, sisaDetik)` dan mengembalikan `{lepas, masukLayarPenuh, periksa, reset}` (`reset` dipanggil `tampilTerkunci`). Hanya aktif bila `opsi.laptop` true DAN Fullscreen API tersedia (`document.fullscreenEnabled` atau `webkitFullscreenEnabled`, plus `requestFullscreen`/`webkitRequestFullscreen`); selain itu tidak ada gerbang dan tidak ada laporan (HP, SEB/kios yang mematikan API). Event `fullscreenchange` + `webkitfullscreenchange`; `requestFullscreen` pada `document.documentElement`.
- [x] Keadaan: `minta` (soal sudah dimuat, belum layar penuh, belum pernah keluar sesudah masuk: muat awal, muat ulang, sesudah buka kunci), `keluar` (keluar layar penuh sesudah masuk, hitung mundur 10 detik), `tercatat` (hitung mundur habis dan laporan dikirim), `ok` (layar penuh). Gerbang dievaluasi ulang oleh `ujian.js` lewat `periksa()` sesudah soal tampil dan sesudah layar terkunci ditutup.
- [x] `keluar` -> `keluar_fullscreen` dilapor sekali per insiden bila 10 detik lewat tanpa kembali, `aktif()` true, dan tidak ada laporan `pindah_tab`/`blur` sejak insiden mulai (satu insiden, satu hitungan; alt-tab yang ikut keluar layar penuh tidak dobel). Tidak diulang selama tetap di luar: soal tertutup gerbang, tidak ada untung bertahan di luar, dan ulangan berkala mengunci siswa bila browser menolak masuk lagi. Kembali sebelum 10 detik: tidak dihitung (Esc tak sengaja, misalnya menutup dialog).
- [x] UI di `siswa-sesi.html`: `<section id="layar-penuh" class="layar-blokir">` dengan ikon, judul, paragraf `aria-live="polite"`, tombol `tombol-utama tombol-sentuh` "Masuk layar penuh". Selama gerbang tampil `#akar-ujian` `hidden` (soal tidak terlihat, bukan hanya `inert`) dan `dlg-selesai` ditutup. Layar terkunci/diambil alih/waktu habis menang atas gerbang. Copy: `minta` judul "Masuk layar penuh", teks "Ujian di laptop dikerjakan dalam layar penuh. Keluar dari layar penuh atau pindah jendela dihitung pelanggaran."; `keluar` judul "Kembali ke layar penuh", teks "Kembali dalam {n} detik agar tidak dihitung pelanggaran."; `tercatat` teks "Keluar dari layar penuh tercatat sebagai pelanggaran. Kembali ke layar penuh untuk melanjutkan."; `requestFullscreen` ditolak: "Browser menolak layar penuh. Coba lagi atau panggil pengawas."
- [x] Waktu ujian tetap berjalan di balik gerbang (timer server). `ujianAktif()` tidak berubah: pindah tab saat gerbang `minta` tetap dihitung bila soal sudah dimuat.
- Tes: tampilan Go `siswa-sesi.html` memuat `id="layar-penuh"` ber-`hidden`; `TestAnggaranAset_HalamanSiswa` < 51.200 byte. Playwright fixture (batas 3), bukti gagal sebelum implementasi untuk 1-3: (1) laptop 1280: soal tersembunyi + gerbang `minta`; klik tombol -> layar penuh, soal tampil, 0 POST; (2) `exitFullscreen` lalu masuk lagi < 10 detik: 0 POST; (3) keluar dan bertahan > 10 detik: tepat 1 POST `keluar_fullscreen`, toast ke-1, teks `tercatat`, tidak ada POST kedua sesudah 12 detik berikutnya; (4) keluar lalu blur+hidden dalam 10 detik: 1 POST `pindah_tab` saja; (5) UA Android 360 px: tanpa gerbang, soal langsung tampil, `exitFullscreen`/`fullscreenchange` tiruan 0 POST. Tangkapan 360/1280 terang/gelap untuk gerbang `minta` dan `keluar` (1280) serta HP (360).
- File boleh diubah: `web/static/js/pelanggaran.js`, `web/static/js/ujian.js`, `web/templates/halaman/siswa-sesi.html`, `web/static/css/app.css` (hanya bila perlu), `web/static/icons/ikon.svg` (ikon layar penuh), `internal/tampilan/` (tes), `docs/API.md` (baris pemicu), `docs/TODO.md`, `docs/HANDOFF.md`, `docs/DECISION.md`.
- Di luar scope: perubahan API/domain/migrasi, deteksi SEB, mengunci keyboard (`navigator.keyboard.lock`), uji perangkat nyata (AC-07), perbaikan layar terkunci yang hanya `inert` (dicatat sebagai temuan bila relevan).

#### AC-07 Uji manual (owner)
- [ ] HP Android + Exambro: tekan lama teks, keyboard virtual, notifikasi masuk, dialog konfirmasi, putar layar, kunci layar sebentar
- [ ] Laptop + SEB: alt-tab, keluar fullscreen, klik kanan
- [ ] Catat per perangkat (merek, OS, browser) dan hasil (dihitung/tidak, benar/keliru) di HANDOFF
- Terima: 0 penguncian keliru

---

### 10. Realtime (`internal/realtime`): zona Codex
| ID | Tugas | Eks | Dep | Pri | Rujukan |
|---|---|---|---|---|---|
| [x] RT-01 | Kontrak pembaruan status (G-066: polling HTTP, tanpa WS) | Cl | – | P0 | `internal/sesi/monitor_kontrak.go`, `internal/apistaf/kontrak.go`, [API](API.md), G-066 |
| [x] RT-02 | Snapshot monitor: domain `Monitor` + `GET /api/ujian/{id}/monitor` ⚡ [DB] | G | RT-01, SE-06, SE-08 | P0 | [RT-02](tiket/RT-02.md) (G-066; HO-164, review HO-166 LULUS) |
| [-] RT-03 | Heartbeat, batas pesan, backpressure (batal G-066: tanpa WS; backoff klien di UI-03) | C | – | – | – |
| [-] RT-04 | Event WS siswa (batal G-066: jalur HTTP AU-12a sudah memeriksa token) | C | – | – | – |
| [-] RT-05 | Kanal pengawas WS (batal G-066: digantikan polling RT-02) | C | – | – | – |

#### RT-01 Kontrak
Riwayat: Claude, G-066.
- [x] Keputusan transport: v1 polling HTTP, tanpa WebSocket/SSE dan tanpa dependensi baru (G-066)
- [x] Siklus klien dan reaksi per respons di `docs/API.md` ("Pembaruan status tanpa realtime")
- [x] Kontrak `sesi.Monitor` (`internal/sesi/monitor_kontrak.go`) dan API staf (`internal/apistaf/kontrak.go`)
- [x] Autentikasi: cookie sesi yang sama dengan API lain; perangkat dicek tiap request (409 token_lama)

#### RT-02 Snapshot monitor
Riwayat: Gemini, HO-164; review HO-166 LULUS.
- [x] Domain `Monitor`: jumlah statement tetap, pelanggaran sesudah buka_kunci terakhir, online dari terakhir_aktif
- [x] `GET /api/ujian/{id}/monitor` (apistaf), no-store, akses guru per mapel
- [x] Pemasangan main.go sesudah AU-12b putaran 2 [x]
- [x] Tes ⚡: 7 tes di tiket, `-race` bersih, EXPLAIN dan durasi 450 peserta di HANDOFF (HO-164)

#### RT-03..RT-05 dibatalkan (G-066)
Heartbeat/backpressure WS, event WS siswa, dan kanal pengawas tidak dibutuhkan tanpa WebSocket. Backoff klien masuk UI-03; deteksi online lewat Detak (SE-08); siaran pengawas digantikan polling RT-02. Bila QA-02 membuktikan polling tidak cukup, buka item baru (SSE) dengan keputusan baru.

---

### 11. Monitor pengawas
| ID | Tugas | Eks | Dep | Pri | Rujukan |
|---|---|---|---|---|---|
| [x] PW-01 | Halaman monitor per ujian [UI] | G | RT-02, SE-08, UI-02 | P0 | [PW-01](tiket/PW-01.md) (G-069; HO-170; REVISI HO-172; LULUS HO-174) |
| [x] PW-02 | Aksi buka kunci, paksa selesai, tambah waktu [UI] | G | SE-06, SE-10, PW-01 | P0 | [PW-02](tiket/PW-02.md) (G-070; HO-176; LULUS HO-179) |
| [ ] PW-03 | Peran pengawas tersendiri (B5) | Cl | GV-01 | P2 | – |
| [ ] PW-04 | Berita acara ujian (B7) [UI] | Cl | PW-01 | P1 | – |
| [ ] PW-05 | Ujian berlangsung lintas ujian (admin) [UI] | Cl | PW-01, UI-02 | P1 | G-095 |
| [ ] PW-06 | Daftar pelanggaran (admin) [UI] | Cl | AC-02, UI-02 | P1 | G-095 |
| [ ] PW-07 | Sesi dan perangkat, baca saja (admin) [UI] | Cl | AU-14, SE-08 | P1 | G-095 |
| [ ] PW-08 | Kesehatan sistem (admin) [UI] | Cl | OP-03 | P1 | G-095 |

#### PW-01 Monitor
Riwayat: LULUS HO-174.
- [x] Grid/tabel siswa: status, progres (dijawab/total), pelanggaran, perangkat, online/offline, sisa waktu
- [x] Filter status; siswa yang butuh tindakan (terkunci, offline > 2 menit) di atas (fokus DESIGN)
- [x] Data awal via HTTP, pembaruan polling `GET /api/ujian/{id}/monitor` tiap 2 detik (G-066); jeda saat tab tersembunyi
- [x] Token ujian tampil bila ada
- [x] Tes: Playwright dengan 450 baris sintetis tanpa lag nyata (ukur waktu render) (HO-170)

#### PW-02 Aksi
Riwayat: Gemini HO-176; review HO-179 LULUS.
- [x] API JSON `POST /api/staf/sesi/{id}/buka-kunci`, `/paksa-selesai`, `POST /api/ujian/{id}/tambah-waktu` (apistaf, G-070)
- [x] Dialog kelola per siswa + konfirmasi paksa selesai; alasan opsional untuk buka kunci; log aktivitas dari domain
- [x] Tambah waktu per siswa dan semua siswa aktif; cegah kirim ganda (tidak idempoten)
- [x] Tes: Go API (auth, body, pemetaan galat, CSRF) + Playwright 7-15 (siswa lanjut sesudah buka kunci)

#### PW-04 Berita acara
- [ ] Ringkasan per ujian/ruang: hadir, tidak hadir, selesai, terkunci, catatan pengawas; versi cetak

#### PW-05 Ujian berlangsung lintas ujian
Dirinci Claude (G-095). Admin saja (guru memakai monitor per ujian). Membuat grup sidebar "Pemantauan" (`internal/halaman/menu.go`, grup baru tepat di bawah Beranda; item pertama "Ujian berlangsung", ikon yang sudah ada di `ikon.svg`).
- [ ] Domain `internal/sesi` (dekat `monitor.go`): `Pemantauan(ctx, p auth.Pelaku) (PantauanSemua, error)`; hanya admin. Memuat ujian yang sedang dalam jendela waktu (`NOW()` DB antara mulai dan selesai) ditambah ujian yang masih punya sesi `sedang_ujian`. Per ujian: judul, mapel, kelas, peserta terdaftar, sudah mulai, online, offline lebih dari 2 menit, terkunci, selesai, total pelanggaran, sisa waktu jendela. Definisi online/offline/terkunci IDENTIK dengan `Monitor` PW-01 (pakai konstanta/fungsi yang sama, bukan salinan).
- [ ] SATU query agregat (`GROUP BY ujian_id`), bukan memanggil `Monitor` per ujian. Ujian dengan butuh tindakan (terkunci, offline) diurut paling atas.
- [ ] Halaman `GET /admin/pemantauan` (data awal server-side) + `GET /api/staf/pemantauan` (apistaf, no-store, admin saja) dipoll tiap 5 detik, jeda saat tab tersembunyi, pola dan JS sama dengan `monitor.js` (aset lokal, tanpa inline script, anggaran G-083 tidak berlaku). Tiap kartu/baris menaut ke `/admin/ujian/{id}/monitor`. Kartu ringkas di atas: jumlah ujian berlangsung, siswa online, terkunci, offline.
- [ ] State: memuat (skeleton), kosong ("Tidak ada ujian yang sedang berlangsung."), galat polling (banner, data lama tetap tampil).
- Tes wajib (bukti gagal dulu) [DB]: (1) guru/siswa ditolak, API 403; (2) dua ujian berlangsung + satu selesai + satu terjadwal -> hanya dua yang muncul, angka online/offline/terkunci sama dengan hasil `Monitor` ujian yang sama (tes silang); (3) hitung statement konstan untuk 1 vs 10 ujian; (4) urutan butuh-tindakan di atas; (5) API no-store. Playwright: polling memperbarui angka tanpa reload, jeda di tab tersembunyi.
- UI: Playwright 360/1280 px terang/gelap, antislop-ui; mengikuti `standar-ui-project` dan `docs/DESIGN.md`, tanpa warna baru.
- File boleh diubah: `internal/sesi/` (baru `pemantauan.go`, `pemantauan_kontrak.go` + tes), `internal/apistaf/`, `internal/halaman/` (baru `pemantauan.go` + tes, `pasang.go`, `menu.go`, `kontrak.go`), `web/templates/halaman/pemantauan.html` (baru), `web/static/js/pemantauan.js` (baru), `web/static/css/app.css` (hanya bila kurang), `cmd/server/main.go`, `docs/`.
- Di luar scope: aksi (buka kunci, tambah waktu) dari layar ini (tetap di monitor per ujian), WebSocket, notifikasi suara/push, versi guru.

#### PW-06 Daftar pelanggaran
Dirinci Claude (G-095). Admin saja. Menu "Pelanggaran" di grup Pemantauan. Tanpa migrasi; bila `EXPLAIN` menunjukkan pemindaian penuh yang berarti untuk rentang waktu, catat di HANDOFF dan usulkan indeks lewat DECISION (jangan ubah migrasi 00001 sendiri).
- [ ] Domain `internal/laporan`: `DaftarPelanggaran(ctx, p auth.Pelaku, f FilterPelanggaran) (HalamanPelanggaran, error)`; filter ujian, kelas, jenis, rentang tanggal; paginasi 50; urut `dicatat_pada DESC, id DESC`. Baris: waktu (WIB, milidetik tidak ditampilkan), siswa (nama, NIS, kelas), ujian, jenis (label Indonesia dari konstanta jenis di `internal/sesi/pelanggaran.go`), perangkat (hp/laptop). Ringkasan di atas: jumlah per jenis dan siswa dengan pelanggaran terbanyak (5 teratas) untuk filter yang sama.
- [ ] Join `pelanggaran` -> `sesi_ujian` -> `siswa` -> `kelas` -> `ujian` dalam satu query data + satu query ringkasan + satu hitung total; konstan terhadap jumlah baris.
- [ ] Halaman `GET /admin/pelanggaran`; nama siswa menaut ke rekap ujian terkait (`/admin/ujian/{id}/rekap`). Filter GET tanpa JS, paginasi mempertahankan filter. State kosong "Belum ada pelanggaran tercatat."
- Tes wajib (bukti gagal dulu) [DB]: otorisasi (guru/siswa ditolak); filter ujian, kelas, jenis, tanggal (hari terakhir ikut); ringkasan per jenis sama dengan jumlah baris terfilter; paginasi dan urutan stabil; hitung statement konstan; jenis tak dikenal jatuh ke kode aslinya; `<script>` di nama siswa di-escape.
- UI: Playwright 360/1280 px terang/gelap, tabel gulir horizontal di 360 px, antislop-ui.
- File boleh diubah: `internal/laporan/` (baru `pelanggaran.go` + tes), `internal/halaman/` (baru `pelanggaran.go` + tes, `pasang.go`, `menu.go`), `web/templates/halaman/pelanggaran.html` (baru), `docs/`.
- Di luar scope: tindakan atas pelanggaran (diskualifikasi, catatan), ambang batas otomatis, ekspor, grafik tren, versi guru.

#### PW-07 Sesi dan perangkat (baca saja)
Dirinci Claude (G-095). Admin saja. Keputusan owner (asumsi G-095): tidak ada aksi paksa keluar di v1; bila owner meminta, jadi item baru dengan konfirmasi dan `log_aktivitas`.
- [ ] Domain `internal/auth` atau `internal/sesi` (putuskan di kontrak): `SesiAktif(ctx, p auth.Pelaku, f FilterSesi) (HalamanSesi, error)`; baris dari `sesi_login` yang `kedaluwarsa > NOW()`: peran (staf/siswa), nama (+ kelas untuk siswa), IP, perangkat ringkas dari `user_agent` lewat `internal/perangkat` (jenis + peramban, bukan string mentah panjang), login sejak, kedaluwarsa. Untuk siswa tambahkan ujian dan status `sesi_ujian` bila sedang mengerjakan (satu LEFT JOIN, bukan per baris).
- [ ] Ringkasan di atas: staf online, siswa login, siswa sedang ujian, IP dengan akun terbanyak (deteksi satu perangkat dipakai banyak akun, 5 teratas).
- [ ] Halaman `GET /admin/sesi`, paginasi 50, filter peran dan kelas. Tidak menampilkan `token_hash` maupun user agent mentah utuh. Tanpa tombol aksi.
- Tes wajib (bukti gagal dulu) [DB]: otorisasi; sesi kedaluwarsa tidak tampil; tidak ada `token_hash` di HTML/keluaran; satu IP banyak akun terdeteksi; hitung statement konstan; siswa sedang ujian menampilkan ujiannya; user agent aneh/kosong tidak membuat panik.
- UI: Playwright 360/1280 px terang/gelap, antislop-ui.
- File boleh diubah: `internal/auth/` atau `internal/sesi/` (baru, + tes), `internal/halaman/` (baru `sesi.go` + tes, `pasang.go`, `menu.go`), `web/templates/halaman/sesi.html` (baru), `docs/`.
- Di luar scope: paksa keluar/cabut sesi, geolokasi, riwayat login lama (itu LP-04 memakai AU-14), peringatan otomatis.

#### PW-08 Kesehatan sistem
Perlu rinci saat dimulai (butuh keluaran OP-03: lokasi dan nama berkas backup). Arah (G-095): halaman admin baca saja `GET /admin/sistem` di grup Sistem: versi aplikasi (`cbt-go versi`), waktu aktif, ping database + latensi, jumlah sesi login aktif, waktu backup terakhir dan umurnya (peringatan bila lebih tua dari ambang), ruang disk folder data/backup. Tanpa menjalankan perintah shell dari aplikasi; backup dibaca dari berkas penanda/mtime.

---

### 12. Antarmuka (`web/`)
| ID | Tugas | Eks | Dep | Pri | Rujukan |
|---|---|---|---|---|---|
| [x] UI-01 | DESIGN.md, token, komponen dasar, lembar komponen | Cl | – | P0 | disetujui G-055 |
| [x] UI-00 | Mockup FigCraft utama | Cl | UI-01 | P0 | disetujui G-055 |
| [ ] UI-00b | Mockup sisa (daftar di `docs/mockups/README.md`) | Cl | UI-00 | P1 | – |
| [x] UI-02 | Layout admin/guru + navigasi [UI] | G | GV-02, PL-07 | P0 | [UI-02](tiket/UI-02.md) (bersama AU-04, G-055, G-056, HO-124, HO-129, review HO-131) |
| [x] UI-03 | Halaman ujian siswa [UI] | G | GV-02, SE-09, JW-02, AU-12b | P0 | [UI-03](tiket/UI-03.md) (G-066; mencakup UI-04 dan antrean dasar UI-07; HO-160, review HO-161 REVISI, Revisi 1 HO-162, review HO-163 LULUS) |
| [x] UI-04 | Layar terkunci, peringatan, diambil alih, selesai [UI] | Cl→G | UI-03, GV-03 | P0 | copy final + implementasi di [UI-03](tiket/UI-03.md) (review HO-163); peringatan ke-n di AC-03 |
| [ ] UI-05 | Audit aksesibilitas seluruh halaman | Cl | UI-02, UI-03 | P1 | Utang UI-06 LUNAS (HO-227): Playwright CLI halaman `/siswa/sesi/{id}` lulus pada 360/1280 px terang/gelap. Sisa audit aksesibilitas halaman lain. |
| [x] UI-06 | Aset lokal, JS halaman ujian < 50 KB | Cl | UI-03 | P0 | HO-222, review HO-223 (G-083); Playwright halaman sesi dilimpahkan ke UI-05 |
| [x] UI-07 | Antrean jawaban offline `localStorage` di klien | G | UI-03, JW-02 | P0 | di [UI-03](tiket/UI-03.md) (HO-162, review HO-163) |
| [x] UI-08 | Pengaturan ukuran teks soal oleh siswa (FR-08) [UI] | Cl | UI-03 | P0 | HO-226, review HO-227 (G-084); fixture `scripts/fixture-sesi.go` |
| [ ] UI-09 | Cache soal sesi di klien: reload saat offline tetap menampilkan soal | Cl | UI-07, SE-09 | P1 | – (dari SE-09, HO-177) |
| [r] UI-10a | Komponen tabel CRUD bersama [UI] | Cl | UI-02 | P1 | G-097 |
| [r] UI-10b | Cari, filter, paginasi, urut menu CRUD [UI] | Cl | UI-10a | P1 | G-097 |
| [r] UI-10c | Hub ujian: detail + tab, baris ujian 3 aksi [UI] | Cl | UI-10a | P1 | G-097, HO-259 |
| [r] UI-10d | Audit akhir menu CRUD [UI] | Cl | UI-10a..c | P1 | G-097 |
| [r] UI-10e | Sisa audit menu CRUD [UI] | Cl | UI-10d | P1 | G-100 |

#### UI-02 Layout admin/guru
Riwayat: Gemini, HO-124.
- [x] Template layout dari `komponen.html`: sidebar (diciutkan, sheet di ponsel), topbar, breadcrumb, toggle tema
- [x] Menu hanya halaman yang sudah ada (R-24); menu berbeda admin vs guru
- [x] Beranda admin: ujian yang sedang berlangsung (fokus DESIGN)

#### UI-03 Halaman ujian
Riwayat: Gemini, HO-160, HO-162; review HO-163 LULUS.
- [x] Satu soal per layar, grid nomor (motif kotak 6 px), tandai ragu-ragu, status simpan, timer dari `sisa_detik` server
- [x] Skema HP (portrait, 44 px) dan laptop (panel nomor kanan) sesuai G-024
- [x] RTL + Amiri untuk soal `rtl`
- [x] Konfirmasi "Selesai dan kumpulkan" menyebut jumlah soal belum dijawab
- [x] Timer disinkron ulang dari server setiap sinkron (tidak hanya hitung mundur lokal)

#### UI-04 Layar status
- [x] (Cl) Copy final untuk terkunci, diambil alih, offline, waktu habis, selesai (DESIGN §State; peringatan ke-n di AC-03)
- [x] (G) Implementasi terkunci, diambil alih, offline, waktu habis; tidak bisa ditutup oleh siswa (peringatan ke-n di AC-03)

#### UI-06 Anggaran aset
Rincian HO-220 disetujui Claude dengan tambahan (G-083): ambang 50 KB dinilai pada ukuran MENTAH (server tidak mengompresi, kompresi di luar scope), gzip hanya dilaporkan; tambah tes Go permanen agar anggaran tidak regresi diam-diam; tanpa perubahan kode aplikasi bila baseline sudah lolos. Implementasi selesai pada guard test; kode aplikasi tidak berubah.
Konteks: PRD NFR-03, `docs/DESIGN.md` §Aset/Verifikasi, `docs/tiket/UI-03.md` Langkah B dan G-066. Halaman sesi memakai aset yang sudah disajikan lokal oleh `/static/`; tidak boleh menambah CDN, framework, build step, atau service worker.
- [x] Inventarisasi aset yang benar-benar dimuat oleh `layout/siswa.html` dan `halaman/siswa-sesi.html`: `tema-awal.js`, `dasar.js`, `antrean.js`, `ujian.js`, `app.css`, `token.css`, font lokal, dan sprite ikon. Pastikan semua URL memakai origin halaman atau path relatif lokal, tanpa URL absolut eksternal.
- [x] Ukur empat JS halaman sesi pada revisi akhir: jumlah byte mentah dan jumlah byte sesudah gzip level 9 per berkas serta totalnya. Total BYTE MENTAH harus < 51.200 (50 KiB; NFR-03/UI-03); angka gzip hanya dilaporkan. Angka asli ditempel di HANDOFF.
- [ ] Verifikasi tidak ada request ke luar origin pada halaman sesi dengan Playwright, termasuk dokumen, CSS, JS, font, ikon, gambar soal, API sesi, dan polling. Request lintas origin, pelanggaran CSP, atau galat JS menggagalkan item.
- [x] Pertahankan perilaku UI-03/UI-04/UI-07: skeleton memuat, pita offline, layar terkunci/diambil alih/waktu habis, antrean jawaban, timer, dan dialog selesai tidak boleh berubah. Bila ukuran sudah memenuhi batas, perubahan kode tidak diperlukan.
- [x] Bila pengukuran menemukan pelanggaran, lakukan perbaikan sekecil mungkin hanya pada referensi/JS halaman sesi tanpa mengubah kontrak API atau perilaku antrean; ukur ulang setelah perubahan. Baseline lolos sehingga perbaikan aplikasi tidak diperlukan.
- Tes wajib:
  1. [x] Pemeriksaan statis URL aset pada template, JS, dan CSS halaman sesi: tidak ada `http://`, `https://`, atau referensi CDN; `node --check` untuk JS halaman sesi.
  2. [x] Tes Go permanen (berkas baru `internal/tampilan/anggaran_aset_test.go`, memakai FS embed `web` yang sudah ada atau path relatif repo): total byte mentah JS yang dimuat `siswa-sesi.html` + `layout/siswa.html` (diturunkan dari tag `<script src>` pada template, bukan daftar tetap) harus < 51.200, dan semua `src`/`href` pada kedua template serta `url(...)` di `app.css`/`token.css` harus lokal (tanpa skema `http(s)://` atau `//`). Gagal bila terlampaui. Gzip level 9 hanya dicatat di HANDOFF.
  3. Playwright dengan DB uji sintetis dan satu sesi siswa: 360 px dan 1280 px, tema terang dan gelap; catat seluruh request dan pastikan origin sama dengan halaman, konsol tanpa galat CSP/JS, `scrollWidth` tidak melebihi viewport, serta target sentuh siswa minimal 44 px.
  4. Playwright keyboard smoke: Tab mencapai kontrol halaman sesi dengan fokus terlihat, navigasi soal dan dialog selesai dapat dioperasikan, lalu satu kontrol dari tiap kelompok aksi diklik tanpa request lintas origin.
- Mutasi: mengganti satu `src` aset menjadi URL eksternal harus membuat tes origin gagal; menambahkan muatan JS hingga melewati ambang harus membuat tes ukuran gagal; menghapus `defer` dari JS halaman sesi harus membuat pemeriksaan kontrak asset-loading gagal atau dicatat sebagai regresi yang harus ditolak.
- File boleh diubah: `internal/tampilan/anggaran_aset_test.go` (baru), `web/templates/layout/siswa.html`, `web/templates/halaman/siswa-sesi.html`, `web/static/js/tema-awal.js`, `web/static/js/dasar.js`, `web/static/js/antrean.js`, `web/static/js/ujian.js`, `docs/TODO.md`, `docs/HANDOFF.md`. File JS hanya diubah bila bukti ukuran atau pemuatan menuntut perbaikan.
- Di luar scope: perubahan API/domain/database, perilaku soal/jawaban/timer/antrean, UI-08 ukuran teks, UI-09 cache offline, AC-03..AC-06, perubahan `token.css`, CDN atau dependensi baru, service worker, bundler, kompresi server, dan perubahan ambang 50 KB.
- Baseline perincian, bukan bukti akhir: empat JS saat ini berjumlah 35.128 byte mentah dan 8.712 byte gzip level 9.

#### UI-07 Antrean offline
- [x] Kunci `localStorage` per sesi; versi per soal naik setiap perubahan
- [x] Kirim tiap 5 detik dan saat berubah (debounce 1 detik); hapus item sesuai aturan ACK JW-01
- [x] Indikator: "Tersimpan", "Menyimpan", "Offline, N jawaban menunggu"
- [x] Tes Playwright: offline, jawab 5 soal, online, semua ter-ACK; reload saat offline tidak kehilangan jawaban (HO-162)

#### UI-08 Ukuran teks
Rincian HO-224 disetujui Claude dengan perubahan (G-084): fixture generik `scripts/fixture-sesi.go`, server sementara dibangun ke biner sementara (bukan `go run`) dengan pembersihan anak proses yang kuat, pengaman `DROP DATABASE`, dan tes Go ringan untuk kontrol A-/A+. Implementasi HO-226 menunggu review.
Konteks: FR-08, NFR-03, UI-03/UI-04/UI-07, `docs/DESIGN.md` §Tipografi dan §Verifikasi, serta utang Playwright UI-06 yang dilimpahkan ke UI-05. Tidak ada keputusan produk baru; G-083 tetap berlaku.
- [x] Kontrol ukuran: tambahkan tombol `A-` dan `A+` yang dapat dicapai keyboard, memiliki nama aksesibel berbahasa Indonesia, target sentuh minimal 44 px, dan menonaktifkan tombol pada batas bawah/atas. Gunakan tepat tiga tingkat ukuran teks soal; jangan mengubah ukuran timer, navigasi, atau layout halaman.
- [x] Persistensi: simpan tingkat aktif pada `localStorage` dengan kunci khusus fitur, pulihkan saat muat ulang, clamp nilai rusak/di luar rentang ke tingkat bawaan, dan tetap berfungsi bila `localStorage` diblokir atau penuh.
- [x] Cakupan teks: tingkat ukuran berlaku pada pertanyaan, pilihan, pasangan menjodohkan, dan keterangan essay kertas. Soal `arah_teks=rtl`/kelas `arab` harus ikut membesar dan mengecil tanpa mengubah `dir`, font Amiri, atau escaping `textContent`.
- [x] Fixture Playwright siswa sintetis: buat `scripts/fixture-sesi.go` (nama generik; dipakai ulang item berikutnya seperti NL-04/AC-03, bukan `fixture-ui08.go`) yang memakai `TEST_DATABASE_DSN` hasil ekspor resmi, membuat database sementara berprefiks `cbt_test_` (bukan `cbt_go`), menjalankan migrasi yang sudah ada, lalu mengisi tepat satu kelas, satu siswa, satu ujian berjalan, dan soal PG, menjodohkan, serta `essay_kertas`. Data dibuat lewat layanan domain yang ada (`master`, `ujian`, `bank`), bukan SQL mentah, agar lolos validasi produksi; jadwal ujian mencakup waktu sekarang (mulai sekitar 1 jam lalu, selesai sekitar 3 jam lagi, jam acuan DB). Data sintetis; NIS, PIN, URL, dan ID sesi dicetak, tetapi DSN, isi `.env`, dan rahasia koneksi tidak pernah dicetak atau ditulis ke berkas.
- [x] Harness fixture: dengan `--serve --addr :18088`, fixture membangun server ke biner sementara, menjalankannya sebagai proses anak dengan DSN fixture eksplisit, `Pdeathsig`/grup proses, dan cleanup `DROP DATABASE` terjaga prefiks/nama. Direct-binary smoke pada port uji membuktikan SIGTERM menghentikan server dan port bebas; dokumentasi tidak lagi memakai `go run`.
- [x] Pelunasan utang UI-06: dibayar reviewer dengan Playwright CLI terhadap fixture (HO-227); baris UI-05 diperbarui.
- Tes wajib:
  1. [x] Tulis tes/browser assertion terlebih dahulu dan buktikan gagal sebelum implementasi; bukti command/output awal ditempel di HANDOFF.
  2. [x] `node --check web/static/js/ujian.js` dan pemeriksaan Go/template relevan; tidak ada inline script/style atau URL eksternal.
  3. [x] Fallback Chrome CDP dengan fixture aktif: 360/1280 px, terang/gelap, origin lintas 0, galat JS/CSP 0, overflow lulus, dan target sentuh lulus. Playwright CLI tetap belum terverifikasi karena EROFS.
  4. [x] Fallback Chrome keyboard: Tab fokus terlihat; A-/A+, navigasi soal, dialog selesai, ukuran pertanyaan biasa/Arab, dan reload `localStorage` lulus.
  5. [x] Fixture direct-binary dihentikan SIGTERM; server berhenti dan port uji bebas. Cleanup DB dilakukan pada jalur defer fixture; nama DB sintetis tidak dicetak sebagai DSN.
  6. [x] Tes Go ringan `internal/tampilan/ukuran_teks_test.go` dan `scripts/fixture_sesi_test.go` lulus.
  7. [x] `CBT_WAJIB_DB=1 make check` dengan DSN hasil ekspor resmi, `git diff --check`, dan `node --check` lulus.
- Mutasi wajib:
  - [ ] hapus baca/tulis `localStorage` -> assertion reload/persistensi gagal (belum dijalankan sebagai mutasi sumber terpisah);
  - [ ] ubah clamp atau batas tiga tingkat -> assertion batas A-/A+ gagal (belum dijalankan sebagai mutasi sumber terpisah);
  - [ ] hapus selector ukuran pada teks `rtl`/`arab` -> assertion perubahan ukuran Arab gagal (belum dijalankan sebagai mutasi sumber terpisah);
  - [x] ganti satu URL menjadi lintas origin -> tes aset lokal gagal;
  - [ ] hilangkan salah satu tipe soal fixture -> setup atau assertion inventaris soal gagal (belum dijalankan sebagai mutasi sumber terpisah).
- File boleh diubah: `AGENTS.md`, `scripts/fixture-sesi.go` (baru) dan `scripts/fixture_sesi_test.go` (baru), `internal/tampilan/ukuran_teks_test.go` (baru), `web/templates/halaman/siswa-sesi.html`, `web/static/js/ujian.js`, `web/static/css/app.css`, `docs/TODO.md`, `docs/HANDOFF.md`. Berkas Playwright sementara dan screenshot hanya di `/tmp` atau `scratch/.playwright-cli/`; tidak masuk source tree. `go.mod`, migrasi, API/domain, dan binary server tidak boleh berubah.
- Di luar scope: perubahan skema/migrasi, login atau kontrak API siswa, penilaian/jawaban/antrean/timer, UI-09 cache offline, AC-03..AC-06, redesign responsif, font/CDN/ikon/dependensi baru, kompresi server, data siswa nyata, serta perubahan ambang aset UI-06.

#### UI-09 Cache soal offline (P1)
- [ ] Simpan muatan soal sesi (tanpa kunci, sudah dijamin SE-09) per sesi di klien; reload saat offline menampilkan soal + jawaban antrean, sinkron saat online
- [ ] Hapus cache saat sesi selesai/terkirim; tidak berlaku lintas siswa di perangkat sama

---

#### UI-10 Menu CRUD proper (Kelas, Siswa, Guru, Mapel, Ujian)
Dirinci Claude (G-097) atas arahan owner "hasil akhirnya proper untuk menu-menu CRUD". Latar: inspeksi template 2026-12-10 (belum visual; kredensial demo dari HO-253 Codex dapat dipakai untuk Playwright). Temuan: (1) baris Ujian punya 9 ikon aksi tanpa label, ikon `settings` untuk token bentrok dengan menu Pengaturan; (2) hanya Siswa punya cari/filter/paginasi; (3) tabel belum sticky/elipsis/angka rata kanan sesuai `rules/03-actions-buttons-tables.md`; (4) tidak ada urut kolom; (5) halaman tidak saling terhubung (jumlah siswa, judul ujian, pengampu mapel bukan tautan); (6) toast, dialog hapus, dan pola tabel disalin per file. Acuan: `~/Projects/standar-ui-project` (README, `rules/03`, `rules/06`), `docs/DESIGN.md`. Tanpa migrasi, tanpa dependensi baru, tanpa token warna baru. Urutan wajib a -> b -> c -> d; satu item sekaligus.

**UI-10a Komponen tabel CRUD bersama**
- [ ] Tes dulu: handler membuat sel angka berkelas rata kanan; partial dirender identik di 5 halaman (tes render per halaman, tanpa duplikasi markup toast/dialog hapus).
- [ ] CSS `app.css`: `.tabel th` sticky (`top` memperhitungkan topbar 56 px) di dalam `.tabel-bungkus` yang bisa gulir vertikal; `.sel-potong` (elipsis satu baris + `title`) untuk teks panjang; `.angka` rata kanan + `tabular-nums` hanya untuk desimal/nominal, bilangan bulat tetap tengah (aturan standar). Tanpa warna baru.
- [ ] Partial template: `toast-sukses` dan `dialog-hapus` (parameter: id, judul, teks, aksi, galat) dipakai Kelas, Guru, Mapel, Ujian, Siswa; hapus salinan di tiap halaman.
- [ ] Tautan antarhalaman: Kelas "Jumlah siswa" -> `/admin/siswa?kelas={id}`; Mapel pengampu -> `/admin/guru`; judul ujian -> halaman ujian (diisi UI-10c, sementara ke halaman ubah).
- Tes wajib: `internal/halaman` render per halaman (judul, kolom, tautan, tanpa regresi dialog); Playwright 1280 terang/gelap + 360 (header sticky saat gulir, elipsis, overflow horizontal `scrollWidth == innerWidth`).
- File boleh diubah: `web/static/css/app.css`, `web/templates/partial/*`, `web/templates/halaman/{kelas,guru,mapel,ujian,siswa}.html`, `internal/halaman/*_test.go`. Di luar scope: query, repository, rute baru.

**UI-10b Cari, filter, paginasi, urut**
- [ ] Kontrak dulu (`*_kontrak.go` paket master/ujian): filter + urut + halaman untuk `DaftarGuru`, `DaftarMapel`, `DaftarKelas`, `DaftarUjian`; ukuran halaman tetap (sama dengan Siswa); urut dari daftar tertutup (`urut` + `arah`), nilai lain -> 400; `ORDER BY` dibangun dari peta kolom tetap, bukan input mentah; selalu ada pengurut sekunder `id` agar paginasi stabil.
- [ ] Ujian: cari judul, filter status (jadwal terlewat/berlangsung/akan datang/draf sesuai label yang ada), mapel, kelas; urut jadwal (bawaan: terbaru dulu), judul. Guru hanya melihat ujian miliknya (aturan akses yang ada tidak dilonggarkan; tes).
- [ ] Guru: cari nama/username, filter status; urut nama. Mapel: cari kode/nama; urut kode, nama. Kelas: cari nama + filter tingkat; urut nama, tingkat, jumlah siswa; tanpa paginasi bila <= 50 baris.
- [ ] Header kolom bisa diurut = tautan dengan `aria-sort`; paginasi dan filter saling mempertahankan; "Hapus filter" seperti Siswa; state kosong membedakan "belum ada data" vs "tidak ada hasil".
- Tes wajib (DB nyata): tiap daftar dengan filter, urut, halaman 2, nilai urut berbahaya/tak valid -> 400, SQL berplaceholder, akses guru vs admin, pencarian dengan karakter `%` `_` di-escape. Playwright 1280 + 360.
- File boleh diubah: paket domain terkait + `*_kontrak.go`, `internal/halaman/{kelas,guru,mapel,ujian}*.go`, template halaman terkait, `app.css` seperlunya. Di luar scope: migrasi/indeks baru kecuali EXPLAIN membuktikan perlu (catat di HANDOFF), ekspor, aksi massal selain Siswa.

**UI-10c Hub ujian**
- [ ] Rute `GET /admin/ujian/{id}` dan `GET /guru/ujian/{id}` (pemilik/guru pengampu saja; selain itu 404 seperti pola yang ada). Halaman memakai tab berlabel teks: Ringkasan (jadwal, durasi, status, mapel), Soal, Kelas, Token, Pantau, Nilai essay, Rekap. Tab menaut ke halaman yang sudah ada (bukan menulis ulang); aksi hanya ditampilkan bila status ujian mengizinkan, sama seperti aturan yang ada.
- [ ] Baris tabel Ujian: judul menaut ke hub; aksi hanya Buka, Ubah, Hapus. Ikon token tidak lagi `settings`; tab "Token" memakai `i-lock-open` (sudah ada di `ikon.svg`; `i-key` belum ada), tanpa aset eksternal.
- [ ] Remah roti: Ujian > {judul} > {tab}. Halaman anak (soal, kelas, token, rekap, nilai essay) memakai remah yang sama dan tombol "Kembali ke ujian".
- Tes wajib: akses per peran dan pemilik (guru lain 404), tab sesuai status, tautan benar, escape HTML judul, tes menu/rute lama tetap hijau (URL lama tidak dihapus). Playwright 1280/360 terang/gelap, keyboard (urutan Tab, fokus terlihat, tab dapat dicapai tanpa mouse).
- File boleh diubah: `internal/halaman/ujian*.go` + rute di `pasang.go`, `web/templates/halaman/{ujian,ujian-hub}.html` (baru), `app.css`, `ikon.svg` bila perlu. Di luar scope: mengubah isi halaman soal/rekap/token, domain ujian, pratinjau siswa (UJ-03).

**UI-10d Audit akhir**
- [ ] Walk-through tiap menu CRUD (Kelas, Siswa, Impor siswa, Guru, Mapel, Ujian + hub, Pengaturan): Playwright 360/1280 terang/gelap, keyboard saja (Tab, Enter, Esc di dialog, fokus kembali ke pemicu), kontras AA, tanpa overflow, skill `antislop-ui` + Delivery Gate, galat validasi dan 409 hapus terlihat jelas.
- [ ] Perbaiki temuan kecil di tempat; temuan besar dicatat sebagai item baru, bukan melebar.
- [ ] Pengaturan sekolah: tidak diubah (tahun ajaran, logo, zona waktu butuh migrasi/keputusan produk; MS-09b logo sudah di P1). Ditanyakan ke owner bila diinginkan.
- Keputusan teknis G-097: ubah/hapus tetap memakai dialog yang dibuka server lewat `?ubah=`/`?hapus=` (jalan tanpa JS, GET hanya membuka dialog, eksekusi tetap POST); tidak diganti AJAX.

**UI-10e Sisa audit** (dipecah dari UI-10d, G-100; kueri dialog sudah selesai di UI-10d, HO-260)
- [x] Fokus setelah Esc/Tutup pada dialog yang dibuka server (`?ubah=`/`?hapus=`/`?tambah=`) kembali ke tautan pemicu (bukan BODY). Verifikasi di browser memakai binary yang DIBUILD ULANG (aset di-embed) dan hard reload.
- [x] Urutan Tab penuh tiap menu CRUD, fokus terlihat; kontras AA terukur (terang/gelap).
- [x] Skill `antislop-ui` + Delivery Gate; hub ujian dan `/guru/*` di browser; dialog POST Mapel/Kelas/Ujian di browser.
- [x] `make test-race` hanya bila menyentuh sesi/goroutine (tidak diperlukan untuk JS/template).
- Di luar scope: Pengaturan sekolah, perubahan domain.

---

### 13. Laporan
| ID | Tugas | Eks | Dep | Pri | Rujukan |
|---|---|---|---|---|---|
| [x] LP-01 | Rekap nilai per ujian/kelas [UI] | Cl | NL-02, UI-02 | P0 | G-089, HO-240, review HO-241 |
| [x] LP-02 | Ekspor XLSX/CSV | Cl | LP-01 | P0 | G-090, HO-242, review HO-243 |
| [ ] LP-03 | Laporan PDF/cetak + rincian jawaban siswa [UI] | Cl | LP-01, MS-09 | P1 | – |
| [x] LP-04 | Tampilan log aktivitas + filter [UI] | Cl | PL-11, UI-02, AU-14 | P1 | G-095 |
| [ ] LP-05 | Hasil dan rekap lintas ujian [UI] | Cl | LP-01 | P1 | G-095 |

#### LP-01 Rekap
Dirinci Claude (G-089). Riwayat: HO-240, review HO-241. Domain di paket baru `internal/laporan` agar LP-02 (ekspor) dan LP-03 (cetak) memakai sumber yang sama; halaman di `internal/halaman`.
- [x] Kontrak `internal/laporan/kontrak.go`: `Layanan.Rekap(ctx, p auth.Pelaku, ujianID, kelasID uint64) (Rekap, error)`; `kelasID` 0 = semua kelas ujian. `Rekap{UjianID, Judul, Mapel string, Kelas []KelasOpsi{ID, Nama}, Baris []BarisRekap}`; `BarisRekap{SesiID *uint64, NIS, Nama, Kelas, Status string (belum_ikut|belum_mulai|sedang_ujian|keluar_paksa|selesai), SkorPGSeratus, SkorEssaySeratus, NilaiAkhir *int, StatusKoreksi, CaraSelesai string, Pelanggaran int}`. Skor dalam satuan seratusan seperti `penilaian`.
- [x] Akses: `akses.BolehKelolaUjian` (admin semua, guru hanya ujian mapel yang diampunya); ujian tidak ada -> `galat.ErrTidakDitemukan`; `kelasID` bukan kelas di `ujian_kelas` -> `galat.ErrTidakDitemukan`.
- [x] Peserta = siswa aktif di kelas `ujian_kelas` (filter kelas bila ada) DIGABUNG siswa mana pun yang punya `sesi_ujian` di ujian ini (siswa pindah kelas/nonaktif sesudah ujian tetap muncul; dengan filter kelas memakai kelas siswa saat ini). Tanpa sesi -> status `belum_ikut`, semua nilai kosong. Skor/nilai/status koreksi/cara selesai hanya diisi untuk sesi `selesai`; status lain tampil statusnya saja. Pelanggaran = jumlah semua baris `pelanggaran` sesi (termasuk sebelum buka kunci), 0 bila tanpa sesi.
- [x] Baris dibaca dengan SATU query (agregat pelanggaran lewat subquery `GROUP BY sesi_id` yang di-`LEFT JOIN`, bukan per baris); query lain hanya judul/mapel ujian dan daftar kelas ujian. Urut kelas, nama, NIS.
- [x] Halaman `GET {/admin|/guru}/ujian/{id}/rekap?kelas={id}`: judul "Rekap nilai", remah Ujian > Rekap nilai, subjudul judul ujian + mapel. Filter kelas `<select>` + tombol "Tampilkan" (GET, tanpa JS). Ringkasan di atas tabel: jumlah peserta, selesai, menunggu essay, belum ikut. Tabel `tabel` dengan wrapper gulir horizontal: No, NIS, Nama, Kelas, Skor PG, Skor essay, Nilai akhir, Status koreksi, Cara selesai, Pelanggaran; angka rata kanan, `formatSkor` ("12.50"), sel kosong "–". Label: status koreksi pakai `labelStatusKoreksi`; status sesi "Belum ikut", "Belum mulai", "Sedang ujian", "Terkunci"; cara selesai "Dikirim siswa", "Waktu habis", "Dihentikan pengawas", "Dikunci otomatis". Keadaan kosong (tidak ada peserta) memakai pola `keadaan-kosong`. Tautan ikon `i-chart-column` "Rekap nilai {judul}" di daftar ujian. `Cache-Control: no-store`.
- Tes wajib (bukti gagal dulu) [DB] di `internal/laporan`: (1) guru bukan pengampu -> `akses.ErrTidakBerwenang`, admin dan guru pengampu boleh; (2) campuran sesi selesai final, menunggu essay, sedang ujian, keluar paksa, dan siswa tanpa sesi -> nilai hanya pada selesai, `belum_ikut` benar; (3) siswa pindah kelas sesudah ujian tetap muncul tanpa filter; (4) filter kelas hanya kelas itu, kelas di luar ujian -> `ErrTidakDitemukan`; (5) pelanggaran 3 baris (sebagian sebelum buka kunci) -> 3; (6) `testdb.BaruHitung`: jumlah statement `Rekap` sama untuk 1 dan 50 siswa bersesi (tanpa N+1). Halaman (`internal/halaman`, httptest): guru lain 403, id/kelas bukan angka 404, render kolom + label Indonesia, `?kelas=` asing 404.
- UI: Playwright 360/1280 px terang/gelap memakai `scripts/fixture-sesi.go` (tambah bila perlu satu sesi selesai dengan essay dan satu siswa tanpa sesi), skill antislop-ui.
- File boleh diubah: `internal/laporan/` (baru: `kontrak.go`, `rekap.go`, tes), `internal/halaman/` (baru `rekap.go` + tes, `pasang.go`, `kontrak.go` menambah antarmuka `PembacaRekap`), `web/templates/halaman/rekap.html` (baru), `web/templates/halaman/ujian.html` (tautan), `web/static/css/app.css` (hanya bila komponen yang ada kurang), `scripts/fixture-sesi.go`, `cmd/server/main.go` (pemasangan), `docs/TODO.md`, `docs/HANDOFF.md`, `docs/DECISION.md`.
- Di luar scope: ekspor (LP-02), cetak/kop (LP-03), rata-rata/statistik/grafik, rincian jawaban per siswa, paginasi (maks ~450 baris per ujian), menu sidebar "Laporan", perubahan migrasi/aturan skor.

#### LP-02 Ekspor
Dirinci Claude (G-090). Riwayat: HO-242, review HO-243. Sumber data tunggal `laporan.Layanan.Rekap` (LP-01); ekspor tidak membuat query baru.
- [x] Domain `internal/laporan/ekspor.go`: `TulisEkspor(w io.Writer, f FormatEkspor, r Rekap) error` (`FormatCSV`, `FormatXLSX`) dan `NamaBerkas(r Rekap, f FormatEkspor, tgl time.Time) string`. Label status dan cara selesai pindah ke `laporan.LabelStatus(BarisRekap)` dan `laporan.LabelCaraSelesai(string)` agar layar dan berkas sama; `halaman` memakainya (kelas badge tetap di `halaman`).
- [x] Kolom sama dengan LP-01 (FR-18), satu baris header: No, NIS, Nama, Kelas, Skor PG, Skor essay, Nilai akhir, Status, Cara selesai, Pelanggaran. Nilai kosong = sel kosong (bukan "–").
- [x] XLSX: lembar "Nilai", baris header dibekukan, NIS/Nama/Kelas/Status/Cara sel teks (NIS berawalan nol utuh), skor sel angka format `0.00` (1250 -> 12.5), nilai akhir dan pelanggaran sel bilangan bulat. Sel teks ditulis sebagai string bertipe (tidak pernah rumus), tanpa awalan `'`.
- [x] CSV: UTF-8 dengan BOM (Excel membaca Arab/Latin benar), pemisah koma, desimal titik ("12.50"), akhir baris CRLF. Injeksi formula: sel teks berawalan `= + - @`, tab, atau CR diberi awalan `'`.
- [x] Nama berkas `nilai-<ujian>-<kelas>-<YYYY-MM-DD>.<xlsx|csv>`: `<ujian>` slug judul (huruf kecil a-z0-9, lainnya jadi `-`, maks 40 karakter), kosong -> `ujian-<id>`; `<kelas>` slug nama kelas filter atau `semua`; tanggal WIB saat unduh. Header `Content-Disposition: attachment; filename="..."` (slug ASCII saja, aman dari injeksi header).
- [x] Halaman: `GET {/admin|/guru}/ujian/{id}/rekap/ekspor.xlsx` dan `.csv`, `?kelas=` sama dengan rekap; galat sama dengan rekap (403/404). `Content-Type` XLSX `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`, CSV `text/csv; charset=utf-8`; `Cache-Control: no-store`. Berkas ditulis ke buffer dulu: gagal tulis -> 500 halaman galat, bukan berkas terpotong. Di halaman rekap dua tautan "Unduh XLSX" dan "Unduh CSV" membawa `?kelas=` aktif, disembunyikan bila tidak ada peserta.
- Tes wajib (bukti gagal dulu), tanpa DB di `internal/laporan`: (1) CSV: BOM, header, nama Arab "عبد الله" utuh, `=1+1`/`+62`/`-5`/`@x` diberi `'`, nil -> kosong, skor "12.50"; (2) XLSX dibuka ulang dengan excelize: nama Arab utuh, sel `=1+1` bernilai persis `=1+1` dan `GetCellFormula` kosong, NIS "0012" utuh, skor tipe angka 12.5, panel beku; (3) `NamaBerkas`: judul biasa, judul Arab saja -> `ujian-7`, kelas filter vs `semua`, tanggal WIB (23:30 UTC -> hari berikutnya). Halaman (httptest): Content-Type/Disposition/no-store per format, `kelasID` diteruskan, guru lain 403, id/kelas bukan angka 404, galat tulis tidak ada (format salah tidak dirutekan), halaman rekap memuat kedua tautan dengan `kelas`.
- UI: Playwright 360/1280 px terang/gelap untuk posisi tautan unduh di halaman rekap (fixture `scripts/fixture-sesi.go`), unduhan XLSX dibuka ulang dengan excelize; skill antislop-ui.
- File boleh diubah: `internal/laporan/` (baru `ekspor.go`, `label.go` + tes), `internal/halaman/rekap.go`, `rekap_test.go`, `pasang.go`, `web/templates/halaman/rekap.html`, `web/static/css/app.css` (hanya bila perlu), `docs/TODO.md`, `docs/HANDOFF.md`, `docs/DECISION.md`.
- Di luar scope: PDF/cetak/kop (LP-03), lembar metadata/judul di berkas, rata-rata/statistik, rincian jawaban per soal, ekspor lintas ujian, pencatatan unduhan ke `log_aktivitas` (LP-04), pemisah titik koma per lokal.

#### LP-03 Cetak
- [ ] Kop dari pengaturan; versi cetak HTML (PDF lewat print browser, tanpa dependensi bila memungkinkan)

#### LP-04 Log aktivitas
Dirinci Claude (G-095). Riwayat: HO-253. Admin saja. Layar baca saja atas `log_aktivitas`; menu sidebar grup "Pemantauan" (dibuat PW-05; bila LP-04 dikerjakan lebih dulu, LP-04 yang membuat grupnya).
- [x] Domain `internal/laporan` (atau `internal/audit` bila lebih natural, putuskan di kontrak): `DaftarLog(ctx, p auth.Pelaku, f FilterLog) (HalamanLog, error)`; hanya `auth.PeranAdmin`, selain itu `akses.ErrTidakBerwenang`. `FilterLog{PenggunaID, Aksi string (awalan "siswa." boleh), Objek string, Dari, Sampai time.Time, Halaman int}`; ukuran halaman tetap 50, urut `dibuat_pada DESC, id DESC`.
- [x] Satu query data + satu query hitung total, `LEFT JOIN pengguna` untuk nama pelaku (nama pelaku hilang -> "Pengguna dihapus"); tidak ada query per baris. Rentang tanggal memakai indeks `idx_log_waktu`; batas atas eksklusif (`< Sampai + 1 hari`) agar tanggal akhir ikut.
- [x] Halaman `GET /admin/log`: judul "Log aktivitas", remah Pemantauan > Log aktivitas. Filter GET tanpa JS: pelaku (select), kelompok aksi (select dari awalan: ujian, soal, siswa, guru, kelas, mapel, sesi, nilai, pengaturan, login), tanggal dari/sampai. Tabel: Waktu (WIB), Pelaku, Aksi (label Indonesia, kode asli di `title`), Objek (jenis + id), IP, Ringkasan detail. Paginasi dengan tautan sebelumnya/berikutnya mempertahankan filter. State kosong "Belum ada aktivitas yang cocok dengan filter."
- [x] Ringkasan detail: render hanya kunci aman dari JSON (angka/teks pendek, dipotong 120 karakter), di-escape oleh `html/template`; tidak pernah mencetak JSON mentah panjang. Label aksi tak dikenal jatuh ke kode aslinya (log lama tetap terbaca).
- [x] Tidak membuat entri `log_aktivitas` baru saat membaca log.
- Tes wajib (bukti gagal dulu) [DB]: (1) guru/siswa -> `ErrTidakBerwenang`, rute guru 403; (2) filter pelaku, awalan aksi, dan rentang tanggal (hari terakhir ikut) benar; (3) paginasi: 120 baris -> halaman 1..3, total benar, urutan stabil untuk `dibuat_pada` sama; (4) `testdb.BaruHitung` membuktikan jumlah statement konstan (tidak N+1); (5) pelaku terhapus tetap tampil; (6) `<script>` di detail muncul sebagai teks; (7) halaman tidak memuat nilai sandi/PIN/token walau ada di JSON mentah lama.
- UI: Playwright 360/1280 px terang/gelap, tabel gulir horizontal di 360 px, fixture dari `scripts/fixture-sesi.go` atau seed domain; skill antislop-ui; sidebar menandai item aktif.
- File boleh diubah: `internal/laporan/` (baru `log.go`, `log_kontrak.go`, tes) atau `internal/audit/`, `internal/halaman/` (baru `log.go` + tes, `pasang.go`, `menu.go`, `kontrak.go`), `web/templates/halaman/log.html` (baru), `web/static/css/app.css` (hanya bila komponen kurang), `cmd/server/main.go`, `docs/`.
- Di luar scope: ekspor log, hapus/arsip log, log per ujian di halaman ujian, versi guru, pencarian teks bebas, grafik.

#### LP-05 Hasil dan rekap lintas ujian
Dirinci Claude (G-095). Pintu masuk admin ke LP-01/02 tanpa harus membuka ujian satu per satu.
- [ ] Domain `internal/laporan`: `DaftarHasil(ctx, p auth.Pelaku, f FilterHasil) ([]RingkasUjian, error)`; admin semua ujian, guru hanya mapel yang diampu (aturan `akses.BolehKelolaUjian`). `RingkasUjian{ID, Judul, Mapel, Mulai, Selesai, JumlahPeserta, JumlahSelesai, MenungguEssay, BelumIkut}`; filter mapel, kelas, rentang tanggal, status (berlangsung/selesai/terjadwal).
- [ ] Satu query agregat (subquery `GROUP BY ujian_id`), tidak per ujian; paginasi 25.
- [ ] Halaman `GET {/admin|/guru}/hasil`, menu "Hasil & rekap" di grup Ujian. Tiap baris punya tautan Rekap nilai, Nilai essay (bila ada essay menunggu), Monitor (bila berlangsung).
- Tes wajib [DB]: otorisasi per mapel, angka ringkas cocok dengan `Rekap` LP-01 untuk ujian yang sama (satu sumber kebenaran), tes hitung statement konstan, filter, state kosong.
- File boleh diubah: `internal/laporan/` (baru `hasil.go` + tes), `internal/halaman/` (baru `hasil.go` + tes, `pasang.go`, `menu.go`), `web/templates/halaman/hasil.html` (baru), `docs/`.
- Di luar scope: statistik/grafik nilai, rata-rata lintas ujian, ekspor lintas ujian, cetak (LP-03).

---

### 14. Operasional dan deployment
| ID | Tugas | Eks | Dep | Pri | Rujukan |
|---|---|---|---|---|---|
| [ ] OP-01 | memtest86+ mesin dev dan server (E0.1) | U | – | P0 | – |
| [x] OP-02 | `docs/DEPLOYMENT.md` LAN (G-032) | Cx | GV-01 | P0 | – |
| [ ] OP-03 | Backup tiap 10 menit + uji restore (E2.5) | Cx | OP-02 | P0 | – |
| [ ] OP-04 | Backup/restore lewat UI admin (B7) [UI] | Cl | OP-03 | P1 | – |
| [ ] OP-05 | Server, IP tetap, cek jaringan per area (E2.1-E2.3) | U | OP-02 | P0 | – |
| [ ] OP-06 | `docs/PANDUAN_HARI_H.md` + panduan Exambro/SEB | Cl | UI-03, PW-02 | P0 | – |
| [x] OP-07 | Unit systemd, `.env.example` final, skrip rilis binary | Cx | OP-02 | P0 | – |

#### OP-02 Deployment
- [x] Spesifikasi server minimum, instalasi MySQL 8.4 + TZ, pembuatan user DB hak minimum, firewall (hanya port aplikasi di LAN), `COOKIE_SECURE=false` dan alasannya
- [x] Langkah buat admin pertama (AU-09), cek `/healthz`, rollback ke binary sebelumnya
- Isi wajib `docs/DEPLOYMENT.md` (bahasa Indonesia, untuk operator sekolah, perintah bisa disalin):
  1. Topologi LAN (G-008): server di LAN router sekolah, HTTP, tanpa port ke internet; WiFi bersandi, terpisah dari jaringan tamu; IP server tetap.
  2. Spesifikasi minimum server untuk 450 peserta serentak (CPU, RAM, disk, OS Linux 64-bit), ditandai "perkiraan, dikonfirmasi QA-0x" karena belum diuji beban.
  3. MySQL 8.4: pemasangan, `default-time-zone='+07:00'`, buat DB `cbt_sekolah_go` utf8mb4, user `cbt_app@127.0.0.1` hanya hak DML+DDL di DB itu (DDL perlu untuk `AUTO_MIGRATE=true`), tanpa hak global; MySQL hanya mendengar `127.0.0.1`.
  4. Pemasangan aplikasi: user sistem non-root, folder (mis. `/opt/cbt-go`), binary dari `make build`, `.env` dari profil produksi `.env.example` (`chmod 600`), penjelasan tiap variabel profil itu (rujuk `.env.example`, jangan salin ulang komentar). `COOKIE_SECURE=false` dan `TRUST_PROXY=false` beserta alasan (G-008) dan risikonya.
  5. Firewall (`ufw` atau `nftables`): izinkan port `ADDR` dari subnet LAN saja + SSH; tolak sisanya; port 3306 tidak terbuka.
  6. Admin pertama: `cbt-go admin buat --username <nama>` (AU-09) dengan `.env` termuat; tidak ada akun bawaan.
  7. Cek sehat: `curl http://<ip>:8080/healthz` dan arti jawabannya (baca `internal/httpx/router.go` `healthz`), login admin dari HP di LAN.
  8. Rollback: simpan binary lama berversi, ganti symlink/berkas, restart; peringatan bahwa migrasi tidak dibalik otomatis, jadi rollback setelah migrasi baru butuh restore backup (rujuk OP-03).
  9. Bagian "Belum tersedia" yang menunjuk item lanjutan: unit systemd dan `make release` (OP-07), backup terjadwal (OP-03), cek jaringan per area (OP-05), panduan hari H (OP-06). Untuk sementara tulis cara menjalankan manual (`set -a; . ./.env; set +a; ./cbt-go`).
- Bukti: setiap perintah, nama variabel, subperintah CLI, rute, dan nama target `make` di dokumen dicocokkan dengan kode/`Makefile`/`.env.example` (daftar cek di entri HO); `make check` tetap hijau (tidak ada kode berubah). Langkah MySQL dan firewall tidak dijalankan di mesin pengembang; tulis sebagai "belum diuji di server" di HO.
- File boleh diubah: `docs/DEPLOYMENT.md` (baru), `docs/HANDOFF.md` (entri HO), status OP-02 di `docs/TODO.md` bagian E. Komentar `.env.example` hanya bila ada rujukan yang salah.
- Di luar scope: kode Go, `Makefile`, unit systemd, skrip rilis (OP-07), skrip backup (OP-03), keputusan `TRUST_PROXY` (OP-07), HTTPS.

#### OP-03 Backup
- [ ] `mysqldump --single-transaction` tiap 10 menit saat ujian (systemd timer), rotasi 24 jam, salin ke media kedua
- [ ] Latihan restore ke DB uji; catat lama pemulihan di HANDOFF
- Rincian (G-093):
  1. `deploy/cbt-backup.sh` (bash, `set -euo pipefail`, `umask 077`). Variabel dengan bawaan: `CBT_BACKUP_DB=cbt_sekolah_go`, `CBT_BACKUP_CNF=/etc/cbt-go/backup.cnf`, `CBT_BACKUP_DIR=/var/backups/cbt-go`, `CBT_BACKUP_SALINAN=` (kosong), `CBT_BACKUP_RETENSI_MENIT=1440`. Kredensial hanya lewat `mysqldump --defaults-extra-file="$CBT_BACKUP_CNF"` (bukan argumen/env); berkas cnf wajib ada dan tidak boleh terbaca grup/lain (cek mode, tolak bila longgar).
  2. Dump: `mysqldump --single-transaction --quick --no-tablespaces --skip-triggers --set-gtid-purged=OFF --default-character-set=utf8mb4 "$DB"` (satu DB tanpa `--databases`, jadi tanpa `CREATE DATABASE`/`USE` dan bisa dipulihkan ke nama DB lain), di-pipe ke `gzip` ke `<dir>/.<nama>.part`. Nama `cbt_sekolah_go-YYYYMMDD-HHMMSS.sql.gz` (waktu lokal). Berkas sah bila pipeline sukses, `gzip -t` lolos, dan baris terakhir isi = `-- Dump completed ...`; baru lalu `mv` atomik ke nama akhir. Gagal = hapus `.part`, pesan ke stderr, keluar 1, berkas lama TIDAK dirotasi.
  3. Rotasi sesudah sukses saja: hapus `cbt_sekolah_go-*.sql.gz` (pola ketat, `-maxdepth 1 -type f`) lebih tua dari retensi di folder utama dan folder salinan. Tidak pernah menghapus berkas di luar pola.
  4. Salinan: `CBT_BACKUP_SALINAN` kosong = peringatan ke stderr, keluar 0. Terisi tetapi bukan direktori yang bisa ditulis (USB belum dipasang) = berkas utama tetap disimpan, pesan galat, keluar 2. Salin ke `.part` lalu `mv` di folder salinan. Disarankan titik pasang media kedua (disk kedua/USB) dan dicek `mountpoint -q` bila ditandai `CBT_BACKUP_WAJIB_MOUNT=1` (bawaan 1 bila salinan terisi; 0 hanya untuk tes).
  5. `deploy/cbt-restore.sh <berkas.sql.gz> <db-tujuan>`: hanya memulihkan ke DB yang belum ada atau kosong (0 tabel), menolak selain itu; kredensial `--defaults-extra-file` (`CBT_RESTORE_CNF`, bawaan `/etc/cbt-go/restore.cnf`; operator boleh memakai `sudo` + socket root dengan `CBT_RESTORE_CNF=` kosong). `gzip -t` dulu, `CREATE DATABASE IF NOT EXISTS ... utf8mb4_unicode_ci`, `gunzip -c | mysql`, lalu cetak jumlah baris per tabel (`COUNT(*)`) dan lama pemulihan dalam detik. Nama DB divalidasi `^[A-Za-z0-9_]+$`.
  6. `deploy/cbt-backup.service` (`Type=oneshot`, `User=`/`Group=cbt-backup`, `EnvironmentFile=-/etc/cbt-go/backup.env`, `ExecStart=/opt/cbt-go/cbt-backup.sh`, `Nice=10`, `IOSchedulingClass=idle`, pengerasan `NoNewPrivileges`, `ProtectSystem=strict` + `ReadWritePaths=/var/backups/cbt-go` dan folder salinan lewat drop-in yang dijelaskan di DEPLOYMENT, `ProtectHome=yes`, `PrivateTmp=yes`) dan `deploy/cbt-backup.timer` (`OnCalendar=*:0/10`, `AccuracySec=30s`, `Persistent=false`). Timer aktif sepanjang hari (dump kecil), operator boleh `disable` di luar masa ujian. `deploy/backup.env.example` memuat semua variabel di butir 1.
  7. User DB `cbt_backup@127.0.0.1` hanya `SELECT` pada `cbt_sekolah_go.*` (cukup karena `--single-transaction` tanpa LOCK TABLES, `--no-tablespaces` tanpa PROCESS, `--skip-triggers` karena skema tanpa trigger/view/routine/event). Bukti wajib: dump sukses dengan user hanya-SELECT. Bila migrasi kelak menambah trigger/view, item itu wajib memperbarui grant dan opsi dump.
  8. `docs/DEPLOYMENT.md` bagian baru "Backup terjadwal" (sesudah layanan): user sistem `cbt-backup`, folder `/var/backups/cbt-go` 0700, `/etc/cbt-go/backup.cnf` 0600 milik `cbt-backup` (diisi lewat `sudoedit`, contoh isi `[client]` tanpa sandi nyata), user DB + `SHOW GRANTS`, media kedua (format, `/etc/fstab` dengan `nofail`, izin, drop-in `ReadWritePaths`), pasang unit + timer, `systemctl list-timers`, `journalctl -u cbt-backup`, cek berkas terbaru. Bagian "Pulihkan dan latihan restore": latihan rutin ke `cbt_latihan_pulih` + bandingkan jumlah baris + hapus DB latihan; pemulihan produksi (hentikan `cbt-go`, backup manual sekali `sudo systemctl start cbt-backup`, `DROP`+`CREATE` DB lewat `sudo mysql` interaktif, `cbt-restore.sh` ke DB yang kini kosong, nyalakan, `/healthz`, login). Bagian Rollback merujuk bagian ini; hapus butir backup dari "Belum tersedia". Semua perintah bisa disalin, termasuk `scp` skrip + unit ke `/tmp/cbt-go/` (izin eksekusi 0755 milik root, bukan milik `cbt-backup`).
- Tes wajib (gagal dulu): `deploy/backup_test.go` (`package deploy_test`, memakai `testdb.BaruDSN`; tanpa `mysqldump`/`mysql`/`bash` = skip, kecuali `CBT_WAJIB_DB=1` = gagal). Kasus: (a) siklus isi DB -> `cbt-backup.sh` dengan user MySQL sementara hanya-SELECT (nama acak, `DROP USER` di cleanup) -> `cbt-restore.sh` ke `cbt_test_*` baru -> jumlah baris dan `CHECKSUM TABLE` tiap tabel sama; (b) cnf mode 0644 ditolak, tanpa berkas dibuat; (c) DB sumber tidak ada -> keluar 1, tidak ada `.part`/berkas sah tertinggal, dan berkas lama tidak terhapus; (d) rotasi menghapus berkas berpola lebih tua dari retensi (mtime diatur `os.Chtimes`) dan membiarkan berkas di luar pola; (e) salinan ke folder sementara (`CBT_BACKUP_WAJIB_MOUNT=0`) berisi berkas identik; salinan ke path tidak ada -> keluar 2 dan berkas utama ada; (f) restore ke DB yang sudah bertabel ditolak dan DB itu tidak berubah. Semua DB uji `cbt_test_*` dan dibersihkan.
- Bukti lain: `CBT_WAJIB_DB=1 make check`; `bash -n` kedua skrip; `shellcheck` bila terpasang (bila tidak, catat); `systemd-analyze verify deploy/cbt-backup.service deploy/cbt-backup.timer` (peringatan path `/opt` tidak ada di mesin pengembang boleh, catat apa adanya). Latihan restore: backup DB pengembangan `cbt_go` -> restore ke `cbt_test_pulih_<rand>` -> bandingkan jumlah baris -> catat ukuran berkas, lama backup, dan lama pemulihan di HANDOFF -> hapus DB latihan. Volume produksi belum terukur: ulangi latihan di server saat gladi (QA-06).
- File boleh diubah: `deploy/cbt-backup.sh`, `deploy/cbt-restore.sh`, `deploy/cbt-backup.service`, `deploy/cbt-backup.timer`, `deploy/backup.env.example`, `deploy/backup_test.go` (semua baru), `docs/DEPLOYMENT.md`, `docs/HANDOFF.md`, status OP-03 di `docs/TODO.md` bagian E.
- Di luar scope: backup/restore lewat UI (OP-04), binlog/point-in-time recovery, enkripsi berkas backup, backup ke jaringan/cloud, kode Go aplikasi, `Makefile`, `deploy/cbt-go.service`, panduan hari H (OP-06).

#### OP-05 Jaringan (owner)
- [ ] Dari tiap area router: `/healthz` dan login akun uji dari HP; client isolation mati ke server; DHCP > 450; WS tidak putus lewat router berantai. Catat per area

#### OP-06 Panduan hari H
- [ ] Ceklis H-1 (backup, token, cetak kartu), H (urutan nyala server, monitor), gangguan (listrik, WiFi, server mati) dan cadangan (soal cetak)

#### OP-07 Rilis
- [x] `make release` membuat binary statis + checksum; unit systemd `Restart=always`, `TZ=Asia/Jakarta`, user non-root
- [x] `.env.example` memuat semua variabel config dengan komentar (HO-178)
- [x] `TRUST_PROXY` dibaca config tetapi tidak dipakai kode: putuskan hapus atau implementasi (HO-178). Diputuskan G-092: hapus
- Rincian (G-092):
  1. Versi: `var versi = "dev"` di `cmd/server`, diisi `-ldflags "-X main.versi=$(VERSI)"`. Subperintah `cbt-go versi` mencetak versi lalu keluar 0 tanpa membaca config/DB. Log `server mulai` memuat atribut `versi`.
  2. `make release`: `VERSI ?= $(shell git describe --tags --always --dirty)`; `CGO_ENABLED=0 GOOS=linux GOARCH=amd64`, `-trimpath -ldflags "-s -w -X main.versi=$(VERSI)"`; keluaran `dist/cbt-go-$(VERSI)-linux-amd64` + `dist/SHA256SUMS` (format `sha256sum`). `dist/` masuk `.gitignore`. Target `build` tetap ada dan ikut mengisi versi.
  3. `deploy/cbt-go.service`: `User=`/`Group=cbt-go`, `WorkingDirectory=/opt/cbt-go`, `EnvironmentFile=/opt/cbt-go/.env`, `Environment=TZ=Asia/Jakarta`, `ExecStart=/opt/cbt-go/cbt-go`, `Restart=always`, `RestartSec=2`, `After=`/`Wants=mysql.service network-online.target`, `TimeoutStopSec=20` (> shutdown 15 detik di `main.go`), `LimitNOFILE=65536` (450 WS + DB), pengerasan dasar (`NoNewPrivileges=yes`, `ProtectSystem=strict`, `ProtectHome=yes`, `PrivateTmp=yes`). Komentar di unit: cara pasang, dan bahwa nilai `.env` berkutip tunggal dibaca benar oleh `EnvironmentFile` (tanpa ekspansi `%`).
  4. Hapus `TRUST_PROXY`: field `Config.TrustProxy`, pembacaan di `config.Load`, baris di `.env.example` (dua tempat), baris tabel dan paragraf di `docs/DEPLOYMENT.md`. Variabel lama yang masih ada di `.env` server diabaikan (bukan galat).
  5. `docs/DEPLOYMENT.md`: bagian 4 pakai `make release` + `sha256sum -c` di server; bagian baru "Jalankan sebagai layanan" (`install` unit ke `/etc/systemd/system/`, `daemon-reload`, `enable --now`, `systemctl status`, `journalctl -u cbt-go -f`); bagian 6 dan 9 tetap pakai pola `sudo -u cbt-go sh -c` untuk `admin buat`; rollback bagian 8 = ganti symlink + `systemctl restart cbt-go` + cek `./cbt-go versi`; hapus OP-07 dari "Belum tersedia".
- Tes wajib (gagal dulu): `internal/config` tes `TRUST_PROXY=bukan-bool` tidak membuat `Load` gagal (bukti diabaikan) dan tes default yang menyebut `TrustProxy` disesuaikan; `cmd/server` tes subperintah `versi` (fungsi murni yang menulis ke `io.Writer`, tanpa env DB).
- Bukti lain: `make release VERSI=uji-1` lalu `cd dist && sha256sum -c SHA256SUMS`; `file dist/cbt-go-uji-1-linux-amd64` menyebut statically linked; `./dist/cbt-go-uji-1-linux-amd64 versi` mencetak `uji-1`; `systemd-analyze verify deploy/cbt-go.service` tanpa galat (peringatan karena `/opt/cbt-go/cbt-go` tidak ada di mesin pengembang boleh, catat apa adanya); `CBT_WAJIB_DB=1 make check`.
- File boleh diubah: `Makefile`, `.gitignore`, `cmd/server/main.go`, `cmd/server/main_test.go` (atau `versi_test.go` baru), `internal/config/config.go`, `internal/config/config_test.go`, `.env.example`, `deploy/cbt-go.service` (baru), `docs/DEPLOYMENT.md`, `docs/HANDOFF.md`, status OP-07 di `docs/TODO.md` bagian E.
- Di luar scope: HTTPS/reverse proxy, backup (OP-03), panduan hari H (OP-06), paket .deb, CI rilis, tag git (owner).

---

### 15. QA dan kapasitas (Gate G1-G3)
| ID | Tugas | Eks | Dep | Pri | Rujukan |
|---|---|---|---|---|---|
| [ ] QA-01 | Alat uji beban `tools/loadtest` (pola polling G-066: sinkron 5 dtk + detak 15 dtk per siswa, monitor 2 dtk) | Cl | JW-02, RT-02, SE-09 | P0 | – |
| [ ] QA-02 | Uji beban lewat LAN (E3.1) | U+Cl | QA-01, OP-05 | P0 | – |
| [ ] QA-03 | Uji gangguan (E3.2) | U+Cl | QA-02 | P0 | – |
| [ ] QA-04 | Suite E2E Playwright penuh | Cl | UI-03, NL-02, PW-02 | P0 | – |
| [ ] QA-05 | Review keamanan menyeluruh (Gate G1) | Cl | AC-06, RT-02, JW-05 | P0 | – |
| [ ] QA-06 | Gladi kelas, angkatan, keputusan jalan (E3.3-E3.5) | U | QA-03, QA-04, QA-05, AC-07 | P0 | – |

#### QA-01 Loadtest
- [ ] Data sintetis (bukan siswa asli): 500 siswa, 1 ujian 40 soal
- [ ] Skenario per klien: login, mulai, muat soal, WS, sinkron tiap 5 detik, pelanggaran acak, selesai
- [ ] Keluaran: p50/p95/p99 per endpoint, error rate, jumlah jawaban ber-ACK vs di DB

#### QA-02 Beban LAN
- Terima: p95 sinkron < 500 ms, error < 1%, 0 jawaban hilang, dari mesin LAIN lewat router sekolah

#### QA-03 Gangguan
- [ ] Matikan WiFi satu area, restart server di tengah ujian, tutup-buka browser, ganti perangkat
- Terima: jawaban ber-ACK utuh, timer tidak reset, sesi tidak terkunci keliru

#### QA-04 E2E
- [ ] Alur: admin buat kelas/siswa/ujian/soal → siswa login → ujian → selesai → nilai muncul di rekap → ekspor
- [ ] Alur pelanggaran sampai terkunci → buka kunci → lanjut
- [ ] Jalan paralel `--workers`, data diisolasi per worker

#### QA-05 Keamanan
- [ ] Otorisasi tiap rute (tabel peran × rute), IDOR, upload, CSRF, rate limit, kunci tidak bocor ke klien, header keamanan, `govulncheck`
- Terima: tanpa BLOCKER/MAJOR terbuka

#### QA-06 Gladi (owner)
- [ ] Satu kelas (HP Exambro + laptop SEB), ujian bukan penentu nilai
- [ ] Satu angkatan, cadangan soal cetak siap
- [ ] Keputusan jalan/tidak tertulis di DECISION

---

## F. Pemetaan ID lama
| Paket eksekusi (`eksekusi/03-TODO.md`) | ROADMAP | TODO ini |
|---|---|---|
| E0.1 | – | OP-01 |
| E0.2 | – | PL-09, PL-10 |
| E1.1 | F4.1 | AC-01 |
| E1.2 | F4.2 | RT-02, RT-04 |
| E1.3 | F4.3 | AC-02, AC-03 |
| E1.4 | F4.4 | AC-04, AC-05, AC-07 |
| E1.5 | F1.3 | AU-07 |
| E1.6 | F3.2 | JW-03 |
| E1.7 | F2.4 | BS-07 |
| E1.8 | Gate G1 | QA-05 |
| E2.1-E2.3 | – | OP-05 |
| E2.2 | F5.3 | OP-02, OP-07 |
| E2.4 | F1.5 | AU-08 |
| E2.5 | F5.2 | OP-03 |
| E3.1 | – | QA-01, QA-02 |
| E3.2 | – | QA-03 |
| E3.3-E3.5 | – | QA-06 |

## G. Urutan kritis P0 (riwayat)
Urutan awal di bawah sudah dijalankan sampai PW-01. Urutan aktif ada di bagian C.

GV-01..05 → kontrak Claude (PL-06, AU-01, SE-01, BS-01, JW-01, RT-01) → PL-09, PL-11, PL-05, PL-07, PL-12 → AU-02, AU-03 → MS-08, AU-05, MS-01..03, MS-06, UJ-01, UJ-02, UJ-06 → BS-02, BS-03, BS-10, NL-01 → SE-02..05, SE-08..10, JW-02..05, NL-02 → AU-06, AU-07, AU-12, AC-01, AC-02, RT-02..05 → UI-02, UI-03, UI-04, UI-06..08, AC-03..06, PW-01, PW-02, BS-07, NL-04 → LP-01, LP-02 → OP + QA.
