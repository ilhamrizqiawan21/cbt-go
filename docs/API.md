# API siswa (JSON)

Kontrak HTTP untuk halaman ujian. Domain di `internal/sesi`; handler di AU-12. Semua respons galat memakai bentuk `httpx` (`{"error": {"kode": ..., "pesan": ...}}`) dan dipetakan dari sentinel `internal/galat`.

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
| HTTP | Sentinel | Kapan | Tindakan klien |
|---|---|---|---|
| 400 | `ErrInputTidakSah` | Lebih dari 100 item, JSON rusak | Pecah batch, kirim ulang |
| 401 | – | Tidak login | Ke halaman login |
| 403 | `ErrSesiTidakAktif` | Sesi terkunci (`keluar_paksa`) atau belum mulai | Layar terkunci; antrean DISIMPAN, kirim lagi setelah dibuka |
| 403 | `ErrWaktuHabis` | Lewat `batas_waktu` + 30 detik | Layar waktu habis; antrean dibuang |
| 404 | `ErrSesiTidakAda` | Sesi tidak ada / milik siswa lain | Ke beranda |
| 409 | `ErrTokenLama` | Sesi diambil perangkat lain | Layar diambil alih; antrean dibuang |
| 409 | `ErrSudahSelesai` | Sesi sudah selesai | Layar selesai; antrean dibuang |
| 413 | – | Body > 256 KB | Pecah batch |

Selesai oleh siswa (G-047): klien mengirim batch terakhir lebih dulu, menunggu ACK, baru memanggil selesai. Jawaban yang sudah ber-ACK selalu ikut dinilai, karena Sinkron dan Selesai sama-sama mengunci baris sesi.
