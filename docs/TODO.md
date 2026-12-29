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
- Eks: **Cl** Claude (eksekutor kode sejak G-078), **U** User/owner. **G** Gemini dan **C** Codex hanya muncul di item lama yang sudah selesai (riwayat).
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
| GV-06 | Rumus nilai akhir resmi. Rekap/ekspor/KKM memakai total poin / poin maksimal × 100 (PRD §5, `penilaian/skor.go:81`), leger memakai rata-rata PG, menjodohkan, essay / 3 (`laporan/leger_ujian.go:247`). Contoh: poin maks 60/20/20, siswa 54/10/10 → rekap 74, leger 63,3 | NL-06, LP-05 | [ ] |
| GV-07 | Nasib `benar_salah` dan `essay_ketik` di v1: (a) lengkapi layar siswa (benar/salah + BS-17), atau (b) sembunyikan dari bank dan tolak masuk ujian. Penjaga sementara BS-18 tetap dikerjakan dulu | BS-18 lanjutan, BS-17 | [x] G-149 (a) |
| GV-08 | Model pengawas ruang: (a) guru yang ditugaskan di matriks pengawas mendapat akses monitor ruangnya pada slot itu, (b) peran pengawas tersendiri (PW-03, B5), atau (c) tetap akun admin bersama | PW-09 | [ ] |
| GV-09 | Apakah soal yang belum lolos verifikasi boleh dimulai siswa? Sekarang hanya peringatan (`ujian/kesiapan.go:83`) | UJ-13 | [ ] |
| GV-10 | Mode `BUKTI_APLIKASI` untuk produksi (`wajib`/`ua`/`bebas`); dev kini `bebas` (G-142) | AC-07, QA-06 | [ ] |
| GV-11 | Izin commit bertahap untuk perubahan yang belum di-commit (124 berkas per 2026-12-29) dan izin menjalankan `govulncheck` (mengirim daftar dependensi ke vuln.go.dev) | OP-09, QA-05 | [~] 2026-12-29: lepas 5 berkas `data/unggahan/` disetujui; `govulncheck` belum diizinkan (QA-05 tetap menunggu) |
| GV-12 | Boleh ada tombol "bentuk nomor peserta" dari format yang diisi panitia (tetap aksi panitia, bukan migrasi; lihat G-146), atau isi hanya lewat impor/ubah? | MS-10 bagian isi massal | [ ] |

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
Disusun ulang dari analisis kematangan 2026-12-29 (HO-394; rincian item baru di bagian E "Temuan analisis kematangan"). Fase dikerjakan berurutan; di dalam fase, urut nomor. Item yang menunggu keputusan owner (bagian B) dilewati dulu, lalu dikerjakan begitu keputusannya ada.

| No | Fase | ID | Eks | Status | Catatan |
|---|---|---|---|---|---|
| 1 | F0 Amankan pekerjaan | OP-08 catat pekerjaan tanpa HO + `.gitignore` `data/unggahan/` | Cl | menunggu review | HO-395..HO-400; review ikut QA-07 |
| 2 | F0 Amankan pekerjaan | QA-07 review tumpukan `[r]` (30 item) dan perubahan belum di-commit | Cl | selesai | HO-401: kelompok 1-5 LULUS (1 MAJOR diperbaiki, 1 ke NL-06); HO-402: kelompok 6 (EB) LULUS; HO-403: kelompok 7 LULUS kecuali BS-08/09 (ke BS-18), 1 MAJOR diperbaiki |
| 6 | F1 Pemblokir hari H | NL-06 satu rumus nilai akhir | Cl | perlu rinci | T1; butuh GV-06 |
| 7 | F1 Pemblokir hari H | UI-17 pengingat panitia kembali di beranda admin + lencana sidebar | Cl | rinci siap | Regresi desain ulang G-147 |
| 8 | F2 Alur peran | UJ-11 pemberitahuan revisi dan tenggat untuk guru | Cl | rinci siap | T3 |
| 9 | F2 Alur peran | UI-12 menu guru jadi 5 | Cl | perlu rinci | T4, G-144 H |
| 10 | F2 Alur peran | LP-05 hasil per kelas, PG/jodoh/essay terpisah | Cl | perlu rinci | Sesudah NL-06 dan UI-12 |
| 11 | F2 Alur peran | PW-09 monitor per ruang dan slot untuk pengawas | Cl | perlu rinci | T2; butuh GV-08 |
| 12 | F2 Alur peran | PW-10 berkas hari H per ruang, lalu PW-05 potongan PIN | Cl | rinci siap | S2 |
| 13 | F2 Alur peran | UJ-12 tambah ujian satu alur (kelas peserta di form) | Cl | rinci siap | S1 |
| 14 | F2 Alur peran | UI-18 istilah seragam + menu admin dirapikan | Cl | rinci siap | S3, T4 sisi admin |
| 15 | F2 Alur peran | AU-16 siswa keluar otomatis sesudah jawaban terkirim | Cl | rinci siap | S5 |
| 16 | F2 Alur peran | UJ-13 verifikasi menahan mulai | Cl | belum | S4; hanya bila GV-09 = ya |
| 17 | F3 Dokumen dan kualitas | OP-06 panduan hari H diperbarui ke alur sekarang | Cl | perlu rinci | Isi lama basi: NIS, kartu login, Exambro (HO-280, HO-291) |
| 18 | F3 Dokumen dan kualitas | OP-10 panduan singkat panitia dan guru | Cl | rinci siap | Sesudah F2 agar tangkapan layar tidak basi |
| 19 | F3 Dokumen dan kualitas | UI-05 audit aksesibilitas (+ target sentuh layar staf di HP) | Cl | perlu rinci | Tombol staf 36/32 px vs NFR-10 44 px |
| 20 | F4 Gerbang produksi | OP-01 memtest, OP-05 jaringan per area | U | belum | Owner; boleh paralel kapan saja |
| 21 | F4 Gerbang produksi | QA-01 alat uji beban | Cl | perlu rinci | |
| 22 | F4 Gerbang produksi | QA-05 review keamanan menyeluruh (+ `govulncheck`, risiko PIN mapel bersama) | Cl | belum | `govulncheck` butuh GV-11 |
| 23 | F4 Gerbang produksi | QA-04 suite E2E Playwright (+ tes antrean offline dan sinkron `ujian.js`) | Cl | perlu rinci | |
| 24 | F4 Gerbang produksi | QA-02 beban LAN, QA-03 gangguan | U+Cl | belum | Butuh OP-05 |
| 25 | F4 Gerbang produksi | AC-07 uji perangkat nyata (+ EB-05), QA-06 gladi | U | belum | Butuh GV-10; keputusan jalan/tidak |
| 26 | F4 Gerbang produksi | DB-07 bekukan migrasi 00001 | Cl | belum | Sesudah dipasang di server pertama |

Sesudah P0, putaran kedua dengan urutan tabel yang sama (P1): `pengguna` AU-10; `siswa` MS-04; `ujian` UJ-03; `soal` BS-04, BS-05, BS-06b; `sesi_ujian` SE-07; `jawaban` UI-09; `buka_kunci` PW-04; `log_aktivitas` LP-04; `pengaturan` MS-09b logo; laporan LP-03; pemasangan OP-04; lintas UI-05, UI-00b. P2 (hanya bila dicentang owner): MS-07, BS-08, BS-09, UJ-05, NL-03, PW-03.

Selesai terakhir: uji live PR #7 + 4 perbaikan (HO-408), OP-09 commit bertahap + lepas unggahan uji (HO-407), BS-18 layar siswa benar/salah + essay ketik (HO-406, G-149), MS-10 nomor peserta kosong (HO-404, review HO-405, G-148), OP-03 + OP-04 (HO-277, G-109, review HO-284), LP-04 (HO-253), OP-07 (HO-251), OP-02 (HO-247), LP-02 (HO-243), G-103 paritas CBT-Sekolah + UI-11b..h (HO-266 s.d. HO-283, review HO-284), LP-01 rekap nilai (HO-240, review HO-241), AC-06 layar penuh laptop (HO-238, review HO-239), AC-04 + AC-05 pemicu fokus dan input (HO-236, review HO-237), AC-03 klien lapor pelanggaran (HO-234, review HO-235), NL-04a/b/c nilai essay (HO-228 s.d. HO-233), UJ-01b + UJ-02b (HO-202, review HO-203), MS-05 (HO-200, review HO-201), MS-09 (HO-198, review HO-199), MS-03b (HO-195), MS-08b (HO-189), MS-06 (HO-184), PW-02 (HO-179), PW-01 (HO-174, `13308ef`), AU-13 (HO-168), RT-02 (HO-166), UI-03 + UI-04 + UI-07 (HO-163).

Riwayat antrean lama (sampai HO-098) ada di git history file ini.

---

## D. Indeks
Kolom Rujukan di bagian E: tiket arsip (item lama), keputusan, dan nomor HANDOFF. Detail tiap item ada di bagian E.

