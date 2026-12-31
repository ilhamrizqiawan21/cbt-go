# Deployment cbt-go di LAN sekolah

Panduan ini untuk pemasangan satu server cbt-go di jaringan sekolah. Jalankan perintah sebagai administrator server kecuali jika disebutkan lain. Ganti semua nilai dalam tanda `<...>` sebelum menjalankan perintah.

## 1. Topologi LAN

Tempatkan server pada LAN router sekolah dengan IP tetap, misalnya `192.168.10.10`. Aplikasi memakai HTTP di LAN, bukan port yang dibuka ke internet.

```text
HP/laptop siswa dan admin
          |
WiFi sekolah bersandi, bukan jaringan tamu
          |
Router sekolah ---- LAN ---- server cbt-go:8080
                              |
                              +-- MySQL:3306, hanya 127.0.0.1
```

WiFi sekolah harus memakai sandi dan dipisahkan dari jaringan tamu. Atur DHCP reservation atau konfigurasi IP tetap agar alamat server tidak berubah. Jangan meneruskan port aplikasi atau port MySQL ke internet. HTTP tanpa enkripsi adalah risiko yang diterima untuk ujian pertama di LAN sekolah, sesuai G-008. Karena itu, siapa pun yang dapat mengakses jaringan yang sama dapat mengamati lalu lintas HTTP.

## 2. Spesifikasi minimum server

Untuk 450 peserta serentak, gunakan spesifikasi berikut sebagai titik awal:

| Komponen | Minimum perkiraan |
|---|---|
| CPU | 4 core |
| RAM | 8 GiB |
| Disk | 100 GB SSD, dengan ruang kosong untuk database dan log |
| Sistem operasi | Linux 64-bit |

Spesifikasi ini adalah **perkiraan, dikonfirmasi QA-0x**. Beban 450 peserta belum diuji sehingga belum menjadi jaminan kapasitas.

## 3. Pasang MySQL 8.4

Gunakan repositori MySQL resmi yang menyediakan MySQL Community Server 8.4 untuk distro Linux yang dipakai. Contoh berikut berlaku setelah repositori tersebut dipilih pada Debian/Ubuntu:

```sh
sudo apt update
sudo apt install -y mysql-server
sudo systemctl enable --now mysql
mysql --version
```

Hentikan pemasangan jika `mysql --version` bukan seri 8.4. Jangan mengganti MySQL dengan MariaDB.

Tambahkan dua pengaturan berikut pada blok `[mysqld]` konfigurasi MySQL. Pada Debian/Ubuntu, berkas yang umum adalah `/etc/mysql/mysql.conf.d/mysqld.cnf`. Jangan menghapus pengaturan lain yang sudah ada.

```ini
bind-address = 127.0.0.1
default-time-zone = '+07:00'
```

Jika blok `[mysqld]` belum ada, buat blok itu. Setelah menyimpan:

```sh
sudo systemctl restart mysql
sudo ss -ltnp | grep ':3306'
```

Hasil pemeriksaan harus menunjukkan MySQL mendengar di `127.0.0.1:3306`, bukan di alamat LAN.

Buat database dan user aplikasi dari akun administrator MySQL. Ganti `<password-kuat>` dengan sandi acak yang berbeda dari sandi pengembangan. Buka sesi MySQL interaktif, lalu tempel SQL berikut pada prompt `mysql>`. Jangan menaruhnya dalam heredoc atau satu baris shell agar sandi tidak masuk history shell. Perintah ini memberi hak hanya pada `cbt_sekolah_go.*`; tidak ada hak global.

```sh
sudo mysql
```

```sql
CREATE DATABASE IF NOT EXISTS cbt_sekolah_go
  CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER IF NOT EXISTS 'cbt_app'@'127.0.0.1'
  IDENTIFIED BY '<password-kuat>';
ALTER USER 'cbt_app'@'127.0.0.1'
  IDENTIFIED BY '<password-kuat>';
GRANT SELECT, INSERT, UPDATE, DELETE,
      CREATE, ALTER, DROP, INDEX, REFERENCES,
      CREATE TEMPORARY TABLES, LOCK TABLES
  ON cbt_sekolah_go.* TO 'cbt_app'@'127.0.0.1';
FLUSH PRIVILEGES;
SHOW GRANTS FOR 'cbt_app'@'127.0.0.1';
```

