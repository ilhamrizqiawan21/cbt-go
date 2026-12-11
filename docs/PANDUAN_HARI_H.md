# Panduan ujian hari H

## H-1

- Operator memeriksa server, penyimpanan, daya dan titik akses setiap ruang. Dari perangkat peserta, buka URL LAN sekolah dan cek `/healthz`.
- Pastikan backup terjadwal berjalan, media kedua terpasang, dan latihan pemulihan berhasil di database latihan. Catat waktu pemulihan. Ikuti [panduan deployment](DEPLOYMENT.md#backup-terjadwal).
- Siapkan jadwal, durasi, kelas peserta dan token bila ujian memakainya. Periksa daftar peserta dan cetak kartu login. Serahkan kartu hanya kepada pemiliknya.
- Siapkan perangkat pengganti, daya cadangan dan paket soal cetak sesuai prosedur sekolah. Uji [Exambro atau SEB](PANDUAN_EXAMBRO.md) dengan akun latihan pada perangkat yang dipakai peserta.

## Sebelum ujian

1. Nyalakan perangkat jaringan, server, MySQL, lalu layanan CBT. Periksa `systemctl status cbt-go`, `systemctl list-timers cbt-backup.timer`, dan respons `/healthz` dari ruang ujian.
2. Pengawas membuka monitor pada ujian yang sesuai. Cocokkan judul, kelas dan jumlah peserta dengan daftar hadir. Bagikan token setelah pengawas mengizinkan mulai.
3. Minta peserta masuk ke `/siswa/login` dengan NIS dan PIN. Periksa siswa yang belum masuk, offline atau terkunci dari monitor.

## Saat ada gangguan

| Gangguan | Tindakan |
| --- | --- |
| WiFi terputus | Biarkan halaman ujian tetap terbuka. Pulihkan koneksi dan tunggu status jawaban kembali tersimpan. Jangan hapus data browser. |
| Perangkat siswa mati | Catat waktu kejadian dan periksa sesi di monitor. Ikuti prosedur pindah perangkat sekolah. Verifikasi sisa waktu dan jawaban tersimpan sebelum peserta melanjutkan. |
| Listrik atau server mati | Catat waktu, hentikan pemberian token, lalu pulihkan listrik dan jaringan. Periksa MySQL, layanan CBT, dan sesi pada monitor sebelum membuka ujian kembali. |
| Database gagal pulih | Operator mengikuti [prosedur restore](DEPLOYMENT.md#pulihkan-dan-latihan-restore). Koordinator memutuskan jadwal susulan atau penggunaan paket cetak berdasarkan kondisi ruang. |

## Penutupan

Cocokkan sesi selesai dengan daftar hadir, catat insiden dalam berita acara, dan periksa backup setelah ujian. Simpan arsip dan laporan pada media dengan akses terbatas.

## Akses arsip backup

Arsip backup memuat hash sandi/PIN dan log audit. Jika `CBT_BACKUP_BOLEH_UNDUH=1`, izin berkas arsip adalah `0640`: pemilik dan anggota grup berkas dapat membacanya. Batasi keanggotaan grup tersebut kepada operator yang berwenang dan simpan salinan unduhan pada media dengan akses terbatas.
