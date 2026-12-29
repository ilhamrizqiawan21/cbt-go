# SCHEMA: kamus data cbt-go

Sumber kebenaran: `migrations/*.sql`. Dokumen ini menjelaskan arti kolom, bentuk JSON, dan aturan yang tidak bisa ditulis sebagai constraint SQL. Diagram relasi ada di [ERD.md](ERD.md).

Konvensi:
- Nama tabel dan kolom memakai bahasa Indonesia, `snake_case`, tabel berbentuk tunggal.
- PK `BIGINT UNSIGNED AUTO_INCREMENT`. Charset `utf8mb4_unicode_ci` untuk tabel yang berisi teks.
- Waktu memakai `DATETIME` zona Asia/Jakarta, yang diisi dari `NOW()` database, bukan dari jam aplikasi. Kolom yang dipakai untuk dedup dan urutan memakai presisi milidetik (`DATETIME(3)`).
- Hash password/PIN memakai argon2id atau bcrypt (diputuskan di AU-02). Token disimpan sebagai SHA-256 hex (`CHAR(64)`), nilai aslinya tidak pernah disimpan.

## pengguna
Akun admin dan guru.
| Kolom | Arti |
|---|---|
| `username` | unik, huruf kecil |
| `peran` | `admin` atau `guru`. Pengawas (B5) menambah nilai enum lewat migrasi baru |
| `aktif` | false = tidak bisa login, data tetap ada |

## kelas, siswa
- `kelas.tingkat`: 7, 8, 9 (dipakai untuk filter dan kenaikan kelas B4).
- `siswa.nis`: pengenal lama yang dipertahankan untuk kompatibilitas internal. Kolom `pin_hash` dihapus di 00011; login siswa memakai nomor peserta + PIN mapel (`pin_mapel`, 00010).
- `siswa.nomor_peserta` (00021): identitas login dan operasional, wajib pada formulir dan impor. Migrasi 00022 memastikan nomor terisi unik. Nilai lama yang kosong tetap kosong hingga diisi panitia dan belum bisa dipakai login.
- Siswa tidak dihapus bila sudah punya sesi ujian. Gunakan `aktif=false`.

## mapel, guru_mapel
Guru hanya boleh mengelola soal dengan `mapel_id` yang ada di `guru_mapel` miliknya. Sejak UJ-07 (G-122) jadwal ujian (buat, ubah, hapus, rombel, token, susulan) hanya diatur admin; guru pengampu melihat ujian mapelnya, mengisi soal, memantau, dan menilai.

## ruang, penempatan_ruang
Ruang ujian fisik (00016, RU-01, G-122). `ruang.nama` unik, `jumlah_bangku` 1..100, dua kursi per bangku. `penempatan_ruang` menyimpan satu kursi per siswa (PK `siswa_id`, `UNIQUE (ruang_id, kursi)`) untuk satu periode ujian dan berlaku untuk semua ujian sampai diatur ulang. Kursi bernomor 1..`jumlah_bangku*2`; bangku = `(kursi+1) DIV 2`, ganjil di kiri. Penempatan otomatis (`master.TempatkanOtomatis`) memasangkan jenjang berbeda per bangku dan ditolak saat ada sesi `sedang_ujian`/`keluar_paksa`. Hapus siswa atau ruang ikut menghapus kursinya (CASCADE). Aturan sisi (00025, G-151): `ruang.tingkat_kiri`/`tingkat_kanan` TINYINT NULL; NULL keduanya = bebas, selain itu dua jenjang berbeda untuk kursi ganjil/genap.

## pin_mapel
PIN login siswa per mapel dan tingkat (00010). PK `(mapel_id, tingkat)`, `UNIQUE (tingkat, pin)` sehingga nomor peserta + PIN menentukan mapel. PIN 6 digit acak disimpan apa adanya (seperti `ujian.token_ujian`) agar admin/TU bisa melihatnya; dibuat otomatis oleh `master.DaftarPINMapel`, diganti lewat `BangkitkanPINMapel`.

## sesi_login
Sesi cookie untuk semua peran. Tepat satu dari `pengguna_id` / `siswa_id` terisi (dicek di aplikasi; MySQL melarang CHECK pada kolom FK yang memakai ON DELETE CASCADE). Baris kedaluwarsa dibersihkan oleh job berkala. Restart server tidak me-logout siapa pun (NFR-02).
`mapel_id` (00010): hanya sesi siswa, mapel dari PIN login; sesi hanya boleh melihat dan memulai ujian mapel ini. NULL = tanpa pembatas.
`device_token_hash` (00002, G-026): hanya sesi siswa. Hash token perangkat yang diterbitkan saat login; disalin ke `sesi_ujian.device_token` saat sesi ujian dibuat dan diganti saat login di perangkat baru.

