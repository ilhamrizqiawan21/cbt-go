# TODO cbt-go per komponen

Sumber kebenaran pekerjaan. Ringkasan urutan ada di `ROADMAP.md`. Rincian temuan ada di `eksekusi/01-TEMUAN.md`.

**Aturan**
- Ambil item yang statusnya `[ ]` dan semua dependensinya (`Dep`) sudah `[x]`.
- Item UI juga wajib lulus Delivery Gate antislop dan standar-ui-project (G-016, G-017). Item selesai bila: tes ditulis lebih dulu, `make check` hijau (ditambah `make test-race` untuk item bertanda ⚡), review Claude LULUS, dan entri tercatat di `HANDOFF.md`.
- Status: `[ ]` belum, `[~]` dikerjakan (tulis agen dan tanggal), `[r]` menunggu review, `[x]` selesai, `[-]` dibatalkan (alasan masuk ke DECISION).
- Eksekutor: **Cl** = Claude, **C** = Codex/ChatGPT, **G** = Gemini, **U** = User.
- Prioritas: **P0** = wajib untuk ujian pertama, **P1** = penting, **P2** = setelah G3.

---

## 0. Platform dan fondasi
| ID | Tugas | Eks | Dep | Pri | Kriteria terima |
|---|---|---|---|---|---|
| [x] PL-01 | Skeleton Go, config env, graceful shutdown | Cl | – | P0 | `make check` hijau (2026-12-07) |
| [x] PL-02 | Router stdlib, `/healthz`, header keamanan, CrossOriginProtection | Cl | PL-01 | P0 | Tes 503 tanpa DB, 403 lintas origin |
| [x] PL-03 | Runner migrasi ter-embed dan tabel `schema_migrations` | Cl | PL-01 | P0 | Tes split statement dan embed |
| [ ] PL-04 | Logger terstruktur dan middleware request log (id, durasi, status, tanpa data sensitif) | G | PL-02 | P1 | Tes: password/token tidak muncul di log |
| [ ] PL-05 | Middleware recover panic menjadi 500 JSON/HTML dan dicatat | G | PL-02 | P0 | Tes handler panic menghasilkan 500 dan server tetap hidup |
| [ ] PL-06 | Helper respons JSON dan error API seragam `{error:{kode,pesan}}` | Cl→G | PL-02 | P0 | Kontrak ditulis Claude di `internal/httpx/respon.go` |
| [ ] PL-07 | Renderer `html/template`: layout, partial, cache template saat produksi | G | PL-02 | P0 | Tes render layout dan escape XSS |
| [ ] PL-08 | CI GitHub Actions: gofmt, vet, test, test-race, govulncheck, build | C | – | P1 | Workflow hijau di PR pertama |
| [ ] PL-09 | Uji migrasi terhadap MySQL nyata (`cbt_sekolah_go_test`), helper `testdb` untuk tes integrasi (skema bersih tiap paket) | C | PL-03 | P0 | `go test ./internal/db -run Integrasi` lulus tanpa SKIP |
| [ ] PL-10 | Pasang `govulncheck` dan pastikan `eksekusi/scripts/verifikasi.sh` lulus | C | PL-08, PL-09 | P0 | Keluaran "VERIFIKASI LULUS" |

## 1. Database dan skema
| ID | Tugas | Eks | Dep | Pri | Kriteria terima |
|---|---|---|---|---|---|
| [x] DB-01 | Skema inti 00001 (pengguna, kelas, siswa, ujian, soal, sesi, jawaban, pelanggaran, log) | Cl | PL-03 | P0 | Ter-embed. Belum diuji ke MySQL (lihat PL-09) |
| [x] DB-02 | ERD, SCHEMA, revisi 00001 sesuai PRD | Cl | DB-01 | P1 | Diterapkan ke MySQL 8.4 tanpa error (2026-12-07) |
| [x] DB-03 | Tabel `sesi_login` (masuk 00001) | Cl | – | P0 | G-015 |
| [x] DB-04 | Tabel `pengaturan` (masuk 00001) | Cl | – | P1 | G-015 |
| [ ] DB-05 | Lapisan repository per paket (tanpa ORM), query memakai placeholder, tanpa N+1 | C/G | DB-01 | P0 | Ditinjau per tiket |
| [ ] DB-06 | Uji zona waktu: `NOW()` DB dan `time.Now()` app sama-sama Asia/Jakarta | C | PL-09 | P0 | Tes integrasi |

