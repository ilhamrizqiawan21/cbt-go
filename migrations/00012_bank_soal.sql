-- 00012: bank soal mandiri (G-114, BS-11). Butir berdiri sendiri per mapel, tidak terikat ujian.
-- Ujian memakai salinan beku; soal.bank_soal_id hanya penanda asal.

-- +statement
CREATE TABLE bank_soal (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  pemilik_id BIGINT UNSIGNED NOT NULL,
  mapel_id BIGINT UNSIGNED NOT NULL,
  tingkat TINYINT UNSIGNED NULL,
  tipe ENUM('pg','menjodohkan','essay_kertas','benar_salah','essay_ketik') NOT NULL,
  pertanyaan TEXT NOT NULL,
  arah_teks ENUM('ltr','rtl') NOT NULL DEFAULT 'ltr',
  gambar VARCHAR(255) NULL,
  opsi JSON NULL,
  kunci JSON NULL,
  bobot DECIMAL(5,2) NOT NULL DEFAULT 2,
  level_kognitif ENUM('C1','C2','C3','C4','C5','C6') NULL,
  pembahasan TEXT NULL,
  sumber VARCHAR(200) NULL,
  dibuat_pada DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  diubah_pada DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_bank_soal_pemilik (pemilik_id, mapel_id, id),
  INDEX idx_bank_soal_mapel (mapel_id, tingkat),
  INDEX idx_bank_soal_gambar (gambar),
  CONSTRAINT fk_bank_soal_pemilik FOREIGN KEY (pemilik_id) REFERENCES pengguna(id),
  CONSTRAINT fk_bank_soal_mapel FOREIGN KEY (mapel_id) REFERENCES mapel(id),
  CONSTRAINT ck_bank_soal_bobot CHECK (bobot > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci

-- +statement
CREATE TABLE bank_soal_tag (
  bank_soal_id BIGINT UNSIGNED NOT NULL,
  tag VARCHAR(40) NOT NULL,
  PRIMARY KEY (bank_soal_id, tag),
  INDEX idx_bank_soal_tag (tag),
  CONSTRAINT fk_bank_soal_tag_butir FOREIGN KEY (bank_soal_id) REFERENCES bank_soal(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci

-- +statement
ALTER TABLE soal
  ADD COLUMN bank_soal_id BIGINT UNSIGNED NULL,
  ADD CONSTRAINT fk_soal_bank_soal FOREIGN KEY (bank_soal_id) REFERENCES bank_soal(id) ON DELETE SET NULL
