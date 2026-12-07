# AGENTS.md: aturan bersama semua agen (Claude, Codex/ChatGPT, Gemini)

Proyek: **cbt-go**, aplikasi ujian berbasis komputer untuk LAN sekolah (Go 1.26, MySQL 8, HTML + JS tanpa framework).
Referensi perilaku: `~/Projects/CBT-Sekolah` (Node): **read-only**, jangan diubah.

## Tim dan wewenang
| Peran | Agen | Tugas | Tidak boleh |
|---|---|---|---|
| Owner | User | Keputusan akhir produk, centang `docs/eksekusi/02-KEPUTUSAN.md`, aksi destruktif |: |
| Mastermind: senior engineer, arsitek, desainer, shadow decision maker, evaluator | **Claude** | Blueprint, kontrak (interface/tipe/error/migrasi), desain UI, pecah tugas, review WAJIB semua diff | Menyetujui hasil tanpa bukti tes |
| Asisten Claude + eksekutor kode sulit | **ChatGPT / Codex** | Konkurensi, transaksi DB, WebSocket hub, race, keamanan, bug sulit; second opinion; review lapis pertama hasil Gemini | Mengubah kontrak/arsitektur tanpa persetujuan Claude |
| Eksekutor kode utama | **Gemini** | Handler CRUD, template/halaman, JS UI, tes tabel, migrasi yang sudah dirancang | Menyentuh `internal/sesi`, `internal/realtime`, migrasi baru, atau kontrak tanpa tiket |

Pembagian default: lihat kolom **Eks** di `docs/TODO.md`. Bila ragu, tugas yang menyentuh goroutine, `FOR UPDATE`, token perangkat, atau penilaian → Codex.

## Pencatatan wajib (G-014)
- **Pekerjaan** → tambahkan entri ke `docs/HANDOFF.md` setiap selesai atau berhenti (template ada di file itu). Pekerjaan tanpa entri HANDOFF dianggap belum dikerjakan.
- **Keputusan** → tambahkan baris ke `docs/DECISION.md`. Eksekutor hanya boleh mengusulkan; Claude atau owner yang menetapkan.
- **Status tugas** → perbarui checkbox di `docs/TODO.md` (`[~]` saat mulai, `[r]` menunggu review, `[x]` setelah review Claude LULUS), dan centang setiap subtugas item di bagian E. Definition of Done (bagian A.2) wajib disalin ke laporan.

## Alur kerja satu tiket
1. Claude menulis tiket (`docs/tiket/<ID>.md`, format di `docs/WORKFLOW_TIM_AI.md`) berisi kontrak & kriteria terima.
2. Eksekutor: cocokkan tiket dengan kode → tulis tes gagal → implementasi sekecil mungkin → `make check` (+ `make test-race` bila menyentuh sesi/realtime).
3. Eksekutor menulis laporan (format di WORKFLOW) dengan keluaran perintah ASLI.
4. Hasil Gemini → review Codex (opsional untuk tiket ringan) → review Claude (wajib) → User merge.

## Aturan keras
- Kerjakan HANYA tiket yang diberikan. Jangan refactor di luar scope.
- Jangan commit/push, jangan baca `.env`, jangan pakai data siswa asli.
- Jangan ubah migrasi yang sudah ada; tambah file `migrations/0000N_*.sql` baru (hanya bila tiket menyuruh).
- Semua query pakai placeholder `?`. Tidak ada string SQL dari input.
- Error tidak boleh ditelan; bungkus dengan `fmt.Errorf("konteks: %w", err)`.
- Event realtime dikirim SESUDAH commit transaksi.
- Jam acuan = jam database (`NOW()`), zona Asia/Jakarta.
- Jangan menandai selesai tanpa bukti. "Belum diverifikasi" wajib ditulis jujur.
- UI WAJIB mengikuti `~/Projects/standar-ui-project` (global + `projects/cbt-sekolah/`) dan `docs/DESIGN.md`, serta lulus Delivery Gate **antislop** (laporan PASS/FAIL dilampirkan di HANDOFF). Bahasa antarmuka Indonesia.
- Maksimal 2 percobaan untuk akar masalah yang sama, lalu berhenti dan laporkan.

## Perintah
```
make db-up        # MySQL dev di 127.0.0.1:3307
cp .env.example .env
make run          # http://localhost:8080
make check        # gofmt + vet + test
make test-race
bash docs/eksekusi/scripts/verifikasi.sh   # gerbang penuh (butuh git + govulncheck)
```

## Dokumen produk
`docs/PRD.md` (kebutuhan), `docs/ERD.md` + `docs/SCHEMA.md` (data), `docs/ARCHITECTURE.md` (struktur), `docs/DESIGN.md` (UI).

## Peta kode
```
cmd/server/          entrypoint, graceful shutdown
internal/config/     env → Config (G-032 default LAN)
internal/db/         koneksi MySQL + runner migrasi ter-embed
internal/httpx/      router, middleware, CrossOriginProtection
internal/sesi/       aturan sesi ujian & pelanggaran (KONTRAK: zona Codex)
internal/realtime/   (F4) WebSocket hub: zona Codex
internal/auth/       (F1) login admin/guru/siswa
internal/master/     data kelas, siswa, guru, mapel, pengaturan
internal/bank/       soal + validator bentuk JSON
internal/ujian/      jadwal, penugasan kelas, token
internal/penilaian/  skor murni + hitung ulang
internal/laporan/    rekap, ekspor
migrations/          SQL bernomor, ter-embed ke binary
web/static, web/templates   antarmuka
docs/                keputusan, roadmap, desain, paket eksekusi
```
