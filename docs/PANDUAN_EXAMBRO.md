# Perangkat ujian: APK sekolah dan laptop

Gunakan alamat LAN yang dibagikan pengawas, dengan jalur `/siswa/login`. Uji alamat dari jaringan ruang ujian sebelum membagikan QR atau konfigurasi.

## HP: wajib APK ujian sekolah

Sejak G-123, HP hanya bisa ujian lewat APK ujian sekolah. Exambro dan browser HP biasa ditolak di halaman mulai ujian.

1. Sambungkan HP ke jaringan ujian, buka `/unduh/aplikasi` di browser, lalu pasang APK `cbt-ujian`.
2. Buka APK, masuk dengan nomor peserta ujian dan PIN mapel, pilih ujian, lalu masukkan token bila diminta.
3. Selama ujian, aplikasi terkunci. Keluar hanya dengan PIN keluar dari pengawas (tampil di monitor) dan tercatat sebagai pelanggaran. Keluar tanpa PIN mengunci ujian sampai pengawas membukanya.
4. Setelah status pengumpulan tampil, tunggu pengawas sebelum menutup aplikasi.

Dengan `BUKTI_APLIKASI=wajib` (bawaan), APK juga harus lolos pemeriksaan keamanan Android: APK asli, bootloader terkunci, sistem bawaan. HP yang di-root atau memakai ROM ubahan ditolak; siapkan HP pengganti.

## Laptop

- `BUKTI_APLIKASI=wajib`: laptop juga ditolak bila memakai browser biasa. Untuk lab komputer, pilih salah satu: atur `BUKTI_APLIKASI=ua` (hanya HP yang wajib APK), atau buka alamat khusus laptop `ADDR_LAPTOP` dan tutup port itu dari Wi-Fi siswa di router (lihat `.env.example` dan [DEPLOYMENT](DEPLOYMENT.md)).
- Safe Exam Browser boleh dipakai di laptop sebagai pengunci tambahan. Operator menyiapkan berkas konfigurasi SEB dengan URL siswa sebagai alamat awal, mengizinkan JavaScript, cookie dan penyimpanan lokal, dan menyimpan kata sandi keluar pada pengawas.

## Cek bersama pengawas

- Uji satu akun latihan dari login hingga pengumpulan di HP dan laptop yang dipakai. Pastikan perangkat terdeteksi sesuai jenisnya di monitor.
- Putuskan lalu sambungkan kembali jaringan pada sesi latihan. Tunggu status jawaban tersimpan sebelum pengumpulan.
- Coba keluar dari APK saat ujian latihan: ujian harus terkunci, lalu dibuka dari monitor. Pengawas tetap mengamati ruang ujian.