`CREATE`, `ALTER`, `DROP`, dan `INDEX` diperlukan karena profil produksi memakai `AUTO_MIGRATE=true`. User aplikasi tidak boleh diberi `GRANT ALL ON *.*`, `CREATE USER`, atau hak administrasi MySQL.

## 4. Siapkan binary dan konfigurasi aplikasi

Jalankan rilis di komputer pengembang yang memiliki Go dan checkout repository yang sudah ditinjau. `make release` menghasilkan binary Linux amd64 berversi dan `SHA256SUMS`.

```sh
VERSI=20261210-01
make release VERSI="$VERSI"
ssh <admin>@<ip-server> 'install -d -m 0700 /tmp/cbt-go'
scp "dist/cbt-go-${VERSI}-linux-amd64" dist/SHA256SUMS .env.example \
  deploy/cbt-go.service <admin>@<ip-server>:/tmp/cbt-go/
```

Lanjutkan perintah berikut pada server sebagai administrator. Jangan menjalankan `make build` di server kecuali server memang disiapkan sebagai mesin pengembang.

Periksa checksum di server sebelum memasang binary:

```sh
cd /tmp/cbt-go
sha256sum -c SHA256SUMS
VERSI=20261210-01
```

Buat user sistem non-root dan folder aplikasi pada server. Jika user sudah ada, lewati perintah `useradd`.

```sh
sudo useradd --system --home-dir /opt/cbt-go --create-home \
  --shell /usr/sbin/nologin cbt-go
sudo install -d -o cbt-go -g cbt-go -m 0750 /opt/cbt-go
```

Simpan binary dengan nama berversi. Nama versi di bawah hanya contoh, bukan flag aplikasi.

```sh
VERSI=20261210-01
sudo install -o cbt-go -g cbt-go -m 0750 \
  "/tmp/cbt-go/cbt-go-${VERSI}-linux-amd64" "/opt/cbt-go/cbt-go-${VERSI}"
sudo ln -sfn "/opt/cbt-go/cbt-go-${VERSI}" /opt/cbt-go/cbt-go
sudo install -o cbt-go -g cbt-go -m 0644 \
  /tmp/cbt-go/.env.example /opt/cbt-go/.env.example
```

Jangan membuat `.env` di checkout pengembang karena file itu berisi sandi produksi. Buat salinannya langsung di server dari templat yang sudah disalin, lalu edit dengan `sudoedit`. Pilih profil produksi di `.env.example`, bukan nilai pengembangan yang aktif di bagian atas file. Pada server, hanya user aplikasi yang boleh membacanya.

```sh
sudo install -o cbt-go -g cbt-go -m 0600 \
  /opt/cbt-go/.env.example /opt/cbt-go/.env
sudoedit /opt/cbt-go/.env
sudo chown cbt-go:cbt-go /opt/cbt-go/.env
sudo chmod 600 /opt/cbt-go/.env
```

Profil produksi membaca variabel berikut dari environment:

| Variabel | Nilai produksi | Fungsi |
|---|---|---|
| `APP_ENV` | `produksi` | Memakai template yang tertanam di binary. |
| `ADDR` | `:8080` | Alamat HTTP aplikasi. Firewall membatasi aksesnya ke subnet LAN. |
| `ADDR_LAPTOP` | kosong, atau `:8081` bila ada ujian di laptop sekolah | Alamat khusus laptop sekolah (G-135): browser laptop boleh ujian tanpa APK di alamat ini. HP tetap wajib APK. Wajib ditutup dari Wi-Fi siswa, lihat bagian firewall. |
| `LOG_LEVEL` | `info` | Tingkat log JSON yang ditulis ke stdout. |
| `DATABASE_DSN` | DSN `cbt_app` ke `127.0.0.1:3306/cbt_sekolah_go` | Koneksi aplikasi ke MySQL. Pertahankan `parseTime=true`, `loc=Asia%2FJakarta`, `multiStatements=false`, dan `time_zone=%27%2B07%3A00%27`. |
| `AUTO_MIGRATE` | `true` | Menjalankan migrasi yang tertanam saat aplikasi mulai. |
| `COOKIE_SECURE` | `false` | Cookie login tetap dikirim melalui HTTP LAN. |
| `CBT_PROXY_LOKAL` | kosong | G-152: `1` hanya bila aplikasi berada di belakang reverse proxy pada mesin yang sama. Lihat catatan IP klien di bawah tabel. |
| `BUKTI_APLIKASI` | `wajib` | EB-07 (G-127): siswa hanya bisa ujian lewat APK sekolah yang lolos key attestation. `ua` = hanya HP wajib APK, laptop boleh browser (lab komputer). `bebas` (G-142) = tanpa gerbang, browser apa pun boleh ujian. |
| `BOBOT_SOAL` | `guru` | G-143: `guru` = guru mengisi bobot tiap soal. `admin` = admin menetapkan poin per tipe soal untuk tiap mapel (halaman Mapel, kolom "Bobot soal"); editor soal guru tidak menampilkan bobot. Mengubah bobot mapel ikut mengubah soal ujian yang belum dimulai; ujian yang sedang berjalan atau selesai tidak berubah. |
| `APK_SIDIK` | kosong | Sidik SHA-256 penanda tangan APK yang diterima; kosong = kunci rilis sekolah. |
| `APK_DIR` | `/var/lib/cbt-go/apk` | Folder `cbt-ujian-<versi>.apk` yang dibagikan di `/unduh/aplikasi` (EB-04). Bawaan `./data/apk`. Pada systemd dengan `ProtectSystem=strict` cukup dapat dibaca. |

Jangan menyalin `TEST_DATABASE_DSN` ke server sekolah. Pastikan hanya ada satu `DATABASE_DSN` aktif dan sandinya bukan `cbt_dev_only`.

`COOKIE_SECURE=false` wajib untuk topologi G-008 karena akses siswa adalah `http://`. Jika diubah menjadi `true` tanpa HTTPS, browser tidak mengirim cookie login sehingga login gagal. Nilai `false` juga berarti cookie melintas pada HTTP tanpa enkripsi, sehingga akses jaringan harus dibatasi oleh WiFi bersandi, pemisahan jaringan tamu, dan firewall.

IP klien diambil dari koneksi langsung sesuai topologi G-008 tanpa reverse proxy.

Bila aplikasi dipasang di belakang reverse proxy HTTPS pada mesin yang sama (G-152), isi `ADDR=127.0.0.1:<port>`, `COOKIE_SECURE=true`, dan `CBT_PROXY_LOKAL=1`. IP klien lalu dibaca dari entri terakhir `X-Forwarded-For`, hanya untuk koneksi dari loopback, sehingga proxy wajib menambahkan header itu (`mod_proxy_http` Apache melakukannya secara bawaan). Tanpa `CBT_PROXY_LOKAL=1`, semua siswa terbaca sebagai satu IP dan berbagi batas percobaan login.

## 5. Atur firewall

Ganti `<subnet-lan>` dengan subnet siswa dan admin, misalnya `192.168.10.0/24`. SSH dan aplikasi dibuka hanya dari subnet tersebut. Jangan membuka port 3306 ke LAN.

Sebelum mengaktifkan firewall, pastikan Anda masih memiliki sesi SSH aktif dan aturan SSH dari subnet administrator sudah benar. Jalankan blok berikut tanpa `ufw --force enable`, lalu periksa aturan yang akan dipakai. Jangan lanjut jika port 22 dari subnet administrator belum terlihat.

```sh
sudo apt install -y ufw
sudo ufw default deny incoming
sudo ufw default allow outgoing
sudo ufw allow from <subnet-lan> to any port 22 proto tcp
sudo ufw allow from <subnet-lan> to any port 8080 proto tcp
sudo ufw deny 3306/tcp
sudo ufw status verbose
sudo ufw show added
```

Periksa dan hapus aturan lama yang membuka port 22 atau 8080 dari semua alamat. `ufw default deny incoming` menolak koneksi masuk lain. Pemeriksaan MySQL pada langkah sebelumnya harus tetap menunjukkan `127.0.0.1:3306`. Setelah hasil `ufw show added` benar, aktifkan firewall sebagai langkah terakhir:

```sh
sudo ufw --force enable
sudo ufw status verbose
```

**Alamat khusus laptop (`ADDR_LAPTOP`).** "Situs desktop" di Chrome HP terbaca sebagai laptop, jadi alamat ini harus tertutup dari Wi-Fi siswa. Bila lab memakai subnet sendiri dan alamat asalnya terlihat dari server, buka portnya hanya untuk subnet itu:

