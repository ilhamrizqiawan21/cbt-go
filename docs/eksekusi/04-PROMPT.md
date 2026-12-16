# Prompt eksekusi (G-078: Claude, tanpa tiket)

Kerjakan item teratas `docs/TODO.md` bagian C sesuai AGENTS.md dan rincian item di bagian E beserta Definition of Done (bagian A.2). Baca juga keputusan yang dirujuk di `docs/DECISION.md` dan `docs/eksekusi/01-TEMUAN.md` bila item merujuk temuan A/B. CBT-Sekolah hanya referensi perilaku, read-only.
1. Cocokkan rincian dengan kode saat ini; bila tidak cocok, perbaiki rincian di TODO dulu dan catat alasannya.
2. Tulis tes dulu, tunjukkan gagal, baru implementasi sekecil mungkin.
3. Ekspor TEST_DATABASE_DSN (AGENTS.md, bagian Perintah), lalu jalankan CBT_WAJIB_DB=1 make check dan make test-race bila relevan. Tempel keluaran asli.
4. Centang subtugas, status [r], tulis entri docs/HANDOFF.md (format `docs/WORKFLOW_TIM_AI.md`).
5. Jangan push, jangan baca/tampilkan isi .env (pengecualian: ekspor TEST_DATABASE_DSN lewat perintah di AGENTS.md, tanpa mencetak nilainya), jangan pakai data siswa asli, jangan menandai [x] sebelum review.

# Prompt review (untuk Claude)
Review diff item <ID> terhadap rincian item + Definition of Done di docs/TODO.md: correctness, keamanan, otorisasi, validasi, transaksi, N+1, error handling, tes, dampak deployment. Beri bukti file:baris dan tingkat temuan (BLOCKER/MAJOR/MINOR). Periksa juga subtugas yang tidak dicentang atau dicentang tanpa bukti. Tolak bila HANDOFF kosong.
