# API siswa (JSON)

Kontrak HTTP untuk halaman ujian. Domain di `internal/sesi`; handler di `internal/apisiswa` (AU-12a), pemasangan aplikasi di AU-12b. Semua respons galat memakai bentuk `httpx` (`{"error": {"kode": ..., "pesan": ...}}`) dan dipetakan dari sentinel `internal/galat`.

Semua rute di bawah memerlukan pelaku siswa dari cookie sesi yang sah. Staf mendapat 403 `terlarang`; tanpa login mendapat 401 `belum_masuk`. Identitas siswa, hash perangkat, dan jenis perangkat berasal dari pelaku login, bukan body atau query. `{id}` harus bilangan uint64 lebih dari nol; selain itu 404 `tidak_ditemukan`.

Respons API memasang `Cache-Control: no-store`. Body JSON wajib memakai `Content-Type: application/json`; field asing, JSON rusak, dan nilai JSON tambahan ditolak 400 `tidak_valid`. POST dilindungi pemeriksaan cross-origin oleh router aplikasi.

Klien membedakan layar ujian dari **`error.kode`**, bukan hanya status HTTP: 403 dapat berarti `sesi_tidak_aktif`, `waktu_habis`, atau `terlarang`; 409 dapat berarti `token_lama` atau `sudah_selesai`. Galat internal menghasilkan 500 `internal` dengan pesan generik tanpa detail DB.

## Sinkron jawaban (JW-01, G-054)

`POST /api/sesi/{id}/jawaban`

Autentikasi: cookie sesi siswa. Device token diambil dari sesi login, tidak dikirim di body. Body maks 256 KB (413 bila lebih, diperiksa di handler).

Request:
```json
{"item": [{"soal_id": 12, "isi": "B", "versi": 7},
          {"soal_id": 13, "isi": {"k1": "n3"}, "versi": 2},
          {"soal_id": 14, "isi": null, "versi": 4}]}
```
- `isi`: PG `"A"`..`"D"`; menjodohkan objek kiri -> kanan (boleh sebagian); `null` mengosongkan jawaban. Essay kertas tidak dijawab di aplikasi.
- `versi`: naik per soal di klien, mulai 1. Setelah memuat soal (`GET /api/sesi/{id}/soal`), klien melanjutkan dari `max(versi lokal, versi dari server) + 1`.
- Maks 100 item per batch, `isi` maks 30 KB per item.

Respons 200:
```json
{"ack": [{"soal_id": 12, "versi": 7, "status": "ok"},
         {"soal_id": 13, "versi": 2, "status": "basi"},
         {"soal_id": 14, "versi": 4, "status": "tidak_sah"}],
 "sesi": {"sesi_id": 5, "ujian_id": 2, "status": "sedang_ujian", "batas_waktu": "...",
          "sisa_detik": 1234, "pelanggaran": 0, "batas_pelanggaran": 3}}
```
| status | Arti | Tindakan klien |
|---|---|---|
| `ok` | Tersimpan, atau versi dan isi yang sama sudah tersimpan | Hapus dari antrean |
| `basi` | Server punya versi lebih baru | Hapus dari antrean |
| `konflik` | Versi sudah dipakai oleh jawaban yang berbeda | Kirim ulang jawaban lokal dengan versi berikutnya |
| `tidak_sah` | Item ditolak validasi | Hapus dari antrean, tampilkan peringatan |

`ack` berurutan dan berjumlah sama dengan `item`. Batch kosong (`"item": []`) sah dan dipakai untuk menyinkronkan timer. Timer klien selalu disetel ulang dari `sesi.sisa_detik`.

