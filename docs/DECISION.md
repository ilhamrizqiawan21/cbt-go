# DECISION.md (append-only: jangan hapus entri lama)

| ID | Tanggal | Keputusan | Status |
|---|---|---|---|
| G-001 | 2026-12-07 | Repo `cbt-go` dibangun dari nol (repo lama tidak tersedia). Paket `docs/eksekusi/` dipakai sebagai acuan desain: temuan A1–A8/B1 diterapkan sejak awal, bukan sebagai patch | Disetujui owner |
| G-002 | 2026-12-07 | Stack: Go 1.26 stdlib `net/http` (routing pola Go 1.22+), `html/template`, JS vanilla, MySQL 8.4 via `go-sql-driver/mysql`. Tanpa ORM, tanpa framework SPA | Usulan Claude |
| G-003 | 2026-12-07 | Migrasi SQL ter-embed ke binary, dijalankan saat start (`AUTO_MIGRATE`). File lama tidak pernah diubah | Usulan Claude |
| G-004 | 2026-12-07 | Database terpisah dari CBT-Sekolah (`cbt_sekolah_go`, `cbt_sekolah_go_test`) | Usulan Claude |
| G-005 | 2026-12-07 | Pelanggaran hanya dicatat lewat satu jalur `sesi.PencatatPelanggaran` (kontrak di `internal/sesi/pelanggaran.go`) | Usulan Claude |
| G-006 | 2026-12-07 | Essay belum didukung (tipe soal: `pg`, `menjodohkan`) sampai B2 dicentang | Usulan Claude |

Usulan G-031..G-035 dari paket eksekusi menunggu centang owner di `docs/eksekusi/02-KEPUTUSAN.md`. Karena repo baru, nomornya dipetakan menjadi G-007..G-011 saat disetujui.

## Format entri baru
`| G-xxx | tanggal | keputusan + alasan singkat | Usulan <agen> / Disetujui owner / Ditolak |`
Keputusan yang diubah tidak dihapus: tambahkan entri baru dengan "menggantikan G-xxx".

