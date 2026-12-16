-- +statement
ALTER TABLE siswa
  ADD COLUMN lulus_pada DATETIME NULL,
  ADD CONSTRAINT ck_siswa_lulus_nonaktif CHECK (lulus_pada IS NULL OR aktif = FALSE)