| Komponen | Item |
|---|---|
| 0 Platform | PL-01..PL-12 |
| 1 Database | DB-01..DB-07 |
| 2 Auth | AU-01..AU-13 |
| 3 Master | MS-01..MS-09 |
| 4 Bank soal | BS-01..BS-10 |
| 5 Ujian | UJ-01..UJ-06 |
| 6 Sesi | SE-01..SE-10 |
| 7 Jawaban | JW-01..JW-05 |
| 8 Penilaian | NL-01..NL-04 |
| 9 Anti-cheat | AC-00..AC-07 |
| 10 Realtime | RT-01..RT-05 |
| 11 Monitor | PW-01..PW-04 |
| 12 Antarmuka | UI-00..UI-09 |
| 13 Laporan | LP-01..LP-04 |
| 14 Operasional | OP-01..OP-07 |
| 15 QA | QA-01..QA-06 |

---

## E. Detail per komponen

### Permintaan owner di luar antrean
| ID | Tugas | Eks | Dep | Pri | Rujukan |
|---|---|---|---|---|---|
| [x] UI-REF | Portal, login, dasbor dan navigasi staf responsif [UI] | Cx | – | – | HO-334, HO-335 |
| [x] SE-11 | Ujian tanpa soal tidak bisa dimulai [DB] | Cl | SE-02 | P0 | G-122, HO-341 |
| [x] UJ-07 | Jadwal ujian hanya admin [UI] [DB] | Cl | UJ-01 | P0 | G-122, HO-341 |
| [x] RU-01 | Ruang ujian + penempatan siswa campur jenjang [UI] [DB] | Cl | MS-02 | P0 | G-122, HO-341 |
| [x] UJ-08 | Cek kesiapan ujian sebelum hari H [UI] [DB] | Cl | UJ-07, RU-01 | P0 | G-122, HO-341 |
| [x] PW-04b | Berita acara per ruang [UI] [DB] | Cl | RU-01 | P1 | G-122, HO-341 (berita acara per ujian/kelas sudah ada di `laporan.BeritaAcara`) |
| [x] UJ-09 | Verifikasi soal panitia: ajukan, lolos/revisi, tenggat, target (B) [UI] [DB] | Cl | UJ-07 | P0 | G-144, HO-386 |
| [x] UJ-10 | Jadwal ujian sekaligus untuk satu periode (A) [UI] [DB] | Cl | UJ-09 | P0 | G-144, HO-387 |
| [ ] UI-12 | Menu guru jadi 5: Beranda, Isi soal, Pantau ujian, Hasil, Ekspor (H) [UI] | Cl | UJ-09 | P0 | G-144 |
| [r] LP-05a | Nomor peserta manual di Data Siswa, Monitor, rekap dan ekspor hasil [UI] [DB] | Cx | – | P0 | G-145, HO-391 |
| [r] LP-05b | Nomor peserta menggantikan NIS di login, data siswa, impor, pemantauan dan laporan [UI] [DB] ⚡ | Cx | LP-05a | P0 | G-146, HO-392 |
| [ ] LP-05 | Hasil per kelas dan nomor peserta, PG/jodoh/essay terpisah, essay diisi di tabel (F) [UI] [DB] | Cl | UI-12 | P0 | G-144 |
| [x] UI-13 | Pilihan "tanpa huruf ABCD" di layar siswa, nomor navigasi tetap (D) [UI] [DB] | Cl | – | P1 | G-144, HO-388 |
| [r] UI-16 | Semua menu web, progres kelas dan data sekolah langsung [UI] [DB] | Cx | UI-15 | P0 | HO-390 |
| [r] UI-15 | Beranda admin: data langsung (segar 10/60 dtk, status gagal), ujian hari ini, perlu tindakan ringkas, pekan ini, tanpa kartu [UI] | Cl | – | P0 | HO-389 |
| [ ] PW-05 | Potongan PIN per ruang per jam ujian untuk map ruang (E) [UI] | Cl | RU-01 | P1 | G-144 |
| [x] EB-00 | Toolchain Android + keystore | Cl | – | P1 | G-123, HO-344 |
| [x] EB-01 | Kerangka APK pembungkus WebView | Cl | EB-00 | P1 | G-123, HO-344, review HO-402 |
| [x] EB-02 | Penguncian kiosk di APK | Cl | EB-01 | P1 | G-123, HO-345, HO-346, HO-349, review HO-402 |
| [~] EB-03 | Pengenalan APK di server + gerbang layar penuh [UI] | Cl | EB-01 | P1 | G-123; 3 dari 4 subtugas ada di dfd9ec1 (HO-402), sisa label monitor |
| [x] EB-04 | Distribusi APK dari server [UI] | Cl | EB-02, EB-03 | P1 | G-123, G-128, HO-351, review HO-402 |
| [ ] EB-05 | Uji emulator + HP nyata | Cl+U | EB-04 | P1 | G-123, AC-07 |
| [x] EB-06 | Lepas sematan = ujian langsung dikunci | Cl | EB-02 | P1 | G-124, HO-346, HO-349, review HO-402 |
| [x] EB-07 | Bukti APK asli (key attestation) + tolak root/emulator/APK diubah | Cl | EB-03 | P1 | G-124, G-127, HO-350, review HO-402 |
| [x] EB-08 | Deteksi alat bantu curang (overlay, layar terbagi, aksesibilitas, cermin layar, opsi pengembang) | Cl | EB-02 | P1 | G-124, review ringkas HO-403 |
| [ ] EB-09 | Foto berkala kamera terbuka + monitor pengawas [UI] | Cl | EB-02 | P1 | G-124 |
| [x] EB-10 | Alamat khusus laptop sekolah (`ADDR_LAPTOP`) | Cl | EB-07 | P1 | G-135, HO-370, review HO-402 |

#### UI-REF Tampilan ringan
- [x] Hapus garis bawah judul kartu tautan dan uji navigasi keyboard.
- [x] Perjelas jalur siswa, akses tema dan kontrol login.
- [x] Filter menu lokal sesuai peran, perbaiki fokus dan tampilan kartu ringkasan.
- [x] Tes wajib navigasi keyboard, hasil kosong, login gagal, pemulihan, 360/1280 px dan kedua tema.
- File boleh diubah di web/static (css/app.css, js/sidebar.js), web/templates (halaman landing, login, siswa-login, partial bar-publik, header, sidebar), scripts/audit-ui/navigasi.js serta catatan TODO dan HANDOFF.
- Di luar lingkup meliputi sesi ujian, kontrak, data, dan otorisasi.

#### SE-11 Ujian tanpa soal
- [x] Tes regresi `TestMulai_TanpaSoal` gagal dulu (sesi terbuat), lalu `Mulai` cek `EXISTS soal` sesudah cek jadwal
- [x] Halaman siswa 409 "Soal ujian ini belum siap. Beri tahu pengawas ruangan."; fixture tes sesi diberi satu soal bawaan
- File: `internal/sesi/{layanan,mulai}.go`, tes sesi/laporan/halaman terkait.

#### UJ-07 Jadwal hanya admin
- [x] Domain: `Buat`, `Ubah`, `Hapus`, `AturKelas`, `AturToken`, `Jadwalkan`/`BatalkanSusulan` menolak guru (403, `akses.WajibAdmin`)
- [x] Halaman guru: daftar ujian mapel yang diampu tanpa tombol buat/ubah/hapus, tab Kelas/Token, dialog jadwal; halaman susulan baca saja
- [x] Tes domain dan halaman; tes lama yang memakai guru sebagai pembuat ujian dialihkan ke admin

#### RU-01 Ruang dan penempatan
- [x] Migrasi 00016 `ruang`, `penempatan_ruang` (+ referensi pemulihan); domain CRUD ruang, penempatan otomatis campur jenjang, pindah/tukar kursi
- [x] Halaman `/admin/ruang`: daftar ruang, denah bangku per ruang, siswa belum ditempatkan, cetak daftar peserta ruang
- [x] Tes: algoritma (7/8/9 seimbang, dua jenjang, satu jenjang dominan, kapasitas kurang), penempatan ulang saat sesi berjalan ditolak, audit, halaman

#### UJ-08 Cek kesiapan
- [x] Halaman `/admin/kesiapan`: per ujian yang belum selesai cek soal, rombel, PIN mapel per jenjang, jadwal bentrok rombel, pengampu; ringkasan ruang dan kursi

