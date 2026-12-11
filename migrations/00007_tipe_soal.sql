-- 00007: tipe soal tambahan (G-103): benar_salah dan essay_ketik.
-- PG lima opsi (A-E) dan gambar opsi hidup di kolom JSON opsi, tanpa perubahan skema.

-- +statement
ALTER TABLE soal MODIFY COLUMN tipe ENUM('pg','menjodohkan','essay_kertas','benar_salah','essay_ketik') NOT NULL