```sh
sudo ufw allow from <subnet-lab> to any port 8081 proto tcp
```

Bila router lab atau router Wi-Fi memakai NAT, server hanya melihat alamat router. Pasang pemblokiran port 8081 di router Wi-Fi siswa. Uji sebelum ujian: dari HP di Wi-Fi siswa, `http://<ip-server>:8081` harus tidak terbuka.

## 6. Jalankan sebagai layanan

Pasang unit systemd dari artefak yang sudah disalin ke `/tmp/cbt-go/`, lalu aktifkan layanan setelah binary dan `.env` siap:

```sh
sudo install -o root -g root -m 0644 \
  /tmp/cbt-go/cbt-go.service /etc/systemd/system/cbt-go.service
sudo systemctl daemon-reload
sudo systemctl enable --now cbt-go
sudo systemctl status cbt-go --no-pager
sudo journalctl -u cbt-go -f
```

Layanan berjalan sebagai user non-root `cbt-go`, membaca konfigurasi yang sama dari `/opt/cbt-go/.env`, dan otomatis dimulai ulang bila proses berhenti.

Untuk diagnosis interaktif yang harus menjalankan binary manual, hentikan layanan terlebih dahulu:

```sh
sudo systemctl stop cbt-go
```

Jangan menjalankan proses manual bersamaan dengan layanan karena keduanya memakai port 8080.

## 7. Buat admin pertama

Tidak ada akun bawaan. Jalankan perintah berikut dari terminal interaktif sebagai administrator biasa. `sudo` menjalankan proses sebagai `cbt-go`, memuat environment dari `/opt/cbt-go/.env`, dan meneruskan terminal sehingga sandi dibaca dua kali oleh `term.ReadPassword`. Jangan memakai pipe, redirection, atau mode tanpa TTY.

```sh
sudo -u cbt-go sh -c 'cd /opt/cbt-go && set -a && . ./.env && set +a && exec ./cbt-go admin buat --username <nama>'
```

## 8. Cek kesehatan dan login dari LAN

Dari server atau perangkat yang berada di subnet LAN:

```sh
curl -i http://<ip-server>:8080/healthz
```

Kondisi sehat menghasilkan HTTP `200` dengan JSON `{"status":"ok"}`. Jika aplikasi hidup tetapi koneksi MySQL gagal, hasilnya HTTP `503` dengan JSON `{"status":"db_down"}`. Rute ini melakukan ping database dengan batas dua detik dan tidak memerlukan login.

Dari HP atau laptop di LAN, buka `http://<ip-server>:8080/login`, lalu login memakai admin yang baru dibuat. Jika halaman tidak terbuka, periksa IP tetap, subnet WiFi, firewall port 8080, dan apakah proses aplikasi masih berjalan.

## Aplikasi ujian Android (EB-04, EB-07)

Dengan `BUKTI_APLIKASI=wajib` (bawaan), siswa hanya bisa ujian lewat APK sekolah yang lolos pemeriksaan keamanan. Siapkan sebelum hari ujian:

1. Di mesin build (berinternet, toolchain `scripts/android-env.sh`, keystore rilis `~/.config/cbt-go/rilis.*`): `make perbarui-bukti-aplikasi`, lalu build binary server, lalu `make apk APK_SERVER=http://<IP-server>:8080/`. Hasil: `output/cbt-ujian-<versi>.apk`, sidik penanda tangan harus `fd04cc61...d9ee`.
2. Salin APK ke `APK_DIR` server (mis. `/var/lib/cbt-go/apk/`), dapat dibaca user layanan. Versi tertinggi yang dibagikan.
3. Siswa membuka `http://<IP-server>:8080/unduh/aplikasi` di browser HP, mengunduh, dan memasang. Bandingkan SHA-256 di halaman itu dengan keluaran `make apk`.
4. Gladi: satu HP dengan Opsi pengembang mati masuk, buka ujian, dan halaman "Memeriksa aplikasi ujian" berlanjut ke konfirmasi. Log server memuat `bukti aplikasi lolos`; penolakan tercatat `bukti aplikasi ditolak` dengan alasan.
5. Lab komputer tanpa HP: set `BUKTI_APLIKASI=ua`, restart layanan.

## Backup terjadwal

