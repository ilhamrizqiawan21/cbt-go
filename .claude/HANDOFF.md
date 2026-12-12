# Handoff: audit keamanan sisi siswa (2026-12-12)

## Keputusan pemilik
- Ambil alih ujian teman: DITUTUP saat perangkat lama aktif (detak < 45 dtk); boleh bila detak berhenti (perangkat bermasalah) atau login ulang dari perangkat sama. Alur ambil alih lain tidak berubah.
- Tenggang sinkron setelah waktu habis: DIHAPUS (0 detik), agar siswa tidak berpikir lebih lama.
- Anti-curang sisi klien (D), cookie Secure (I), cookie lama hidup (J): tidak diubah (inheren/desain).

## Yang sudah diubah (belum commit)
- auth: `tebakan.go` (baru), `terbatas.go`, `siswa.go`, `sesi.go` (`tolakAmbilAlihAktif`), `kontrak.go` (ErrSesiAktifDiPerangkatLain, MasaAktifSesiUjian=45s, MaksTebakanPIN/NIS=100, MaksPercobaanSiswaIP=3000), `aktivitas.go`; tes di `terbatas_test.go`, `siswa_test.go`.
- B/C: batas login siswa per IP = banjir 3000/mnt + tebakan PIN/NIS BERBEDA (100/10 mnt, kunci 10 mnt); PIN salah sama dihitung satu.
- halaman: `siswa_masuk.go` (pesan 409 sesi aktif), `soal.go` (gambar soal siswa hanya ujian yang punya sesinya), `latar.go` + `pasang.go` (/media/latar hanya latar aktif), tes `gambar_soal_test.go` (baru), `soal_test.go`, `latar_test.go`.
- sesi: `sinkron.go`/`sinkron_kontrak.go` (MasaTenggangSinkron=0), `mulai.go` (token ujian waktu-konstan), `sinkron_test.go` (TestSinkron_TanpaTenggang); apisiswa: `api.go` batas laju 120 tulis/240 baca per menit per siswa, `api_test.go`.
- Dokumen: `docs/API.md` (waktu_habis tanpa tenggang), `autofinalize_kontrak.go` komentar; dialog selesai di `web/templates/halaman/siswa-sesi.html:86`; CSS Arab `web/static/css/app.css:20` (1.75em, lh 2).

## Status verifikasi
- Lulus: `go test ./internal/auth/` (42,7 dtk, termasuk 3 tes ambil alih baru), build, vet, gofmt bersih.
- BELUM keluar: `go test ./internal/auth ./internal/sesi ./internal/halaman ./internal/apisiswa` (latar belakang, task bd0r3jigy) setelah perubahan terakhir. Ulangi bila perlu.
- Belum: `CBT_WAJIB_DB=1 make check`, `make test-race`, uji browser (UI Arab 1.75em, dialog selesai, pesan 409 login).

## Terbuka
- docs/DECISION.md (G-054/G-057) dan docs/TODO.md baris ~782/835 masih menyebut grace 30 dtk; tulis keputusan baru + entri docs/HANDOFF.md (HO) sebelum commit.
- Batas laju API 120/240 per menit belum diuji dengan klien sungguhan.
- Risiko sisa: siswa terputus > 45 dtk bisa diambil alih teman; PIN 6 digit dibagi satu tingkat.

## Env
- Go: `export PATH="$HOME/.local/go/bin:$PATH"`; DSN tes dari `.env` (lihat memori dsn-tes-verifikasi).
- Fixture berjalan di :18088 (PID 323991, build lama, binari di scratchpad). Hentikan: `kill -TERM 323991` (SIGTERM agar DB `cbt_test_fixture*` terhapus). Restart bila web/ berubah; PIN berganti tiap start.

Siap di-clear.
