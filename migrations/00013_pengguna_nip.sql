-- 00013: nomor identitas guru (NIP/NUPTK/NPK) diisi sendiri oleh guru di halaman Profil.

-- +statement
ALTER TABLE pengguna ADD COLUMN nip VARCHAR(32) NULL AFTER nama
