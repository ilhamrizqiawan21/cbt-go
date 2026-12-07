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