Galat level request (seluruh batch tidak disimpan):
| HTTP | Kode | Sentinel | Kapan | Tindakan klien |
|---|---|---|---|---|
| 400 | `tidak_valid` | `ErrInputTidakSah` | Lebih dari 100 item, item tiada/null, JSON rusak atau field asing | Perbaiki atau pecah batch |
| 401 | `belum_masuk` | – | Tidak login | Ke halaman login |
| 403 | `terlarang` | `galat.ErrTerlarang` | Pelaku bukan siswa | Tolak akses |
| 403 | `sesi_tidak_aktif` | `ErrSesiTidakAktif` | Terkunci atau belum mulai | Simpan antrean, kirim lagi setelah dibuka |
| 403 | `waktu_habis` | `ErrWaktuHabis` | Tepat pada atau lewat batas waktu (tanpa tenggang) | Layar waktu habis; buang antrean |
| 404 | `tidak_ditemukan` | `ErrSesiTidakAda` | ID tidak sah/tidak ada/milik siswa lain | Ke beranda |
| 409 | `token_lama` | `ErrTokenLama` | Sesi diambil perangkat lain | Layar diambil alih; buang antrean |
| 409 | `sudah_selesai` | `ErrSudahSelesai` | Sesi sudah selesai | Layar selesai; buang antrean |
| 413 | `terlalu_besar` | – | Body > 256 KB (262.144 byte) | Pecah batch |
| 415 | `jenis_konten` | – | Content-Type bukan JSON | Kirim application/json |
| 500 | `internal` | – | Galat internal | Coba ulang; simpan antrean |

Selesai oleh siswa (G-047): klien mengirim batch terakhir lebih dulu, menunggu ACK, baru memanggil selesai. Jawaban yang sudah ber-ACK selalu ikut dinilai, karena Sinkron dan Selesai sama-sama mengunci baris sesi.


## Muat soal sesi

`GET /api/sesi/{id}/soal`

Request tanpa body. Respons 200 berupa `Muatan`: field Info rata dan daftar soal menurut urutan siswa, tanpa kunci atau bobot.

```json
{"sesi_id":5,"ujian_id":2,"status":"sedang_ujian","batas_waktu":"2026-12-08T10:00:00+07:00","sisa_detik":120,"pelanggaran":0,"batas_pelanggaran":3,"soal":[{"id":12,"urutan":1,"tipe":"pg","pertanyaan":"Pertanyaan ujian","arah_teks":"ltr","opsi":[{"id":"A","teks":"Pilihan A"},{"id":"B","teks":"Pilihan B"},{"id":"C","teks":"Pilihan C"},{"id":"D","teks":"Pilihan D"}],"jawaban":"B","versi":7}]}
```

Pada status `keluar_paksa`, respons tetap 200 dengan Info dan `soal:null` untuk layar terkunci. Versi jawaban dipakai klien untuk melanjutkan versi lokal.

| HTTP | Kode | Kapan |
|---|---|---|
| 401 | `belum_masuk` | Tidak login |
| 403 | `terlarang` | Pelaku staf |
| 403 | `sesi_tidak_aktif` | Sesi belum mulai |
| 404 | `tidak_ditemukan` | ID tidak sah, sesi tidak ada, atau milik siswa lain |
| 409 | `token_lama` | Perangkat login tidak cocok |
| 409 | `sudah_selesai` | Sesi sudah selesai |
| 500 | `internal` | Galat internal |

Soal bergambar menyertakan field opsional `gambar` berisi nama berkas. Klien memuatnya melalui `GET /media/soal/{nama}`. Rute memakai sesi login staf atau siswa, mengembalikan 401 bila anonim dan 404 bila nama atau berkas tidak ditemukan. Respons sukses memakai `Content-Type` sesuai ekstensi, `X-Content-Type-Options: nosniff`, dan `Cache-Control: private, max-age=3600`.

## Selesai dan kumpulkan

`POST /api/sesi/{id}/selesai`

Request tanpa body; body yang dikirim diabaikan. Klien mengirim jawaban terakhir melalui rute sinkron dan menunggu ACK lebih dahulu. Respons 200 berupa Info; nilai tidak dikirim ke siswa.

