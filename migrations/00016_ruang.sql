-- RU-01 (G-122): ruang ujian fisik. Satu bangku berisi dua kursi (kiri dan kanan).
-- penempatan_ruang: satu kursi per siswa untuk satu periode ujian, berlaku untuk semua ujian
-- sampai diatur ulang. Kursi bernomor 1..jumlah_bangku*2: bangku = (kursi+1) DIV 2, ganjil di kiri.
-- Statement diawali CREATE TABLE tanpa komentar agar pemulihan migrasi (migrasi_pulih.go) mengenalinya.

-- +statement
CREATE TABLE ruang (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  nama VARCHAR(60) NOT NULL,
  jumlah_bangku SMALLINT UNSIGNED NOT NULL,
  dibuat_pada DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uq_ruang_nama (nama),
  CONSTRAINT ck_ruang_bangku CHECK (jumlah_bangku BETWEEN 1 AND 100)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci

-- +statement
CREATE TABLE penempatan_ruang (
  siswa_id BIGINT UNSIGNED NOT NULL PRIMARY KEY,
  ruang_id BIGINT UNSIGNED NOT NULL,
  kursi SMALLINT UNSIGNED NOT NULL,
  UNIQUE KEY uq_penempatan_kursi (ruang_id, kursi),
  CONSTRAINT fk_penempatan_siswa FOREIGN KEY (siswa_id) REFERENCES siswa(id) ON DELETE CASCADE,
  CONSTRAINT fk_penempatan_ruang FOREIGN KEY (ruang_id) REFERENCES ruang(id) ON DELETE CASCADE,
  CONSTRAINT ck_penempatan_kursi CHECK (kursi >= 1)
) ENGINE=InnoDB
