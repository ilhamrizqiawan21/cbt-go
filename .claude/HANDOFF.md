# Handoff sesi 2026-12-12 (audit keamanan ujian siswa, HO-326)

## Konteks keputusan
- Ujian hanya di LAN sekolah (tanpa internet); siswa boleh meminjam perangkat teman yang sudah selesai dan logout. Karena itu mekanisme ambil alih setelah detak 45 dtk (`auth.MasaAktifSesiUjian`) DIPERTAHANKAN. Joki dari luar tidak relevan.
- Pilihan: pindah perangkat dan putus detak dicatat sebagai informasi untuk pengawas, tanpa kunci otomatis (G-117 di `docs/DECISION.md`).

## Status: kode dan tes paket selesai, belum review terpisah, belum dicommit
Tree masih memuat perubahan HO-325 dan lainnya (layar penuh HP G-116, `.claude/HANDOFF.md`, `docs/PRD.md`, `assets/`, `data/`). Commit ditentukan owner.

## File yang diubah (HO-326)
- `migrations/00014_sesi_jejak_perangkat.sql` (baru): kolom `pindah_perangkat`, `putus_jumlah`, `putus_terlama_detik`.
- `internal/auth/sesi.go`: `tolakAmbilAlihAktif` kini mengembalikan hash perangkat lama; UPDATE ambil alih memakai `IF(device_token<=>?,0,1)`.
- `internal/sesi/detak.go`: catat putus (> `BatasPutus` = 3*JedaDetak).
- `internal/sesi/monitor.go`, `monitor_kontrak.go`: tiga field baru di `BarisMonitor`.
- `web/static/js/monitor.js`: `teksJejak`, `formatDurasi`, span `jejak` di kartu.
- `web/templates/halaman/siswa-login.html`: NIS `autocomplete="off"`, PIN `one-time-code`.
- Tes: `TestBuat_HitungPindahPerangkat` (auth/sesi_test.go), `TestDetak_CatatPutus` (sesi/detak_test.go).
- Docs: DECISION G-117, HANDOFF HO-326, SCHEMA, API.

## Bukti
gofmt dan vet bersih; `CBT_WAJIB_DB=1 go test ./internal/auth ./internal/sesi ./internal/tampilan ./internal/halaman` lulus; `node --check monitor.js` OK.

## Belum diverifikasi / terbuka
- Tampilan kartu monitor di browser: server :8080 (pid 355349) bukan dijalankan Claude; butuh build ulang + restart, migrasi 00014 ke `cbt_go` (cek AUTO_MIGRATE). Jangan buat DB atau port baru (owner: DB terpusat). Screenshot 360 dan 1280 px, terang dan gelap.
- Chrome Android masih menawarkan simpan sandi untuk PIN atau tidak (uji di HP).
- `make check` penuh, `make test-race`, review terpisah.

## Langkah berikutnya (sisa audit, urut prioritas)
1. Kunci soal menjodohkan bocor lewat ID kiri/kanan: ganti ID kanan dengan token acak per sesi di `sesi/muat.go` (`acakOpsiSoalSiswa`) dan petakan balik di `sesi/sinkron.go`.
2. Token ujian masih opsional (`sesi/mulai.go:97`): pertimbangkan wajib (keputusan produk, tanya owner).
3. Konfigurasi router: pakai AP/bridge tanpa NAT agar pembatas login per IP tidak mengunci satu lab (`halaman/masuk.go ipDariRequest` memakai RemoteAddr).
4. Batas DevTools di laptop sekolah lewat kebijakan browser; screenshot tidak terdeteksi.

## Env
Go di `~/.local/go/bin`; DSN tes: `export TEST_DATABASE_DSN="$(grep '^TEST_DATABASE_DSN=' .env | cut -d= -f2- | tr -d "'\"")"`.

Siap di-clear.
