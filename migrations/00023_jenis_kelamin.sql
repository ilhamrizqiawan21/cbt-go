-- Jenis kelamin siswa: 'L' (Laki-laki), 'P' (Perempuan), atau '' jika belum diisi.
ALTER TABLE siswa ADD COLUMN jenis_kelamin VARCHAR(1) NOT NULL DEFAULT '';