#### UJ-09 Verifikasi soal panitia (G-144)
- [x] Migrasi 00019: `ujian.status_soal`, `catatan_soal`, `tenggat_soal`, `target_pg/jodoh/essay`
- [x] Domain `ujian`: `AjukanSoal`, `TarikPengajuan`, `LoloskanSoal`, `MintaRevisi`, `AturSoalMassal`, `DaftarVerifikasi`, `HitungSoal`; audit `ujian.*_soal`
- [x] Kunci di `bank.kunciUjianDanCekBerjalan`: guru ditolak saat diajukan/lolos/lewat tenggat (`ErrSoalDiajukan`, `ErrSoalLolos`, `ErrTenggatSoal`), admin bebas
- [x] Halaman soal: kotak status, tenggat, jumlah vs target, tombol ajukan/tarik/loloskan/minta revisi; tombol ubah disembunyikan saat terkunci
- [x] Papan `/admin/verifikasi-soal`: saring status, tabel isi soal vs target, loloskan, dialog revisi, atur tenggat/target massal; menu admin "Verifikasi soal"
- [x] Cek kesiapan: peringatan `belum_lolos`

#### UJ-10 Jadwal ujian sekaligus (G-144 A)
- [x] `/admin/ujian/jadwal`: tempel tabel (Tanggal, Jam mulai, Jam selesai, Mapel, Jenjang, Durasi opsional) dari spreadsheet; pemisah tab, titik koma, atau koma
- [x] Periksa dulu: galat per baris, rencana per jenjang (semua kelas jenjang yang punya siswa aktif), tandai yang sudah ada; simpan semua dalam satu transaksi beserta target dan tenggat
- [ ] Format contoh owner (menyusul)

#### UI-13 Pilihan tanpa huruf (G-144 D)
- [x] Migrasi 00020 `ujian.huruf_opsi` (bawaan TRUE untuk ujian lama); centang "Tampilkan huruf A, B, C, D" di form ujian, ujian baru dan jadwal sekaligus tanpa huruf
- [x] `sesi.TanpaHurufPG`: soal yang pilihan atau pertanyaannya menyebut huruf tetap berhuruf; `tanpa_huruf` di JSON soal sesi dan pratinjau
- [x] `ujian.js`: kotak penanda kosong, centang saat dipilih; nomor soal tetap

#### PW-04b Berita acara per ruang
- [x] Pilihan ruang di cetak berita acara dan daftar hadir; hitungan hadir/tidak hadir/selesai/terkunci per ruang; baris catatan pengawas
- [ ] Lanjutan (belum dirinci): berita acara per ruang per sesi waktu yang menggabungkan beberapa ujian jenjang berbeda di ruang yang sama

#### EB Aplikasi ujian Android (APK, pengganti Exambro)
Tujuan: APK milik sekolah yang membuka server cbt-go saja, terkunci selama ujian, dan dikenali server. Bukan aplikasi native penuh: seluruh UI tetap halaman web yang ada. Hanya Android; iOS di luar scope.

Keputusan owner 2026-12-17 (G-123):
1. HP **selalu wajib** APK sekolah: siswa HP tanpa penanda ditolak di halaman mulai ujian; laptop tidak terpengaruh
2. Keluar saat ujian berjalan hanya dengan PIN keluar yang diatur admin, dan dicatat sebagai pelanggaran; di luar ujian bebas
3. Alamat server bawaan ditanam saat build, bisa diubah di layar setup HP
4. Android minimum 7 (API 24)
5. Nama aplikasi dan ikon: nama sekolah + logo dari MS-09b (belum dikonfirmasi owner)

##### EB-00 Toolchain
- [x] Toolchain dipinjam dari `~/Projects/siata-mobile/.tooling` (JDK 17.0.21, platform 34-36, build-tools 36.0.0, Gradle 9.5, AGP 9.3.1, Kotlin 2.4.20 di cache) lewat `scripts/android-env.sh`; dicatat di `AGENTS.md` bagian Perintah
- [x] Keystore rilis RSA 4096 di `~/.config/cbt-go/rilis.jks` + `rilis.properties` (600, di luar repo; owner wajib mencadangkan); `.gitignore` menolak `*.jks`, `*.keystore`, `android/local.properties`, `android/**/build`
- Temuan: CPU mesin ini tanpa VT-x/AMD-V (`/dev/kvm` tidak ada), jadi emulator tidak bisa dipakai. EB-05 dialihkan: uji di HP nyata lewat `adb` (USB debugging), emulator hanya bila ada mesin lain

##### EB-01 Kerangka APK
- [x] Modul `android/` (Kotlin 2.4.20 eksplisit, AGP 9.3.1, Gradle wrapper 9.5, satu `MainActivity` berbasis `android.app.Activity`, tanpa dependensi runtime; hanya JUnit untuk tes)
- [x] Layar setup alamat server (`AlamatServer.normalisasi`: http/https, tanpa path/query/fragmen/userinfo, port 1-65535; disimpan di SharedPreferences). Pertama kali dibuka langsung ke alamat bawaan build; setup muncul bila bawaan tidak sah atau lewat "Ubah alamat server" di layar galat
- [x] WebView: JavaScript + DOM storage aktif, file/content access mati, debugging WebView hanya build debug, tanpa jembatan JS
- [x] UA = UA WebView bawaan + ` CBTGoUjian/<versiName>`
- [x] Layar galat koneksi bawaan app (Coba lagi, Ubah alamat server) untuk galat frame utama
- [x] `make apk` (tes unit + `lintRelease` + `assembleRelease`, verifikasi tanda tangan, SHA-256) menghasilkan `output/cbt-ujian-<versi>.apk`; `make apk-cek` untuk tes + lint debug. Nama, versi, dan alamat bawaan lewat `APK_NAMA`, `APK_VERSI`, `APK_KODE`, `APK_SERVER`
- Tes: `AlamatServerTest` (6 alamat sah, 13 ditolak).
- Catatan: tombol kembali Android 13+ lewat `OnBackInvokedCallback` (lint `GestureBackNavigation` menolak `onBackPressed` saja pada target 36). Peringatan lint tersisa: target/compile SDK 37 belum dipakai (platform 37 belum terpasang), `fullBackupContent` (tidak perlu karena `allowBackup=false`).
- Warna dari `token.css` (OKLCH dikonversi ke sRGB) untuk tema terang dan gelap; ikon vektor lembar jawaban + centang (adaptif di Android 8+).

##### EB-02 Penguncian
- [x] `FLAG_SECURE` selalu aktif sejak app dibuka (bukan hanya saat ujian), `FLAG_KEEP_SCREEN_ON` + bilah sistem disembunyikan saat kunci. Orientasi potret tidak dikunci (tidak menambah keamanan)
- [x] Lock task / screen pinning (`startLockTask`) saat halaman ujian aktif; lepas otomatis bila halaman meninggalkan `/siswa/sesi/{id}`. Sematan ditolak/dilepas = panel "Sematkan layar" menutup soal sampai disematkan lagi. Dialog sematan sistem menjeda deteksi halaman (`CBTGoUjianJeda`, maks 30 dtk); Home saat dialog tetap dihitung (`onStop`)
- [x] Tombol back diblokir saat ujian; navigasi dibatasi ke asal server (`AlamatServer.samaAsal`, termasuk redirect); popup/`window.open`, unduhan, pilih berkas, dan izin kamera/mikrofon ditolak; tekan lama mati dan papan klip dikosongkan saat kunci
- [x] Multi-window/picture-in-picture dimatikan (`resizeableActivity=false`; diabaikan Android 12+ layar besar, kehilangan fokus tetap dilaporkan)
- [x] Kehilangan fokus Activity (`onPause`/`onWindowFocusChanged`) dilaporkan lewat `CBTGoUjianLapor` ke `pemicu.laporAplikasi` (cooldown sama), jenis `pindah_tab`/`blur` yang ada
- [x] Jembatan JS sempit `CBTGoUjian.mulaiKunci()/selesaiKunci()/versi()`; `mulaiKunci` hanya berlaku bila URL aktif = halaman sesi di server yang sama. `ujian.js` melewati gerbang layar penuh bila `data-aplikasi`
- [x] Perbaikan EB-01: server tak terjangkau dulu layar putih >70 dtk; kini panel "Menghubungkan" lalu layar galat setelah 15 dtk; renderer WebView mati = Activity dibuat ulang
- [x] Keluar saat ujian: tombol kembali membuka dialog PIN di halaman ujian; `POST /api/sesi/{id}/keluar-aplikasi` (5 salah per siswa lalu 429 5 menit); berhasil = sesi `keluar_paksa` + log `sesi.keluar_aplikasi`, tanpa pelanggaran (G-125); PIN tidak disimpan di APK; PIN tampil di monitor
- Tes: rencana awal instrumentasi + emulator; diganti uji manual di HP nyata SM-N960F karena mesin tanpa KVM (HO-345: screencap 0 byte, URL luar ditolak). Tes instrumentasi tidak ada (HO-402).
- Batas teknis: tanpa mode device-owner, screen pinning bisa dilepas pengguna pada sebagian versi Android; pelepasan terdeteksi sebagai `blur`/`pindah_tab`, tidak dapat dicegah sepenuhnya.

