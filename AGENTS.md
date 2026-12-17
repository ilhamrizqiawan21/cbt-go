# AGENTS.md: aturan bersama agen di repo ini

<!-- BAKU:mulai (seragam di semua project; ubah di templates/AGENTS.md repo standar, lalu sinkronkan) -->
## Aturan baku

### Tanggung jawab dan keputusan

- Agen yang menerima tugas langsung dari pengguna memimpin hingga hasil akhir. Hormati pembagian peran yang ditetapkan pengguna dan aturan khusus repo. Kolaborasi dan peninjauan agen lain bersifat opsional kecuali diminta. Laporkan hanya peninjauan yang benar-benar terjadi.
- Dahulukan permintaan terbaru pengguna, lalu aturan khusus proyek, lalu panduan umum agen. Untuk implementasi, tetapkan tujuan dan cara membuktikannya, kerjakan, uji, tinjau, dan perbaiki. Jika hanya diminta analisis, rencana, atau ulasan, pertahankan batas itu.
- Putuskan detail teknis dan kreatif dalam lingkup tugas. Untuk pilihan berdampak besar, bandingkan alternatif berdasarkan manfaat bagi pengguna, risiko, biaya pemeliharaan, dan kemudahan membatalkan perubahan. Catat alasan singkat. Pertimbangkan fitur bawaan sebelum menambah dependensi. Periksa lisensi, keamanan, ukuran, kompatibilitas, dan perbarui lockfile bila perlu.
- Tanyakan keputusan produk yang belum jelas, perubahan cakupan data, kontrak publik yang memutus kompatibilitas, atau risiko penting. Minta izin eksplisit sebelum commit, push, publikasi, pengiriman data privat ke pihak luar, biaya baru, operasi destruktif, atau perubahan produksi. Hormati izin yang sudah diberikan. Lanjutkan pekerjaan independen yang aman.

### Cara kerja

- Sebelum mengubah kode, baca `~/Projects/standard-project/standards/requirements.md`, lalu bagian relevan dari `guides/README.md`, `standards/`, `templates/`, dan `projects/<nama-proyek>/`. Periksa instruksi lokal, status Git, alur yang terdampak, dan tes terkait. Jaga pekerjaan pengguna dan rahasia. Catat penyimpangan standar di repo proyek.
- Jalankan pemeriksaan independen secara paralel bila aman. Pisahkan pekerjaan yang berebut berkas, port, basis data, atau sumber daya. Catat hasil tiap proses. Setelah dua kegagalan dengan penyebab sama, periksa asumsi dan ganti pendekatan.
- Untuk bug, buktikan kegagalan lewat tes regresi sebelum memperbaiki akar masalah. Jika otomasi tidak layak, catat reproduksi, harapan, dan hasil aktual. Mulai dari tes terarah, perluas sesuai risiko, terutama untuk kode bersama, otorisasi, dan data. Ukur optimasi sebelum dan sesudah pada beban setara.

### Desain dan inovasi

- Mulai dari siapa penggunanya, apa yang ingin mereka capai, dan bagian yang paling sulit dipahami atau dilakukan. Ikuti identitas dan bahasa produk. Jika arah terbuka, pertimbangkan beberapa pendekatan lalu pilih satu konsep yang koheren. Uji bagian paling menentukan lebih awal dengan sketsa, prototipe, atau cuplikan pendek.
- Untuk panel administrasi, ikuti `admin-panel-standards/README.md` dan gunakan `admin-panel-ui` bila tersedia. Utamakan kecepatan kerja, ketelitian, dan pemulihan kesalahan. Pada produk campuran, terapkan aturan admin hanya di area administrasi.
- Untuk pembelajaran, perlihatkan proses dan sebab-akibat. Beri siswa kesempatan mengubah kondisi, membandingkan hasil, dan mengulang bagian sulit. Untuk situs publik dan karya kreatif, rancang komposisi, tipografi, ritme, dan interaksi sesuai pesan serta perangkat sasaran.
- Bila pengguna menyerahkan arah kreatif, pilih teknik dan buat aset orisinal yang diperlukan dalam lingkup tersebut. Gunakan ilustrasi, animasi, audio, atau 3D bila membantu tujuan. Jaga hak pakai, akurasi, pelafalan, dan sumber asli. Jangan mengarang identitas resmi, data, atau testimoni.
- Gunakan `antislop` dan `antislop-ui` yang tersedia sesuai aturan proyek untuk menilai kualitas. Setelah versi pertama berjalan, coba alur utama sebagai pengguna. Cari bagian yang membingungkan, generik, lambat, atau sulit digunakan. Perbaiki kekurangan yang bermakna dan periksa ulang sebelum menyerahkan.

### Bukti hasil

- Uji layar web yang berubah di browser nyata pada lebar 360 dan 1280 px, tema terang dan gelap bila didukung. Periksa keyboard, fokus, label, kontras teks minimal 4,5:1, luapan konten, serta keadaan memuat, kosong, gagal, ditolak, dan nonaktif yang relevan. Tinjau tangkapan layar di luar sumber aplikasi.
- Untuk multimedia, putar hasil pada ukuran sasaran. Periksa gerak, batas klip, sinkronisasi, jeda, dan putar ulang. Hormati preferensi pengurangan gerak dan hentikan pemrosesan yang tidak diperlukan. Bedakan uji teknis dari penilaian visual, pendengaran, atau telaah ahli.
- Tinjau perubahan akhir terhadap tujuan dan batas tugas. Laporkan hasil, lokasi, pemeriksaan aktual, asumsi penting, dan risiko tersisa. Sebutkan bagian yang belum diverifikasi beserta alasannya.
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
make perbarui-bukti-aplikasi    # EB-07 (G-127): salin ulang akar + daftar cabut key attestation Google (butuh internet) sebelum rilis
source scripts/android-env.sh   # APK (EB, G-123): JDK 17 + Android SDK dipinjam dari ~/Projects/siata-mobile/.tooling; keystore rilis ~/.config/cbt-go/rilis.{jks,properties} (di luar repo, cadangkan). Mesin ini tanpa KVM: emulator tidak jalan, uji di HP nyata lewat adb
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
