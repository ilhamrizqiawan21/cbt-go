# AGENTS.md: aturan bersama agen di repo ini

<!-- BAKU:mulai (seragam di semua project; ubah di semua repo sekaligus) -->
## Aturan baku

- **Prioritas:** permintaan User di sesi ini > file ini > instruksi global agen (`~/.claude/CLAUDE.md`).
- **Peran:** Claude mengerjakan seluruh siklus (rancang, kode, tes, review). Codex dan Gemini hanya dipakai bila User mengaktifkannya di sesi; hasilnya direview Claude sebelum diserahkan. Keputusan teknis diputuskan agen dan dicatat singkat; tanya User hanya untuk keputusan produk/bisnis, perubahan scope data, dan aksi berisiko atau tak bisa dibatalkan (`git push`, hapus data, reset/migrasi DB produksi).
- **Eksekusi paralel (setara `Promise.all`):** langkah yang tidak saling bergantung (baca file, grep, cek status, tes, lint, build) dijalankan sekaligus: banyak tool call dalam satu giliran, atau di shell `cmd1 & cmd2 & wait` / `xargs -P`, dengan exit code tiap perintah dicatat. Tetap berurutan bila satu langkah bergantung pada yang lain (edit lalu tes) atau dua perintah menulis ke berkas/DB yang sama. Suite besar memakai runner paralel (`artisan test --parallel`, `pest --parallel`, `playwright --workers`).
- **Tidak berputar-putar:** jangan mengulang perintah tanpa hipotesis baru. Setelah 2 perbaikan gagal pada akar yang sama, ganti pendekatan: catat yang terbukti dan terbantah, kumpulkan bukti baru, baru coba lagi.
- **Efisien tanpa mengorbankan hasil:** baca kode sebelum mengubahnya, tes bertarget dulu, suite penuh untuk kode bersama/otorisasi/data. Kerjakan yang diminta; tanpa refactor di luar scope.
- **UI:** acuan `~/Projects/standar-ui-project` dan skill `antislop-ui`; arah desain khusus repo ada di bagian UI file ini. Verifikasi di browser nyata (Playwright, 360 dan 1280 px, terang dan gelap bila ada) dan lihat screenshot sebelum melapor selesai. Antarmuka berbahasa Indonesia.
- **Laporan jujur:** sebut hanya perintah dan hasil yang benar-benar dijalankan; yang tidak diverifikasi ditulis "belum diverifikasi".
<!-- BAKU:selesai -->

Proyek: **cbt-go**, aplikasi ujian berbasis komputer untuk LAN sekolah (Go 1.26, MySQL 8, HTML + JS tanpa framework).
Referensi perilaku: `~/Projects/CBT-Sekolah` (Node): **read-only**, jangan diubah.

## Peta aturan (satu sumber per topik)
| Topik | Sumber tunggal |
|---|---|
| Peran, aturan keras, perintah, peta kode, cara membaca dokumen besar | file ini |
| Perilaku khusus Claude (mulai sesi, review, keputusan, env tes) | `CLAUDE.md` |
| Urutan kerja (bagian C), alur mengambil item (A.1), Definition of Done (A.2 + DoD UI), legenda status | `docs/TODO.md` |
| Rincian item (bagian E) dan format entri HO | `docs/WORKFLOW_TIM_AI.md` |
| Prompt eksekusi dan Prompt review | `docs/eksekusi/04-PROMPT.md` |
| Keputusan (append-only) | `docs/DECISION.md` |
| Produk dan teknis | `docs/PRD.md`, `ERD.md`, `SCHEMA.md`, `ARCHITECTURE.md`, `API.md`, `DESIGN.md`, `DEPLOYMENT.md` |

Arsip, **bukan alur kerja**: `docs/tiket/`, `docs/eksekusi/` selain `04-PROMPT.md`, dan `GEMINI.md`.
Bila dua sumber bertentangan, entri `DECISION.md` terbaru yang menang; perbaiki dokumen yang basi, jangan menurutinya diam-diam.

## Tim dan wewenang

