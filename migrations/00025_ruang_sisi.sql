-- G-151: aturan sisi per ruang. tingkat_kiri untuk kursi ganjil, tingkat_kanan untuk kursi genap.
-- NULL keduanya = bebas (penempatan memasangkan jenjang apa saja, perilaku lama).

-- +statement
ALTER TABLE ruang ADD COLUMN tingkat_kiri TINYINT UNSIGNED NULL

-- +statement
ALTER TABLE ruang ADD COLUMN tingkat_kanan TINYINT UNSIGNED NULL
