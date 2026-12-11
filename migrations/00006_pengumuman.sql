-- 00006: pengumuman pengawas ke siswa yang sedang ujian (G-103).
-- ujian_id NULL = untuk semua ujian (hanya admin). Siswa mengambilnya lewat polling; tidak ada
-- push, sehingga tetap jalan di LAN sekolah tanpa soket tambahan.

-- +statement
CREATE TABLE pengumuman (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  ujian_id BIGINT UNSIGNED NULL,
  pesan VARCHAR(300) NOT NULL,
  dibuat_oleh BIGINT UNSIGNED NULL,
  dibuat_pada DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_pengumuman_ujian (ujian_id, id),
  CONSTRAINT fk_pengumuman_ujian FOREIGN KEY (ujian_id) REFERENCES ujian(id) ON DELETE CASCADE,
  CONSTRAINT fk_pengumuman_oleh FOREIGN KEY (dibuat_oleh) REFERENCES pengguna(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
