-- 00001: skema inti v1. Rincian di docs/SCHEMA.md, diagram di docs/ERD.md.
-- Semua waktu disimpan dalam DATETIME zona Asia/Jakarta (G-032, NFR-04).

-- +statement
CREATE TABLE pengguna (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  username VARCHAR(64) NOT NULL,
  password_hash VARCHAR(255) NOT NULL,
  nama VARCHAR(150) NOT NULL,
  peran ENUM('admin','guru') NOT NULL,
  aktif BOOLEAN NOT NULL DEFAULT TRUE,
  dibuat_pada DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uq_pengguna_username (username)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci

-- +statement
CREATE TABLE kelas (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  nama VARCHAR(50) NOT NULL,
  tingkat TINYINT UNSIGNED NOT NULL,
  UNIQUE KEY uq_kelas_nama (nama)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci

-- +statement
CREATE TABLE siswa (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  nis VARCHAR(32) NOT NULL,
  nama VARCHAR(150) NOT NULL,
  kelas_id BIGINT UNSIGNED NOT NULL,
  pin_hash VARCHAR(255) NOT NULL,
  aktif BOOLEAN NOT NULL DEFAULT TRUE,
  UNIQUE KEY uq_siswa_nis (nis),
  INDEX idx_siswa_kelas (kelas_id),
  CONSTRAINT fk_siswa_kelas FOREIGN KEY (kelas_id) REFERENCES kelas(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci

-- +statement
CREATE TABLE mapel (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  kode VARCHAR(20) NOT NULL,
  nama VARCHAR(100) NOT NULL,
  UNIQUE KEY uq_mapel_kode (kode)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci

-- +statement
CREATE TABLE guru_mapel (
  pengguna_id BIGINT UNSIGNED NOT NULL,
  mapel_id BIGINT UNSIGNED NOT NULL,
  PRIMARY KEY (pengguna_id, mapel_id),
  CONSTRAINT fk_gm_pengguna FOREIGN KEY (pengguna_id) REFERENCES pengguna(id) ON DELETE CASCADE,
  CONSTRAINT fk_gm_mapel FOREIGN KEY (mapel_id) REFERENCES mapel(id) ON DELETE CASCADE
) ENGINE=InnoDB

-- +statement
CREATE TABLE sesi_login (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  token_hash CHAR(64) NOT NULL,
  pengguna_id BIGINT UNSIGNED NULL,
  siswa_id BIGINT UNSIGNED NULL,
  user_agent VARCHAR(255) NOT NULL DEFAULT '',
  ip VARCHAR(45) NOT NULL DEFAULT '',
  dibuat_pada DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  kedaluwarsa DATETIME NOT NULL,
  UNIQUE KEY uq_sesi_login_token (token_hash),
  INDEX idx_sesi_login_kedaluwarsa (kedaluwarsa),
  CONSTRAINT fk_sl_pengguna FOREIGN KEY (pengguna_id) REFERENCES pengguna(id) ON DELETE CASCADE,
  CONSTRAINT fk_sl_siswa FOREIGN KEY (siswa_id) REFERENCES siswa(id) ON DELETE CASCADE
) ENGINE=InnoDB

-- +statement
CREATE TABLE ujian (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  judul VARCHAR(200) NOT NULL,
  mapel_id BIGINT UNSIGNED NOT NULL,
  guru_id BIGINT UNSIGNED NOT NULL,
  durasi_menit SMALLINT UNSIGNED NOT NULL,
  mulai DATETIME NOT NULL,
  selesai DATETIME NOT NULL,
  batas_pelanggaran TINYINT UNSIGNED NOT NULL DEFAULT 3,
  acak_soal BOOLEAN NOT NULL DEFAULT TRUE,
  acak_opsi BOOLEAN NOT NULL DEFAULT TRUE,
  token_ujian VARCHAR(12) NULL,
  dibuat_pada DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_ujian_jadwal (mulai, selesai),
  CONSTRAINT fk_ujian_mapel FOREIGN KEY (mapel_id) REFERENCES mapel(id),
  CONSTRAINT fk_ujian_guru FOREIGN KEY (guru_id) REFERENCES pengguna(id),
  CONSTRAINT ck_ujian_jadwal CHECK (selesai > mulai),
  CONSTRAINT ck_ujian_durasi CHECK (durasi_menit > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci

-- +statement
CREATE TABLE ujian_kelas (
  ujian_id BIGINT UNSIGNED NOT NULL,
  kelas_id BIGINT UNSIGNED NOT NULL,
  PRIMARY KEY (ujian_id, kelas_id),
  CONSTRAINT fk_uk_ujian FOREIGN KEY (ujian_id) REFERENCES ujian(id) ON DELETE CASCADE,
  CONSTRAINT fk_uk_kelas FOREIGN KEY (kelas_id) REFERENCES kelas(id)
) ENGINE=InnoDB

-- +statement
CREATE TABLE soal (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  ujian_id BIGINT UNSIGNED NOT NULL,
  urutan SMALLINT UNSIGNED NOT NULL,
  tipe ENUM('pg','menjodohkan','essay_kertas') NOT NULL,
  pertanyaan TEXT NOT NULL,
  arah_teks ENUM('ltr','rtl') NOT NULL DEFAULT 'ltr',
  gambar VARCHAR(255) NULL,
  opsi JSON NULL,
  kunci JSON NULL,
  bobot DECIMAL(5,2) NOT NULL DEFAULT 2,
  INDEX idx_soal_ujian (ujian_id, urutan),
  CONSTRAINT fk_soal_ujian FOREIGN KEY (ujian_id) REFERENCES ujian(id) ON DELETE CASCADE,
  CONSTRAINT ck_soal_bobot CHECK (bobot > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci

-- +statement
CREATE TABLE sesi_ujian (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  ujian_id BIGINT UNSIGNED NOT NULL,
  siswa_id BIGINT UNSIGNED NOT NULL,
  status ENUM('belum_mulai','sedang_ujian','keluar_paksa','selesai') NOT NULL DEFAULT 'belum_mulai',
  device_token CHAR(64) NULL,
  device_type ENUM('hp','laptop') NULL,
  seed_acak BIGINT UNSIGNED NOT NULL,
  mulai_pada DATETIME NULL,
  batas_waktu DATETIME NULL,
  tambahan_menit SMALLINT UNSIGNED NOT NULL DEFAULT 0,
  terakhir_aktif DATETIME NULL,
  selesai_pada DATETIME NULL,
  cara_selesai ENUM('siswa','waktu_habis','paksa_pengawas','autofinalize_kunci') NULL,
  skor_otomatis DECIMAL(7,2) NULL,
  skor_essay DECIMAL(7,2) NULL,
  nilai_akhir TINYINT UNSIGNED NULL,
  status_koreksi ENUM('belum','menunggu_essay','final') NOT NULL DEFAULT 'belum',
  susulan_mulai DATETIME NULL,
  susulan_selesai DATETIME NULL,
  UNIQUE KEY uq_sesi (ujian_id, siswa_id),
  INDEX idx_sesi_status (ujian_id, status),
  INDEX idx_sesi_batas (status, batas_waktu),
  CONSTRAINT fk_sesi_ujian FOREIGN KEY (ujian_id) REFERENCES ujian(id),
  CONSTRAINT fk_sesi_siswa FOREIGN KEY (siswa_id) REFERENCES siswa(id)
) ENGINE=InnoDB

-- +statement
CREATE TABLE jawaban (
  sesi_id BIGINT UNSIGNED NOT NULL,
  soal_id BIGINT UNSIGNED NOT NULL,
  isi JSON NOT NULL,
  versi INT UNSIGNED NOT NULL,
  diperbarui_pada DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (sesi_id, soal_id),
  CONSTRAINT fk_jawaban_sesi FOREIGN KEY (sesi_id) REFERENCES sesi_ujian(id) ON DELETE CASCADE,
  CONSTRAINT fk_jawaban_soal FOREIGN KEY (soal_id) REFERENCES soal(id) ON DELETE CASCADE
) ENGINE=InnoDB

-- +statement
CREATE TABLE nilai_essay (
  sesi_id BIGINT UNSIGNED NOT NULL,
  soal_id BIGINT UNSIGNED NOT NULL,
  skor DECIMAL(5,2) NOT NULL,
  dinilai_oleh BIGINT UNSIGNED NOT NULL,
  dinilai_pada DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (sesi_id, soal_id),
  CONSTRAINT fk_ne_sesi FOREIGN KEY (sesi_id) REFERENCES sesi_ujian(id) ON DELETE CASCADE,
  CONSTRAINT fk_ne_soal FOREIGN KEY (soal_id) REFERENCES soal(id) ON DELETE CASCADE,
  CONSTRAINT fk_ne_guru FOREIGN KEY (dinilai_oleh) REFERENCES pengguna(id),
  CONSTRAINT ck_ne_skor CHECK (skor >= 0)
) ENGINE=InnoDB

-- +statement
CREATE TABLE pelanggaran (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  sesi_id BIGINT UNSIGNED NOT NULL,
  jenis VARCHAR(32) NOT NULL,
  device_type ENUM('hp','laptop') NULL,
  dicatat_pada DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  INDEX idx_pelanggaran_dedup (sesi_id, jenis, dicatat_pada),
  CONSTRAINT fk_pelanggaran_sesi FOREIGN KEY (sesi_id) REFERENCES sesi_ujian(id) ON DELETE CASCADE
) ENGINE=InnoDB

-- +statement
CREATE TABLE buka_kunci (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  sesi_id BIGINT UNSIGNED NOT NULL,
  oleh BIGINT UNSIGNED NOT NULL,
  alasan VARCHAR(255) NOT NULL DEFAULT '',
  dibuka_pada DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  INDEX idx_bk_sesi (sesi_id, dibuka_pada),
  CONSTRAINT fk_bk_sesi FOREIGN KEY (sesi_id) REFERENCES sesi_ujian(id) ON DELETE CASCADE,
  CONSTRAINT fk_bk_oleh FOREIGN KEY (oleh) REFERENCES pengguna(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci

-- +statement
CREATE TABLE log_aktivitas (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  pengguna_id BIGINT UNSIGNED NULL,
  aksi VARCHAR(64) NOT NULL,
  objek VARCHAR(32) NULL,
  objek_id BIGINT UNSIGNED NULL,
  detail JSON NULL,
  ip VARCHAR(45) NOT NULL DEFAULT '',
  dibuat_pada DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_log_waktu (dibuat_pada),
  INDEX idx_log_objek (objek, objek_id),
  CONSTRAINT fk_log_pengguna FOREIGN KEY (pengguna_id) REFERENCES pengguna(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci

-- +statement
CREATE TABLE pengaturan (
  kunci VARCHAR(64) PRIMARY KEY,
  nilai TEXT NOT NULL,
  diperbarui_pada DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
