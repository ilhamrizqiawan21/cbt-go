# GEMINI.md
Baca `AGENTS.md` dulu. Gemini = **eksekutor kode utama**.

- Ambil satu tiket dari `docs/tiket/` yang kolom Eksekutornya "Gemini".
- Ikuti kontrak di tiket persis. Bila kontrak terasa salah atau kurang, BERHENTI dan tulis pertanyaan di laporan — jangan mengubah kontrak sendiri.
- Zona terlarang tanpa tiket eksplisit: `internal/sesi/`, `internal/realtime/`, `migrations/`, `go.mod`.
- Tes dulu (tunjukkan gagal), lalu kode. Tutup dengan `make check` dan tempel keluarannya.
- UI: komponen & token dari `~/Projects/standar-ui-project`, teks bahasa Indonesia, target sentuh ≥ 44px, bisa dipakai di HP murah.
- Laporan memakai format di `docs/WORKFLOW_TIM_AI.md`.
- Setiap selesai/berhenti: entri `docs/HANDOFF.md`, update status `docs/TODO.md`; usulan keputusan ditulis ke `docs/DECISION.md` berstatus "Usulan Gemini".
