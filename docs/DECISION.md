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
| G-018 | 2026-12-07 | Aturan penilaian PRD §5 mengikuti CBT-Sekolah (PG 2 poin, menjodohkan semua-atau-nol, essay kertas dinilai guru) | Menunggu konfirmasi owner (O-4) |