##### EB-03 Server
- [x] `perangkat.Aplikasi(ua) string` (versi kosong = bukan APK) mengenali penanda `CBTGoUjian/`; tes tabel `aplikasi_test.go` (dfd9ec1)
- [x] Gerbang layar penuh dilewati bila halaman ditandai `data-aplikasi="1"` dan jembatan ada (dikerjakan di `ujian.js:8`, bukan `pelanggaran.js`) (kiosk native menggantikan Fullscreen API; di WebView `requestFullscreen` tidak berlaku tanpa `onShowCustomView`)
- [x] Siswa HP tanpa penanda ditolak di halaman mulai ujian (dan API mulai) dengan pesan + tautan unduh; laptop tidak terpengaruh. Klien dinilai dari UA server, bukan klaim klien (mode `BUKTI_APLIKASI=ua`, `halaman/siswa_ujian.go:157`)
- [ ] Monitor pengawas menampilkan "Aplikasi v<versi>" / "Browser" per sesi
- Batas: penanda UA bisa dipalsukan (lihat G-046); ini penghalang, bukan bukti. Penguat opsional (tanda tangan HMAC per perangkat) tidak dikerjakan di v1.

##### EB-04 Distribusi
- [x] Rute publik `GET /unduh/aplikasi` (halaman: versi, ukuran, SHA-256, langkah pasang "izinkan sumber tidak dikenal", Play Protect, alamat server dari Host) dan `GET /unduh/cbt-ujian.apk` (HO-351)
- [x] APK dibaca dari direktori data (`APK_DIR`, bawaan `data/apk/`), bukan di-embed ke binary; versi tertinggi `cbt-ujian-<versi>.apk` dipakai; tanpa berkas = halaman menyatakan belum tersedia
- [x] Versi minimum (`perangkat.VersiAPKMinimal` = 1.2.0) ditegakkan di gerbang ujian server: APK lama mendapat halaman "Perbarui aplikasi ujian" (G-128 menggantikan `/api/aplikasi/versi`: tidak perlu kode APK, berlaku juga untuk APK lama yang sudah terpasang)

##### EB-06 Lepas sematan
- [x] Jenis `lepas_sematan` di `sesi.JenisSah`; `Catat` langsung `keluar_paksa` untuk jenis ini tanpa menunggu batas; label "Lepas sematan layar" + filter di halaman pelanggaran
- [x] APK melapor `lepas_sematan` saat lock task hilang selama kunci (cek tiap 1 dtk; sematan yang belum pernah aktif tetap panel Sematkan)

##### EB-07 Bukti APK asli
- [x] Server memberi tantangan acak; APK membuat kunci Android Keystore dengan attestation atas tantangan itu; server memverifikasi rantai ke root Google, `attestationApplicationId` (paket + digest sertifikat rilis), verified boot. Lolos = sesi login ditandai aplikasi terverifikasi; penanda UA saja tidak cukup untuk HP (HO-350, G-127: `internal/perangkat/bukti.go`, `POST /api/aplikasi/{tantangan,bukti}`, migrasi 00017, `BuktiAplikasi.kt`, `bukti.js`)
- [x] Mode `BUKTI_APLIKASI=wajib` (bawaan): semua siswa wajib sesi terbukti di konfirmasi, mulai, halaman sesi, dan `/api/sesi/*`; `ua` = perilaku EB-03. Daftar cabut + akar Google tertanam, `make perbarui-bukti-aplikasi`
- [x] Pemeriksaan lokal (`PemeriksaanPerangkat.kt`, HO-347): su/Magisk/KernelSU (jalur `su`, paket di `<queries>`, `test-keys`), Xposed/LSPosed (paket + kelas `XposedBridge`), Frida (port 27042 + `/proc/self/maps`), emulator (ciri `Build`), `debuggable`; gagal = panel "HP belum memenuhi syarat" dengan alasan, halaman server tidak dimuat. Diperiksa saat buka, saat kembali ke app, dan tiap 10 dtk selama ujian
- [x] Pematangan (HO-348): debugger/ptrace (`TracerPid`), debugging nirkabel, ruang ganda (UID pengguna sekunder, direktori data bukan milik paket), isi-otomatis dan content capture dimatikan; build rilis ditolak di HP dengan debug USB aktif (terverifikasi di SM-N960F)
- Sengaja tidak dibuat: pemeriksaan tanda tangan APK di klien: APK yang dipatch ikut mematikannya; buktinya hanya sah lewat attestation server (butir pertama)

##### EB-08 Alat bantu curang
- [x] Tolak mulai/lanjut bila: layanan aksesibilitas non-sistem aktif (TalkBack bawaan lolos), opsi pengembang/debug USB aktif (hanya build rilis), layar presentasi (HDMI/cast/mirroring); HP lipat dengan layar sampul tidak ikut tertolak
- [x] Saat ujian: multi-window = soal ditutup + `blur`; Android 12+ `setHideOverlayWindows(true)`; `filterTouchesWhenObscured` di WebView (Android 7-11); pemeriksaan gagal di tengah ujian dilaporkan `blur`
- Belum diverifikasi di HP: jalur panel blokir (tidak ada layanan aksesibilitas pihak ketiga di HP uji, mengubah pengaturan HP tidak diizinkan), Android 12+ overlay, multi-window

##### EB-09 Foto berkala
- [ ] Izin kamera wajib di APK sebelum mulai; teks pemberitahuan di halaman konfirmasi
- [ ] Foto kamera depan 320x240 JPEG saat mulai, selang acak 60-120 dtk, dan saat pelanggaran; antre offline seperti jawaban
- [ ] `POST /api/sesi/{id}/foto` (batas ukuran, batas laju), simpan di direktori data; monitor pengawas: foto terakhir + riwayat per sesi; hapus otomatis 30 hari

##### EB-10 Alamat laptop
- [x] `ADDR_LAPTOP` divalidasi, alamat kedua pada proses yang sama; laptop boleh tanpa APK hanya di alamat itu (halaman dan API), HP tetap ditolak
- Uji router (port laptop ditutup dari Wi-Fi siswa, diuji dari HP) dipindah ke EB-05 karena butuh jaringan sekolah (HO-402)

##### EB-05 Uji
- [ ] HP nyata Android 7-9 dan Android 13+ (emulator tidak tersedia, lihat EB-00): login, ujian penuh, pindah app terhitung, tangkapan layar hitam, URL luar ditolak, putus jaringan lalu sambung
- [ ] HP nyata minimal dua merek (Samsung, Xiaomi/Oppo) bersama AC-07; hasil ke HANDOFF
- [ ] Sekolah (EB-10): port `ADDR_LAPTOP` ditutup dari Wi-Fi siswa di router, diuji dari HP

File boleh diubah: `android/**`, `Makefile`, `.gitignore`, `internal/perangkat/*`, `web/static/js/{pelanggaran,ujian}.js`, template halaman ujian/mulai/unduh, `internal/halaman` (rute unduh, monitor), `internal/pengaturan` (kunci PIN keluar, hash), `internal/sesi` (verifikasi PIN keluar), `AGENTS.md` (perintah), `docs/{TODO,DECISION,HANDOFF}.md`.
Di luar scope: iOS, Play Store, MDM/device-owner, deteksi HP kedua, perubahan skema pelanggaran.

### Temuan analisis kematangan (2026-12-29, HO-394)
Sumber: analisis kemudahan, alur, keandalan, keamanan, penilaian, operasional, dan kualitas (HO-394). Kode temuan K = kritis, T = tinggi, S = sedang. Urutan kerja ada di C.2; keputusan owner di B (GV-06..GV-12).

| ID | Tugas | Eks | Dep | Pri | Rujukan |
|---|---|---|---|---|---|
| [r] OP-08 | Catat pekerjaan sesudah HO-393 yang belum punya entri HO + abaikan `data/unggahan/` di git | Cl | – | P0 | HO-394, HO-395..HO-400 |
| [x] QA-07 | Review terpisah tumpukan `[r]` dan perubahan belum di-commit, per kelompok item | Cl | OP-08 | P0 | HO-394, HO-401, HO-402, HO-403 |
| [x] OP-09 | Commit bertahap per kelompok yang LULUS | Cl | QA-07, GV-11 | P0 | HO-394, HO-407 |
| [x] MS-10 | Nomor peserta kosong: cek kesiapan, peringatan, jalur isi [UI] [DB] | Cl | LP-05b | P0 | K1, G-146, G-148, HO-404, review HO-405; tombol bentuk otomatis menunggu GV-12 |
| [x] BS-18 | Penjaga tipe soal yang belum didukung layar siswa [UI] [DB] | Cl | BS-12 | P0 | K2, G-107, G-143, G-149, HO-406 (review LULUS putaran 2) |
| [ ] NL-06 | Satu rumus nilai akhir di rekap, leger, ekspor, KKM [DB] | Cl | GV-06 | P0 | T1 |
| [ ] UI-17 | Pengingat panitia di beranda admin + lencana angka di sidebar [UI] | Cl | – | P0 | Regresi G-147 |
| [ ] UJ-11 | Pemberitahuan revisi dan tenggat soal untuk guru [UI] | Cl | UJ-09 | P0 | T3 |
| [ ] PW-09 | Monitor per ruang dan slot untuk pengawas [UI] [DB] | Cl | GV-08, RU-01 | P0 | T2 |
| [ ] PW-10 | Berkas hari H per ruang dari halaman Ruang/beranda [UI] | Cl | PW-04b | P1 | S2 |
| [ ] UJ-12 | Tambah ujian satu alur: kelas peserta di form, lanjut ke ringkasan [UI] | Cl | UJ-07 | P1 | S1 |
| [ ] UI-18 | Istilah seragam + menu admin dirapikan [UI] | Cl | UI-12 | P1 | S3, T4 |
| [ ] AU-16 | Siswa keluar otomatis sesudah jawaban terkirim [UI] | Cl | – | P1 | S5 |
| [ ] UJ-13 | Soal belum lolos verifikasi tidak bisa dimulai [DB] | Cl | GV-09 | P2 | S4 |
| [ ] OP-10 | Panduan singkat panitia dan guru | Cl | F2 selesai | P1 | – |

