-- 00005: catatan dan pembuat jadwal susulan per siswa (G-103, UJ-05).
-- Jendela susulan sudah ada di sesi_ujian.susulan_mulai/susulan_selesai (00001) dan dibaca
-- Mulai lewat COALESCE; migrasi ini hanya menambah catatan dan siapa yang menjadwalkan.

-- +statement
ALTER TABLE sesi_ujian
  ADD COLUMN susulan_catatan VARCHAR(255) NULL AFTER susulan_selesai,
  ADD COLUMN susulan_oleh BIGINT UNSIGNED NULL AFTER susulan_catatan,
  ADD CONSTRAINT fk_sesi_susulan_oleh FOREIGN KEY (susulan_oleh) REFERENCES pengguna(id) ON DELETE SET NULL
