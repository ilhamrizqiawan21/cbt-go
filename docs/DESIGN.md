# DESIGN.md: arah UI cbt-go

Status: **disetujui owner (GV-02, G-055, 2026-12-08)** bersama lembar komponen (`docs/mockups/komponen.html`) dan mockup UI-00.

## Sumber aturan (urutan prioritas)
1. Standar global `~/Projects/standard-project/admin-panel-standards/` (aturan 01–11). Tidak disalin ke sini.
2. Konfigurasi proyek `~/Projects/standard-project/projects/cbt-sekolah/` (theme, overrides, routes). Sekolah dan identitasnya sama, jadi cbt-go memakai konfigurasi itu (G-016).
3. Mockup acuan: `~/Projects/CBT-Sekolah/docs/mockups/` (m1 komponen, m2 admin/guru/siswa). cbt-go mengikuti mockup itu, tidak membuat arah baru.
4. Filter antislop mode DURING (G-020). Setiap UI ditutup dengan laporan Delivery Gate di HANDOFF.

## Design Read
> Reading this as: aplikasi ujian sekolah (panel admin/guru + layar kiosk siswa) untuk guru dan siswa MTs, dengan bahasa visual panel administrasi indigo yang tegas dan berwarna terukur, dial **ENERGY 1 / RHYTHM 1 / MOTION 1**.

Alasan dial:
- **ENERGY 1:** ini alat kerja dan alat ujian. Siswa yang tegang harus melihat soal, bukan dekorasi. Hidupnya datang dari warna kategori dan status yang bermakna, bukan dari efek.
- **RHYTHM 1:** keseragaman disengaja. Admin bekerja dengan pola yang sama di setiap modul (tabel, filter, dialog), dan siswa harus mengenali layar ujian dalam sekejap.
- **MOTION 1:** hanya transisi state (hover 150 ms, dialog 200 ms, skeleton). Gerak di layar ujian adalah gangguan, dan HP murah berat menjalankannya.

## Fokus per layar
| Layar | Satu titik fokus |
|---|---|
| Ujian siswa | Teks soal dan pilihannya |
| Login | Field NIS/username |
| Monitor pengawas | Siswa yang butuh tindakan (terkunci, offline lama) |
| Daftar data admin | Tabel |
| Beranda admin | Ujian yang sedang berlangsung |

## Motif identitas
**Penanda kotak bersudut 6 px** dipakai lintas layar siswa dan panel staf: pilihan A/B/C/D dan grid navigasi soal di layar siswa, editor soal guru, serta stempel jam jadwal (`.stempel-waktu`), token ujian (`.stempel-token`), dan lencana hitungan tindakan (`.lencana-aksen`) di panel admin/guru. Warnanya mengikuti status: primary = dijawab/aktif, aksen amber = menunggu tindakan manusia, garis = belum.

## Aksen
Satu aksen, **amber** (`--accent`), hanya untuk hal yang menunggu tindakan manusia: soal ragu-ragu, pita "Perlu tindakan" dan lencana hitungannya di beranda admin/guru, tombol "Isi nomor peserta" pada peringatan siswa, tombol "Lanjutkan menilai", serta tombol "Buka kunci". Tidak dipakai sebagai dekorasi.

## Permukaan panel staf
Kanvas panel staf memakai `var(--background)` (tint indigo halus) agar panel kerja, tabel, dan bilah filter putih (`var(--card)`, border 1 px, radius 10 px, kontrol 8 px) terpisah tegas secara figur-latar tanpa *nested box* maupun *side-tab* (`border-left: 3px` pada kotak ber-radius). Lebar konten dibatasi `1424 px` untuk kenyamanan baca layar ultrawide.

