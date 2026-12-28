-- EB-07 (G-127): waktu sesi login siswa lolos bukti APK asli (key attestation Android).
-- NULL = belum terbukti; gerbang ujian (mode wajib) menolak sesi siswa tanpa bukti.

-- +statement
ALTER TABLE sesi_login ADD COLUMN aplikasi_terverifikasi_pada DATETIME NULL AFTER user_agent