## 2. Autentikasi dan otorisasi (`internal/auth`)
| ID | Tugas | Eks | Dep | Pri | Kriteria terima |
|---|---|---|---|---|---|
| [ ] AU-01 | Kontrak auth: interface `Penyimpan`, peran, error, cookie | Cl | – | P0 | File kontrak dan tiket |
| [ ] AU-02 | Hash password argon2id/bcrypt, perbandingan waktu konstan | C | AU-01 | P0 | Tes hash, verifikasi, salah |
| [ ] AU-03 | Sesi login berbasis DB, cookie HttpOnly + SameSite=Lax + `Secure` dari config, rotasi token saat login | C | AU-02, DB-03 | P0 | Tes cookie flag dan sesi kedaluwarsa |
| [ ] AU-04 | Login, logout, dan halaman login admin/guru | G | AU-03, UI-01 | P0 | Tes httptest 200/401, Playwright login |
| [ ] AU-05 | Middleware `WajibPeran(admin|guru)` dan kepemilikan data guru | G | AU-03 | P0 | Tes tabel: guru tidak bisa akses ujian guru lain |
| [ ] AU-06 | Login siswa: terbitkan `device_token`, takeover dari perangkat lain menandai token lama | C ⚡ | AU-03, SE-01 | P0 | Tes token lama ditolak |
| [ ] AU-07 | Deteksi `device_type` dari User-Agent, klaim `hp` dari UA desktop menjadi `laptop` (A7) | C | AU-06 | P0 | Tes tabel UA |
| [ ] AU-08 | Rate limit login per akun + IP, sadar NAT (banyak siswa dari satu IP) | C ⚡ | AU-04 | P0 | Tes 450 login dari satu IP tidak diblok, brute force satu akun diblok |
| [ ] AU-09 | Seed admin pertama lewat CLI (`cbt-go admin buat`), bukan data seed | G | AU-02 | P0 | Password dibaca dari stdin |
| [ ] AU-10 | Ganti password sendiri dan reset password oleh admin | G | AU-05 | P1 | |

## 3. Data master (`internal/master`)
| ID | Tugas | Eks | Dep | Pri | Kriteria terima |
|---|---|---|---|---|---|
| [ ] MS-01 | CRUD kelas | G | AU-05 | P0 | Tes CRUD + tolak hapus kelas yang punya siswa |
| [ ] MS-02 | CRUD siswa, filter per kelas, pencarian, paginasi | G | MS-01 | P0 | Tanpa N+1 |
| [ ] MS-03 | Impor siswa CSV/XLSX: validasi per baris, laporan error, transaksi | G | MS-02 | P0 | Tes file rusak, NIS duplikat |
| [ ] MS-04 | Aksi massal: reset password, nonaktifkan, pindah kelas (B7) | G | MS-02 | P1 | |
| [ ] MS-05 | Cetak kartu login siswa (PDF/HTML cetak) | G | MS-02 | P1 | |
| [ ] MS-06 | CRUD guru oleh admin | G | AU-05 | P0 | |
| [ ] MS-07 | Tahun ajaran dan kenaikan kelas (B4) | G | – | P2 | Hanya bila dicentang di 02-KEPUTUSAN |

## 4. Bank soal (`internal/bank`)
| ID | Tugas | Eks | Dep | Pri | Kriteria terima |
|---|---|---|---|---|---|
| [ ] BS-01 | Kontrak bentuk JSON `opsi` dan `kunci` per tipe (pg, menjodohkan) + validator | Cl | – | P0 | `internal/bank/tipe.go` dan tes |
| [ ] BS-02 | CRUD soal PG: pertanyaan, opsi A–D, kunci, bobot, urutan | G | BS-01, UJ-01 | P0 | |
| [ ] BS-03 | Soal menjodohkan (maks 50 pasangan, teks maks 500) | G | BS-01 | P0 | |
| [ ] BS-04 | Gambar soal: upload, validasi MIME/ukuran, kompres, sajikan lokal | C | BS-02 | P1 | Tes file bukan gambar ditolak |
| [ ] BS-05 | Impor soal dari template DOCX/XLSX | G | BS-02 | P1 | |
| [ ] BS-06 | Salin soal antarujian (D-025) | G | BS-02 | P1 | |
| [ ] BS-07 | Kunci soal saat ada sesi `sedang_ujian` (409), dalam transaksi, untuk admin dan guru, lalu hitung ulang nilai (B1/E1.7) | C ⚡ | BS-02, NL-01 | P0 | Tes paralel |
| [ ] BS-08 | Opsi E, gambar per opsi, Benar/Salah (B3) | G | BS-01 | P2 | Bila dicentang |
| [ ] BS-09 | Essay diketik (B2), menggantikan G-006 | C | – | P2 | Bila dicentang |

