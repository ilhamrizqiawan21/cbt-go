# PRD: cbt-go

Versi 1.0 (2026-12-07). Disusun oleh Claude untuk disetujui owner.
Dokumen terkait: [ERD](ERD.md), [SCHEMA](SCHEMA.md), [ARCHITECTURE](ARCHITECTURE.md), [DESIGN](DESIGN.md), [DECISION](DECISION.md), [TODO](TODO.md).
Kebutuhan bisnis diambil dari PRD CBT-Sekolah (versi Node) dan pelajaran di `eksekusi/01-TEMUAN.md`.

## 1. Latar belakang
Sekolah menjalankan ujian (SAS, SAT, ujian semester) memakai HP siswa dengan Exambro dan Google Form. Masalah yang berulang:
1. Siswa putus koneksi lalu mengulang dari awal.
2. Teks Arab kecil dan sulit dibaca.
3. Kecurangan: pindah tab, mencari jawaban, memakai dua perangkat.
4. Nilai essay dari kertas tidak tergabung dengan nilai PG.

Versi Node (CBT-Sekolah) menjawab sebagian, tetapi pembacaan kodenya menemukan celah anti-cheat dan integritas (A1–A8, B1). cbt-go dibangun ulang di Go agar satu binary ringan sanggup melayani seluruh siswa di server sekolah, dengan aturan integritas yang benar sejak awal.

## 2. Tujuan dan ukuran keberhasilan
| ID | Tujuan | Ukuran |
|---|---|---|
| T1 | Progres siswa tidak hilang | Login ulang melanjutkan sesi dengan jawaban dan sisa waktu yang sama. 0 jawaban ber-ACK hilang pada uji gangguan |
| T2 | Teks Arab nyaman dibaca | RTL, font Arab lokal, ukuran teks bisa diatur, lolos cek visual di layar 360px |
| T3 | Nilai sesuai aturan sekolah | Nilai akhir otomatis sesuai §5 dan tes tabel lulus |
| T4 | Pengawasan langsung | Monitor menampilkan status ±450 siswa dengan jeda < 3 detik |
| T5 | Kecurangan ditekan tanpa menghukum siswa jujur | Tidak ada penguncian keliru pada uji manual HP (AC-07). Event terlambat tidak mengubah sesi selesai |
| T6 | Tanpa biaya hosting | Berjalan di server LAN sekolah, lulus uji beban 500 klien |

## 3. Pengguna
| Peran | Jumlah | Kebutuhan utama |
|---|---|---|
| Admin | 1–3 | Kelola data master, ujian, pemantauan, backup |
| Guru | ±30 | Kelola soal mapel yang diampu, input nilai essay, lihat hasil |
| Pengawas (P2) | per ruang | Pantau dan buka kunci di ruangnya (sementara dijalankan admin) |
| Siswa | ±450 | Ujian dari HP (Exambro) atau laptop (SEB), jaringan sering putus |

## 4. Ruang lingkup
### Termasuk (v1)
- Tipe soal PG (A–D), menjodohkan, dan essay kertas (soal tampil, jawaban di kertas, nilai diinput guru).
- Sesi tahan putus: timer server, jawaban disimpan lokal lalu disinkron berversi, autofinalize.
- Acak soal dan opsi per siswa dengan urutan tetap (seed di DB).
- Teks Arab/RTL per soal.
- Anti-cheat per perangkat dan log pelanggaran (A1–A8).
- Monitor pengawas realtime: buka kunci, tambah waktu, paksa selesai.
- Penilaian otomatis, input nilai essay, ekspor Excel.
- Impor siswa Excel, cetak kartu login, token ujian opsional.
- Deployment LAN, backup berkala, uji beban.

### Tidak termasuk v1 (butuh centang di `eksekusi/02-KEPUTUSAN.md`)
Essay diketik (B2), opsi E/gambar opsi/Benar-Salah (B3), tahun ajaran dan kenaikan kelas (B4), peran pengawas terpisah (B5), susulan dengan jam mulai (B6, kolom sudah disiapkan), aplikasi native, hosting internet, deteksi HP kedua.

## 5. Aturan penilaian
Sama dengan CBT-Sekolah, disetujui owner (G-018).
- PG: benar = `bobot` poin (bawaan **2**), salah atau kosong = 0.
- Menjodohkan: `bobot` poin hanya bila **semua pasangan benar**, tanpa nilai parsial.
- Essay kertas: guru menginput skor 0..`bobot` per soal (contoh 5 soal × 4).
- Nilai akhir = `round(total poin / total poin maksimal × 100)`.
- Bila ada soal essay yang belum dinilai, `status_koreksi = menunggu_essay` dan nilai belum final.
- Kunci jawaban tidak pernah dikirim ke klien.

