# AGENTS.md: aturan bersama agen di repo ini

Proyek: **cbt-go**, aplikasi ujian berbasis komputer untuk LAN sekolah (Go 1.26, MySQL 8, HTML + JS tanpa framework).
Referensi perilaku: `~/Projects/CBT-Sekolah` (Node): **read-only**, jangan diubah.

## Tim dan wewenang
| Peran | Agen | Tugas | Tidak boleh |
|---|---|---|---|
| Owner | User | Keputusan produk, centang `docs/eksekusi/02-KEPUTUSAN.md`, aksi destruktif, `git push`, memilih model sesi | – |
| Arsitek + eksekutor + reviewer | **Claude** | Merinci item di `docs/TODO.md`, kontrak (interface/tipe/error/migrasi), desain UI, menulis kode + tes, review terpisah sebelum commit | Menandai `[x]` tanpa bukti tes; mengubah file `*_kontrak.go` di tengah eksekusi tanpa mencatat alasannya |

Sejak G-078 Claude mengerjakan semua item kode langsung (owner memilih model per sesi, mis. Sonnet untuk eksekusi). Gemini dan Codex tidak dipakai; `GEMINI.md` dan kolom Eks G/C di item lama hanya riwayat.

## Pencatatan wajib (G-014)
- **Pekerjaan** → tambahkan entri ke `docs/HANDOFF.md` setiap selesai atau berhenti (template ada di file itu). Pekerjaan tanpa entri HANDOFF dianggap belum dikerjakan.
- **Keputusan** → tambahkan baris ke `docs/DECISION.md`. Eksekutor hanya boleh mengusulkan; Claude atau owner yang menetapkan.
- **Status tugas** → perbarui checkbox di `docs/TODO.md` (`[~]` saat mulai, `[r]` menunggu review, `[x]` setelah review Claude LULUS), dan centang setiap subtugas item di bagian E. Definition of Done (bagian A.2) wajib disalin ke laporan.

## Alur kerja satu item (tanpa tiket, G-078)
1. Ambil item teratas di `docs/TODO.md` bagian C. Rincian (subtugas, tes wajib, file, di luar scope) ada di bagian E; bila belum lengkap, lengkapi di sana dulu.
2. Cocokkan rincian dengan kode → tulis tes gagal → implementasi sekecil mungkin → `make check` (+ `make test-race` bila menyentuh sesi/goroutine/`FOR UPDATE`).
3. Tulis entri `docs/HANDOFF.md` dengan keluaran perintah ASLI dan DoD (TODO A.2); status `[r]`.
4. Review terpisah dengan "Prompt review" `docs/eksekusi/04-PROMPT.md` → LULUS: `[x]` + commit; push oleh owner.

## Aturan keras
- Kerjakan HANYA item teratas antrean. Jangan refactor di luar scope item.
- Commit hanya sesudah review LULUS; jangan push (owner). Jangan baca atau tampilkan isi `.env`, jangan pakai data siswa asli. Satu-satunya pengecualian: perintah `export TEST_DATABASE_DSN=...` di bagian Perintah (grep satu variabel ke variabel shell; jangan mencetak nilainya, jangan menyalinnya ke berkas/laporan). Tes [DB] wajib dijalankan dengan DSN itu; tanpa DSN, gate DB ditulis "BELUM DIVERIFIKASI" di HANDOFF, bukan PASS.
- Jangan ubah migrasi yang sudah ada; tambah file `migrations/0000N_*.sql` baru (hanya bila rincian item menyuruh, dengan baris DECISION).
- Semua query pakai placeholder `?`. Tidak ada string SQL dari input.
- Error tidak boleh ditelan; bungkus dengan `fmt.Errorf("konteks: %w", err)`.
- Event realtime dikirim SESUDAH commit transaksi.
- Jam acuan = jam database (`NOW()`), zona Asia/Jakarta.
- Jangan menandai selesai tanpa bukti. "Belum diverifikasi" wajib ditulis jujur.
- UI WAJIB mengikuti `~/Projects/standar-ui-project` (global + `projects/cbt-sekolah/`) dan `docs/DESIGN.md`, serta lulus Delivery Gate **antislop** (laporan PASS/FAIL dilampirkan di HANDOFF). Bahasa antarmuka Indonesia.
- Maksimal 2 percobaan untuk akar masalah yang sama, lalu berhenti dan laporkan.

## Perintah
```
cp .env.example .env && chmod 600 .env   # pilih MySQL A (docker, make db-up, :3307) atau B (terpasang, :3306); lihat komentar di file
make run          # http://localhost:8080 (membaca .env)
export TEST_DATABASE_DSN="$(grep '^TEST_DATABASE_DSN=' .env | cut -d= -f2- | tr -d "'\"")"
fixture_dir="$(mktemp -d /tmp/cbt-fixture-sesi.XXXXXX)"; trap 'rm -rf "$fixture_dir"' EXIT; GOCACHE="$fixture_dir/go-cache" go build -o "$fixture_dir/fixture-sesi" ./scripts/fixture-sesi.go; "$fixture_dir/fixture-sesi" --serve --addr :18088  # biner fixture langsung; server anak dibangun internal, Ctrl-C/SIGTERM membersihkan DB, DSN tidak dicetak
CBT_WAJIB_DB=1 make check   # gofmt + vet + test; tanpa DSN tes DB dilewati diam-diam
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
internal/sesi/       aturan sesi ujian & pelanggaran (wajib -race)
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