#### OP-08 Catat pekerjaan tanpa HO
- [x] Satu entri HO per kelompok pekerjaan Antigravity sesudah HO-393 (HO-395 beranda lanjutan + data evaluasi, HO-396 verifikasi, HO-397 nilai essay, HO-398 leger dan laporan, HO-399 bank soal) yang belum tercatat: komposisi kelas per ruang di matriks pengawas, lebar penuh beranda admin, perapian halaman Verifikasi soal, nilai essay mode per siswa, titimangsa leger (`OpsiPDF.TandaTanganKananSaja`), leger per ujian (`laporan/leger_ujian.go`), alur halaman Laporan tanpa saringan jenis, isi bank soal demo `guru.demo`, hapus tombol CSV, desain ulang Bank soal. Tiap entri: berkas, bukti yang memang ada, dan "belum diverifikasi" yang jujur
- [x] `.gitignore`: tambah `data/unggahan/` (7 gambar uji kini tak terlacak dan bisa ikut ter-commit); 5 berkas lama ter-commit di `15cf5fb`, dilepas di OP-09 (HO-407)
- [x] Data demo di DB dev (ujian 28-32, akun `guru.demo`, 24 butir bank) dicatat sebagai data uji, bukan fitur
- Di luar lingkup: mengubah kode

#### QA-07 Review tumpukan
- [x] Kelompokkan 30 item `[r]` dan perubahan belum di-commit: (1) nomor peserta LP-05a/05b + migrasi 00021-00023; (2) beranda UI-15/UI-16/G-147 + migrasi 00024 pengawas; (3) laporan leger + alur Laporan; (4) bank BS-11..16 + desain ulang Bank soal; (5) nilai essay per siswa; (6) EB-01..07, EB-10; (7) sisa lama (UI-REF, SE-11, UJ-07, RU-01, UJ-08, PW-04/04b, BS-08/09, UJ-03, UJ-05, SE-07, UI-09, OP-06)
- [x] Tiap kelompok: Prompt review (`docs/eksekusi/04-PROMPT.md`), `CBT_WAJIB_DB=1 make check`, `make test-race` bila menyentuh sesi; hasil LULUS/REVISI di HO. Kelompok 1-5 LULUS di HO-401, kelompok 6 LULUS di HO-402, kelompok 7 di HO-403 (BS-08/09 REVISI ke BS-18)
- [x] Temuan review yang berupa bug masuk antrean, bukan diperbaiki di tempat kecuali kecil. HO-401: leger kelas kosong diperbaiki di tempat (1 baris + tes), `LegerUjian` tanpa `benar_salah` ke NL-06. HO-403: reset sesi oleh guru diperbaiki di tempat (izin owner), panduan hari H diselaraskan
- Bukti awal (HO-394): `CBT_WAJIB_DB=1 go test -cover ./...` lulus semua paket, `gofmt` bersih, `go vet` lulus; `make test-race` belum

#### OP-09 Commit bertahap
- [x] Satu commit per kelompok QA-07 yang LULUS, format `<ID> <ringkasan>; HO-<n>`; migrasi ikut commit kelompoknya
- [x] Tidak push (wewenang owner)
- [x] Lepas 5 gambar uji `data/unggahan/` (ter-commit di `15cf5fb`) dengan `git rm --cached`; berkas tetap di disk, sudah diabaikan `.gitignore` (owner setuju 2026-12-29, HO-407)
- Sudah: ca0cab4 (kelompok 4), 8a0b073 (kelompok 1, 2, 3, 5; hunk bertumpuk). Kelompok 6 (EB) sudah ter-commit sebelum QA-07 (dfd9ec1, 4d0a626, f4da8de, d1afa2d), jadi tidak butuh commit kode; hanya docs HO-402 (8093523). Kelompok 7 sudah ter-commit sebelum QA-07 (78fc514, 72f6f08, HO-272/HO-333); perbaikan HO-403 dicommit tersendiri

#### MS-10 Nomor peserta kosong (K1)
Masalah: login siswa mencari `NULLIF(nomor_peserta,'')` (`auth/siswa.go:29`); di DB dev 389 dari 389 siswa aktif tanpa nomor. Tidak ada peringatan di Cek kesiapan maupun beranda.
- [x] Cek kesiapan: masalah `tanpa_nomor` tingkat Bahaya per ujian, berisi jumlah peserta rombel tanpa nomor + tautan ke Data siswa tersaring
- [x] Data siswa: saringan "Tanpa nomor peserta" dan bilah peringatan berisi jumlah
- [x] Jalur isi (G-148): impor siswa ternyata hanya menambah siswa baru, jadi impor ulang tidak mengisi nomor siswa lama. Diganti unduh daftar tanpa nomor (Excel/CSV, kolom nis dikunci) lalu unggah kembali dengan pratinjau di `/admin/siswa/nomor`; hanya mengisi nomor kosong, audit `siswa.isi_nomor` per siswa
- [ ] Tombol bentuk nomor dari format panitia: hanya bila GV-12 = ya (item terpisah)
- [x] Tes: kesiapan dengan 0, sebagian, dan semua siswa tanpa nomor; halaman saringan; unduh, pratinjau, simpan isi nomor

#### BS-18 Penjaga tipe soal (K2)
Masalah: `ujian.js` hanya menggambar `pg`, `menjodohkan`, `essay_kertas`; `bank.AmbilKeUjian` (`bank/bank_pakai.go:46`) tanpa cek tipe; DB dev: 9 ujian memuat 18 `benar_salah` + 9 `essay_ketik`. Siswa melihat soal tanpa isian, nilai benar/salah selalu 0, penghitung "belum dijawab" tak pernah habis (`ujian.js:1294`).
Owner memilih GV-07 (a) sebelum penjaga dikerjakan (G-149), jadi penjaga "tolak masuk ujian" diganti dengan melengkapi layar siswa; alur guru/panitia tidak berubah (editor tetap PG, menjodohkan, essay kertas; impor tidak diubah).
- [x] Satu daftar tipe: `bank.SemuaTipe` + `bank.TipeSah`, dipakai validator jawaban, saringan bank, opsi tipe dan strip bank; tes `TestLayarSiswa_SemuaTipeSoalDigambar` gagal bila ada tipe tanpa cabang di `renderSoal` (`ujian.js`)
- [x] ~~`AmbilKeUjian`, salin, duplikat menolak tipe di luar daftar~~ dan ~~Cek kesiapan `tipe_tak_didukung`~~: tidak diperlukan, semua tipe di daftar kini digambar layar siswa
- [x] Bank soal: label "Essay" diganti "Essay ketik" (satu fungsi label `labelTipeSoal`, juga menamai benar/salah dan essay ketik di daftar soal ujian); saringan tetap menampilkan semua tipe karena semuanya bisa dipakai
- [x] GV-07 (a): layar siswa benar/salah (tampilan opsi PG, dua opsi tanpa huruf) dan kotak ketik essay (maks 5000, simpan 0,4 dtk sesudah berhenti mengetik atau saat kotak ditinggalkan); batas JS siswa 68 KB (G-149)
- [x] Papan nilai essay guru: sel skor essay ketik menampilkan "Lihat jawaban" (teks ketikan siswa) atau "Tidak menjawab"; ringkasan "N soal essay"
- [x] Tes regresi gagal dulu: `TestLayarSiswa_SemuaTipeSoalDigambar` (merah untuk `benar_salah`, `essay_ketik`), `TestNilaiEssay_GETMenampilkanJawabanEssayKetik`
- [ ] Sisa di luar BS-18: editor soal untuk benar/salah dan essay ketik (BS-08/BS-09, P2) dan saran skor kata kunci (BS-17, P1)