Pengumpulan otomatis saat hitung mundur klien habis memakai `POST /api/sesi/{id}/selesai?otomatis=1` (G-133). Server mengakhiri sesi hanya bila batas waktu DB sudah lewat; bila pengawas sudah menambah waktu, sesi tidak diubah dan respons 200 berstatus `sedang_ujian` dengan `sisa_detik` terbaru, lalu klien menutup layar waktu habis dan melanjutkan ujian.

```json
{"sesi_id":5,"ujian_id":2,"status":"selesai","cara_selesai":"siswa","batas_waktu":"2026-12-08T10:00:00+07:00","sisa_detik":120,"pelanggaran":0,"batas_pelanggaran":3}
```

Jika waktu sudah habis saat dikumpulkan, `cara_selesai` adalah `waktu_habis`.

| HTTP | Kode | Kapan |
|---|---|---|
| 400 | `tidak_valid` | Identitas perangkat tidak sah |
| 401 | `belum_masuk` | Tidak login |
| 403 | `terlarang` | Pelaku staf |
| 403 | `sesi_tidak_aktif` | Sesi terkunci atau belum mulai |
| 404 | `tidak_ditemukan` | ID tidak sah, sesi tidak ada, atau milik siswa lain |
| 409 | `token_lama` | Perangkat login tidak cocok |
| 409 | `sudah_selesai` | Sesi sudah selesai |
| 500 | `internal` | Galat internal |

## Detak sesi

`POST /api/sesi/{id}/detak`

Request tanpa body. Respons **204 tanpa body**. Domain membatasi pembaruan `terakhir_aktif` paling sering sekali setiap 15 detik.

| HTTP | Kode | Kapan |
|---|---|---|
| 400 | `tidak_valid` | Identitas perangkat tidak sah |
| 401 | `belum_masuk` | Tidak login |
| 403 | `terlarang` | Pelaku staf |
| 403 | `sesi_tidak_aktif` | Sesi bukan sedang_ujian |
| 404 | `tidak_ditemukan` | ID tidak sah, sesi tidak ada, atau milik siswa lain |
| 409 | `token_lama` | Perangkat login tidak cocok |
| 500 | `internal` | Galat internal |

## Catat pelanggaran

`POST /api/sesi/{id}/pelanggaran`

Body maksimum **1 KB (1.024 byte)**, Content-Type application/json.

```json
{"jenis":"pindah_tab"}
```

Jenis yang sah: `pindah_tab`, `blur`, `keluar_fullscreen`, `copy_paste`. Respons 200 berupa HasilPelanggaran: `diabaikan` dan seluruh field Info rata, bukan di bawah field `sesi`.

```json
{"diabaikan":false,"sesi_id":5,"ujian_id":2,"status":"keluar_paksa","batas_waktu":"2026-12-08T10:00:00+07:00","sisa_detik":120,"pelanggaran":3,"batas_pelanggaran":3}
```

`diabaikan:true` berarti tidak ada baris baru, misalnya dedup jenis yang sama dalam 3 detik, atau waktu ujian sudah habis. `status:keluar_paksa` mengarahkan klien ke layar terkunci. Aturan A1/A2/A5 tetap melalui Catat; wire format Node diganti sesuai G-062, dengan sesi dari path.

| HTTP | Kode | Kapan |
|---|---|---|
| 400 | `tidak_valid` | Jenis tidak sah (termasuk contextmenu), JSON rusak, field asing, atau identitas perangkat tidak sah |
| 401 | `belum_masuk` | Tidak login |
| 403 | `terlarang` | Pelaku staf |
| 403 | `sesi_tidak_aktif` | Sesi terkunci, selesai, atau belum mulai |
| 404 | `tidak_ditemukan` | ID tidak sah, sesi tidak ada, atau milik siswa lain |
| 409 | `token_lama` | Perangkat login tidak cocok |
| 413 | `terlalu_besar` | Body > 1 KB |
| 415 | `jenis_konten` | Content-Type bukan JSON |
| 500 | `internal` | Galat internal |

Method selain yang terdaftar mendapat 405 dari ServeMux. Pemasangan rute ke main.go menjadi bagian AU-12b; event realtime ditambahkan pada tiket RT.