## ujian
| Kolom | Arti |
|---|---|
| `mulai`, `selesai` | jendela waktu siswa boleh **memulai** ujian |
| `durasi_menit` | lama pengerjaan sejak siswa mulai |
| `batas_pelanggaran` | jumlah pelanggaran yang mengunci sesi |
| `acak_soal`, `acak_opsi` | diterapkan per sesi memakai `sesi_ujian.seed_acak` |
| `huruf_opsi` | (00020, UI-13) TRUE = pilihan ganda berhuruf A-D di layar siswa. Bawaan kolom TRUE untuk ujian lama; ujian baru dari aplikasi FALSE kecuali dicentang. Soal yang menyebut huruf pilihan tetap berhuruf |
| `token_ujian` | opsional. Bila terisi, siswa wajib memasukkannya sebelum mulai |
| `peserta_beku` | daftar peserta untuk laporan sudah disimpan (migrasi 00015) |
| `status_soal` | verifikasi panitia (00019, G-144): `draf`, `diajukan`, `revisi`, `lolos`. Guru hanya bisa mengubah soal pada `draf`/`revisi` sebelum tenggat; admin selalu bisa |
| `catatan_soal` | catatan revisi dari panitia, dikosongkan saat lolos |
| `tenggat_soal` | batas guru mengubah dan mengajukan soal; NULL = tanpa tenggat |
| `target_pg`, `target_jodoh`, `target_essay` | jumlah soal yang diminta panitia per tipe; 0 = tanpa target (essay = kertas + ketik) |

## riwayat_peserta_ujian

Satu baris per pasangan ujian dan siswa menyimpan rombel untuk laporan historis. Aplikasi menyimpan daftar ujian yang sudah mulai sebelum perubahan rombel atau status siswa yang memengaruhinya. Peserta tambahan yang memperoleh sesi setelah daftar tersimpan ikut dicatat. Pemeriksaan kelayakan mengikuti ujian tetap memakai penugasan rombel dan status siswa yang berlaku saat ujian diakses.

Migrasi 00015 mengisi rombel sesi lama yang siswanya sudah berada di luar rombel ujian jika ujian hanya memiliki satu rombel yang ditugaskan. Data lama lainnya mengikuti rombel yang tersedia ketika daftar pertama kali disimpan. Riwayat rombel lama yang ambigu tidak dapat dipulihkan otomatis.

## soal
| Kolom | Arti |
|---|---|
| `tipe` | `pg`, `menjodohkan`, `essay_kertas` |
| `arah_teks` | `rtl` untuk teks Arab. Klien memakai font Arab lokal |
| `gambar` | nama berkas relatif di `UPLOAD_DIR` (32 digit heksadesimal dengan ekstensi `.jpg` atau `.png`), NULL bila tidak ada. Soal salinan dapat merujuk berkas yang sama |
| `bobot` | poin maksimum soal, bawaan 2 |

Bentuk JSON (divalidasi di `internal/bank`, BS-01):
```jsonc
// pg
"opsi":  [{"id":"A","teks":"..."},{"id":"B","teks":"..."},{"id":"C","teks":"..."},{"id":"D","teks":"..."}]
"kunci": "B"

// menjodohkan (maksimal 50 pasangan, teks maksimal 500 karakter)
"opsi":  {"kiri":[{"id":"k1","teks":"..."}], "kanan":[{"id":"n1","teks":"..."}]}
"kunci": {"k1":"n3","k2":"n1"}

// essay_kertas
"opsi": null, "kunci": null
```
Aturan: `kunci` **tidak pernah** dikirim ke klien. Soal tidak boleh diubah selama ujian punya sesi `sedang_ujian` (BS-07).

