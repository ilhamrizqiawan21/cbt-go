# Usulan keputusan (butuh persetujuan owner)
Setelah disetujui, tambahkan sebagai entri baru di docs/DECISION.md. Jangan menghapus entri lama.

| ID | Usulan | Setuju? |
|---|---|---|
| G-031 | Lanjutkan cbt-go. Laravel Go/Rust dan SPA React tidak dipakai; G-011 tetap | [x] G-007 |
| G-032 | Ujian pertama lewat LAN router sekolah, HTTP, `COOKIE_SECURE=false`, `TRUST_PROXY=false`, tanpa port terbuka ke internet. Risiko: lalu lintas tidak terenkripsi; WiFi harus berkata sandi dan terpisah dari tamu | [x] G-008 |
| G-033 | Perilaku anti-cheat mengikuti CBT-Sekolah 64a9679 (A1-A8). Ini mengizinkan rute baru `POST /api/pelanggaran` sesuai kontrak Node | [x] G-009 |
| G-034 | Soal terkunci saat ujian berjalan (adopsi D-022) | [x] G-010 |
| G-035 | Bekukan fitur sampai G3 lulus. B2-B7 hanya dikerjakan bila dicentang di bawah | [x] G-011 |

## Fitur yang benar-benar dipakai pada ujian pertama
- [ ] Essay diketik (B2)
- [ ] Opsi E / gambar opsi / Benar-Salah (B3)
- [ ] Tahun ajaran dan kenaikan kelas (B4)
- [ ] Peran pengawas (B5)
- [ ] Susulan dengan jam mulai (B6)

Bila B2 dicentang, D-006 harus digantikan. Bila ada data nyata di database CBT-Sekolah yang ingin dipindahkan, itu pekerjaan tersendiri (G-006 memisahkan database); beri tahu perancang dulu.
