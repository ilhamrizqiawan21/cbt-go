-- 00004: KKM per mapel (G-103, keputusan owner: KKM per mapel, bukan per ujian).
-- Bawaan 75; rentang 0..100 dijaga layanan master.

-- +statement
ALTER TABLE mapel ADD COLUMN kkm TINYINT UNSIGNED NOT NULL DEFAULT 75 AFTER nama
