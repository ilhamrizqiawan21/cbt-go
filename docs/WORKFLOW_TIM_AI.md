# Workflow tim AI

## Format tiket (`docs/tiket/<ID>.md`, ditulis Claude)
```
# <ID> — <judul>
Eksekutor: Gemini | Codex
Konteks: <temuan/keputusan terkait, mis. A7, G-005>
Kontrak: <interface/fungsi/rute/JSON/migrasi yang WAJIB diikuti>
File boleh diubah: <daftar>
Tes wajib: <nama tes>
Kriteria terima: <terukur>
Di luar scope: <yang jangan disentuh>
```

## Format laporan eksekutor
```
## Laporan <ID> — <agen>
File diubah: ...
Tes ditambah: ... (bukti gagal sebelum implementasi: tempel)
make check: <tempel keluaran asli>
make test-race: <bila relevan>
Risiko / belum diverifikasi: ...
Pertanyaan ke Claude: ...
```

## Review Claude
Gunakan "Prompt review" di `docs/eksekusi/04-PROMPT.md`. Hasil: LULUS / REVISI (daftar temuan file:baris + BLOCKER/MAJOR/MINOR).
Maksimal 2 putaran revisi per tiket; lebih dari itu Claude mengambil alih atau memecah tiket.

## Cara memanggil
- Codex: `codex exec "$(cat docs/eksekusi/04-PROMPT.md)" ` lalu ganti `<ID>`.
- Gemini: buka repo, minta "Kerjakan tiket docs/tiket/<ID>.md sesuai GEMINI.md".

## Setelah bekerja
1. Tambah entri `docs/HANDOFF.md`.
2. Perbarui status di `docs/TODO.md`.
3. Bila ada keputusan, tambah baris di `docs/DECISION.md`.
