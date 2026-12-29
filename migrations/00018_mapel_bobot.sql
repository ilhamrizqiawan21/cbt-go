-- 00018: bobot soal per tipe per mapel (G-143). Dipakai hanya bila BOBOT_SOAL=admin:
-- guru tidak mengisi bobot; bobot soal ujian disalin dari mapel. Bawaan 2 = BawaanBobotSeratus.
-- Satu kolom essay untuk essay_kertas dan essay_ketik. Rentang dijaga layanan master.

-- +statement
ALTER TABLE mapel
  ADD COLUMN bobot_pg DECIMAL(5,2) NOT NULL DEFAULT 2 AFTER kkm,
  ADD COLUMN bobot_jodoh DECIMAL(5,2) NOT NULL DEFAULT 2 AFTER bobot_pg,
  ADD COLUMN bobot_bs DECIMAL(5,2) NOT NULL DEFAULT 2 AFTER bobot_jodoh,
  ADD COLUMN bobot_essay DECIMAL(5,2) NOT NULL DEFAULT 2 AFTER bobot_bs
