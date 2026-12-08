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
| `ok` | Tersimpan (atau versi sama sudah tersimpan) | Hapus dari antrean |
| `basi` | Server punya versi lebih baru | Hapus dari antrean |
| `tidak_sah` | Item ditolak validasi | Hapus dari antrean, tampilkan peringatan |

`ack` berurutan dan berjumlah sama dengan `item`. Batch kosong (`"item": []`) sah dan dipakai untuk menyinkronkan timer. Timer klien selalu disetel ulang dari `sesi.sisa_detik`.

Galat level request (seluruh batch tidak disimpan):
| HTTP | Kode | Sentinel | Kapan | Tindakan klien |
|---|---|---|---|---|
| 400 | `tidak_valid` | `ErrInputTidakSah` | Lebih dari 100 item, item tiada/null, JSON rusak atau field asing | Perbaiki atau pecah batch |
| 401 | `belum_masuk` | – | Tidak login | Ke halaman login |
| 403 | `terlarang` | `galat.ErrTerlarang` | Pelaku bukan siswa | Tolak akses |
| 403 | `sesi_tidak_aktif` | `ErrSesiTidakAktif` | Terkunci atau belum mulai | Simpan antrean, kirim lagi setelah dibuka |
| 403 | `waktu_habis` | `ErrWaktuHabis` | Lewat batas waktu + 30 detik | Layar waktu habis; buang antrean |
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

## Selesai dan kumpulkan

`POST /api/sesi/{id}/selesai`

Request tanpa body; body yang dikirim diabaikan. Klien mengirim jawaban terakhir melalui rute sinkron dan menunggu ACK lebih dahulu. Respons 200 berupa Info; nilai tidak dikirim ke siswa.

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

`diabaikan:true` berarti tidak ada baris baru, misalnya dedup jenis yang sama dalam 3 detik, fullscreen pada HP, atau waktu ujian sudah habis. `status:keluar_paksa` mengarahkan klien ke layar terkunci. Aturan A1/A2/A5 tetap melalui Catat; wire format Node diganti sesuai G-062, dengan sesi dari path.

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
