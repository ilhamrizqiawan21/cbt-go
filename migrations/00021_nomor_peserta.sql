-- Nomor peserta manual untuk Monitor dan laporan hasil. NIS tetap menjadi pengenal login.
ALTER TABLE siswa ADD COLUMN nomor_peserta VARCHAR(32) NOT NULL DEFAULT '';