Salin berkas dari komputer pengelola ke server.

```bash
ssh operator@server mkdir -p /tmp/cbt-go
scp deploy/cbt-{backup,restore}.sh deploy/cbt-backup-media.py deploy/cbt-backup.{service,timer} deploy/backup.env.example operator@server:/tmp/cbt-go/
```

Pada server, pasang skrip dan unit sebagai root. Jalankan `useradd` satu kali.

```bash
sudo useradd --system --user-group --shell /usr/sbin/nologin cbt-backup
sudo install -d -m 0700 -o cbt-backup -g cbt-backup /var/backups/cbt-go
sudo install -d -m 0755 /etc/cbt-go
sudo install -m 0755 /tmp/cbt-go/cbt-{backup,restore}.sh /opt/cbt-go/
sudo install -m 0644 /tmp/cbt-go/cbt-backup-media.py /opt/cbt-go/
sudo install -m 0644 /tmp/cbt-go/cbt-backup.{service,timer} /etc/systemd/system/
sudo install -m 0644 /tmp/cbt-go/backup.env.example /etc/cbt-go/backup.env
sudo install -m 0600 -o cbt-backup -g cbt-backup /dev/null /etc/cbt-go/backup.cnf
sudoedit /etc/cbt-go/backup.cnf
```

Di MySQL, buat akun backup melalui sesi admin interaktif. Ganti nilai sandi dengan sandi unik sebelum menjalankan perintah.

```sql
CREATE USER 'cbt_backup'@'127.0.0.1' IDENTIFIED BY '<sandi>';
GRANT SELECT ON cbt_sekolah_go.* TO 'cbt_backup'@'127.0.0.1';
SHOW GRANTS FOR 'cbt_backup'@'127.0.0.1';
```

Isi `backup.cnf` dengan bagian berikut dan sandi yang sama.

```ini
[client]
host=127.0.0.1
user=cbt_backup
password=<sandi>
```

Untuk media kedua, pasang sistem berkas yang mendukung izin Unix, misalnya ext4. Daftarkan UUID dan opsi `nofail` di `/etc/fstab`, lalu pasang media di `/mnt/cbt-backup`. Beri akun sistem backup izin tulis sesudah media terpasang. Isi `CBT_BACKUP_SALINAN=/mnt/cbt-backup` di `backup.env`. Tambahkan drop-in dengan `sudo systemctl edit cbt-backup.service`.

```ini
[Service]
ReadWritePaths=/mnt/cbt-backup
```

```bash
sudo systemctl daemon-reload
sudo systemctl start cbt-backup.service
sudo systemctl enable --now cbt-backup.timer
systemctl list-timers cbt-backup.timer
sudo journalctl -u cbt-backup.service -n 20
sudo ls -lt /var/backups/cbt-go
```

Timer berjalan setiap 10 menit. Retensi bawaan 24 jam. Bila media kedua hilang, backup utama tetap tersimpan dan unit mencatat kegagalan di journal.

### Unduhan admin

Aktifkan akses baca arsip utama hanya bila admin aplikasi boleh mengunduh seluruh isi database. Jalankan pada server.

```bash
sudo chgrp cbt-go /var/backups/cbt-go
sudo chmod 2750 /var/backups/cbt-go
sudoedit /etc/cbt-go/backup.env
sudo systemctl edit cbt-go.service
```

Tambahkan `CBT_BACKUP_BOLEH_UNDUH=1` pada `backup.env`. Gunakan drop-in berikut untuk unit aplikasi.

```ini
[Service]
Environment=CBT_BACKUP_UNDUH_DIR=/var/backups/cbt-go
```

Jalankan `sudo systemctl daemon-reload`, `sudo systemctl restart cbt-go.service`, lalu `sudo systemctl start cbt-backup.service`. Unduh arsip baru melalui **Pengaturan → Unduh backup**. Arsip lama dengan mode 0600 memerlukan perubahan izin oleh operator bila perlu disediakan lewat UI.

Untuk tombol **Buat backup**, pasang unit `cbt-backup.path` dan versi terbaru `cbt-backup.service`. Buat direktori dengan akses tulis untuk dua akun layanan saja.

```bash
sudo install -d -o cbt-backup -g cbt-go -m 0770 /var/lib/cbt-backup-permintaan
sudo systemctl enable --now cbt-backup.path
```