**Claude, Gemini, dan Antigravity:** gunakan skill `parallel-exec` saat ada dua atau lebih perintah shell independen. Jika skill belum terdaftar di klien, baca `~/.claude/skills/parallel-exec/SKILL.md` dan jalankan skripnya dengan Node. Untuk baca dan pencarian berkas, kelompokkan panggilan tool asli dalam satu giliran. Jalankan berurutan bila perintah berbagi port, basis data uji, atau direktori keluaran.

| Peran | Agen | Tugas | Tidak boleh |
|---|---|---|---|
| Owner | User | Keputusan produk, centang `docs/eksekusi/02-KEPUTUSAN.md`, aksi destruktif, `git push`, memilih model sesi, meminta pekerjaan di luar antrean | – |
| Arsitek + eksekutor + reviewer | **Claude** | Merinci item di `docs/TODO.md`, kontrak (interface/tipe/error/migrasi), desain UI, menulis kode + tes, review terpisah sebelum `[x]` dan commit | Menandai `[x]` tanpa bukti tes atau tanpa review terpisah; mengubah `*_kontrak.go` di tengah eksekusi tanpa mencatat alasannya |
| Eksekutor tambahan | **Codex** | Hanya atas permintaan owner (mis. demo, polesan UI di luar antrean). Menulis entri HO sendiri; hasilnya direview Claude sebelum commit | Commit, push, memilih item antrean sendiri |
| Nonaktif | Gemini | Tidak dipakai sejak G-078 (`GEMINI.md` hanya penanda) | – |

Eksekutor kode default adalah Claude langsung (G-078, G-096). Kolom Eks `G`/`C`/`Cx` di item lama hanya riwayat.

## Membaca dokumen besar (WAJIB)
Jangan membuka utuh dokumen di bawah ini. Satu pembacaan utuh menghabiskan konteks sesi dan membuat hasil memburuk. Ukuran per 2026-12-11.

| Dokumen | Ukuran | Cara baca |
|---|---|---|
| `docs/HANDOFF.md` | ~920 KB, ~12 rb baris, entri terbaru di BAWAH | Entri terakhir: `tail -n 120 docs/HANDOFF.md`. Entri tertentu: `grep -nE '^##+ HO-<n> ' docs/HANDOFF.md`, lalu `sed -n '<awal>,<akhir>p'` |
| `docs/TODO.md` | ~167 KB, ~1400 baris | Alur dan DoD: `sed -n '/^## A\./,/^## B\./p' docs/TODO.md`. Antrean: `sed -n '/^## C\./,/^## D\./p' docs/TODO.md`. Rincian item: `grep -n '^#### <ID> ' docs/TODO.md`, lalu `sed -n` dari baris itu sampai judul `####` berikutnya |
| `docs/DECISION.md` | ~52 KB | `grep -n '^| G-0xx' docs/DECISION.md`, atau `tail -n 15` untuk yang terbaru |

Nomor berikutnya (ambil tepat sebelum menulis, karena dua agen yang bekerja bersamaan pernah memakai nomor HO yang sama):
```
grep -oE '^##+ HO-[0-9]+' docs/HANDOFF.md | grep -oE '[0-9]+' | sort -n | tail -1   # HO terakhir
grep -oE '^\| G-[0-9]+' docs/DECISION.md | grep -oE '[0-9]+' | sort -n | tail -1    # G terakhir
```
Header entri HO memakai `### HO-<n> | <tanggal> | <agen> | <ID>` (format di `docs/WORKFLOW_TIM_AI.md`); pencarian di atas menerima `##` maupun `###` karena entri lama tidak seragam.

## Pencatatan wajib (G-014)
- **Pekerjaan** → tambahkan entri ke `docs/HANDOFF.md` setiap selesai atau berhenti. Pekerjaan tanpa entri HANDOFF dianggap belum dikerjakan. Berkas ini append-only: jangan menulis ulang atau menghapus entri lama.
- **Keputusan** → tambahkan baris ke `docs/DECISION.md` (append-only). Eksekutor hanya mengusulkan; Claude atau owner yang menetapkan.
- **Status tugas** → perbarui di `docs/TODO.md` (`[~]` saat mulai, `[r]` menunggu review, `[x]` setelah review LULUS), centang tiap subtugas di bagian E, dan salin Definition of Done (A.2) ke laporan.

