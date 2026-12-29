-- 00020: huruf A-D pada pilihan ganda di layar siswa (G-144 D, UI-13).
-- Ujian lama tetap menampilkan huruf (bawaan TRUE) agar perilakunya tidak berubah;
-- ujian baru dari formulir atau jadwal sekaligus memakai nilai dari aplikasi (bawaan FALSE).
-- Soal yang pilihannya menyebut huruf ("A dan B benar") tetap berhuruf di layar siswa.
ALTER TABLE ujian
  ADD COLUMN huruf_opsi BOOLEAN NOT NULL DEFAULT TRUE AFTER acak_opsi
