-- 00002: token perangkat siswa disimpan di sesi_login (G-026, GV-05).
-- Diisi hanya untuk sesi siswa. SE-02 menyalinnya ke sesi_ujian.device_token
-- saat sesi ujian dibuat; login di perangkat baru mengganti keduanya (AU-06).

-- +statement
ALTER TABLE sesi_login
  ADD COLUMN device_token_hash CHAR(64) NULL AFTER siswa_id
