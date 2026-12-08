# AU-12a: API JSON siswa (muat, jawaban, selesai, detak, pelanggaran) + kode galat ujian
Eksekutor: Codex
Dep: SE-09 [x], JW-02 [x], SE-04 [x], SE-08 [x], AC-01 [x], AU-06 [x], PL-15 [x].
Mencakup: AC-02 (endpoint pelanggaran), JW-04 sisi handler (body 256 KB -> 413), handler domain SE-09/JW-02/SE-04/SE-08.
Konteks: G-054 (`docs/API.md` sinkron), G-009 (rute pelanggaran pengganti Node), G-056 (perakitan), G-062 (tiket ini: paket `apisiswa`, kode `waktu_habis`/`sudah_selesai`, tanpa kompatibilitas wire Node), HO-139.

## Kontrak (sudah ditulis Claude, JANGAN diubah)
- `internal/apisiswa/kontrak.go`: `LayananSesi`, `Deps`, `Pasang`, aturan 1-6, rute, kode galat.
- `internal/galat/galat.go`: `ErrWaktuHabis`, `ErrSudahSelesai` (turunan ErrTerlarang/ErrKonflik).
- `internal/sesi/layanan.go` dan `sinkron_kontrak.go`: `sesi.ErrSudahSelesai`/`sesi.ErrWaktuHabis` kini membungkus sentinel galat baru (sudah diubah Claude; `go build`/`go vet` bersih).

## Implementasi
1. `internal/httpx/respon.go`: konstanta `KodeWaktuHabis = "waktu_habis"`, `KodeSudahSelesai = "sudah_selesai"`; dua entri baru di `petaGalatDomain` SEBELUM `ErrTerlarang`/`ErrKonflik` (pesan: "Waktu ujian sudah habis", "Ujian ini sudah selesai"). Perilaku entri lain tidak berubah.
2. `internal/apisiswa/api.go` (baru): `Pasang` + handler lima rute persis kontrak. Tambahkan di tes `var _ apisiswa.LayananSesi = (*sesi.LayananDB)(nil)`.
3. `docs/API.md`: dokumentasikan empat rute baru (muat, selesai, detak, pelanggaran: request, respons contoh, tabel galat seperti bagian sinkron), ganti kode 403 waktu habis menjadi `waktu_habis` dan 409 selesai menjadi `sudah_selesai` di tabel sinkron, catat bahwa klien membedakan layar dari `error.kode`, bukan hanya status HTTP.
4. TIDAK memasang ke `cmd/server/main.go` (Gemini sedang di sana; pemasangan di AU-12b).

## Tes wajib (tulis dulu, tunjukkan gagal)
`internal/httpx/respon_test.go`:
1. `TestTulisGalatDomain_KodeUjian`: `sesi.ErrWaktuHabis` -> 403 `waktu_habis`; `sesi.ErrSudahSelesai` -> 409 `sudah_selesai`; `sesi.ErrSesiTidakAktif` -> 403 `sesi_tidak_aktif`; `sesi.ErrTokenLama` -> 409 `token_lama`; `galat.ErrKonflik` biasa tetap `konflik`; `galat.ErrTerlarang` biasa tetap `terlarang`. (Bila httpx tidak boleh mengimpor sesi di tes, pakai sentinel galat yang dibungkus `fmt.Errorf("x: %w", ...)`.)
`internal/apisiswa/api_test.go` (tiruan `LayananSesi`, konteks lewat `auth.DenganPelaku`):
2. Akses: tanpa pelaku -> 401 JSON `belum_masuk` untuk kelima rute; pelaku admin -> 403 JSON; siswa -> diteruskan.
3. Perangkat: tiruan menerima `Perangkat{SiswaID, DeviceHash, Jenis}` dari pelaku; body berisi `siswa_id`/`device_token` liar -> 400 (DisallowUnknownFields) untuk jawaban/pelanggaran.
4. `{id}`: `0`, `abc`, `-1`, `18446744073709551616` -> 404 `tidak_ditemukan`, tiruan tidak dipanggil.
5. Muat 200 berisi field Muatan; Selesai 200 Info; Detak 204 tanpa body; Pelanggaran 200 dengan `diabaikan` dan field Info rata (tidak bersarang).
6. Jawaban: body tepat 256 KB yang sah diterima; 256 KB + 1 -> 413 `terlalu_besar`; tanpa Content-Type JSON -> 415; `{}` atau `{"item":null}` -> 400; `{"item":[]}` -> diteruskan (batch kosong sah).
7. Pelanggaran: body > 1 KB -> 413; `{"jenis":"contextmenu"}` (tiruan mengembalikan `sesi.ErrJenisTidakSah`) -> 400 `tidak_valid`.
8. Pemetaan galat dari tiruan per rute: ErrSesiTidakAda 404, ErrTokenLama 409 `token_lama`, ErrSesiTidakAktif 403 `sesi_tidak_aktif`, ErrWaktuHabis 403 `waktu_habis`, ErrSudahSelesai 409 `sudah_selesai`, galat DB -> 500 `internal` dan teks galat DB TIDAK ada di body.
9. Semua respons (sukses dan galat, termasuk 401) punya `Cache-Control: no-store`. Bila 401/403 dari WajibPeran tidak bisa diberi header tanpa mengubah auth, pasang header di middleware pembungkus paket ini SEBELUM WajibPeran; jangan ubah `internal/auth`.
10. Metode salah (GET ke `/jawaban`) -> 405 dari ServeMux (cukup dicek statusnya).
11. CSRF: POST cross-site lewat `httpx.NewRouter(Deps{Rute: func(m){apisiswa.Pasang(m, d)}})` -> 403 sebelum handler.

