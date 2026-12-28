# Lab demo CBT lokal

Lab menyediakan satu database MySQL sintetis, direktori unggahan, dan satu arsip backup tersendiri. Server demo hanya mendengarkan pada `127.0.0.1:18090`. Server utama tetap menggunakan database dan port lokalnya.

## Menjalankan lab baru

Jalankan dari root repo. Siapkan MySQL pengujian lokal, `mysqldump`, serta Python 3.10 atau lebih baru.

```bash
make build
export TEST_DATABASE_DSN="$(grep '^TEST_DATABASE_DSN=' .env | cut -d= -f2- | tr -d "'\"")"
demo_dir="$(mktemp -d /tmp/cbt-demo-lengkap.XXXXXX)"
go run ./scripts/demo-lengkap "$demo_dir"
```

Buka [lab demo](http://127.0.0.1:18090). File `akses-demo.json` di direktori yang dicetak server memuat kredensial sintetis. Direktori itu juga memuat CSV latihan untuk impor siswa, bank soal, dan nilai esai ujian **Matematika VIII · Antrean koreksi esai**. Setiap peluncuran membuat skema `cbt_test_demo_*` baru. Skema dan berkas lab tetap tersedia setelah server berhenti.

## Skenario latihan

| Peran | Menu dan skenario |
| --- | --- |
| Admin | `admin` / `demo12345678` — 4 rombel, 64 siswa, akun aktif dan nonaktif, kelulusan, 3 mapel dan PIN, penugasan guru, semester, konfigurasi sekolah dan logo, impor, ekspor, dan unduh backup |
| Guru | `guru` / `demo12345678` — 51 butir bank soal, lima tipe soal, teks kanan-ke-kiri, gambar, pratinjau, cetak, kisi-kisi, monitor, pengumuman, susulan, koreksi esai, analisis butir, dan ekspor |
| Guru IPA terbatas | `guru-ipa` / `demo12345678` — Kelola ujian IPA kelas VII-A Lab. Ujian IPA rombel lain tersedia untuk menguji perbedaan cakupan |
| Siswa | `LAB-08-001` dengan PIN `741082` dan token `LABVIII` untuk mencoba ujian dari awal. `LAB-08-002` memakai PIN yang sama untuk melihat kondisi terkunci |
| Siswa susulan | `LAB-08-004`, PIN `741082`, ujian Matematika VIII · Ujian susulan |
| Siswa dengan nilai akhir | `LAB-07-004`, PIN `742073`, ujian IPA VII · Hasil dan analisis butir |

Gunakan dua profil browser atau tab privat saat berpindah peran. Untuk melihat pengumuman sebagai siswa, mulai ujian terlebih dahulu, lalu kirim pengumuman dari monitor melalui profil guru yang terpisah. Arsip backup demo dapat diunduh dari menu admin. Tombol backup manual bergantung pada unit systemd pemasangan dan tidak diaktifkan pada lab loopback.
