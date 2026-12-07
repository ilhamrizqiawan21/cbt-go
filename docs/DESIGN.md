# DESIGN.md: arah UI

**Status: kerangka.** Arah visual lengkap (Design Read, dial, motif identitas, alasan tiap keputusan) diisi pada tugas UI-01 setelah mode antislop dipilih owner.

## Sumber aturan (urutan prioritas)
1. Standar global: `~/Projects/standar-ui-project/admin-panel-standards/` (aturan 01–11). Jangan disalin ke sini, cukup dirujuk.
2. Konfigurasi proyek: `~/Projects/standar-ui-project/projects/cbt-sekolah/` (theme, overrides, routes). cbt-go memakai konfigurasi yang sama karena sekolah dan identitasnya sama (G-016).
3. Filter antislop (skill `antislop`, `antislop-ui`, `antislop-copywriting`, `antislop-human`, `antislop-layoutmobile`). Setiap UI wajib lulus Delivery Gate antislop sebelum review Claude.
4. File ini hanya mencatat hal yang khusus cbt-go.

## Yang sudah ditetapkan standar
- Preset tema **indigo-pulse**, terang dan gelap.
- Font Plus Jakarta Sans (self-hosted). Amiri hanya untuk teks Arab di soal.
- Ikon Lucide, disajikan lokal, stroke 1.75. Alasan (antislop R-04): standar lintas proyek milik owner, bukan pilihan default AI.
- Skala tipografi `text-xs` sampai `text-3xl`. Admin padat (tinggi kontrol 36 px), layar siswa lega (target sentuh ≥ 44 px).
- Peta warna kategori: ujian `--chart-3`, soal `--chart-1`, siswa `--chart-6`, nilai `--chart-4`, pelanggaran `--chart-2`, essay `--chart-5`.
- Area: `/admin`, `/guru` (sidebar + topbar), `/ujian` (kiosk siswa tanpa sidebar), `/` dan `/login` (publik).

## Khusus cbt-go
- Semua aset lokal (server LAN tanpa internet). Total JS halaman ujian < 50 KB.
- Layar ujian memiliki satu titik fokus, yaitu soal. Timer dan status simpan selalu terlihat, tetapi tidak bersaing dengan soal.
- Wajib ada empty, loading, error, offline ("Menunggu jaringan, jawaban aman di perangkat ini"), dan terkunci.
- Copy bahasa Indonesia, tanpa em dash, dan tanpa kata `contoh`, `dummy`, atau `sample` di UI produksi.
- Tidak membuat logo atau aset orang tanpa persetujuan owner. Logo sekolah dibaca dari `pengaturan.logo`, atau tampil sebagai nama sekolah bila kosong.

## Verifikasi UI
Playwright (skill `playwright-cli`) di viewport 360 px dan 1280 px, tema terang dan gelap, navigasi keyboard, dan daftar klik per elemen (antislop R-35) dilampirkan di HANDOFF.
