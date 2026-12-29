-- Matriks pengawas per ruang dan slot jam ujian (beranda admin).
-- Statement diawali CREATE TABLE tanpa komentar agar pemulihan migrasi mengenalinya.

-- +statement
CREATE TABLE pengawas_ruang (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  tanggal DATE NOT NULL,
  jam_mulai CHAR(5) NOT NULL,
  jam_selesai CHAR(5) NOT NULL,
  ruang_id BIGINT UNSIGNED NOT NULL,
  guru_id BIGINT UNSIGNED NOT NULL,
  dibuat_pada DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uq_pengawas_slot_ruang (tanggal, jam_mulai, jam_selesai, ruang_id),
  KEY idx_pengawas_tanggal (tanggal),
  CONSTRAINT fk_pengawas_ruang FOREIGN KEY (ruang_id) REFERENCES ruang(id) ON DELETE CASCADE,
  CONSTRAINT fk_pengawas_guru FOREIGN KEY (guru_id) REFERENCES pengguna(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