#### NL-06 Satu rumus nilai akhir (T1)
- [ ] Sesudah GV-06: satu fungsi di `internal/penilaian` dipakai rekap, ekspor, leger, KKM, analisis
- [ ] Kolom dan teks ringkasan laporan menyebut rumus yang sama; ikon Excel di Rekap dan Laporan menghasilkan angka yang sama
- [ ] Tes tabel dengan contoh GV-06 (60/20/20, siswa 54/10/10) di semua jalur ekspor
- [ ] Temuan QA-07 (HO-401): `laporan.LegerUjian` (`laporan/leger_ujian.go:126-133,197-206`) menilai ulang jawaban sendiri dan melewatkan `benar_salah` (tidak masuk maksimum maupun skor). Pakai `penilaian.Hitung`; GV-07 = (a), jadi `benar_salah` wajib dihitung (G-149)

#### UI-17 Pengingat panitia (regresi G-147)
Masalah: `tindakanVerifikasi` tetap dihitung (`halaman/beranda.go:558`) tetapi `partial/beranda-admin.html` tidak menampilkannya; sidebar tanpa lencana.
- [ ] Beranda admin: satu baris ringkas "N ujian menunggu verifikasi", "N ujian lewat tenggat", "N essay menunggu nilai", masing-masing bertaut; ikut pembaruan live
- [ ] Lencana angka di menu Verifikasi soal (dan Perlu dinilai untuk guru); `ItemMenu` mendapat kolom hitungan
- [ ] Hapus perhitungan yang tidak lagi ditampilkan bila memang tidak dipakai
- [ ] Uji 360/1280 px

#### UJ-11 Pemberitahuan untuk guru (T3)
Masalah: pengingat verifikasi hanya untuk admin; daftar "Ujian saya" tanpa status soal.
- [ ] Beranda guru: "Soal diminta revisi" berisi catatan panitia, "Tenggat soal kurang dari 2 hari", "Belum diajukan"
- [ ] Daftar ujian guru: kolom status soal (Draf, Diajukan, Revisi, Lolos) + tenggat
- [ ] Tes beranda guru untuk tiap status

#### PW-09 Monitor per ruang (T2)
Masalah: peran hanya admin/guru/siswa; guru hanya memantau mapel yang diampu (`akses/akses.go:87`); monitor tanpa saringan ruang; satu ruang berisi 2-3 ujian jenjang berbeda.
- [ ] Halaman monitor ruang per slot: semua peserta ruang dari semua ujian yang berlangsung, urut kursi; aksi buka kunci, tambah waktu sesuai aturan yang ada
- [ ] Akses sesuai GV-08 (mis. guru di `pengawas_ruang` untuk tanggal + slot itu)
- [ ] Saringan ruang di monitor per ujian
- [ ] Tes otorisasi: pengawas ruang lain ditolak, di luar slot ditolak

#### PW-10 Berkas hari H per ruang (S2)
Masalah: daftar hadir dan berita acara per ruang hanya lewat Laporan, Lihat nilai, Daftar hadir, pilih ruang (`rekap.html:44`).
- [ ] Dari halaman Ruang ujian (dan baris ruang di matriks pengawas): cetak daftar hadir, berita acara, dan daftar peserta per ruang per slot, menggabungkan ujian jenjang berbeda
- [ ] PW-05 potongan PIN menyusul di tempat yang sama

#### UJ-12 Tambah ujian satu alur (S1)
Masalah: form tanpa kelas peserta, sesudah simpan kembali ke daftar (`ujian_aksi.go:102`), tab Kelas/Token membuka halaman daftar (`hub_ujian.go:61`).
- [ ] Form tambah ujian memuat kelas peserta (centang per jenjang/kelas)
- [ ] Sesudah simpan menuju ringkasan ujian; Kelas dan Token dibuka sebagai dialog di ringkasan
- [ ] Tes: buat ujian dengan kelas dalam satu kiriman

#### UI-18 Istilah dan menu admin (S3, T4)
- [ ] Satu nama per hal: "PIN mapel" (menu dan halaman), "Essay ketik", "Monitor ujian", "Hasil" vs "Leger" dijelaskan
- [ ] Pemetaan rombel pindah ke halaman Tahun ajaran; Pratinjau soal dan Analisis tetap lewat halaman ujian, keluar dari sidebar bila owner setuju di review
- [ ] Tes menu dan remah

#### AU-16 Keluar otomatis sesudah kirim (S5)
- [ ] Halaman "Jawaban terkirim": keluar otomatis sesudah hitung mundur singkat, tombol "Keluar sekarang" jelas; sesi login siswa diakhiri
- [ ] Tes: sesudah kirim, `/siswa` meminta login lagi

#### UJ-13 Verifikasi menahan mulai (S4)
- [ ] Hanya bila GV-09 = ya: `Mulai` menolak ujian dengan `status_soal` bukan `lolos`; kesiapan menaikkan `belum_lolos` ke Bahaya

#### OP-10 Panduan singkat panitia dan guru
- [ ] Panitia: data master, jadwal sekaligus, verifikasi, nomor peserta, ruang, kesiapan, hari H, laporan
- [ ] Guru: isi soal, ajukan, pantau, nilai essay, hasil; tiap langkah satu tangkapan layar

Catatan, bukan item: `halaman/soal.go` (1.023 baris), `halaman/beranda.go` (861), `halaman/beranda_admin_live.go` (818) di atas batas 800; dipecah hanya saat item menyentuh berkas itu.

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
| [~] BS-04 | Gambar soal: upload aman [UI] [DB] | Codex | BS-02 | P1 | Dikerjakan 2026-12-11 atas permintaan owner. JPEG dan PNG (G-085), berkas bersama (G-051) |
| [ ] BS-05 | Impor soal DOCX/XLSX [UI] | Cl | BS-02 | P1 | Rincian di bawah (`#### BS-05`); status `perlu rinci`; tunduk pada BS-07; pola impor siswa MS-03b |
| [~] BS-06 | Salin soal antarujian | Cl | BS-02 | P1 | BS-06a [x] ([tiket](tiket/BS-06a.md), HO-100, review HO-102, G-051); BS-06b UI belum (P1, status `perlu rinci`, rincian di `#### BS-06`) |
| [x] BS-07 | Kunci soal saat sesi berjalan + hitung ulang ⚡ [DB] | Cl | BS-02, NL-02, GV-01 | P0 | HO-218, review HO-219 (G-082) |
| [~] BS-08 | Opsi E, gambar opsi, Benar/Salah (B3) | Cl | GV-01 | P2 | Domain LULUS di HO-403 (G-107); renderer siswa benar/salah di BS-18 (HO-406), gambar opsi PG di layar siswa (HO-408); editor belum |
| [~] BS-09 | Essay diketik (B2) | Cl | GV-01 | P2 | Domain LULUS di HO-403 (G-107); layar ketik siswa + baca jawaban di papan nilai di BS-18 (HO-406); editor belum |
| [x] BS-10 | Soal `essay_kertas` [UI] | Cl | BS-02, GV-04 | P0 | HO-214, review HO-215 |
| [r] BS-11 | Bank soal mandiri: tabel `bank_soal`, CRUD, data lengkap (level, tag, pembahasan, sumber, tingkat), filter [UI] [DB] | Cl | BS-02 | P1 | G-114; rincian `#### BS-11` |
| [r] BS-12 | Ambil soal dari bank ke ujian (salinan beku) dan simpan soal ujian ke bank [UI] [DB] | Cl | BS-11 | P1 | HO-333, menunggu review
| [r] BS-13 | Aksi massal bank: hapus, ubah tingkat/level, tambah/hapus tag, masukkan ke ujian [UI] [DB] | Cl | BS-12 | P1 | HO-333, menunggu review
| [r] BS-14 | Impor/ekspor bank XLSX/CSV dengan pratinjau galat per baris dan template [UI] [DB] | Cl | BS-11 | P1 | HO-333, menunggu review
| [r] BS-15 | Cetak naskah, kunci, kisi-kisi dari butir bank terpilih [UI] | Cl | BS-13 | P1 | HO-333, menunggu review
| [r] BS-16 | Bobot soal per tipe per mapel diatur admin (`BOBOT_SOAL=admin`) [UI] [DB] | Cl | BS-02 | P1 | G-143, HO-385, menunggu review |
| [ ] BS-17 | Essay diketik: kata kunci berpoin sebagai saran skor, layar ketik siswa (menuntaskan BS-09) [UI] | Cl | BS-09, BS-16 | P1 | G-143 (2); layar ketik siswa sudah di BS-18 (HO-406), sisa saran skor |
| [ ] NL-05 | Koreksi essay cepat per soal: saran terisi, Enter lanjut, kelompok jawaban kosong dan sama, terima semua saran [UI] | Cl | BS-17 | P1 | G-143 (2) |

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
Kolom `soal.gambar` sudah ada. G-085 menetapkan JPEG dan PNG untuk v1.
- [x] Paket baru `internal/gambar`: `Simpan(ctx, io.Reader) (path string, err)` dan `Buka(path)`. Baca maks 2 MiB + 1 byte (lebih -> `ErrInputSoal`/400); jenis dari isi file lewat `http.DetectContentType`, bukan nama atau header klien; jpeg dan png memakai stdlib (`image/jpeg`, `image/png`).
- [x] Decode lalu encode ulang (membuang EXIF/metadata dan payload tersisip); sisi terpanjang dibatasi lebar maks 1200 px dengan perbandingan tetap; batas dimensi decode (mis. 8000 x 8000) dicek lewat `image.DecodeConfig` SEBELUM decode penuh agar bom dekompresi ditolak.
- [x] Nama file acak 128 bit hex + ekstensi sesuai jenis terdeteksi; direktori unggahan dari config baru `UPLOAD_DIR` (bawaan `./data/unggahan`, di luar `web/`, izin 0750), path soal disimpan relatif; tolak path dengan `..` atau absolut saat `Buka`.
- [x] Rute baca `GET /media/soal/{nama}`: hanya pelaku masuk (staf, atau siswa dengan sesi sah), `Content-Type` tetap sesuai ekstensi, `X-Content-Type-Options: nosniff`, `Cache-Control: private, max-age=3600`; tidak pernah menyajikan berkas lain di luar direktori.
- [x] Domain: `bank.MasukanSoal` menambah `Gambar string` (path atau kosong); `LayananSoal.Hapus`/`Ubah` menghapus berkas hanya bila tidak ada soal lain yang merujuk path itu (G-051; hitung dalam transaksi, hapus berkas setelah commit); `Salin` memakai path yang sama tanpa menggandakan berkas.
- [x] Form soal: input berkas opsional (PG, menjodohkan, essay kertas), pratinjau gambar, tombol hapus gambar, teks alternatif tidak diperlukan v1; renderer siswa menampilkan gambar dengan `alt=""` dekoratif bila tanpa keterangan dan tidak melebihi lebar kolom di 360 px.
- Tes wajib: `.php` bernama `.png` ditolak; 3 MB ditolak; GIF/SVG ditolak; png valid lolos dan hasil encode ulang tidak memuat metadata uji; dimensi raksasa ditolak tanpa lonjakan memori; lebar 3000 px menjadi 1200 px; path traversal di `Buka` ditolak; hapus soal tidak menghapus berkas yang masih dirujuk soal lain; anonim 401/403 pada rute media; IDOR guru lain pada unggah; tes browser 360/1280 px terang/gelap.
- File boleh diubah: `internal/gambar/` (baru), `internal/bank/{soal,soal_test,salin,salin_test}.go`, `internal/config/`, `internal/halaman/{soal,soal_test,pasang,kontrak}.go`, `internal/apisiswa/` (hanya menyertakan path gambar pada soal), `web/templates/halaman/soal.html` dan template sesi siswa, `web/static/{css/app.css,js/soal.js,js/ujian.js}`, `cmd/server/main.go`, `.env.example`, `docs/{TODO,HANDOFF,API,SCHEMA}.md`.
- Di luar scope: gambar pada opsi (BS-08), logo sekolah (MS-09b, memakai paket ini setelah BS-04 selesai), editor gambar/crop, CDN, dependensi baru tanpa persetujuan.
- WebP ditunda sesuai G-085.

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

