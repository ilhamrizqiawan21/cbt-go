# Prompt eksekutor (salin ke Codex/Gemini)

Kamu eksekutor di repo cbt-go. Baca AGENTS.md, docs/DECISION.md, tiket docs/tiket/<ID>.md, detail item <ID> di docs/TODO.md (bagian E) beserta Definition of Done (bagian A.2), lalu docs/eksekusi/01-TEMUAN.md bila tiket merujuk temuan A/B.
CBT-Sekolah hanya referensi perilaku, read-only.
Kerjakan HANYA item: <ID TODO, mis. PL-09>.
1. Cocokkan temuan dengan kode saat ini; bila tidak cocok, berhenti dan laporkan.
2. Tulis tes dulu, tunjukkan gagal, baru implementasi sekecil mungkin.
3. Jalankan make check (dan make test-race bila menyentuh sesi/realtime). Tempel keluaran asli.
4. Laporkan file diubah, risiko, yang belum diverifikasi, dan konsep Go yang dipakai.
5. Centang subtugas di docs/TODO.md, ubah status ke [r], tulis entri docs/HANDOFF.md. Tanpa HANDOFF, pekerjaan dianggap belum dikerjakan.
6. Jangan commit/push, jangan baca .env, jangan pakai data siswa asli, jangan menandai selesai tanpa bukti.

# Prompt review (untuk Claude)
Review diff item <ID> terhadap tiket docs/tiket/<ID>.md dan detail + Definition of Done di docs/TODO.md: correctness, keamanan, otorisasi, validasi, transaksi, N+1, error handling, tes, dampak deployment. Beri bukti file:baris dan tingkat temuan (BLOCKER/MAJOR/MINOR). Periksa juga subtugas yang tidak dicentang atau dicentang tanpa bukti. Tolak bila HANDOFF kosong.