## 5. Manajemen ujian (`internal/ujian`)
| ID | Tugas | Eks | Dep | Pri | Kriteria terima |
|---|---|---|---|---|---|
| [ ] UJ-01 | CRUD ujian: judul, jadwal, durasi, batas pelanggaran, acak soal/opsi | G | AU-05 | P0 | Validasi selesai > mulai |
| [ ] UJ-02 | Penugasan kelas ke ujian | G | UJ-01, MS-01 | P0 | |
| [ ] UJ-03 | Pratinjau ujian sebagai siswa | G | UJ-01, BS-02 | P1 | |
| [ ] UJ-04 | Token ujian/PIN ruang (opsional, diputuskan Claude) | Cl | – | P1 | Keputusan tercatat |
| [ ] UJ-05 | Susulan per siswa dengan jam mulai dan selesai (B6) | C | SE-02 | P1 | |

## 6. Sesi ujian siswa (`internal/sesi`): zona Codex
| ID | Tugas | Eks | Dep | Pri | Kriteria terima |
|---|---|---|---|---|---|
| [ ] SE-01 | Kontrak siklus status: `belum_mulai → sedang_ujian → selesai / keluar_paksa` dan transisinya | Cl | – | P0 | Diagram + tipe di `internal/sesi/status.go` |
| [ ] SE-02 | Mulai sesi: cek jadwal/kelas, set `mulai_pada` dan `batas_waktu` dari `NOW()` DB, idempoten | C ⚡ | SE-01, AU-06 | P0 | Tes mulai dua kali tidak reset timer |
| [ ] SE-03 | Acak soal/opsi deterministik per sesi (seed tersimpan) | C | SE-02 | P0 | Tes urutan stabil setelah reload |
| [ ] SE-04 | Selesai ujian manual, dengan token dicek dan hanya dari `sedang_ujian` | C ⚡ | SE-02 | P0 | |
| [ ] SE-05 | Autofinalize: waktu habis dan sesi terkunci dinilai otomatis (D-023), job berkala aman paralel | C ⚡ | SE-04, NL-01 | P0 | Tes dua worker tidak dobel |
| [ ] SE-06 | Buka kunci oleh pengawas: kembali ke `sedang_ujian`, hitungan pelanggaran setelahnya dihitung ulang | C ⚡ | AC-01 | P0 | `_SetelahBukaKunciHitungUlang` |
| [ ] SE-07 | Reset sesi siswa oleh admin (dengan konfirmasi dan log) | G | SE-02 | P1 | |

## 7. Jawaban dan sinkronisasi (`internal/sesi/sinkron`)
| ID | Tugas | Eks | Dep | Pri | Kriteria terima |
|---|---|---|---|---|---|
| [ ] JW-01 | Kontrak API simpan jawaban: batch, `versi` per soal, bentuk ACK | Cl | BS-01 | P0 | Dokumen kontrak |
| [ ] JW-02 | Endpoint sinkron: upsert berversi, tolak versi lama, token dan status dicek | C ⚡ | JW-01, SE-02 | P0 | Tes urutan terbalik tidak menimpa |
| [ ] JW-03 | Validasi per tipe (A8/E1.6); item tidak sah tidak memacetkan antrean (respons per item) | C | JW-02 | P0 | |
| [ ] JW-04 | Batas ukuran body dan jumlah item per batch | C | JW-02 | P0 | Tes 413 |
| [ ] JW-05 | Tes kehilangan: 0 jawaban ber-ACK hilang saat server restart | C | JW-02 | P0 | Tes integrasi |

## 8. Penilaian (`internal/penilaian`)
| ID | Tugas | Eks | Dep | Pri | Kriteria terima |
|---|---|---|---|---|---|
| [ ] NL-01 | Fungsi murni skor PG dan menjodohkan (parsial atau tidak, diputuskan Claude) | C | BS-01 | P0 | Tes tabel lengkap |
| [ ] NL-02 | Simpan nilai saat selesai dan hitung ulang massal per ujian | C ⚡ | NL-01, SE-04 | P0 | Transaksi, tanpa N+1 |
| [ ] NL-04 | Input nilai essay per soal (form + impor Excel), lalu status_koreksi menjadi final | G | NL-02 | P0 | Skor ≤ bobot |
| [ ] NL-03 | Analisis butir soal (tingkat kesukaran, daya beda) | G | NL-02 | P2 | |

