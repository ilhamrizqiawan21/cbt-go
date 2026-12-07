# Temuan (dari pembacaan kode)

## A. Anti-cheat dan integritas
| ID | Tingkat | Temuan | Bukti di cbt-go | Pembanding di CBT-Sekolah |
|---|---|---|---|---|
| A1 | BLOCKER | Mengunci sesi tidak memeriksa status: UPDATE `keluar_paksa` hanya memfilter siswa dan ujian, sehingga event terlambat dapat mengubah sesi `selesai` menjadi terkunci | internal/realtime/siswa.go:162-200 | services/pelanggaranService.js (`AND status = 'sedang_ujian'`) |
| A2 | BLOCKER | Pelanggaran dicatat tanpa cek status sesi dan device token. Koneksi lama tidak ditutup saat koneksi baru terdaftar (hanya entri peta yang ditimpa), jadi perangkat lama berpotensi mengunci siswa | realtime/siswa.go:162-175; realtime/hub.go:355-361 | pelanggaranService.js (`diambil_alih`) |
| A3 | MAJOR | `contextmenu` selalu dihitung copy-paste; tekan lama di HP bisa mengunci siswa tak bersalah | web/static/js/ujian.js:675-678 | public/js/ujian.js: contextmenu hanya dicegah |
| A4 | MAJOR | Saat WebSocket putus, `emit` membuang event: pelanggaran saat offline hilang. Tidak ada `POST /api/pelanggaran` | ujian.js:115-121 | routes/api.js:498; public/js/ujian.js `laporkanPelanggaran` |
| A5 | MAJOR | Tidak ada deduplikasi pelanggaran beruntun di server | realtime/siswa.go:162-175 | JEDA_DETIK = 3 |
| A6 | MAJOR | Tidak ada deteksi `blur` (split screen/ganti jendela) | ujian.js hanya `visibilitychange` | public/js/ujian.js `handlePindahFokus` |
| A7 | MAJOR | `device_type=hp` dari form dipercaya; di laptop ini melewati kewajiban fullscreen | internal/auth/siswa.go:53-58 | controllers/authController.js (cek User-Agent, commit a176640) |
| A8 | MAJOR | Jawaban dari klien hanya diubah ke string; tidak terlihat validasi bentuk per tipe atau batas panjang | internal/sesi/sinkron.go:279 | services/jawabanService.js |

## B. Aturan bisnis yang tertinggal
| ID | Tingkat | Temuan |
|---|---|---|
| B1 | MAJOR | Soal dapat diubah/dihapus saat ujian berjalan: tidak ada pemeriksaan `sedang_ujian` di jalur soal (Node D-022: tolak 409, lalu hitung ulang nilai) |
| B2 | perlu keputusan | Essay diketik di layar (D-020) belum ada |
| B3 | perlu keputusan | Opsi E, gambar per opsi, Benar/Salah (D-029) belum ada |
| B4 | perlu keputusan | Tahun ajaran, jenis ujian, kenaikan kelas (D-027) belum ada |
| B5 | perlu keputusan | Peran pengawas (D-030) belum ada |
| B6 | perlu keputusan | Susulan: cbt-go hanya menyimpan `tanggal_selesai`; Node menyimpan `mulai` dan `selesai` |
| B7 | perlu dicek | Berita acara, aksi massal siswa, pengaturan sekolah, backup lewat UI, log aktivitas admin, laporan PDF: bandingkan satu per satu |

Sudah ada padanannya (tidak perlu dikerjakan ulang tanpa bukti kurang): sesi terkunci dinilai otomatis (D-023, internal/sesi/autofinalize.go), salin soal (D-025).

## C. Operasional
- `go.mod` meminta Go 1.26.0, sedangkan README/AGENTS menyebut >= 1.25.
- docs/LAPORAN_PERBAIKAN_ADMIN_GURU mencatat SIGSEGV acak saat build. Server ujian harus lulus uji RAM; jangan pakai mesin yang gagal memtest.
- Uji beban lama berjalan di 127.0.0.1, bukan lewat router sekolah.
