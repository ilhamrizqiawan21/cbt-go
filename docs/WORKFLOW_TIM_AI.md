# Alur kerja (G-078)

Acuan tunggal: `docs/TODO.md`. Bagian C = urutan, bagian E = spesifikasi item. `docs/tiket/` hanya arsip item lama; tiket baru tidak ditulis.

## Rincian item di TODO bagian E (wajib sebelum kode)
```
#### <ID> <judul>
<konteks: PRD/keputusan G-xxx; kontrak yang dipakai; pola acuan>
- [ ] subtugas 1 ... (terukur, menyebut file/rute/aturan)
- Tes wajib: daftar bernomor (tanda [DB], -race)
- Mutasi: perubahan yang harus membuat tes FAIL (untuk logika penting)
- Playwright: skenario + ukuran (item [UI])
- File boleh diubah: ...
- Di luar scope: ...
```

## Entri HANDOFF (sesudah eksekusi)
```
### HO-<n> | <tanggal> | Claude | <ID>: <judul>
Status: [r] menunggu review
File diubah: ...
Bukti gagal sebelum implementasi: <tempel>
Bukti sesudah edit terakhir: gofmt, go vet, make check (DSN + CBT_WAJIB_DB=1), -race, Playwright (angka asli)
Mutasi: ...
DoD A.2 (+ DoD UI): dicentang
Belum diverifikasi: ...
Keputusan terkait: G-...
```

## Review
"Prompt review" di `docs/eksekusi/04-PROMPT.md`, dikerjakan sebagai putaran tersendiri (sebaiknya sesi/model terpisah dari eksekusi). Hasil LULUS / REVISI (file:baris + BLOCKER/MAJOR/MINOR). Maksimal 2 putaran revisi per item; lebih dari itu item dipecah.

## Setelah review LULUS
1. Status `[x]` di bagian E, baris dihapus dari bagian C dan dicatat di "Selesai terakhir".
2. Entri HANDOFF review.
3. Commit (pesan: `<ID> <ringkasan>; HO-<n>`). Push oleh owner.