#### BS-11 Bank soal mandiri
Keputusan G-114. Riwayat: HO-315 (menunggu review). Adaptasi: tipe/kunci/editor dari cbt-go, metadata dan filter dari jurnal-harian-guru, menu "Bank soal" dari CBT-Sekolah.
- [x] Migrasi `00012_bank_soal.sql`: `bank_soal` (pemilik_id, mapel_id, tingkat NULL, tipe, pertanyaan, arah_teks, gambar, opsi, kunci, bobot, level_kognitif NULL, pembahasan NULL, sumber NULL, dibuat_pada, diubah_pada), `bank_soal_tag` (PK bank_soal_id+tag, CASCADE), `soal.bank_soal_id` NULL ON DELETE SET NULL.
- [x] Domain `internal/bank/bank_soal.go`: `LayananBank` (dibuat dari `LayananSoal.Bank()`, berbagi mutex dan penyimpan gambar) dengan `Daftar(saring)` berhalaman, `Ambil`, `Buat`, `Ubah`, `Hapus`, `Tag`, `Mapel`; validasi isi lewat `validasiMasukanSoal`; tag dinormalkan (huruf kecil, spasi dirapatkan, unik).
- [x] Akses: guru hanya butir miliknya (butir lain 404), mapel butir wajib diampu; admin semua. Audit `bank_soal.buat/ubah/hapus` tanpa isi soal.
- [x] Gambar: cek rujukan `soal` dan `bank_soal` sebelum menghapus berkas, di kedua layanan.
- [x] Halaman `{/admin|/guru}/bank-soal`: filter mapel, tingkat, tipe, level, tag, cari; paginasi 20; form dialog memakai editor soal bersama (partial `editor-soal`) plus mapel, tingkat, level, tag, sumber, pembahasan; menu "Bank soal" di grup Ujian.
- Tes wajib: CRUD tiap tipe; tag > 10 / > 40 karakter; level di luar C1-C6; guru A tidak bisa membaca/mengubah/menghapus butir guru B (404); guru tanpa mapel 403; filter dan cari (wildcard `%`/`_` di-escape); gambar dirujuk bank tidak terhapus saat soal ujian dihapus; hapus guru/mapel yang punya butir ditolak; halaman anonim/peran salah; XSS di-escape; Playwright 360/1280 terang/gelap.
- Di luar scope: memakai butir di ujian (BS-12), aksi massal (BS-13), impor/ekspor (BS-14), cetak (BS-15), tipe `benar_salah`/`essay_ketik` di editor bank (mengikuti editor soal ujian).

### 5. Manajemen ujian (`internal/ujian`)
| ID | Tugas | Eks | Dep | Pri | Rujukan |
|---|---|---|---|---|---|
| [x] UJ-01 | CRUD ujian [UI] [DB] | Cl | AU-05, MS-08 | P0 | UJ-01a [x] ([tiket](tiket/UJ-01a.md), HO-061, review HO-063); UJ-01b [x] (HO-202, HO-203) |
| [x] UJ-02 | Penugasan kelas ke ujian [UI] | Cl | UJ-01, MS-01 | P0 | UJ-02a [x] ([tiket](tiket/UJ-02a.md), HO-066, review HO-068); UJ-02b [x] (HO-202, HO-203) |
| [x] UJ-03 | Pratinjau ujian sebagai siswa [UI] | Cl | UJ-01, BS-02, UI-03 | P1 | HO-333, review HO-403
| [x] UJ-04 | Keputusan token ujian/PIN ruang | Cl | – | P1 | G-041; dibuat di UJ-01a |
| [x] UJ-05 | Susulan per siswa (B6) | Cl | SE-02, GV-01 | P2 | HO-272 (G-107), UI susulan HO-341; review HO-403 |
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
- [x] Guru/admin melihat layar ujian siswa tanpa membuat sesi, tanpa kunci terlihat di HTML (`soal_bank.go` `tanganiPratinjauSoal` memakai `bank.TanpaKunci`)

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
| [x] SE-07 | Reset sesi siswa oleh admin [UI] | Cl | SE-02 | P1 | `sesi.ResetSesi` di HO-272; review HO-403: reset hanya admin |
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
- [x] Admin menghapus sesi siswa (jawaban ikut) lewat dialog konfirmasi; log aktivitas `sesi.reset`. Guru pengampu ditolak di domain dan tidak melihat tombol (QA-07 HO-403). Konfirmasi ketik nomor peserta tidak dibuat
- [x] Diputuskan di G-107 (2): sesi `sedang_ujian` ikut terhapus; klien siswa menerima 404 pada detak berikutnya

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
| [x] PW-04 | Berita acara ujian (B7) [UI] | Cl | PW-01 | P1 | `laporan.BeritaAcara` (HO-272), per ruang di PW-04b (HO-341); review HO-403 |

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
- [x] Ringkasan per ujian/ruang: hadir, tidak hadir, selesai, terkunci, catatan pengawas; versi cetak (`laporan.BeritaAcara`, PW-04b)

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
| [x] UI-09 | Cache soal sesi di klien: reload saat offline tetap menampilkan soal | Cl | UI-07, SE-09 | P1 | HO-333, review HO-403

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

#### UI-16 Menu web dan pemantauan langsung
- [x] Rapikan tampilan bersama admin, guru, dan siswa mengikuti mockup Figma, tanpa kartu statistik warna-warni.
- [x] Beranda admin menampilkan kelas, siswa, ruang, dan mapel aktif. Pertahankan fokus saat angka berganti.
- [x] Beranda dan Monitor menampilkan progres per kelas. Pisahkan siswa terkunci dari peringatan koneksi.
- [x] Uji tampilan menu pada 360 dan 1280 px dengan data sintetis serta simulasi tema gelap.
- Lingkup berkas meliputi templat Beranda dan Monitor, CSS aplikasi, JS beranda/monitor/pantau, pembaca dasbor dan ruang, tes terkait, DESIGN, TODO dan HANDOFF.