## Pembaruan status tanpa realtime (RT-01, G-066)

v1 tidak memakai WebSocket atau SSE. Semua pembaruan lewat polling HTTP ke rute yang sudah ada; database tetap satu-satunya sumber keadaan.

### Siklus klien halaman ujian siswa (UI-03)
| Kapan | Panggilan | Catatan |
|---|---|---|
| Halaman dibuka | `GET /api/sesi/{id}/soal` | Status `keluar_paksa` -> layar terkunci, `soal:null` |
| Jawaban berubah | `POST /api/sesi/{id}/jawaban` setelah debounce 1 detik | Maks 100 item per batch, satu request berjalan sekaligus |
| Setiap 5 detik (`sesi.JedaSinkronKlien`) | `POST /api/sesi/{id}/jawaban` | Batch kosong `{"item":[]}` boleh: dipakai untuk menyelaraskan timer dan mendeteksi perubahan status |
| Setiap 15 detik (`sesi.JedaDetak`) | `POST /api/sesi/{id}/detak` | Menandai online di monitor |
| Pelanggaran terdeteksi (AC-03, G-086) | `POST /api/sesi/{id}/pelanggaran` | Antrean `localStorage` `cbt:pelanggaran:{id}` maks 20, dikirim satu per satu berjeda >= 3,1 detik; tetap di antrean bila offline/5xx, dibuang saat terkunci, diambil alih, atau selesai |
| Saat terkunci | `GET /api/sesi/{id}/soal` setiap 5 detik | Sinkron ditolak `sesi_tidak_aktif` selama terkunci; jawaban tetap di antrean |
| Selesai | antrean dikosongkan dulu (semua item ber-ACK), lalu `POST /api/sesi/{id}/selesai` (`?otomatis=1` bila dipicu waktu habis) | Setelah sinkron ditolak `waktu_habis`, jawaban tersisa tidak dikirim ulang; `selesai` langsung dipanggil |

Reaksi klien terhadap respons (berlaku untuk semua rute di atas):
| Respons | Reaksi |
|---|---|
| 200 dengan `status:"sedang_ujian"` | Perbarui timer dari `sisa_detik`; tutup layar terkunci bila sedang tampil (lalu muat ulang soal) |
| 200 dengan `status:"keluar_paksa"` | Layar terkunci |
| 200 dengan `status:"selesai"`, atau 409 `sudah_selesai` | Hapus data lokal sesi, pindah ke `/siswa/ujian/{ujian_id}` (halaman terkirim) |
| 409 `token_lama` | Layar diambil alih; hentikan semua polling |
| 403 `waktu_habis` | Layar waktu habis; panggil `selesai` sekali, lalu ke halaman terkirim |
| 403 `sesi_tidak_aktif` pada sinkron | Panggil `GET .../soal` untuk tahu status sebenarnya |
| 401 `belum_masuk` | Pindah ke `/siswa/login` |
| Galat jaringan / 5xx | Layar offline (tidak menutup soal), coba lagi dengan jeda 2, 4, 8, ... maks 30 detik + jitter acak 0-1 detik |

### Monitor ujian (RT-02)

`GET /api/ujian/{id}/monitor`

Hanya admin dan guru pengampu mapel ujian. Request tanpa body. Respons 200 `sesi.Monitor`, header `Cache-Control: no-store`. Halaman monitor (PW-01) memanggil setiap 2 detik (`sesi.JedaMonitorKlien`).

```json
{"ujian_id":2,"judul":"Matematika PAS Ganjil","token_ujian":"KX7P2","jumlah_soal":40,"batas_pelanggaran":3,"kini":"2026-12-08T08:15:02+07:00","selesai":"2026-12-08T09:30:00+07:00","baris":[{"siswa_id":7,"nis":"3029","nama":"Nama Siswa","kelas":"IX-A","sesi_id":15,"status":"sedang_ujian","perangkat":"laptop","dijawab":11,"sisa_detik":4360,"pelanggaran":1,"online":true,"detik_tak_aktif":4,"pindah_perangkat":0,"putus_jumlah":1,"putus_terlama_detik":95},{"siswa_id":8,"nis":"3030","nama":"Nama Siswa","kelas":"IX-A","sesi_id":0,"status":"belum_mulai","perangkat":"","dijawab":0,"sisa_detik":0,"pelanggaran":0,"online":false,"detik_tak_aktif":-1,"pindah_perangkat":0,"putus_jumlah":0,"putus_terlama_detik":0}]}
```