Tambahkan ke drop-in `cbt-go.service` yang mengatur unduhan backup.

```ini
[Service]
Environment=CBT_BACKUP_MANUAL=1
ReadWritePaths=/var/lib/cbt-backup-permintaan
```

Muat ulang konfigurasi systemd dan mulai ulang `cbt-go.service`. Tombol mengantrekan permintaan, lalu unit backup yang sama dengan timer membuat arsip. Periksa arsip baru lewat panel dan gunakan `journalctl -u cbt-backup.service` bila arsip gagal dibuat.


### Sertakan gambar dalam arsip backup

Siapkan `python3` versi 3.10 atau lebih baru dan pasang `cbt-backup-media.py` di direktori yang sama dengan `cbt-backup.sh`. Isi `CBT_BACKUP_UPLOAD_DIR` di `backup.env` dengan jalur absolut yang sama dengan `UPLOAD_DIR` aplikasi. Akun `cbt-backup` harus dapat membaca direktori dan gambar. Jika direktori dan gambar memakai grup `cbt-go`, tambahkan drop-in unit backup berikut dan jalankan `sudo systemctl daemon-reload`.

```ini
[Service]
SupplementaryGroups=cbt-go
```

Direktori gambar harus terbaca di dalam sandbox unit backup. Backup memeriksa rujukan gambar soal, opsi, dan foto latar dari snapshot SQL sebelum mengemasnya ke arsip `.sql.gz` yang sama. Jika berkas yang dirujuk snapshot hilang atau gagal dibaca, unit melaporkan backup sebagian dengan kode keluar `2`. Arsip SQL tetap terbit. Periksa log unit dan ulangi backup setelah penyebabnya ditangani untuk memperoleh arsip lengkap.

## Pulihkan dan latihan restore

Latih pemulihan secara berkala menggunakan arsip terbaru dan database kosong. Ganti nama arsip pada perintah berikut dengan nama berkas yang diperiksa.

```bash
sudo CBT_RESTORE_CNF= /opt/cbt-go/cbt-restore.sh /var/backups/cbt-go/cbt_sekolah_go-YYYYMMDD-HHMMSS.sql.gz cbt_latihan_pulih
```

Untuk arsip yang menyertakan gambar, tambahkan `CBT_RESTORE_UPLOAD_DIR=/jalur/direktori/tujuan` pada perintah. Gunakan direktori latihan yang sudah dibuat untuk latihan, atau direktori unggahan aplikasi untuk pemulihan produksi. Direktori tujuan menentukan grup berkas. Skrip menerima berkas identik yang sudah ada dan menghentikan pemulihan jika menemukan nama sama dengan isi berbeda.

Catat waktu pemulihan dan bandingkan jumlah baris yang dicetak dengan jumlah pada sumber saat backup diambil. Setelah verifikasi, hapus database latihan lewat sesi admin MySQL.

Untuk pemulihan produksi, hentikan `cbt-go.service` dan jalankan `sudo systemctl start cbt-backup.service` untuk membuat backup pengaman. Pastikan arsip pengaman dan arsip pemulihan tersedia. Operator menghapus dan membuat ulang database tujuan melalui `sudo mysql` interaktif setelah memastikan nama database. Pulihkan dengan perintah di atas memakai nama database produksi, jalankan kembali layanan, lalu periksa `/healthz` dan login.


## 9. Rollback binary

Simpan setiap binary lama dengan nama versi. Untuk rollback layanan:

```sh
sudo ln -sfn /opt/cbt-go/cbt-go-<versi-lama> /opt/cbt-go/cbt-go
sudo systemctl restart cbt-go
sudo systemctl status cbt-go --no-pager
sudo -u cbt-go sh -c 'cd /opt/cbt-go && ./cbt-go versi'
```

Verifikasi lagi `/healthz` dan login admin.

Rollback binary tidak membalikkan migrasi database secara otomatis. Jika binary baru sudah menjalankan migrasi, jangan kembali ke binary lama sebelum database dipulihkan dari backup yang sesuai. Ikuti bagian [Pulihkan dan latihan restore](#pulihkan-dan-latihan-restore).

## 10. Belum tersedia

Fitur berikut belum tersedia di repository ini:

- Pengecekan koneksi dari setiap area jaringan sekolah dikerjakan di OP-05.
