# Mockup cbt-go (UI-00)

Sumber: `cbt-go.figcraft` (FigCraft). PNG di `png/` adalah ekspor untuk dibaca tanpa FigCraft.
Semua nama dan angka di mockup adalah ilustrasi, bukan data nyata.
Status: **disetujui owner (GV-02, G-055, 2026-12-08)**. Kode per halaman dikerjakan Gemini mengikuti mockup ini (G-023).

## Sistem di dalam file
- Variabel `Tema` (mode Terang/Gelap) berisi semua token indigo-pulse. Frame mana pun bisa diganti mode lewat variabel, tidak ada warna lepas.
- Komponen: Ikon/* (49 Lucide), Tombol (6 varian), Tombol ikon (4), Badge status (5), Field (Normal/Galat/Fokus), Menu sidebar (Biasa/Aktif), Opsi jawaban (Biasa/Dipilih), Nomor soal (Belum/Dijawab/Ragu/Dibuka), Kartu monitor siswa (5 status), Sidebar admin, Topbar.

## Halaman
| Halaman FigCraft | Frame | PNG | Catatan |
|---|---|---|---|
| 1 · Komponen | Lembar komponen Terang / Gelap | `m1-komponen-terang.png`, `m1-komponen-gelap.png` | Warna, tipografi, tombol, form, status, kartu ringkasan, tabel, dialog, toast, kosong |
| 2 · Admin | A1 Beranda | `a1-admin-beranda.png` | Fokus: ujian berlangsung + perlu tindakan |
| | A2 Siswa | `a2-admin-siswa.png` | Tabel standar 03 |
| | A3 Monitor ujian | `a3-admin-monitor.png` | Kartu per siswa, saring status, tambah waktu, tutup ujian |
| | A4 Menu ponsel | `a4-admin-menu-ponsel.png` | Sheet sidebar, item 44 px, tombol tutup |
| 3 · Guru | G1 Editor soal | `g1-guru-editor-soal.png` | Halaman penuh + pratinjau siswa (override standar 04) |
| | G2 Penilaian essay | `g2-guru-penilaian-essay.png` | Skor per soal, galat skor > bobot, nilai akhir |
| 4 · Siswa (HP, Exambro) | S1 Masuk, S2 Konfirmasi + token, S3 Soal, S4 Terkunci, S5 Koneksi terputus, S6 Jawaban terkirim | `s1`..`s6` | 360 px, target sentuh 44 px |
| 4 · Siswa (laptop, SEB) | L1 Soal (navigasi di panel kanan), L2 Keluar layar penuh | `l1`, `l2` | 1366×768, layar penuh wajib |
| 5 · Publik | P1 Masuk guru/admin | `p1-publik-masuk.png` | Galat sisa percobaan (rate limit) |

## Belum dibuat (UI-00b)
Admin: jadwal ujian + form, kelas, guru dan mapel, rekap nilai, pelanggaran, pengaturan, backup, dialog buka kunci. Guru: beranda, ujian saya, daftar bank soal, soal menjodohkan. Versi gelap untuk halaman (komponen sudah punya). Admin tablet.

## Audit FigCraft (design.audit, 2026-12-07)
- 166 temuan jarak di luar grid 4 px diperbaiki otomatis (`design.fix`). Field label→input sengaja 6 px (aturan standar 01).
- 2 temuan `layout.clipped` di S3/S5 disengaja: area soal di HP menggulir.
- Ukuran huruf 22/26/28 hanya untuk teks Arab (Amiri), sesuai override proyek.