## Alur satu item (tanpa tiket, G-078)
Rinciannya di `docs/TODO.md` A.1; di sini hanya ringkasan:
1. Ambil item teratas bagian C. Lengkapi rincian di bagian E bila status `perlu rinci`.
2. Tes gagal dulu → implementasi sekecil mungkin → `make check` (+ `make test-race` bila menyentuh sesi/goroutine/`FOR UPDATE`).
3. Entri `docs/HANDOFF.md` dengan keluaran perintah ASLI + DoD A.2; status `[r]`.
4. Review terpisah dengan "Prompt review" (`docs/eksekusi/04-PROMPT.md`). LULUS → `[x]`, perbarui bagian C, commit. REVISI → kembali ke langkah 2.

## Aturan keras
**Lingkup dan commit**
- Kerjakan HANYA item teratas antrean. Jangan refactor di luar scope item.
- Commit hanya sesudah review LULUS. Jangan push; itu wewenang owner.

**Rahasia dan data**
- Jangan membaca atau menampilkan isi `.env`, dan jangan memakai data siswa asli.
- Satu-satunya pengecualian: perintah `export TEST_DATABASE_DSN=...` di bagian Perintah (mengambil satu variabel ke variabel shell). Jangan mencetak nilainya dan jangan menyalinnya ke berkas atau laporan.
- Tes [DB] wajib dijalankan dengan DSN itu. Tanpa DSN, gerbang DB ditulis "BELUM DIVERIFIKASI" di HANDOFF, bukan PASS.

**Kode**
- Jangan ubah migrasi yang sudah ada; tambah `migrations/0000N_*.sql` baru (hanya bila rincian item menyuruh, dengan baris DECISION).
- Semua query memakai placeholder `?`. Tidak ada string SQL dari input.
- Error tidak boleh ditelan; bungkus dengan `fmt.Errorf("konteks: %w", err)`.
- Event realtime dikirim SESUDAH commit transaksi.
- Jam acuan = jam database (`NOW()`), zona Asia/Jakarta.

**UI**
- UI WAJIB mengikuti `~/Projects/standar-ui-project` (global + `projects/cbt-sekolah/`) dan lulus skill **antislop-ui** (laporan PASS/FAIL dilampirkan di HANDOFF). Bahasa antarmuka Indonesia.

**Pembuktian dan batas percobaan**
- Jangan menandai selesai tanpa bukti. "Belum diverifikasi" wajib ditulis jujur.
- Setelah 2 percobaan perbaikan gagal pada akar masalah yang sama, jangan ulangi pendekatan yang sama: catat yang terbukti dan terbantah, cari bukti baru, coba pendekatan berbeda. Berhenti dan laporkan hanya bila butuh keputusan owner atau akses yang tidak ada.
- Ini berbeda dari batas review: maksimal 2 putaran REVISI per item; lebih dari itu item dipecah (`docs/WORKFLOW_TIM_AI.md`).

## Perintah
```
cp .env.example .env && chmod 600 .env   # pilih MySQL A (docker, make db-up, :3307) atau B (terpasang, :3306); lihat komentar di file
export PATH=$PATH:~/.local/go/bin        # bila go belum ada di PATH
make run          # http://localhost:8080 (membaca .env)
export TEST_DATABASE_DSN="$(grep '^TEST_DATABASE_DSN=' .env | cut -d= -f2- | tr -d "'\"")"   # tanpa tr -d kutip, login DSN gagal
fixture_dir="$(mktemp -d /tmp/cbt-fixture-sesi.XXXXXX)"; trap 'rm -rf "$fixture_dir"' EXIT; GOCACHE="$fixture_dir/go-cache" go build -o "$fixture_dir/fixture-sesi" ./scripts/fixture-sesi.go; "$fixture_dir/fixture-sesi" --serve --addr :18088  # biner fixture langsung; server anak dibangun internal, Ctrl-C/SIGTERM membersihkan DB, DSN tidak dicetak
CBT_WAJIB_DB=1 make check   # gofmt + vet + test; tanpa DSN tes DB dilewati diam-diam
make test-race
bash docs/eksekusi/scripts/verifikasi.sh   # gerbang penuh (butuh git + govulncheck)
```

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
docs/                keputusan, roadmap, desain, paket eksekusi (lihat Peta aturan)
```