## 9. Anti-cheat (`internal/sesi/pelanggaran` + `web/static/js`)
| ID | Tugas | Eks | Dep | Pri | Kriteria terima |
|---|---|---|---|---|---|
| [x] AC-00 | Kontrak `PencatatPelanggaran` | Cl | – | P0 | `internal/sesi/pelanggaran.go` |
| [ ] AC-01 | Implementasi `Catat` (A1, A2, A5): FOR UPDATE, token, dedup 3 detik jam DB, kunci bersyarat | C ⚡ | AC-00, PL-09, SE-02 | P0 | 7 tes wajib E1.1 |
| [ ] AC-02 | `POST /api/pelanggaran` (E1.3), di balik middleware siswa | C | AC-01 | P0 | httptest 200/400/401/403/409 |
| [ ] AC-03 | Klien `laporkanPelanggaran`: WS → HTTP → antrean localStorage | G | AC-02, RT-02 | P0 | Uji offline di Playwright |
| [ ] AC-04 | Deteksi visibilitychange + blur (debounce 400 ms, cooldown 2 detik), aktif setelah mulai (A6) | G | AC-03 | P0 | |
| [ ] AC-05 | contextmenu hanya `preventDefault`; tangani keydown, dragstart, drop seperti Node (A3) | G | AC-03 | P0 | |
| [ ] AC-06 | Fullscreen wajib untuk laptop, diabaikan untuk HP | G | AC-03, AU-07 | P0 | |
| [ ] AC-07 | Uji manual HP: tekan lama, keyboard virtual, notifikasi, dialog | U | AC-04, AC-05 | P0 | Catatan per perangkat di HANDOFF |

## 10. Realtime (`internal/realtime`): zona Codex
| ID | Tugas | Eks | Dep | Pri | Kriteria terima |
|---|---|---|---|---|---|
| [ ] RT-01 | Kontrak pesan WS (nama event, payload) dan pilihan library | Cl | – | P0 | DECISION + dokumen |
| [ ] RT-02 | Hub: daftar per sesi, takeover menutup koneksi lama di luar mutex (A2/E1.2) | C ⚡ | RT-01, AU-06 | P0 | Tes race bersih |
| [ ] RT-03 | Heartbeat/ping, batas pesan, backpressure (klien lambat diputus) | C ⚡ | RT-02 | P0 | |
| [ ] RT-04 | Event `siswa-siap` dan `selesai-ujian` menolak token lama | C ⚡ | RT-02 | P0 | |
| [ ] RT-05 | Kanal pengawas: siaran status sesi per ujian, sesudah commit | C ⚡ | RT-02 | P0 | |

## 11. Monitor pengawas
| ID | Tugas | Eks | Dep | Pri | Kriteria terima |
|---|---|---|---|---|---|
| [ ] PW-01 | Halaman monitor per ujian: status tiap siswa, pelanggaran, progres | G | RT-05, UI-01 | P0 | Playwright |
| [ ] PW-02 | Aksi buka kunci, paksa selesai, tambah waktu (dengan log) | G | SE-06 | P0 | |
| [ ] PW-03 | Peran pengawas tersendiri (B5) | C | AU-05 | P2 | Bila dicentang |
| [ ] PW-04 | Berita acara ujian (B7) | G | PW-01 | P1 | |

