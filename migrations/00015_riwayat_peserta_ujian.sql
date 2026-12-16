-- +statement
ALTER TABLE ujian ADD COLUMN peserta_beku BOOLEAN NOT NULL DEFAULT FALSE

-- +statement
CREATE TABLE riwayat_peserta_ujian (
  ujian_id BIGINT UNSIGNED NOT NULL,
  siswa_id BIGINT UNSIGNED NOT NULL,
  kelas_id BIGINT UNSIGNED NOT NULL,
  PRIMARY KEY (ujian_id, siswa_id),
  INDEX idx_riwayat_peserta_kelas (ujian_id, kelas_id),
  CONSTRAINT fk_riwayat_peserta_ujian FOREIGN KEY (ujian_id) REFERENCES ujian(id) ON DELETE CASCADE,
  CONSTRAINT fk_riwayat_peserta_siswa FOREIGN KEY (siswa_id) REFERENCES siswa(id) ON DELETE CASCADE,
  CONSTRAINT fk_riwayat_peserta_kelas FOREIGN KEY (kelas_id) REFERENCES kelas(id)
) ENGINE=InnoDB

-- +statement
-- Hanya ujian dengan satu rombel tujuan menyediakan asal yang tidak ambigu.
INSERT INTO riwayat_peserta_ujian (ujian_id, siswa_id, kelas_id)
SELECT su.ujian_id, su.siswa_id, tujuan.kelas_id
FROM sesi_ujian su
JOIN siswa sw ON sw.id = su.siswa_id
JOIN (
  SELECT ujian_id, MIN(kelas_id) AS kelas_id
  FROM ujian_kelas GROUP BY ujian_id HAVING COUNT(*) = 1
) tujuan ON tujuan.ujian_id = su.ujian_id
WHERE sw.kelas_id <> tujuan.kelas_id
ON DUPLICATE KEY UPDATE kelas_id = riwayat_peserta_ujian.kelas_id
