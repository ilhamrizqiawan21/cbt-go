# MS-08b: Halaman mapel + penugasan guru [UI]
Eksekutor: Gemini (G-067). Pri: P0. Dep: MS-08a [x] (domain mapel + `AturGuru`), MS-06 [x] (akun guru, `DaftarGuru`).
Konteks: antrean C no. 1. G-072 (rancangan), G-060 (pola CRUD MS-01b), MS-06 sebagai contoh halaman terbaru (`internal/halaman/guru.go`, `web/templates/halaman/guru.html`).

## Kontrak (sudah ditulis Claude, JANGAN diubah)
- `internal/master/mapel_kontrak.go`: `MaksRuneNamaMapel`, `Pengampu`, tanda tangan `KodeMapelSah` dan `PengampuSemua`.
- `internal/halaman/kontrak.go`: `PengelolaMapel`, `Deps.Mapel`, bagian "Rute MS-08b mapel".

## Langkah
1. `internal/master/mapel.go`: `KodeMapelSah`, `PengampuSemua` (satu query; peta tanpa kunci untuk mapel tanpa pengampu). Perilaku fungsi MS-08a lain TIDAK berubah.
2. `internal/halaman/mapel.go` + `web/templates/halaman/mapel.html` (baru): sesuai kontrak, salin pola `guru.go`/`guru.html` (dialog lewat query, `data-buka-otomatis`, `data-kirim`, toast). `?ubah/?hapus/?guru` dengan id tidak ada -> 404 halaman galat (pola MS-01b).
3. Dialog atur guru: `<fieldset>` + `<legend>`, checkbox `.cek` per guru aktif. Bila daftar panjang, bungkus dalam satu kelas baru di `app.css` (mis. `.daftar-cek { display: grid; gap: var(--s-2); max-height: 50vh; overflow-y: auto; }`), hanya token yang ada.
4. `pasang.go`: lima rute admin (GET daftar, POST buat, POST ubah, POST guru, POST hapus). `menu.go`: "Mapel" sesudah "Guru". `cmd/server/main.go`: `Mapel: masterLayanan`.
5. Handler guru: `r.Form["guru_id"]` diurai semua dulu; satu nilai tidak sah atau > 500 nilai -> 400 tanpa memanggil `AturGuru`.

## Tes wajib (tulis dulu, tunjukkan gagal)
Go [DB] `internal/master/mapel_test.go` (ditambah):
1. `TestMapel_PengampuSemua`: dua mapel dengan pengampu (urut nama), satu mapel tanpa pengampu (tanpa kunci), guru nonaktif ikut dengan `Aktif=false`, admin tidak pernah muncul.
2. `TestKodeMapelSah` (tabel): `" mtk "` sah, `""`, 21 karakter, `"MT K"`, `"MTK_1"` tidak sah.
Go `internal/halaman/mapel_test.go` (tiruan `PengelolaMapel` + `PengelolaGuru`):
3. Tanpa login 303 `/login`; guru/siswa 403; daftar 200 dengan pengampu, akhiran "(nonaktif)", "Belum ada", state kosong.
4. Buat/ubah: sukses 303 + pesan; galat inline per field (tabel pesan kontrak), nilai dipertahankan; `ErrKodeMapelDipakai` 409 inline.
5. Hapus: `ErrMapelDipakai` 409 + pesan; sukses 303.
6. Dialog guru: hanya guru aktif jadi checkbox, centang sesuai `GuruMapel`, teks pengampu nonaktif, tanpa guru aktif -> tautan tambah guru dan tanpa tombol simpan; `?guru=` id tidak ada -> 404.
7. POST guru: id yang dikirim sampai ke `AturGuru` apa adanya; nol centang -> `AturGuru` dengan irisan kosong; `guru_id=abc`/`0`/501 nilai -> 400 dan `AturGuru` TIDAK dipanggil; `ErrBukanGuru` -> 409 + galat + dialog dengan data terbaru.
8. `TestMenuUntuk`: admin punya "Mapel" sesudah "Guru".
`cmd/server/main_test.go`: `GET /admin/mapel` tanpa login -> 303 `/login`.

Playwright (`playwright-cli`, DB `cbt_test_*`, dihapus sesudahnya; tempel angka asli):
9. Admin tambah mapel `B-IND` -> atur 2 guru -> daftar menampilkan keduanya; login sebagai salah satu guru -> beranda guru menampilkan ujian mapel itu bila ada (atau buktikan `MapelGuru` lewat query DB).
10. Nonaktifkan satu guru di `/admin/guru` -> daftar mapel menampilkan "(nonaktif)" -> buka Atur guru -> teks "akan dilepas" -> simpan -> pengampu nonaktif hilang.
11. Kode duplikat -> galat inline; hapus mapel yang punya ujian -> 409; hapus mapel kosong -> hilang.
12. 360 px dan 1280 px, terang dan gelap, dialog atur guru dengan >= 12 guru (daftar bergulir di dalam dialog, tombol Simpan tetap terlihat), keyboard (Tab antar-checkbox, Spasi mencentang, Escape menutup). Ukur `scrollWidth <= clientWidth` dialog; screenshot SESUDAH transisi selesai dan MEMOTRET dialog, bukan hanya daftar.