## 12. Antarmuka (`web/`)
| ID | Tugas | Eks | Dep | Pri | Kriteria terima |
|---|---|---|---|---|---|
| [r] UI-01 | DESIGN.md lengkap, token indigo-pulse, font/ikon lokal, komponen dasar, lembar komponen + layar ujian (HTML) | Cl | - | P0 | Delivery Gate antislop LULUS (HO-004); menunggu persetujuan owner |
| [r] UI-00 | Mockup FigCraft: lembar komponen terang/gelap, admin (beranda, siswa, monitor, menu ponsel), guru (editor soal, penilaian essay), siswa HP (6 layar) dan laptop (2 layar), publik masuk | Cl | UI-01 | P0 | `docs/mockups/cbt-go.figcraft` + 17 PNG; menunggu persetujuan owner (HO-005) |
| [ ] UI-00b | Mockup sisa: admin jadwal ujian, kelas, guru-mapel, rekap, pelanggaran, pengaturan, backup, dialog buka kunci; guru beranda, ujian saya, daftar soal, menjodohkan; versi gelap halaman | Cl | UI-00 | P1 | Daftar di `docs/mockups/README.md` |
| [ ] UI-02 | Implementasi layout admin/guru dan navigasi | G | UI-00, PL-07 | P0 | Playwright + antislop |
| [ ] UI-03 | Halaman ujian siswa: satu soal per layar, grid nomor, status simpan, timer | G | UI-01, JW-02 | P0 | Uji HP 360px |
| [ ] UI-04 | Layar terkunci, peringatan, dan selesai dengan copy dari Claude | Cl→G | UI-03 | P0 | |
| [ ] UI-05 | Aksesibilitas: kontras AA, fokus keyboard, label form | G | UI-02 | P1 | |
| [ ] UI-06 | Semua aset lokal (tanpa CDN), total JS halaman ujian < 50 KB | G | UI-03 | P0 | |

## 13. Laporan
| ID | Tugas | Eks | Dep | Pri | Kriteria terima |
|---|---|---|---|---|---|
| [ ] LP-01 | Rekap nilai per ujian/kelas | G | NL-02 | P0 | |
| [ ] LP-02 | Ekspor XLSX/CSV | G | LP-01 | P0 | |
| [ ] LP-03 | Laporan PDF dan rincian jawaban siswa | G | LP-01 | P1 | |
| [ ] LP-04 | Log aktivitas admin (tampilan dan filter) | G | PL-04 | P1 | |

## 14. Operasional dan deployment
| ID | Tugas | Eks | Dep | Pri | Kriteria terima |
|---|---|---|---|---|---|
| [ ] OP-01 | (E0.1) memtest86+ mesin dev dan server | U | – | P0 | Tercatat di HANDOFF |
| [ ] OP-02 | `docs/DEPLOYMENT.md` LAN (G-032): systemd, MySQL, TZ, firewall | Cl | – | P0 | |
| [ ] OP-03 | Backup tiap 10 menit saat ujian + uji restore (E2.5) | C | OP-02 | P0 | Waktu pulih tercatat |
| [ ] OP-04 | Backup/restore lewat UI admin (B7) | G | OP-03 | P1 | |
| [ ] OP-05 | (E2.1–E2.3) Server, IP tetap, cek jaringan per area router | U | OP-02 | P0 | |
| [ ] OP-06 | `docs/PANDUAN_HARI_H.md` dan panduan Exambro/SEB | Cl | – | P0 | |

## 15. QA dan kapasitas (Gate G3)
| ID | Tugas | Eks | Dep | Pri | Kriteria terima |
|---|---|---|---|---|---|
| [ ] QA-01 | Alat uji beban `tools/loadtest` (data sintetis, 500 klien, WS + sinkron) | C | JW-02, RT-02 | P0 | |
| [ ] QA-02 | (E3.1) Uji beban dari mesin lain lewat LAN | U+C | QA-01, OP-05 | P0 | p95 < 500 ms, error < 1%, 0 hilang |
| [ ] QA-03 | (E3.2) Uji gangguan: WiFi mati, server restart, tutup browser | U+C | QA-02 | P0 | Jawaban ber-ACK utuh, timer tidak reset |
| [ ] QA-04 | Suite E2E Playwright: login → ujian → selesai → nilai | G | UI-03, NL-02 | P0 | Paralel `--workers` |
| [ ] QA-05 | Review keamanan menyeluruh (otorisasi, IDOR, upload, CSRF, rate limit) | Cl+C | Gate G1 | P0 | Tanpa BLOCKER/MAJOR |
| [ ] QA-06 | (E3.3–E3.5) Gladi kelas, gladi angkatan, lalu keputusan jalan | U | QA-03 | P0 | Keputusan tertulis di DECISION |

---

## Urutan kritis P0 (jalur tercepat menuju gladi)
PL-06/07 → AU-01..08 → MS-01..03, UJ-01..02, BS-01..03 → SE-01..05 + JW-01..05 + NL-01..02 → AC-01..06 + RT-01..05 → UI-03/04 + PW-01/02 → LP-01/02 → OP + QA.
