-- Nomor yang sudah diisi harus unik. Baris lama tanpa nomor tidak bisa login.
CREATE UNIQUE INDEX uq_siswa_nomor_peserta ON siswa ((NULLIF(nomor_peserta, '')));