## Bukti mutasi (tempel, kembalikan)
a. `PengampuSemua` tanpa `peran='guru'` -> tes 1 FAIL (admin yang disisipkan ke guru_mapel lewat SQL tes ikut muncul).
b. Handler guru melewatkan id tidak sah -> tes 7 FAIL.

## File
Boleh diubah: `internal/master/mapel.go`, `internal/master/mapel_test.go`, `internal/halaman/mapel.go` (baru), `internal/halaman/mapel_test.go` (baru), `internal/halaman/pasang.go`, `internal/halaman/menu.go`, `internal/halaman/halaman_test.go`, `web/templates/halaman/mapel.html` (baru), `web/static/css/app.css` (hanya kelas daftar cek, tanpa warna baru), `cmd/server/main.go`, `cmd/server/main_test.go`, `docs/TODO.md`, `docs/HANDOFF.md`.
DILARANG: file kontrak, migrasi, `internal/master/guru.go`/`siswa.go`/`kelas.go`, `go.mod`/`go.sum`, `.env.example`.

## Kriteria terima
Tes gagal dulu (tempel), `gofmt -l cmd internal` kosong (cek keluaran), `go vet ./...`, `make check` dengan DSN uji + `CBT_WAJIB_DB=1` SESUDAH edit terakhir, Playwright 9-12 dengan angka asli, Design Gate + Delivery Gate antislop berupa bukti tampilan (ukuran + screenshot dialog), entri HANDOFF.

## Di luar scope
Mengatur mapel dari halaman guru, impor mapel, mapel per tingkat/kelas, guru melihat daftar mapel sendiri.

## Revisi 1 (review Claude HO-187; laporan Gemini HO-188)
DITERIMA tanpa perubahan:
- domain `KodeMapelSah` dan `PengampuSemua` (satu query, `peran='guru'`);
- lima rute, 404 untuk id tidak ada, dan validasi `guru_id` sebelum `AturGuru`;
- 409 `ErrBukanGuru` dengan data terbaru, menu, dan mutasi a/b.
Diverifikasi ulang: `gofmt -l` kosong, `go vet` ok, tes `Mapel|Menu|PasangRute` dengan DSN uji lulus.

Yang harus diperbaiki:
1. **MAJOR (tampilan): fieldset memakai gaya bawaan browser.** `<fieldset class="field">` tidak punya reset: reset yang ada hanya `.kartu-soal fieldset`, `app.css:270`. Akibatnya, screenshot 360 px terang dan 1280 px gelap menunjukkan garis tepi abu-abu/putih bawaan UA yang memotong legend, plus padding bawaan. Garis putih terang di mode gelap jelas bukan token.
   Perbaikan, hanya token yang ada:
   - `fieldset.field { border: 0; margin: 0; padding: 0; min-width: 0; }`;
   - tepi area gulir pindah ke `.daftar-cek`: `padding: var(--s-3); border: 1px solid var(--border); border-radius: var(--radius-control);`;
   - legend tetap `.label`.
   Bukti: getComputedStyle `borderTopWidth` fieldset = `0px`, dan border `.daftar-cek` = warna `--border`, di terang dan gelap. Sertakan screenshot.
2. **MINOR: gulir belum terbukti.** Tiket 12 meminta daftar bergulir di dalam dialog, tetapi dengan 12 guru tinggi daftar masih di bawah 50vh, jadi gulir tidak pernah terjadi (diakui di laporan). Uji dengan 30 guru pada 360x740 dan 1280x800. Tempel `scrollHeight > clientHeight` milik `.daftar-cek`, `simpanVisibleInViewport: true`, dan bukti bahwa dialog sendiri tidak melebihi viewport (`getBoundingClientRect().bottom <= innerHeight`). Sertakan screenshot.
3. **MINOR: bukti tes 9 belum ada.** Bukti guru yang ditugaskan benar-benar terhubung ke mapel belum ditempel. Tempel hasil `SELECT pengguna_id FROM guru_mapel WHERE mapel_id=<B-IND>` sesudah simpan, atau tunjukkan beranda guru.

Ulangi `make check` (DSN uji, `CBT_WAJIB_DB=1`) SESUDAH edit terakhir.
