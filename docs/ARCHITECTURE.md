# ARCHITECTURE: cbt-go

## Gambaran
```
 HP/Laptop siswa (Exambro / SEB)        Admin, guru, pengawas
        │  HTTP, polling (LAN, G-066)           │ HTTP
        ▼                                       ▼
 ┌──────────────────── cbt-go (satu binary) ─────────────────────┐
 │ httpx: router, middleware (log, recover, keamanan, CSRF, auth) │
 │   ├─ auth      login, sesi cookie, device token, rate limit   │
 │   ├─ master    kelas, siswa, guru, mapel                       │
 │   ├─ bank      soal + validator bentuk JSON                    │
 │   ├─ ujian     jadwal, penugasan kelas, token                  │
 │   ├─ sesi      status, timer, sinkron jawaban, pelanggaran     │
 │   ├─ penilaian fungsi murni skor + hitung ulang                │
 │   └─ laporan   rekap, ekspor                                   │
 │ db: pool MySQL + migrasi ter-embed     web: template + statis  │
 └───────────────────────────────┬────────────────────────────────┘
                                 ▼
                          MySQL 8.4 (Asia/Jakarta)
```

## Prinsip
1. **Database adalah sumber kebenaran.** Status sesi, timer, pelanggaran, dan sesi login semuanya di MySQL. Proses server boleh restart kapan saja (NFR-02).
2. **Jam database.** Semua keputusan berbasis waktu memakai `NOW()` MySQL dalam transaksi.
3. **Satu jalur per aturan.** Contoh: pelanggaran hanya lewat `sesi.PencatatPelanggaran`; handler mana pun memanggil jalur yang sama.
4. **Transaksi dulu, respons kemudian.** Klien hanya melihat keadaan yang sudah commit. v1 tanpa event realtime: klien polling (G-066).
5. **Kontrak sebelum kode.** Claude menulis interface, tipe, error, dan migrasi. Eksekutor mengisi implementasi.
6. **Stdlib dulu.** Dependensi luar hanya untuk driver MySQL, hash password, dan Excel. Setiap dependensi baru dicatat di DECISION.
7. **Offline-first di klien.** Jawaban disimpan di `localStorage` dan dikirim ulang sampai ada ACK berversi.

## Struktur paket
| Paket | Tanggung jawab | Boleh memanggil |
|---|---|---|
| `cmd/server` | wiring, start/stop | semua |
| `internal/config` | env → `Config` | – |
| `internal/db` | koneksi, migrasi, helper transaksi | – |
| `internal/httpx` | router, middleware, helper respons | paket domain |
| `internal/<domain>` | aturan bisnis + query SQL domain itu | `db`, paket domain lain hanya lewat interface |
| `internal/apisiswa`, `internal/apistaf` | handler JSON siswa / staf | `sesi` lewat interface |
| `web` | aset ter-embed | – |

Aturan dependensi: paket domain tidak mengimpor `httpx`. Handler HTTP tinggal di `internal/halaman` (HTML), `internal/apistaf` dan `internal/apisiswa` (JSON); semuanya hanya menerjemahkan HTTP ke panggilan domain lewat interface yang dirakit di `cmd/server/main.go`.

## Akses data (DB-05)
Pedoman ini berlaku untuk setiap item domain; review menolak kode yang melanggarnya.