| ID | Tanggal | Keputusan | Status |
|---|---|---|---|
| G-012 | 2026-12-07 | Repo resmi: github.com/ilhamrizqiawan21/cbt-go (remake), branch utama `main` | Disetujui owner |
| G-013 | 2026-12-07 | Sumber kebenaran pekerjaan adalah `docs/TODO.md` (per komponen, berisi ID, eksekutor, dependensi, kriteria). `ROADMAP.md` hanya ringkasan urutan | Disetujui owner |
| G-014 | 2026-12-07 | Setiap pekerjaan dicatat di `docs/HANDOFF.md` dan setiap keputusan di `docs/DECISION.md`; keduanya append-only dan wajib untuk semua agen | Disetujui owner |
| G-015 | 2026-12-07 | Migrasi 00001 direvisi mengikuti PRD (mapel, guru_mapel, sesi_login, nilai_essay, buka_kunci, pengaturan, seed_acak, tambahan_menit, status_koreksi). Revisi diizinkan karena 00001 belum dipakai di server mana pun. Mulai sekarang, perubahan skema dibuat sebagai file baru | Usulan Claude |
| G-016 | 2026-12-07 | UI mengikuti standar-ui-project: aturan global + konfigurasi `projects/cbt-sekolah` (indigo-pulse, Plus Jakarta Sans, Amiri, Lucide lokal) | Disetujui owner |
| G-017 | 2026-12-07 | Semua UI dan copy wajib lulus Delivery Gate antislop. Lucide tetap dipakai karena standar owner (alasan tertulis, R-04) | Disetujui owner |
| G-018 | 2026-12-07 | Aturan penilaian PRD §5 mengikuti CBT-Sekolah (PG 2 poin, menjodohkan semua-atau-nol, essay kertas dinilai guru) | Disetujui owner |
| G-019 | 2026-12-07 | cbt-go adalah proyek produksi, bukan latihan. Konsekuensi: setiap item P0 wajib punya tes otomatis, review Claude, dan bukti di HANDOFF; tidak ada jalan pintas "nanti diperbaiki"; gate G1-G3 wajib lulus sebelum ujian nyata | Disetujui owner |
| G-020 | 2026-12-07 | Antislop dipakai mode DURING: aturan diterapkan saat merancang dan menulis UI, tiap UI ditutup laporan Delivery Gate | Disetujui owner |
| G-021 | 2026-12-07 | Mockup proyek dibuat detail di FigCraft (per komponen, per menu, per peran) dan disimpan di `docs/mockups/`. Lembar komponen HTML (`docs/mockups/komponen.html`, `ujian-siswa.html`) adalah acuan kode yang memakai CSS produksi, sedangkan FigCraft adalah acuan visual untuk persetujuan owner | Disetujui owner |
| G-022 | 2026-12-07 | Tema dipasang oleh `tema-awal.js` (sinkron di `<head>`) agar tidak berkedip. Pilihan tersimpan di `localStorage`, bawaan mengikuti `prefers-color-scheme` | Usulan Claude |
| G-023 | 2026-12-07 | Pembagian UI: Claude membuat mockup desain (FigCraft) dan meninjau; implementasi kode per halaman dikerjakan Gemini mengikuti mockup yang disetujui | Disetujui owner |
| G-024 | 2026-12-07 | Dua skema ujian: HP (Exambro, portrait, fullscreen tidak dihitung, target sentuh 44 px) dan laptop (SEB, landscape, layar penuh wajib dan keluar layar penuh dihitung pelanggaran, navigasi soal di panel kanan). Skema ditentukan server dari User-Agent (AU-07) | Disetujui owner |
| G-025 | 2026-12-07 | `go.mod` memuat `toolchain go1.26.11` (rilis patch terbaru) agar CI dan dev memakai stdlib tanpa kerentanan yang ditemukan govulncheck (31 temuan di go1.26.0). Versi minimum `go 1.26.0` tetap. Naikkan toolchain saat ada rilis patch keamanan | Disetujui owner |
| G-026 | 2026-12-07 | GV-05: token perangkat siswa disimpan di `sesi_login.device_token_hash` (migrasi 00002, 00001 tidak disentuh). Diterbitkan saat login siswa; SE-02 menyalinnya ke `sesi_ujian.device_token`; login di perangkat baru mengganti keduanya (AU-06). Alasan: login terpisah dari pemilihan ujian, siklus status SE-01 tetap jelas | Disetujui owner |
| G-027 | 2026-12-07 | GV-04, menggantikan G-006: `essay_kertas` didukung di v1 (tanpa opsi/kunci, dinilai guru, G-018). Essay diketik (B2) tetap tidak didukung. Tipe soal v1: `pg`, `menjodohkan`, `essay_kertas` | Disetujui owner |
| G-028 | 2026-12-07 | Hash password/PIN: argon2id m=19 MiB, t=2, p=1, salt 16 byte, panjang 32, format PHC (parameter dibaca dari string hash). Hash serentak dibatasi semafor `NumCPU`. Alasan: baseline OWASP, bcrypt cost 12 terlalu mahal untuk 450 login serentak. Angka benchmark AU-02 bisa memicu revisi | Usulan Claude |
| G-007 | 2026-12-07 | (dari usulan G-031) Lanjutkan cbt-go. Laravel Go/Rust dan SPA React tidak dipakai; G-011 tetap | Disetujui owner |
| G-008 | 2026-12-07 | (dari usulan G-032) Ujian pertama lewat LAN router sekolah, HTTP, `COOKIE_SECURE=false`, `TRUST_PROXY=false`, tanpa port terbuka ke internet. Risiko diterima: lalu lintas tidak terenkripsi; WiFi wajib berkata sandi dan terpisah dari jaringan tamu | Disetujui owner |
| G-009 | 2026-12-07 | (dari usulan G-033) Perilaku anti-cheat mengikuti CBT-Sekolah 64a9679 (A1-A8); rute baru `POST /api/pelanggaran` diizinkan sesuai kontrak Node | Disetujui owner |
| G-010 | 2026-12-07 | (dari usulan G-034) Soal terkunci selama ujian punya sesi berjalan (adopsi D-022) | Disetujui owner |
| G-011 | 2026-12-07 | (dari usulan G-035) Fitur dibekukan sampai G3 lulus. B2-B7 tidak dikerjakan (tidak ada yang dicentang di `eksekusi/02-KEPUTUSAN.md`) | Disetujui owner |
| G-029 | 2026-12-07 | Owner menyetujui usulan Claude yang masih terbuka: G-002, G-003, G-004, G-005, G-015, G-022, G-028. Status baris aslinya tidak diubah (append-only); entri ini yang berlaku. G-006 tidak termasuk (digantikan G-027) | Disetujui owner |
| G-030 | 2026-12-07 | GV-03, jawaban PRD §9: O-1 siswa tidak melihat nilai, hanya "jawaban terkirim"; O-2 batas pelanggaran bawaan 3, dapat diubah per ujian; O-3 login siswa NIS + PIN 6 digit di-hash (G-028); O-5 nama sekolah/kop diisi di tabel `pengaturan` | Disetujui owner |
| G-031 | 2026-12-07 | MS-08 dipecah: MS-08a (domain + DB, tanpa UI) dikerjakan sekarang agar AU-05 tidak menunggu GV-02; MS-08b (halaman) setelah mockup disetujui | Disetujui owner |
| G-036 | 2026-12-07 | SE-01: siklus status sesi `belum_mulai→sedang_ujian↔keluar_paksa→selesai` (tabel di `internal/sesi/status.go`). `batas_waktu = LEAST(mulai_pada + durasi + tambahan, COALESCE(susulan_selesai, ujian.selesai))`, dihitung sekali saat Mulai; siswa yang terlambat mendapat sisa jendela (sama dengan CBT-Sekolah D-007). Nomor G-032..G-035 dilewati karena sudah dipakai sebagai nomor usulan lama | Diputuskan Claude (delegasi owner) |
| G-037 | 2026-12-07 | TambahWaktu oleh pengawas menaikkan `batas_waktu` tanpa dipotong jadwal selesai ujian. BukaKunci tidak mengembalikan waktu selama terkunci; pengawas memakai TambahWaktu bila perlu | Diputuskan Claude (delegasi owner) |
| G-038 | 2026-12-07 | Token perangkat dicek dari `sesi_login.device_token_hash` login yang dipakai (`auth.Pelaku.DeviceHash`), tanpa cookie kedua. Login siswa baru mengganti `sesi_ujian.device_token` sesi aktif dan TIDAK menghapus `sesi_login` lama, sehingga perangkat lama mendapat 409 "berpindah perangkat", bukan 401. Pindah perangkat hanya lewat login ulang dengan PIN; Mulai dari perangkat lain ditolak | Diputuskan Claude (delegasi owner) |
| G-039 | 2026-12-07 | Error domain baru membungkus sentinel `internal/galat` (`fmt.Errorf("...: %w", galat.ErrX)`) agar `httpx.TulisGalatDomain` memetakan status HTTP. Otorisasi domain ada di paket `internal/akses` (AU-05); hak guru berasal dari `guru_mapel`, bukan `ujian.guru_id` | Diputuskan Claude (delegasi owner) |
| G-040 | 2026-12-07 | Batas kerja Claude: file kontrak hanya berisi tipe, konstanta, error, interface, dan dokumentasi; isi fungsi dan tesnya dikerjakan eksekutor lewat tiket (setelah insiden HO-048 dan koreksi owner). Owner mendelegasikan keputusan teknis ke Claude; keputusan produk dan aksi destruktif tetap ke owner | Disetujui owner |
| G-041 | 2026-12-08 | UJ-04: token ujian tetap per ujian (bukan berganti per periode), 6 karakter dari alfabet tanpa huruf/angka mirip (`ABCDEFGHJKLMNPQRSTUVWXYZ23456789`), dibuat server dengan crypto/rand lewat `AturToken`, bisa diganti/dimatikan kapan saja (hanya dicek saat mulai). Perbandingan tidak peka huruf (UJ-06). Token tidak ditulis ke log_aktivitas | Diputuskan Claude (delegasi owner) |
| G-042 | 2026-12-08 | UJ-01 dipecah: UJ-01a (domain + DB + token, tanpa UI) dikerjakan sekarang agar UJ-02/SE-02 tidak menunggu GV-02; UJ-01b (halaman) setelah mockup disetujui | Disetujui owner |
| G-043 | 2026-12-08 | Pola G-031/G-042 diterapkan ke MS-01 dan UJ-02: MS-01a/UJ-02a (domain + DB) sekarang, MS-01b/UJ-02b (halaman) setelah GV-02. NL-02: `nilai_akhir` selalu diisi saat sesi dinilai (sementara bila essay belum lengkap); finalitas ditandai `status_koreksi`. Siswa tetap tidak melihat nilai (G-030 O-1) | Diputuskan Claude (delegasi owner) |
| G-044 | 2026-12-08 | UJ-06: token ujian salah dibatasi `MaksSalahToken`=5 dalam `JedaSalahToken`=1 menit per pasangan (siswa, ujian), lalu terkunci 1 menit (429 `galat.ErrTerlaluBanyak`). Hitungan di memori proses (paket `internal/batas`), bukan tabel DB: aplikasi satu binary, kehilangan hitungan saat restart hanya memberi beberapa percobaan ekstra (ruang token 32^6). Pengecualian sadar atas aturan "waktu dari NOW() DB" karena ini penahan tebakan, bukan keputusan bisnis. Pembatasan dipasang sebagai pembungkus `sesi.MulaiTerbatas` sehingga `Mulai` (SE-02) tidak berubah | Diputuskan Claude (delegasi owner) |
