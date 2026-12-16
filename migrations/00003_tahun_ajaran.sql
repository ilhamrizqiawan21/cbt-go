-- 00003: tahun ajaran + semester aktif dan jenis ujian (G-103, TA-01).
-- Satu baris = satu pasangan (tahun ajaran, semester). Paling banyak satu baris aktif:
-- kolom bangkitan aktif_unik bernilai 1 untuk yang aktif dan NULL untuk lainnya,
-- sehingga indeks unik menolak dua baris aktif sekaligus.
-- ujian.tahun_ajaran_id boleh NULL: ujian lama sebelum migrasi ini tidak punya tahun ajaran.

-- +statement
CREATE TABLE tahun_ajaran (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  nama VARCHAR(9) NOT NULL,
  semester ENUM('ganjil','genap') NOT NULL,
  aktif BOOLEAN NOT NULL DEFAULT FALSE,
  aktif_unik TINYINT GENERATED ALWAYS AS (IF(aktif, 1, NULL)) STORED,
  dibuat_pada DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uq_tahun_ajaran (nama, semester),
  UNIQUE KEY uq_tahun_ajaran_aktif (aktif_unik)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci

-- +statement
ALTER TABLE ujian
  ADD COLUMN jenis ENUM('UH','PTS','PAS','PAT','KUIS','TO','LAIN') NOT NULL DEFAULT 'UH' AFTER judul,
  ADD COLUMN tahun_ajaran_id BIGINT UNSIGNED NULL AFTER jenis,
  ADD INDEX idx_ujian_tahun_ajaran (tahun_ajaran_id),
  ADD CONSTRAINT fk_ujian_tahun_ajaran FOREIGN KEY (tahun_ajaran_id) REFERENCES tahun_ajaran(id)
