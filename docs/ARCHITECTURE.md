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
3. **Satu jalur per aturan.** Contoh: pelanggaran hanya lewat `sesi.PencatatPelanggaran`, dipakai bersama oleh WebSocket dan HTTP.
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

Aturan dependensi: paket domain tidak mengimpor `httpx`. Handler HTTP tinggal di `internal/<domain>/http.go` dan hanya menerjemahkan HTTP ke panggilan domain.

## Alur kritis
**Sinkron jawaban:** klien mengirim batch `[{soal_id, isi, versi}]` → server memeriksa sesi (status, token, `batas_waktu > NOW()`) → upsert `WHERE versi_baru > versi_lama` → membalas ACK per item → klien menghapus item ber-ACK dari antrean.

**Pelanggaran:** event klien → `Catat` (transaksi FOR UPDATE) → commit → respons ke siswa (peringatan/terkunci); pengawas melihatnya di polling monitor berikutnya (≤ 2 detik).

**Takeover perangkat:** login siswa di perangkat B → `device_token` baru disimpan → request berikutnya dari perangkat A (paling lambat satu jeda sinkron, 5 detik) dijawab 409 → layar diambil alih.

**Autofinalize:** ticker tiap 30 detik → pilih sesi `sedang_ujian` yang `batas_waktu < NOW()` atau `keluar_paksa` yang jendela ujiannya habis, memakai `FOR UPDATE SKIP LOCKED` → nilai → `selesai`.

## Keamanan
- Cookie HttpOnly, SameSite=Lax, `Secure` mengikuti config (LAN HTTP = false, G-032).
- CSRF: `http.CrossOriginProtection` untuk semua metode yang mengubah data.
- Otorisasi di lapisan domain (guru ↔ mapel), bukan hanya di router.
- Rate limit login per akun + per IP dengan ambang tinggi (NAT sekolah).
- Upload: periksa MIME dari isi file, batasi ukuran, nama file acak, tidak pernah dieksekusi.
- CSP ketat tanpa inline script. Semua aset lokal.

## Kapasitas
Target 500 klien: pool DB 50, setiap klien sinkron tiap 5 detik (batch kosong boleh) plus saat jawaban berubah (debounce 1 detik), detak 15 detik, monitor pengawas 2 detik (≈ 135 req/detik untuk 450 siswa). Dibuktikan oleh QA-01..03, bukan diasumsikan.
