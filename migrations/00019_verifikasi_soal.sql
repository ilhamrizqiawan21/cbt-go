-- 00019: verifikasi soal oleh panitia (G-144, UJ-09).
-- status_soal: draf (guru mengisi) -> diajukan (menunggu panitia) -> lolos (terkunci untuk guru)
-- atau revisi (dikembalikan dengan catatan). tenggat_soal: lewat waktu ini guru tidak bisa
-- mengubah soal; admin selalu bisa. target_*: jumlah soal yang diminta panitia per tipe
-- (0 = tanpa target). Ujian lama menjadi draf tanpa tenggat, jadi perilakunya tidak berubah.

-- +statement
ALTER TABLE ujian
  ADD COLUMN status_soal ENUM('draf','diajukan','revisi','lolos') NOT NULL DEFAULT 'draf' AFTER token_ujian,
  ADD COLUMN catatan_soal VARCHAR(500) NULL AFTER status_soal,
  ADD COLUMN tenggat_soal DATETIME NULL AFTER catatan_soal,
  ADD COLUMN target_pg SMALLINT UNSIGNED NOT NULL DEFAULT 0 AFTER tenggat_soal,
  ADD COLUMN target_jodoh SMALLINT UNSIGNED NOT NULL DEFAULT 0 AFTER target_pg,
  ADD COLUMN target_essay SMALLINT UNSIGNED NOT NULL DEFAULT 0 AFTER target_jodoh
