# DESIGN.md — arah UI (ditetapkan Claude)

Baseline: `~/Projects/standar-ui-project` (rules, components, themes). File ini hanya mencatat penyesuaian untuk CBT.

- Pengguna utama siswa di HP Android murah lewat Exambro, dan laptop dengan SEB. Prioritas: cepat, jelas, tanpa animasi berat, aset kecil (tanpa CDN — LAN tanpa internet).
- Halaman ujian: satu soal per layar, nomor soal sebagai grid tombol ≥ 44px, status simpan jawaban selalu terlihat ("Tersimpan" / "Menunggu jaringan").
- Layar terkunci & peringatan pelanggaran: bahasa tenang dan spesifik, sebutkan apa yang terjadi dan apa yang harus dilakukan (panggil pengawas).
- Panel admin/guru: tabel + filter mengikuti admin-panel-standards.
- Semua teks bahasa Indonesia baku sederhana. Kontras WCAG AA.