1. **Layanan per paket, tanpa ORM.** Setiap paket domain punya satu struct layanan yang memegang `*sql.DB` (mis. `master.Layanan`, `ujian.Layanan`, `bank.LayananSoal`, `sesi.LayananDB`), dibuat oleh `BaruLayanan...(conn, ...)` di `cmd/server/main.go`. SQL ditulis langsung di method layanan dengan placeholder `?`; tidak ada penyusunan SQL dari input pengguna selain daftar `?` untuk `IN (...)`.
2. **Mutasi = satu transaksi.** Setiap perubahan data memakai `db.DalamTx`, dan `audit.Catat` dipanggil di transaksi yang SAMA sehingga data dan jejak audit commit atau batal bersama. Kerja mahal tanpa DB (hash argon2id, baca file impor) dilakukan SEBELUM transaksi.
3. **Kunci baris yang akan diputuskan.** Aturan yang membaca lalu menulis (status sesi, hapus bila tidak dirujuk, penugasan) mengunci barisnya dengan `SELECT ... FOR UPDATE` (atau `FOR SHARE` bila hanya perlu dijaga tidak berubah). Pekerja latar memakai `FOR UPDATE SKIP LOCKED`. Urutan kunci konsisten (urut id) agar tidak deadlock.
4. **Jam database.** Keputusan waktu memakai `NOW()` di SQL, bukan `time.Now()` Go (lihat Prinsip 2; zona dijaga DB-06).
5. **Galat MySQL diterjemahkan di domain.** 1062 (duplikat) dan 1451 (masih dirujuk) dipetakan ke galat sentinel paket (`ErrXDipakai`, `ErrKodeDipakai`), dibungkus `galat.*` agar `httpx.TulisGalatDomain` memberi status yang benar. Handler tidak pernah membaca nomor galat MySQL.
6. **Tanpa N+1.** Daftar memakai satu query dengan JOIN, atau paling banyak satu query tambahan `IN (?)` untuk semua id sekaligus. Query di dalam loop ditolak review. Jalur panas dibuktikan dengan `testdb.BaruHitung` (PL-13/PL-14).
7. **Batas hasil.** Daftar yang bisa tumbuh tanpa batas (siswa, sesi, log) memakai `LIMIT ? OFFSET ?` dengan ukuran halaman tetap dari konstanta paket (mis. `master.UkuranHalaman = 50`) dan maksimum 200 per permintaan. Daftar kecil yang terbatas oleh sifat sekolah (kelas, guru, mapel) boleh tanpa paginasi; rincian item di TODO wajib menyebut alasan itu.
8. **Peran di dalam query.** Data yang dibatasi peran (`pengguna.peran`, kepemilikan guru↔mapel lewat `akses.Pemeriksa`) disaring di SQL, bukan sesudah dibaca.
9. **Tes [DB].** Setiap aturan SQL diuji terhadap MySQL nyata lewat `testdb` (DB terpisah per tes). `CBT_WAJIB_DB=1` membuat tes gagal, bukan lewat, bila DSN uji tidak ada.

## Alur kritis
**Sinkron jawaban:** klien mengirim batch `[{soal_id, isi, versi}]` → server memeriksa sesi (status, token, `batas_waktu > NOW()`) → menyimpan versi yang lebih baru → membalas ACK per item. Jika versi sudah dipakai untuk isi berbeda, klien mengirim ulang dengan versi berikutnya.

**Pelanggaran:** event klien → `Catat` (transaksi FOR UPDATE) → commit → respons ke siswa (peringatan/terkunci); pengawas melihatnya di polling monitor berikutnya (≤ 2 detik).

**Takeover perangkat:** login siswa di perangkat B → `device_token` baru disimpan → request berikutnya dari perangkat A (paling lambat satu jeda sinkron, 5 detik) dijawab 409 → layar diambil alih.

**Autofinalize:** ticker tiap 30 detik memproses sesi `sedang_ujian` dan `keluar_paksa` setelah batas waktu masing-masing lewat 30 detik. `FOR UPDATE SKIP LOCKED` melewati sesi yang sedang dikunci. Status dan nilai commit bersama. Jika kunci soal rusak, pekerja membagi batch untuk menuntaskan sesi dengan kunci yang valid.

## Keamanan
- Cookie HttpOnly, SameSite=Lax, `Secure` mengikuti config (LAN HTTP = false, G-032).
- CSRF: `http.CrossOriginProtection` untuk semua metode yang mengubah data.
- Otorisasi di lapisan domain (guru ↔ mapel), bukan hanya di router.
- Rate limit login per akun + per IP dengan ambang tinggi (NAT sekolah).
- Upload: periksa MIME dari isi file, batasi ukuran, nama file acak, tidak pernah dieksekusi.
- CSP ketat tanpa inline script. Semua aset lokal.

## Kapasitas
Target 500 klien: pool DB 50, setiap klien sinkron tiap 5 detik (batch kosong boleh) plus saat jawaban berubah (debounce 1 detik), detak 15 detik, monitor pengawas 2 detik (≈ 135 req/detik untuk 450 siswa). Dibuktikan oleh QA-01..03, bukan diasumsikan.
