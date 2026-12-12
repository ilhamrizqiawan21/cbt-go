-- 00014: jejak untuk pengawas pada sesi ujian: berapa kali ujian dipindah ke perangkat lain
-- (login ulang dari perangkat yang berbeda) dan berapa kali detak terputus lebih lama dari
-- 3*JedaDetak beserta putus terlama. Pelanggaran yang tertahan di perangkat tidak bisa
-- diandalkan sebagai satu-satunya sinyal, jadi server mencatat sendiri.

-- +statement
ALTER TABLE sesi_ujian
  ADD COLUMN pindah_perangkat INT UNSIGNED NOT NULL DEFAULT 0 AFTER terakhir_aktif,
  ADD COLUMN putus_jumlah INT UNSIGNED NOT NULL DEFAULT 0 AFTER pindah_perangkat,
  ADD COLUMN putus_terlama_detik INT UNSIGNED NOT NULL DEFAULT 0 AFTER putus_jumlah
