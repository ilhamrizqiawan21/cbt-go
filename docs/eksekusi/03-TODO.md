# TODO eksekusi
Aturan: AGENTS.md tetap berlaku. Daftar kerja yang berlaku adalah docs/TODO.md (pemetaan E-ID ada di bagian F); file ini hanya arsip persyaratan. Tulis tes gagal dulu. Tiap item selesai bila `make check` hijau; yang menyentuh goroutine/sesi juga `make test-race`. Tempel keluaran di laporan.

## G0 - Baseline (wajib pertama)
- [ ] E0.1 (User) Pastikan mesin pengembangan dan server lulus memtest86+ penuh tanpa error.
- [ ] E0.2 Siapkan database `cbt_sekolah_go` dan `cbt_sekolah_go_test`, lalu jalankan `bash docs/eksekusi/scripts/verifikasi.sh`. Terima: semua langkah exit 0 dan tidak ada tes SKIP. Bila merah, perbaiki akar masalahnya sebelum E1.

## G1 - Anti-cheat dan integritas
- [ ] E1.1 (A1, A2, A5) Satu fungsi pencatatan pelanggaran, misalnya `internal/sesi/pelanggaran.go`.
  Dalam satu transaksi: `SELECT status, device_token, device_type ... FOR UPDATE`; tolak bila status bukan `sedang_ujian` atau token tidak sama; abaikan `keluar_fullscreen` untuk HP; abaikan jenis sama dalam 3 detik (jam database); insert; hitung; kunci dengan `AND status = 'sedang_ujian'`; commit; baru kirim event. Error DB tidak boleh ditelan.
  Tes: TestPelanggaran_SesiSelesaiTidakBerubah, _TokenLamaDitolak, _DuplikatDalam3Detik, _BatasMengunci, _ParalelHanyaSekaliPerJeda, _HPAbaikanFullscreen, _SetelahBukaKunciHitungUlang.
- [ ] E1.2 (A2) Client WebSocket membawa device token dari sesi. Saat takeover/koneksi baru, hub menutup koneksi lama di luar mutex. `siswa-siap` dan `selesai-ujian` juga menolak token lama.
  Tes: koneksi lama tertutup; event dari token lama tidak mengubah DB; `make test-race` bersih.
- [ ] E1.3 (A4) `POST /api/pelanggaran` memakai fungsi E1.1, di balik middleware siswa dan CrossOriginProtection. Samakan bentuk JSON dengan routes/api.js Node. Bila terkunci lewat HTTP, klien menampilkan layar terkunci.
  Di ujian.js: satu fungsi `laporkanPelanggaran`; WebSocket bila terbuka, selain itu HTTP; bila offline total, antrekan di localStorage dan kirim saat online.
  Tes: httptest untuk 200, 400 jenis tidak sah, 401, 403 terkunci/selesai, 409 token lama.
- [ ] E1.4 (A3, A6) contextmenu hanya `preventDefault`. Tambah `blur` dengan debounce 400 ms, batal saat `focus`, cooldown 2 detik bersama `visibilitychange`, aktif hanya setelah ujian dimulai. Bandingkan juga penanganan keydown, dragstart, drop dengan Node.
  Uji manual di HP: tekan lama, keyboard virtual, notifikasi, dialog konfirmasi tidak boleh menambah hitungan secara keliru. Catat hasil per perangkat.
- [ ] E1.5 (A7) Klaim `hp` dari User-Agent desktop dijadikan `laptop`. Tes berbasis tabel. Catatan: User-Agent bisa dipalsukan; ini penghalang ringan.
- [ ] E1.6 (A8) Validasi jawaban per tipe mengikuti services/jawabanService.js: PG hanya opsi yang ada; menjodohkan array pasangan maks 50, teks maks 500; essay ditolak selama D-006 berlaku. Satu item tidak sah tidak boleh membuat antrean klien macet: tentukan dan tes respons yang dipahami ujian.js. Terapkan juga ke /api/simpan-jawaban.
- [ ] E1.7 (B1) Tolak tambah/ubah/hapus/impor/salin soal (409) selama ada sesi `sedang_ujian`, untuk admin dan guru, dengan pemeriksaan dan perubahan dalam transaksi yang sama serta aman terhadap siswa yang login bersamaan. Setelah perubahan yang sah, hitung ulang nilai peserta. Tes termasuk kasus paralel.
- [ ] E1.8 (Review perancang) Review diff E1.1-E1.7. Terima: tidak ada BLOCKER/MAJOR; verifikasi.sh hijau.

## G2 - Server dan jaringan
- [ ] E2.1 (User) Server: mesin lulus E0.1, kabel LAN ke router utama, IP tetap, tidak sleep, UPS bila ada.
- [ ] E2.2 Pasang mengikuti docs/DEPLOYMENT.md dengan G-032. Zona waktu OS dan database Asia/Jakarta. Buat akun admin baru; tidak ada data seed.
- [ ] E2.3 (User) Dari tiap area router: buka /healthz dan login dengan akun uji dari HP. Periksa client isolation mati ke arah server, DHCP cukup untuk > 450 perangkat, dan router berantai tidak memutus WebSocket. Catat per area.
- [ ] E2.4 Pantau rate limit bila banyak siswa muncul dari satu IP (router NAT).
- [ ] E2.5 Backup tiap 10 menit saat ujian, salin ke media lain, lalu latihan restore ke database uji. Catat lama pemulihan.

## G3 - Bukti kapasitas
- [ ] E3.1 Uji beban 500 klien dari mesin LAIN lewat jaringan sekolah (tools/loadtest, data sintetis). Ambang: p95 sinkron-jawaban < 500 ms, error < 1%, 0 jawaban hilang.
- [ ] E3.2 Gangguan: matikan WiFi satu area, restart server di tengah ujian, tutup-buka browser. Terima: jawaban yang sudah di-ACK utuh, timer tidak reset.
- [ ] E3.3 Gladi satu kelas (HP Exambro dan laptop SEB), ujian bukan penentu nilai.
- [ ] E3.4 Gladi satu angkatan. Siapkan cadangan: soal cetak atau CBT lama.
- [ ] E3.5 (User) Keputusan jalan/tidak, tertulis.

## G4 - Fitur tambahan (setelah G3, hanya yang dicentang di 02-KEPUTUSAN.md)
Tiap fitur: perancang menulis spesifikasi dan migrasi baru (00003 dst.) lebih dulu, lalu eksekusi, lalu ulang E1.8 dan E3.1 bila menyentuh sesi.
