-- 00001: skema inti. Rancangan sudah memasukkan pelajaran dari 01-TEMUAN.md
-- (status sesi eksplisit, device_token per sesi, indeks dedup pelanggaran).

-- +statement
CREATE TABLE pengguna (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  username VARCHAR(64) NOT NULL UNIQUE,
  password_hash VARCHAR(255) NOT NULL,
  nama VARCHAR(150) NOT NULL,
  peran ENUM('admin','guru') NOT NULL,
  aktif BOOLEAN NOT NULL DEFAULT TRUE,
  dibuat_pada DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci

-- +statement
CREATE TABLE kelas (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  nama VARCHAR(50) NOT NULL UNIQUE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci

-- +statement
CREATE TABLE siswa (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  nis VARCHAR(32) NOT NULL UNIQUE,
  nama VARCHAR(150) NOT NULL,
  kelas_id BIGINT UNSIGNED NOT NULL,
  password_hash VARCHAR(255) NOT NULL,
  aktif BOOLEAN NOT NULL DEFAULT TRUE,
  CONSTRAINT fk_siswa_kelas FOREIGN KEY (kelas_id) REFERENCES kelas(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci

-- +statement
CREATE TABLE ujian (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  judul VARCHAR(200) NOT NULL,
  guru_id BIGINT UNSIGNED NOT NULL,
  durasi_menit INT UNSIGNED NOT NULL,
  mulai DATETIME NOT NULL,
  selesai DATETIME NOT NULL,
  batas_pelanggaran INT UNSIGNED NOT NULL DEFAULT 3,
  acak_soal BOOLEAN NOT NULL DEFAULT TRUE,
  acak_opsi BOOLEAN NOT NULL DEFAULT TRUE,
  dibuat_pada DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT fk_ujian_guru FOREIGN KEY (guru_id) REFERENCES pengguna(id)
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
  urutan INT UNSIGNED NOT NULL,
  tipe ENUM('pg','menjodohkan') NOT NULL,
  pertanyaan TEXT NOT NULL,
  opsi JSON NOT NULL,
  kunci JSON NOT NULL,
  bobot DECIMAL(6,2) NOT NULL DEFAULT 1,
  CONSTRAINT fk_soal_ujian FOREIGN KEY (ujian_id) REFERENCES ujian(id) ON DELETE CASCADE,
  INDEX idx_soal_ujian (ujian_id, urutan)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci

-- +statement
CREATE TABLE sesi_ujian (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  ujian_id BIGINT UNSIGNED NOT NULL,
  siswa_id BIGINT UNSIGNED NOT NULL,
  status ENUM('belum_mulai','sedang_ujian','keluar_paksa','selesai') NOT NULL DEFAULT 'belum_mulai',
  device_token CHAR(64) NULL,
  device_type ENUM('hp','laptop') NULL,
  mulai_pada DATETIME NULL,
  batas_waktu DATETIME NULL,
  selesai_pada DATETIME NULL,
  nilai DECIMAL(6,2) NULL,
  susulan_mulai DATETIME NULL,
  susulan_selesai DATETIME NULL,
  UNIQUE KEY uq_sesi (ujian_id, siswa_id),
  INDEX idx_sesi_status (ujian_id, status),
  CONSTRAINT fk_sesi_ujian FOREIGN KEY (ujian_id) REFERENCES ujian(id),
  CONSTRAINT fk_sesi_siswa FOREIGN KEY (siswa_id) REFERENCES siswa(id)
) ENGINE=InnoDB

-- +statement
CREATE TABLE jawaban (
  sesi_id BIGINT UNSIGNED NOT NULL,
  soal_id BIGINT UNSIGNED NOT NULL,
  isi JSON NOT NULL,
  versi INT UNSIGNED NOT NULL DEFAULT 1,
  diperbarui_pada DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (sesi_id, soal_id),
  CONSTRAINT fk_jawaban_sesi FOREIGN KEY (sesi_id) REFERENCES sesi_ujian(id) ON DELETE CASCADE,
  CONSTRAINT fk_jawaban_soal FOREIGN KEY (soal_id) REFERENCES soal(id) ON DELETE CASCADE
) ENGINE=InnoDB

-- +statement
CREATE TABLE pelanggaran (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  sesi_id BIGINT UNSIGNED NOT NULL,
  jenis VARCHAR(32) NOT NULL,
  dicatat_pada DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  INDEX idx_pelanggaran_dedup (sesi_id, jenis, dicatat_pada),
  CONSTRAINT fk_pelanggaran_sesi FOREIGN KEY (sesi_id) REFERENCES sesi_ujian(id) ON DELETE CASCADE
) ENGINE=InnoDB

-- +statement
CREATE TABLE log_aktivitas (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  pengguna_id BIGINT UNSIGNED NULL,
  aksi VARCHAR(64) NOT NULL,
  detail JSON NULL,
  dibuat_pada DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_log_waktu (dibuat_pada)
) ENGINE=InnoDB