`online` benar bila status `sedang_ujian`/`keluar_paksa` dan `terakhir_aktif` lebih baru dari 45 detik (3 x JedaDetak, PW-01). `selesai` = `ujian.selesai` untuk hitung mundur halaman monitor.

| HTTP | Kode | Kapan |
|---|---|---|
| 400 | `tidak_valid` | Peserta lebih dari 1000 |
| 401 | `belum_masuk` | Tidak login |
| 403 | `terlarang` | Pelaku siswa, atau guru di luar mapelnya |
| 404 | `tidak_ditemukan` | ID tidak sah atau ujian tidak ada |
| 500 | `internal` | Galat internal |

### Aksi pengawas (PW-02)

Hanya admin dan guru pengampu mapel ujian (dicek domain). Semua `POST`, body JSON (`Content-Type: application/json` wajib, maks 2 KiB, field asing ditolak), header `Cache-Control: no-store`. Setiap aksi sukses menulis satu baris `log_aktivitas` di transaksi yang sama. Permintaan lintas situs ditolak `http.CrossOriginProtection` (403).

`POST /api/staf/sesi/{id}/buka-kunci` body `{"alasan":"HP tertutup tidak sengaja"}` (alasan boleh kosong, maks 255 karakter). Sesi harus `keluar_paksa` dan waktunya belum habis. Hitungan pelanggaran mulai dari nol lagi. Respons 200 `sesi.Info`.

`POST /api/staf/sesi/{id}/paksa-selesai` body `{}`. Sesi `sedang_ujian` atau `keluar_paksa` menjadi `selesai` dengan `cara_selesai` `paksa_pengawas`; nilai dihitung saat itu. Respons 200 `sesi.Info`.

`POST /api/ujian/{id}/tambah-waktu` body `{"menit":10,"sesi_id":15}` (`sesi_id` 0 atau tidak dikirim = semua sesi `sedang_ujian`/`keluar_paksa` ujian itu). Menit 1-120. `batas_waktu = GREATEST(batas_waktu, NOW()) + menit` (G-052). TIDAK idempoten: klien wajib mencegah kirim ganda.

```json
{"jumlah":1,"sesi":[{"sesi_id":15,"ujian_id":2,"status":"keluar_paksa","batas_waktu":"2026-12-08T09:40:00+07:00","sisa_detik":600,"pelanggaran":3,"batas_pelanggaran":3}]}
```

| HTTP | Kode | Kapan |
|---|---|---|
| 400 | `tidak_valid` | Menit di luar 1-120, alasan > 255 karakter, field asing, body bukan satu objek JSON |
| 401 | `belum_masuk` | Tidak login |
| 403 | `terlarang` | Pelaku siswa, guru di luar mapelnya, atau permintaan lintas situs |
| 403 | `waktu_habis` | Buka kunci saat waktu siswa sudah habis (tambah waktu dulu) |
| 403 | `sesi_tidak_aktif` | Tambah waktu/paksa selesai pada sesi yang tidak aktif |
| 404 | `tidak_ditemukan` | ID tidak sah, sesi/ujian tidak ada, atau `sesi_id` milik ujian lain |
| 409 | `konflik` | Buka kunci pada sesi yang tidak terkunci |
| 409 | `sudah_selesai` | Sesi sudah selesai |
| 413 | `terlalu_besar` | Body lebih dari 2 KiB |
| 415 | `jenis_konten` | Content-Type bukan `application/json` |
| 500 | `internal` | Galat internal |
