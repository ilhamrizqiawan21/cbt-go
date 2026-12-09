# ROADMAP (ringkasan)

Rincian per komponen, dependensi, dan kriteria terima ada di `docs/TODO.md` (sumber kebenaran, G-013). Kode F di bawah hanya ringkasan fase; jangan dipakai sebagai ID kerja. Pemetaan F/E ke ID TODO ada di `docs/TODO.md` bagian F.

Aturan: satu item sekali, berurutan. Item selesai = `make check` hijau + review Claude lulus. **Urutan kerja aktif hanya di `docs/TODO.md` bagian C (antrean kerja)**; fase di bawah bukan urutan.
Eksekutor: **Cl** = Claude untuk semua item terbuka (G-078), **U** = User. Kolom G/C di tabel fase di bawah adalah rencana awal (riwayat), bukan penugasan.

## F0: Fondasi (selesai 2026-12-07, Claude)
- [x] Skeleton Go, config, router + healthz + CrossOriginProtection, runner migrasi, skema inti 00001, kontrak pelanggaran, dokumen tim

## F1: Autentikasi
| ID | Tugas | Eksekutor |
|---|---|---|
| F1.1 | Hash password (bcrypt/argon2id), store sesi login di DB + cookie HttpOnly SameSite=Lax | C |
| F1.2 | Login admin/guru, middleware peran | G |
| F1.3 | Login siswa: terbitkan `device_token`, deteksi `device_type` dari User-Agent (A7) | C |
| F1.4 | Halaman login (desain dari Claude, mengikuti standar-ui-project) | G |
| F1.5 | Rate limit login per akun + IP, sadar NAT router (E2.4) | C |

## F2: Data master & bank soal (admin/guru)
| F2.1 | CRUD kelas & siswa + impor CSV | G |
| F2.2 | CRUD ujian + penugasan kelas | G |
| F2.3 | CRUD soal PG/menjodohkan + validasi bentuk | G |
| F2.4 | Kunci soal saat ada sesi `sedang_ujian` (B1/E1.7), transaksi + hitung ulang | C |

## F3: Ujian siswa (inti)
| F3.1 | Mulai sesi, timer berbasis `batas_waktu` DB | C |
| F3.2 | Sinkron jawaban berversi + validasi per tipe (A8/E1.6) | C |
| F3.3 | Halaman ujian `ujian.js`: navigasi soal, antrean offline localStorage | G |
| F3.4 | Penilaian otomatis + autofinalize sesi terkunci/habis waktu | C |

## F4: Anti-cheat & realtime
| F4.1 | Implementasi `PencatatPelanggaran` (E1.1) + 7 tes wajib | C |
| F4.2 | WebSocket hub, tutup koneksi lama saat takeover (E1.2) | C |
| F4.3 | `POST /api/pelanggaran` (E1.3) | C |
| F4.4 | Deteksi klien: blur/visibility/fullscreen, contextmenu hanya dicegah (A3/A6/E1.4) | G |
| F4.5 | Monitor pengawas realtime + buka kunci | G |

## F5: Laporan & operasional
| F5.1 | Rekap nilai + ekspor | G |
| F5.2 | Backup terjadwal + uji restore (E2.5) | C |
| F5.3 | `docs/DEPLOYMENT.md` LAN (G-032) | Cl |

## Gate produksi (dari paket eksekusi)
- G1: review Claude atas F3–F4 tanpa BLOCKER/MAJOR, `verifikasi.sh` hijau
- G2: E2.1–E2.5 (server & jaringan): U + C
- G3: E3.1–E3.5 (uji beban 500 klien, gangguan, gladi): U + C
