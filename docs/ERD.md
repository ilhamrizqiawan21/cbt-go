# ERD: cbt-go (skema v1, migrasi 00001)

Kamus data per kolom ada di [SCHEMA.md](SCHEMA.md).

```mermaid
erDiagram
  pengguna ||--o{ guru_mapel : mengampu
  mapel ||--o{ guru_mapel : diampu
  mapel ||--o{ ujian : punya
  pengguna ||--o{ ujian : membuat
  kelas ||--o{ siswa : berisi
  ujian ||--o{ ujian_kelas : ditugaskan
  kelas ||--o{ ujian_kelas : mengikuti
  ujian ||--o{ soal : berisi
  ujian ||--o{ sesi_ujian : punya
  siswa ||--o{ sesi_ujian : mengerjakan
  sesi_ujian ||--o{ jawaban : menyimpan
  soal ||--o{ jawaban : dijawab
  sesi_ujian ||--o{ nilai_essay : dinilai
  soal ||--o{ nilai_essay : untuk
  pengguna ||--o{ nilai_essay : menilai
  sesi_ujian ||--o{ pelanggaran : mencatat
  sesi_ujian ||--o{ buka_kunci : dibuka
  pengguna ||--o{ buka_kunci : membuka
  pengguna ||--o{ sesi_login : login
  siswa ||--o{ sesi_login : login
  pengguna ||--o{ log_aktivitas : melakukan

  pengguna { bigint id PK
    varchar username UK
    enum peran "admin|guru" }
  kelas { bigint id PK
    varchar nama UK
    tinyint tingkat }
  siswa { bigint id PK
    varchar nis UK
    bigint kelas_id FK
    varchar pin_hash }
  mapel { bigint id PK
    varchar kode UK }
  ujian { bigint id PK
    bigint mapel_id FK
    bigint guru_id FK
    datetime mulai
    datetime selesai
    smallint durasi_menit }
  soal { bigint id PK
    bigint ujian_id FK
    enum tipe "pg|menjodohkan|essay_kertas"
    json opsi
    json kunci
    decimal bobot }
  sesi_ujian { bigint id PK
    bigint ujian_id FK
    bigint siswa_id FK
    enum status
    char device_token
    datetime batas_waktu
    bigint seed_acak }
  jawaban { bigint sesi_id PK
    bigint soal_id PK
    json isi
    int versi }
  nilai_essay { bigint sesi_id PK
    bigint soal_id PK
    decimal skor }
  pelanggaran { bigint id PK
    bigint sesi_id FK
    varchar jenis
    datetime dicatat_pada }
  buka_kunci { bigint id PK
    bigint sesi_id FK
    bigint oleh FK }
  sesi_login { bigint id PK
    char token_hash UK }
  log_aktivitas { bigint id PK }
  pengaturan { varchar kunci PK }
```

## Relasi penting
- **Satu siswa, satu sesi per ujian** (`uq_sesi`). Login ulang dan pindah perangkat memakai sesi yang sama, hanya `device_token` yang diganti.
- **`sesi_login` dipisah dari `sesi_ujian`.** `sesi_login` mencatat siapa yang login (cookie). `sesi_ujian` mencatat pekerjaan ujian. Keduanya dihubungkan lewat `siswa_id`.
- **Guru dibatasi lewat mapel.** Guru hanya mengelola ujian yang `mapel_id`-nya ada di `guru_mapel` miliknya.
- **Siswa mengikuti ujian lewat kelas** (`ujian_kelas`). Sesi dibuat saat siswa pertama kali mulai.
- **Pelanggaran tidak pernah dihapus.** Setelah pengawas membuka kunci, hitungan dimulai lagi dari `buka_kunci.dibuka_pada` terakhir.
- **Nilai disimpan di sesi** (`skor_otomatis`, `skor_essay`, `nilai_akhir`) agar rekap tidak menghitung ulang ratusan jawaban. Nilai dihitung ulang saat soal diubah (BS-07) atau essay dinilai.

## Mesin status `sesi_ujian.status`
```mermaid
stateDiagram-v2
  [*] --> belum_mulai
  belum_mulai --> sedang_ujian: siswa mulai
  sedang_ujian --> selesai: siswa selesai / waktu habis / paksa pengawas
  sedang_ujian --> keluar_paksa: pelanggaran >= batas
  keluar_paksa --> sedang_ujian: pengawas buka kunci
  keluar_paksa --> selesai: autofinalize (D-023)
  selesai --> [*]
```
Setiap transisi memakai `UPDATE ... WHERE id=? AND status=<asal>` dan memeriksa jumlah baris yang berubah. Status `selesai` tidak pernah berubah lagi (A1).