## sesi_ujian
Satu baris per (ujian, siswa). Inilah inti integritas ujian.
| Kolom | Arti |
|---|---|
| `status` | lihat mesin status di ERD.md |
| `device_token` | hash token perangkat aktif. Login di perangkat baru menggantinya. Event dari token lama ditolak (A2) |
| `device_type` | ditentukan server dari User-Agent, bukan dari klaim klien (A7) |
| `seed_acak` | dibuat sekali saat sesi dibuat. Urutan soal/opsi = f(seed), stabil setelah reload |
| `batas_waktu` | `LEAST(mulai_pada + durasi_menit + tambahan_menit, COALESCE(susulan_selesai, ujian.selesai))` saat Mulai (G-036). TambahWaktu menambah nilai yang ada tanpa dipotong jadwal (G-037) |
| `terakhir_aktif` | diperbarui oleh heartbeat/sinkron untuk status online/offline di monitor |
| `pindah_perangkat` | jumlah login yang mengambil alih sesi dari perangkat lain (migrasi 00014, G-117) |
| `putus_jumlah`, `putus_terlama_detik` | jumlah detak yang datang setelah jeda > 45 detik dan jeda terlamanya (migrasi 00014, G-117) |
| `cara_selesai` | alasan sesi berakhir, untuk berita acara |
| `skor_otomatis` | total poin PG + menjodohkan |
| `skor_essay` | total `nilai_essay.skor`, NULL bila belum ada yang dinilai |
| `nilai_akhir` | 0–100 sesuai PRD §5. NULL sampai sesi selesai |
| `status_koreksi` | `belum` → `menunggu_essay` (bila ujian punya essay) → `final` |
| `susulan_mulai/selesai` | jendela pribadi untuk susulan (B6). NULL = ikut jadwal ujian |

Invariants:
1. Transisi status selalu memakai `WHERE status=<asal>` dan memeriksa `RowsAffected`.
2. `selesai` bersifat final. Tidak ada jalur yang mengubahnya kembali.
3. Hanya `sedang_ujian` yang menerima jawaban dan pelanggaran.

## jawaban
| Kolom | Arti |
|---|---|
| `isi` | pg: `"B"`, menjodohkan: `{"k1":"n3"}`, kosong: `null` |
| `versi` | angka naik dari klien per soal. Server hanya menyimpan bila `versi` baru > yang tersimpan, sehingga paket yang datang terlambat tidak menimpa jawaban baru |

## nilai_essay
Skor per soal essay per sesi, `0 ≤ skor ≤ soal.bobot` (dicek di aplikasi). `dinilai_oleh` adalah guru pengampu atau admin.

## pelanggaran
Log append-only. `jenis` ∈ {`pindah_tab`, `blur`, `keluar_fullscreen`, `copy_paste`} (lihat `internal/sesi/pelanggaran.go`).
Jumlah pelanggaran = `COUNT(*) WHERE sesi_id=? AND dicatat_pada > COALESCE(buka_kunci terakhir, '1000-01-01')`.
Dedup: jenis sama dalam 3 detik (dihitung dengan `NOW(3)` database) tidak dimasukkan. Indeks `idx_pelanggaran_dedup` mendukung query ini.

## buka_kunci
Jejak setiap buka kunci oleh pengawas/admin. Menjadi titik nol penghitungan pelanggaran berikutnya.

## log_aktivitas
Audit aksi admin/guru (`aksi` contoh: `soal.ubah`, `sesi.buka_kunci`, `siswa.reset_pin`). `detail` berisi ringkasan perubahan tanpa password atau PIN.

## pengaturan
Kunci-nilai untuk satu sekolah: `nama_sekolah`, `logo`, `kop_laporan`, `warna_dasar`, serta profil opsional `npsn`, `alamat_sekolah`, `kepala_sekolah`, `akreditasi` (G-147).

## pengawas_ruang
Penugasan pengawas per ruang pada satu tanggal dan slot jam (`00024_pengawas_ruang.sql`, G-147).
| Kolom | Arti |
|---|---|
| `tanggal` | Tanggal pelaksanaan (`DATE`, WIB) |
| `jam_mulai`, `jam_selesai` | Slot waktu format `HH:MM` (`jam_mulai < jam_selesai`) |
| `ruang_id`, `guru_id` | FK ke `ruang(id)` dan `pengguna(id)` (`ON DELETE CASCADE`) |

Unik pada `(tanggal, jam_mulai, jam_selesai, ruang_id)` sehingga satu ruang memiliki satu pengawas utama per slot jam.

## Kebijakan migrasi
- Migrasi 00001 boleh direvisi **hanya sampai dipakai di server mana pun** (G-015). Setelah itu, setiap perubahan dibuat sebagai file baru `0000N_nama.sql`.
- Pernyataan dipisah dengan baris `-- +statement`. DDL MySQL melakukan commit implisit, jadi satu migrasi sebaiknya berisi satu perubahan logis.