## 6. Kebutuhan fungsional
| ID | Kebutuhan | Pri | TODO |
|---|---|---|---|
| FR-01 | Login admin/guru dengan username + password | Must | AU-04 |
| FR-02 | Login siswa dengan nomor peserta + PIN mapel, hanya untuk ujian kelasnya | Must | AU-06 |
| FR-03 | Login ulang melanjutkan sesi; perangkat lama diputus dan tokennya tidak berlaku | Must | AU-06, RT-02 |
| FR-04 | Sisa waktu = `batas_waktu` DB (mulai + durasi + tambahan) − `NOW()` DB | Must | SE-02 |
| FR-05 | Jawaban disimpan lokal, disinkron batch, idempoten dan berversi | Must | JW-01..05 |
| FR-06 | Sesi habis waktu atau terkunci dinilai otomatis | Must | SE-05 |
| FR-07 | Urutan acak tetap sama setelah sambung ulang | Must | SE-03 |
| FR-08 | Soal bisa diberi arah RTL; ukuran teks bisa diatur siswa | Must | UI-03 |
| FR-09 | Penilaian sesuai §5 | Must | NL-01, NL-02 |
| FR-10 | Guru menginput nilai essay per soal (form dan impor Excel) | Must | NL-04 |
| FR-11 | Monitor: online/offline/selesai/terkunci, progres, pelanggaran, perangkat | Must | PW-01 |
| FR-12 | Buka kunci tanpa menghapus data, tambah waktu, paksa selesai | Must | PW-02, SE-06 |
| FR-13 | Anti-cheat: laptop dan HP sama ketat, keduanya wajib fullscreen bila browser mendukung (G-116) | Must | AC-01..06 |
| FR-14 | Pelanggaran dicatat hanya saat `sedang_ujian` dan dari token aktif, dedup 3 detik | Must | AC-01 |
| FR-15 | Soal terkunci selama ada sesi berjalan | Must | BS-07 |
| FR-16 | Token ujian opsional per ujian | Should | UJ-04 |
| FR-17 | Impor siswa Excel, aksi massal, cetak kartu | Must/Should | MS-03..05 |
| FR-18 | Ekspor hasil Excel (PG, essay, akhir, status koreksi) | Must | LP-02 |
| FR-19 | Salin soal antarujian satu mapel | Should | BS-06 |
| FR-20 | Berita acara | Should | PW-04 |
| FR-21 | Log aktivitas admin/guru | Should | LP-04 |

## 7. Kebutuhan non-fungsional
| ID | Kebutuhan |
|---|---|
| NFR-01 | 500 klien serentak lewat LAN: p95 sinkron < 500 ms, error < 1% |
| NFR-02 | Restart server tidak me-logout siswa dan tidak menghilangkan jawaban (sesi login di DB) |
| NFR-03 | Hemat kuota dan offline-first: JS halaman ujian < 50 KB, tanpa CDN |
| NFR-04 | Jam acuan = jam database, Asia/Jakarta |
| NFR-05 | Rate limit login per akun, sadar NAT (banyak siswa satu IP) |
| NFR-06 | Backup tiap 10 menit saat ujian, restore teruji |
| NFR-07 | Tanpa secret di repo; konfigurasi via `.env` |
| NFR-08 | Sesi, pelanggaran, dan penilaian memiliki tes otomatis, termasuk `-race` |
| NFR-09 | Satu binary statis + MySQL; dapat jalan di laptop server 8 GB RAM yang lulus memtest |
| NFR-10 | Antarmuka bahasa Indonesia, kontras WCAG AA, target sentuh ≥ 44px |

## 8. Alur utama
1. **Persiapan:** admin membuat kelas, mapel, guru, dan mengimpor siswa → guru membuat ujian dan soal → admin menugaskan kelas dan mencetak kartu login.
2. **Hari H:** siswa login → memasukkan token (bila ada) → mulai, server menetapkan `batas_waktu` dan seed → mengerjakan, jawaban disinkron → selesai atau waktu habis → dinilai.
3. **Gangguan:** koneksi putus → jawaban antre di perangkat → tersambung lagi → sinkron. Pindah perangkat → login ulang → perangkat lama diputus.
4. **Pelanggaran:** event dari klien → server memeriksa status dan token → dicatat → bila mencapai batas, sesi dikunci → pengawas membuka kunci.
5. **Pasca ujian:** guru menginput nilai essay → nilai final → ekspor.

## 9. Pertanyaan terbuka
| ID | Pertanyaan | Default sementara |
|---|---|---|
| O-1 | Apakah siswa melihat nilai setelah selesai? | Tidak, hanya "jawaban terkirim" |
| O-2 | Batas pelanggaran bawaan | 3, dapat diubah per ujian |
| O-3 | Login siswa memakai PIN atau password? | PIN 6 digit, di-hash |
| O-4 | Aturan penilaian §5 sama dengan versi Node? | Ya (G-018) |
| O-5 | Nama sekolah/kop untuk laporan | Diisi di tabel `pengaturan` |
