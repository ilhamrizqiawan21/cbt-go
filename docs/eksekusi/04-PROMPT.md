# Prompt eksekutor (salin ke Codex/Gemini)

Kamu eksekutor di repo cbt-go. Baca AGENTS.md, docs/RULES_AI.md, docs/DECISION.md, lalu docs/eksekusi/ (README, 01-TEMUAN, 02-KEPUTUSAN, 03-TODO).
CBT-Sekolah hanya referensi perilaku, read-only.
Kerjakan HANYA item: <ID, mis. E0.2>.
1. Cocokkan temuan dengan kode saat ini; bila tidak cocok, berhenti dan laporkan.
2. Tulis tes dulu, tunjukkan gagal, baru implementasi sekecil mungkin.
3. Jalankan make check (dan make test-race bila menyentuh sesi/realtime). Tempel keluaran asli.
4. Laporkan file diubah, risiko, yang belum diverifikasi, dan konsep Go yang dipakai.
5. Jangan commit/push, jangan baca .env, jangan pakai data siswa asli, jangan menandai selesai tanpa bukti.

# Prompt review (untuk Claude)
Review diff item <ID> terhadap docs/eksekusi/03-TODO.md: correctness, keamanan, otorisasi, validasi, transaksi, N+1, error handling, tes, dampak deployment. Beri bukti file:baris dan tingkat temuan.
