# Panduan ujian hari H

## H-1

- Operator memeriksa server, penyimpanan, daya dan titik akses setiap ruang. Dari perangkat peserta, buka URL LAN sekolah dan cek `/healthz`.
- Pastikan backup terjadwal berjalan, media kedua terpasang, dan latihan pemulihan berhasil di database latihan. Catat waktu pemulihan. Ikuti [panduan deployment](DEPLOYMENT.md#backup-terjadwal).
- Admin menyiapkan jadwal, durasi, rombel peserta dan token bila ujian memakainya. Jadwal, rombel, token, susulan, dan reset sesi hanya bisa diatur admin.
- Buka **Cek kesiapan** (`/admin/kesiapan`). Selesaikan semua tanda Bahaya: ujian tanpa soal, tanpa rombel, atau PIN mapel yang belum dibuat untuk suatu jenjang. Periksa juga peringatan soal belum lolos verifikasi, jadwal bertumpuk, dan mapel tanpa pengampu.
- Pastikan setiap siswa punya nomor peserta ujian (menu **Siswa**). Siswa tanpa nomor peserta tidak bisa masuk; Cek kesiapan menandainya. Untuk banyak siswa sekaligus: **Siswa > Isi nomor peserta**, unduh daftar, isi kolom `nomor_peserta` di Excel, lalu unggah kembali.
- Atur **Ruang ujian**: buat ruang dan jumlah bangku, jalankan penempatan otomatis, lalu cetak daftar peserta dan denah bangku tiap ruang.
- Buka **PIN ujian** dan cetak PIN mapel per jenjang. Serahkan PIN hanya kepada pengawas ruang.
- Siapkan perangkat pengganti, daya cadangan dan paket soal cetak sesuai prosedur sekolah. Pasang APK ujian sekolah di HP peserta dan uji dengan akun latihan ([panduan perangkat](PANDUAN_EXAMBRO.md)).

## Sebelum ujian

1. Nyalakan perangkat jaringan, server, MySQL, lalu layanan CBT. Periksa `systemctl status cbt-go`, `systemctl list-timers cbt-backup.timer`, dan respons `/healthz` dari ruang ujian.
2. Pengawas membuka **Monitor ujian** pada ujian yang sesuai. Cocokkan judul, kelas dan jumlah peserta dengan daftar peserta ruang. PIN keluar aplikasi HP tampil di monitor; simpan untuk pengawas saja.
3. Peserta membuka APK ujian sekolah, lalu masuk dengan **nomor peserta ujian** dan **PIN mapel** yang dibacakan pengawas. Bagikan token setelah pengawas mengizinkan mulai.
4. Dari monitor, periksa siswa yang belum masuk, offline atau terkunci. Siswa yang keluar dari aplikasi tanpa PIN keluar terkunci sampai pengawas membukanya.

## Saat ada gangguan

| Gangguan | Tindakan |
| --- | --- |
| WiFi terputus | Biarkan halaman ujian tetap terbuka. Pulihkan koneksi dan tunggu status jawaban kembali tersimpan. Jangan hapus data browser. |
| Perangkat siswa mati | Catat waktu kejadian dan periksa sesi di monitor. Ikuti prosedur pindah perangkat sekolah. Verifikasi sisa waktu dan jawaban tersimpan sebelum peserta melanjutkan. |
| Siswa tidak bisa memulai | Pesan "Soal ujian ini belum siap" berarti ujian belum punya soal: hubungi admin. Pesan wajib aplikasi berarti HP belum memakai APK sekolah: unduh dari `/unduh/aplikasi`. |
| Siswa harus mengulang | Hanya admin: halaman susulan ujian, Reset sesi. Jawaban, nilai, dan pelanggaran sesi itu terhapus. Siswa yang berhalangan dijadwalkan susulan di halaman yang sama. |
| Listrik atau server mati | Catat waktu, hentikan pemberian token, lalu pulihkan listrik dan jaringan. Periksa MySQL, layanan CBT, dan sesi pada monitor sebelum membuka ujian kembali. |
| Database gagal pulih | Operator mengikuti [prosedur restore](DEPLOYMENT.md#pulihkan-dan-latihan-restore). Koordinator memutuskan jadwal susulan atau penggunaan paket cetak berdasarkan kondisi ruang. |

## Penutupan

Cocokkan sesi selesai dengan daftar hadir. Cetak berita acara dan daftar hadir dari halaman hasil (rekap) ujian; keduanya bisa dipilih per ruang dan memuat jumlah hadir, tidak hadir, selesai, terkunci, serta baris catatan pengawas. Periksa backup setelah ujian. Simpan arsip dan laporan pada media dengan akses terbatas.

## Akses arsip backup

Arsip backup memuat hash sandi/PIN dan log audit. Jika `CBT_BACKUP_BOLEH_UNDUH=1`, izin berkas arsip adalah `0640`: pemilik dan anggota grup berkas dapat membacanya. Batasi keanggotaan grup tersebut kepada operator yang berwenang dan simpan salinan unduhan pada media dengan akses terbatas.