## Bukti mutasi (wajib ditempel; kembalikan sesudahnya)
a. Entri `waktu_habis` diletakkan SESUDAH `ErrTerlarang` -> tes 1 FAIL.
b. Batas body jawaban `256<<10 - 1` atau tanpa batas -> tes 6 FAIL.
c. Perangkat diambil dari body/query (mis. field `device_token` diterima) -> tes 3 FAIL.
d. Header no-store dihapus dari jalur galat -> tes 9 FAIL.

File boleh diubah: `internal/apisiswa/api.go` (baru), `internal/apisiswa/api_test.go` (baru), `internal/httpx/respon.go`, `internal/httpx/respon_test.go`, `docs/API.md`, `docs/TODO.md`, `docs/HANDOFF.md`.
DILARANG: file kontrak (`internal/apisiswa/kontrak.go`, `internal/galat/**`, `internal/sesi/**`), `internal/auth/**`, `internal/halaman/**`, `cmd/**`, `web/**`, `internal/master/**` (Gemini MS-02b sedang di sana), migrasi, `go.mod`/`go.sum`.
Kriteria terima: tes gagal dulu (tempel), `gofmt -l` kosong, `go vet ./...`, `go test -race -count=3 ./internal/apisiswa ./internal/httpx`, `make check` DENGAN `TEST_DATABASE_DSN` dari `.env.example` (grep, jangan source) dan `CBT_WAJIB_DB=1`. Bila `make check` gagal di paket milik Gemini yang sedang dikerjakan (`internal/halaman`, `internal/master`, `cmd/server`), tempel kegagalannya apa adanya dan tunjukkan paket milikmu lulus; jangan memperbaiki file Gemini.
Di luar scope: memasang ke main.go dan mulai ujian dari beranda (AU-12b), WebSocket/event (RT-xx), rate limit API per siswa, klien `ujian.js` (UI-03/AC-03).

## Revisi 1 (review HO-143)
1. BLOCKER `internal/apisiswa/api.go:25`: `mux.Handle("/api/sesi/", ...)` (tanpa metode) bentrok dengan `GET /` yang didaftarkan `httpx.NewRouter` saat `Deps.Renderer` terisi (fallback 404 HTML). ServeMux Go 1.22+ PANIK saat pendaftaran: "GET / matches fewer methods than /api/sesi/, but has a more general path pattern" (dibuktikan Claude dengan program kecil). Begitu AU-12b memasang apisiswa di main.go, server tidak bisa start. Tes 11 tidak menangkapnya karena router tes tanpa Renderer.
   Perbaikan: daftarkan KELIMA rute langsung di `mux` dengan metode (`GET /api/sesi/{id}/soal`, `POST /api/sesi/{id}/jawaban`, dst.), masing-masing dibungkus no-store -> `auth.WajibPeran(auth.PeranSiswa)` -> handler. Tanpa pola catch-all. Perilaku lain (401/403/404/no-store) tetap.
2. Tes wajib baru `TestPasang_BersamaRouterLengkap`: `httpx.NewRouter` dengan `Renderer` nyata (`tampilan.Baru` atas `web.Templates()`) dan `Rute` yang memanggil `halaman.Pasang` (Deps tiruan minimal) DAN `apisiswa.Pasang` -> tidak panik; GET `/api/sesi/1/soal` sebagai siswa -> diteruskan; POST `/api/sesi/1/soal` -> 405; GET `/api/tidak-ada` -> 404 (HTML fallback boleh). Tunjukkan tes ini GAGAL (panik) terhadap kode sekarang, lalu lulus.
   Catatan: impor `halaman` di tes `apisiswa_test` diperbolehkan (paket eksternal `_test`); bila `halaman.Deps` minimal sulit disusun, cukup daftarkan `GET /{$}` + Renderer agar pola `GET /` dari NewRouter aktif.
3. Tes 9 (no-store) tetap lulus untuk 401/403 sesudah perubahan.
File boleh diubah: `internal/apisiswa/api.go`, `internal/apisiswa/api_test.go`, `docs/TODO.md`, `docs/HANDOFF.md`. Gerbang sama dengan tiket. Laporan: HO-144.