## Keputusan dan alasannya (R-31)
| Keputusan | Alasan |
|---|---|
| Preset indigo-pulse | Ditetapkan standar untuk CBT. Kontras tinggi di kedua mode sudah dihitung di preset |
| Plus Jakarta Sans | Font UI tunggal milik standar owner. Bentuk angkanya jelas untuk timer dan nilai |
| Amiri, hanya untuk `dir="rtl"` | Teks Arab harus terbaca (PRD T2). Font UI tidak punya glyph Arab yang layak |
| Lucide 1.75, sprite lokal 37 ikon | Satu set ikon standar owner (bukan pilihan default AI). Sprite membuat satu request dan bisa jalan tanpa internet |
| Admin padat (36 px), siswa lega (≥ 44 px) | Admin memproses ratusan baris. Siswa menekan dengan jempol di HP |
| Radius kontrol 8 px dan panel 10 px pada area staf (UI-16). Bawaan 10 dan 16 px di luar area staf | Sudut yang lebih kecil untuk tabel dan bilah alat yang padat |
| Bayangan hanya untuk dialog, toast, dan dropdown | Bayangan adalah penanda elevasi. Kartu cukup memakai border |
| Tanpa gradien di aplikasi | Tidak ada hierarki yang membutuhkannya. Standar mengizinkan satu gradien, dan kita memilih nol |
| Tema terang dikunci sesuai G-140 | Token gelap tetap diuji lewat simulasi selama tombol tema disembunyikan |
| Statistik dalam satu baris tanpa kartu warna-warni (UI-16) | Garis tipis dan angka tabular memudahkan perbandingan. Warna menandakan status, pilihan, dan aksi |
| Sidebar polos, ikon menu aktif berwarna aksen (G-136, menggantikan motif G-102) | Mengikuti mockup Figma |
| Judul beranda, monitor, dan panel peserta 28/36 px berat 800 (G-136) | Mengikuti mockup Figma; pengecualian dari batas berat huruf standar |
| Beranda admin 3 panel vertikal fokus (G-147) | Menggantikan susunan lama yang ramai: (1) profil lengkap + statistik sekolah, (2) jadwal hari ini (berlangsung dengan progres selesai per kelas + akan datang) dan blok pelanggaran, (3) matriks pengawas ruangan hari ini di jajaran paling bawah. Diperbarui langsung lewat JSON `/admin/beranda/data` tanpa muat ulang |
| Satu notifikasi per masalah | Siswa terkunci masuk ringkasan. Peringatan koneksi hanya untuk sesi yang masih mengerjakan dan tidak mengirim detak selama 45 detik. Tautan Monitor membuka penanganan peserta |
| Progres kelas pada Beranda dan Monitor | Persentase adalah jumlah selesai dibagi peserta kelas, dibulatkan ke bawah agar 100% hanya muncul saat seluruh peserta selesai. Pencarian peserta tidak mengubah rekap |

## Token
Nilai warna diambil persis dari `themes/presets/indigo-pulse.md` dan token bersama `themes/presets/README.md`, lalu ditulis di `web/static/css/token.css`. Jangan membuat nilai warna baru di CSS lain.

Skala: tipografi `text-xs` sampai `text-3xl` (aturan 01), spasi kelipatan 4 px.

## Area dan layout
| Area | Prefix | Layout |
|---|---|---|
| Publik | `/`, `/login`, `/siswa/login` | Identitas sekolah (foto, logo, nama) di kiri; pilihan peran atau form masuk di kanan. Di HP identitas menjadi kepala halaman (G-139) |
| Admin | `/admin/...` | Sidebar gelap ber-tint primary (bisa diciutkan) berisi ganti sandi dan Keluar; breadcrumb di atas isi, kecuali beranda dan monitor. Bilah atas gelap (menu, nama sekolah, tema) hanya di bawah 1024 px, sidebar menjadi laci |
| Guru | `/guru/...` | Sama dengan admin, menu guru |
| Siswa | `/ujian` | Kiosk: topbar (judul, nama, timer), status simpan, kartu soal, navigasi soal, tombol selesai |

Navigasi hanya memuat halaman yang sudah ada (R-24). Modul yang belum dibangun tidak muncul di menu.

## State wajib
Setiap tampilan data memiliki state kosong, memuat (skeleton), dan galat. Layar siswa juga memiliki:
- **Offline:** "Koneksi terputus. Jawaban aman di perangkat ini dan akan terkirim otomatis."
- **Terkunci:** "Ujian dikunci karena pelanggaran. Angkat tangan dan panggil pengawas." Jawaban tetap tersimpan.
- **Diambil alih:** "Akun ini dibuka di perangkat lain. Lanjutkan di perangkat tersebut."
- **Waktu habis / selesai:** konfirmasi bahwa jawaban terkirim. Nilai tidak ditampilkan (O-1).

## Copy
Bahasa Indonesia baku sederhana, kalimat aktif, tanpa em dash, tanpa kata `contoh`/`dummy`/`sample` di UI produksi, dan tanpa buzzword. Tombol memakai kata kerja spesifik ("Hapus ujian", "Buka kunci", "Selesai dan kumpulkan").

## Aset
Logo sekolah dibaca dari `pengaturan.logo`. Bila kosong, tampilkan nama sekolah sebagai teks. Claude tidak membuat logo atau foto orang (R-23).

## Verifikasi
Playwright di 360 px dan 1280 px, terang dan gelap, navigasi keyboard, dan daftar klik per elemen. Hasil dan laporan Delivery Gate antislop dilampirkan di HANDOFF.