#### UI-09 Cache soal offline (P1)
- [x] Simpan muatan soal sesi (tanpa kunci, sudah dijamin SE-09) per sesi di klien (`ujian.js` `cbt:soal:<sesi>`, 12 jam); dipakai saat `/soal` gagal 5xx atau jaringan putus sesudah halaman termuat. Reload saat server sama sekali tak terjangkau tetap gagal karena halaman tidak di-cache (tanpa service worker)
- [x] Hapus cache saat sesi terkirim; cache sesi lain dibuang saat halaman ujian dibuka. Belum diverifikasi di browser

---

### 13. Laporan
| ID | Tugas | Eks | Dep | Pri | Rujukan |
|---|---|---|---|---|---|
| [x] LP-01 | Rekap nilai per ujian/kelas [UI] | Cl | NL-02, UI-02 | P0 | G-089, HO-240, review HO-241 |
| [x] LP-02 | Ekspor XLSX/CSV | Cl | LP-01 | P0 | HO-242, review HO-243 (HO-243 oleh sesi yang sama) |
| [ ] LP-03 | Laporan PDF/cetak + rincian jawaban siswa [UI] | Cl | LP-01, MS-09 | P1 | HO-307 (refactor menu Laporan, PDF server-side; menunggu review) |
| [x] LP-04 | Tampilan log aktivitas + filter [UI] | Cl | PL-11, UI-02 | P1 | HO-253 (review LULUS) |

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
- Di luar scope: ekspor (LP-02), cetak/kop (LP-03), rata-Tambahkan satu bagian baru di AKHIR ~/.claude/CLAUDE.md. Jangan ubah, hapus,
atau susun ulang satu baris pun dari isi yang sudah ada. Langkah:
1. Buat backup ~/.claude/CLAUDE.md.bak.
2. Tambahkan bagian di bawah ini persis apa adanya.
3. Tampilkan diff, lalu berhenti. Jangan melakukan hal lain.

## 4. Hemat Kuota & Handoff

- **Baca seperlunya:** gunakan grep atau baca rentang baris, bukan seluruh file,
  kecuali saya minta. Jangan baca ulang file yang sudah dibaca di sesi ini.
- **Referensi UI:** baca `admin-panel-standards/README.md` dulu, lalu hanya
  file di `rules/`, `components/`, `themes/` yang relevan dengan tugas.
- **Review Gemini/Codex:** dari `git diff`; baca file utuh hanya jika diff
  menunjukkan masalah.
- **Skill antislop:** muat hanya sub-skill yang sesuai tugas, bukan semuanya.
- **Tool eksternal:** jangan memakai web search, MCP, atau konektor jika
  jawabannya bisa dari kode atau file lokal.
- **Awal pekerjaan:** minta semua konteks yang kurang dalam satu pesan, bukan
  bertahap. Gabungkan pertanyaan terkait.
- **Peringatan konteks:** jika topik berganti total, atau percakapan sudah
  panjang dengan banyak hasil tool, sarankan saya `handoff` lalu `/clear`
  sebelum lanjut. Satu kalimat saja, jangan memaksa.
- **Handoff:** saat saya mengetik "handoff", tulis maksimal 30 baris ke
  `.claude/HANDOFF.md` (timpa isi lama): keputusan dan alasannya, status
  terakhir, file yang diubah, masalah terbuka, langkah berikutnya. Jangan salin
  kode; sebut path dan nama fungsi. Akhiri dengan "siap di-clear".
- **Lanjut:** saat saya mengetik "lanjut", baca `.claude/HANDOFF.md` saja dan
  mulai dari langkah berikutnya tanpa menelusuri ulang repo.
- Aturan di bagian ini tidak menggugurkan bagian 1-3, terutama kejujuran
  verifikasi dan batas dua percobaan perbaikan.rata/statistik/grafik, rincian jawaban per siswa, paginasi (maks ~450 baris per ujian), menu sidebar "Laporan", perubahan migrasi/aturan skor.

#### LP-05a Nomor peserta manual (G-145)
- [x] Tambahkan kolom opsional lewat migrasi baru. NIS dan login siswa tetap seperti semula.
- [x] Panitia dapat mengisi, mengubah, dan mengosongkan nomor di Data Siswa.
- [x] Monitor menampilkan nomor peserta dan dapat mencarinya. Rekap dan ekspor hasil memakai kolom Nomor peserta.
- [x] Uji formulir, penyimpanan, rekap, ekspor dan login dengan fixture sintetis.
- Lingkup berkas meliputi migrasi, layanan master/monitor/laporan/essay, handler, templat, JavaScript Monitor, CSS, tes, dan dokumentasi terkait. Bagian lain dari LP-05 tetap terpisah.

#### LP-05b Nomor peserta sebagai identitas siswa (G-146)
- [x] Tambah indeks unik nomor peserta terisi. Nomor lama dan referensi siswa dipertahankan.
- [x] Login nomor peserta + PIN mapel. Uji bahwa NIS lama tidak diterima setelah nomor peserta diganti.
- [x] Data Siswa, impor siswa, Monitor, rekap, dan laporan hasil memakai nomor peserta.
- [x] Unduh templat baru untuk impor siswa dan nilai essay. Penempatan kursi untuk daftar hadir dicocokkan lewat ID siswa.
- Lingkup berkas: migrasi, layanan autentikasi, master, monitor/susulan, laporan/penilaian, handler, templat, dokumentasi dan tes terkait.

#### LP-02 Ekspor
- [ ] Kolom sama dengan LP-01 (FR-18); nama file `nilai-<ujian>-<kelas>-<tanggal>.xlsx`
- [ ] Cegah injeksi formula CSV (nilai berawalan `= + - @` diberi `'`)
- Tes: injeksi formula, karakter Arab utuh

#### LP-03 Cetak
- [ ] Kop dari pengaturan; versi cetak HTML (PDF lewat print browser, tanpa dependensi bila memungkinkan)

#### LP-04 Log aktivitas
- [ ] Filter pelaku, aksi, rentang tanggal; paginasi; hanya admin

---

### 14. Operasional dan deployment
| ID | Tugas | Eks | Dep | Pri | Rujukan |
|---|---|---|---|---|---|
| [ ] OP-01 | memtest86+ mesin dev dan server (E0.1) | U | – | P0 | – |
| [x] OP-02 | `docs/DEPLOYMENT.md` LAN (G-032) | Cl | GV-01 | P0 | HO-246, review HO-247 LULUS |
| [x] OP-03 | Backup tiap 10 menit + uji restore (E2.5) | Cl | OP-02 | P0 | HO-277, review HO-284 LULUS |
| [x] OP-04 | Backup/restore lewat UI admin (B7) [UI] | Cl | OP-03 | P1 | G-109 (unduh arsip terjadwal), review HO-284 LULUS |
| [ ] OP-05 | Server, IP tetap, cek jaringan per area (E2.1-E2.3) | U | OP-02 | P0 | – |
| [x] OP-06 | `docs/PANDUAN_HARI_H.md` + panduan Exambro/SEB | Cl | UI-03, PW-02 | P0 | HO-280, HO-291, diperbarui HO-403 |
| [x] OP-07 | Unit systemd, `.env.example` final, skrip rilis binary | Cl | OP-02 | P0 | HO-248/250, review HO-251 LULUS |

#### OP-02 Deployment
- [ ] Spesifikasi server minimum, instalasi MySQL 8.4 + TZ, pembuatan user DB hak minimum, firewall (hanya port aplikasi di LAN), `COOKIE_SECURE=false` dan alasannya
- [ ] Langkah buat admin pertama (AU-09), cek `/healthz`, rollback ke binary sebelumnya

#### OP-03 Backup
- [ ] `mysqldump --single-transaction` tiap 10 menit saat ujian (systemd timer), rotasi 24 jam, salin ke media kedua
- [ ] Latihan restore ke DB uji; catat lama pemulihan di HANDOFF

#### OP-05 Jaringan (owner)
- [ ] Dari tiap area router: `/healthz` dan login akun uji dari HP; client isolation mati ke server; DHCP > 450; WS tidak putus lewat router berantai. Catat per area

#### OP-06 Panduan hari H
- [x] Ceklis H-1 (backup, token, cetak kartu), H (urutan nyala server, monitor), gangguan (listrik, WiFi, server mati) dan cadangan (soal cetak) (HO-280, HO-291)
- [x] Diselaraskan HO-403: login nomor peserta + PIN mapel, HP wajib APK sekolah (G-123), Cek kesiapan, ruang dan denah, berita acara per ruang, reset/susulan hanya admin

#### OP-07 Rilis
- [ ] `make release` membuat binary statis + checksum; unit systemd `Restart=always`, `TZ=Asia/Jakarta`, user non-root
- [x] `.env.example` memuat semua variabel config dengan komentar (HO-178)
- [ ] `TRUST_PROXY` dibaca config tetapi tidak dipakai kode: putuskan hapus atau implementasi (HO-178)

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
