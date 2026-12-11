package laporan

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
)

// UkuranHalamanPantau adalah jumlah baris per halaman daftar pelanggaran dan hasil lintas ujian.
const UkuranHalamanPantau = 50

// BarisPantau adalah satu ujian berlangsung di layar pemantauan live (PW-05).
type BarisPantau struct {
	UjianID     uint64
	Judul       string
	Mapel       string
	Mulai       time.Time
	Selesai     time.Time
	Peserta     int
	BelumMulai  int
	Mengerjakan int // sedang_ujian dan terhubung (detak dalam DetikOnline), sama dengan monitor per ujian
	Terkunci    int // keluar_paksa, terhubung atau tidak
	SelesaiN    int
	Online      int // sedang_ujian/keluar_paksa yang terhubung
	Offline     int // sedang_ujian tetapi detak lewat batas
	Pelanggaran int
	JumlahSoal  int
	Progres     int // persen soal terjawab oleh peserta yang sesinya masih aktif (0..100)
}

// Pemantauan membaca semua ujian yang sedang dalam jendela waktu atau masih punya sesi
// berjalan, dengan SATU query agregat. Hanya admin. Ujian yang butuh tindakan (terkunci,
// lalu offline) diurut paling atas.
func (l *Layanan) Pemantauan(ctx context.Context, p auth.Pelaku) ([]BarisPantau, error) {
	if err := hanyaAdmin(p); err != nil {
		return nil, err
	}
	rs, err := l.conn.QueryContext(ctx, `
SELECT u.id, u.judul, m.nama, u.mulai, u.selesai,
	(SELECT COUNT(*) FROM siswa sw WHERE (sw.aktif AND sw.kelas_id IN (SELECT kelas_id FROM ujian_kelas WHERE ujian_id = u.id))
		OR sw.id IN (SELECT siswa_id FROM sesi_ujian WHERE ujian_id = u.id)) AS peserta,
	COALESCE(s.mengerjakan, 0), COALESCE(s.kerja_online, 0), COALESCE(s.terkunci, 0), COALESCE(s.selesai, 0), COALESCE(s.online, 0),
	COALESCE(pl.jml, 0), COALESCE(so.jml, 0), COALESCE(jw.jml, 0)
FROM ujian u
JOIN mapel m ON m.id = u.mapel_id
LEFT JOIN (
	SELECT ujian_id,
		SUM(status = 'sedang_ujian') AS mengerjakan,
		SUM(status = 'sedang_ujian' AND terakhir_aktif > NOW() - INTERVAL ? SECOND) AS kerja_online,
		SUM(status = 'keluar_paksa') AS terkunci,
		SUM(status = 'selesai') AS selesai,
		SUM(status IN ('sedang_ujian','keluar_paksa') AND terakhir_aktif > NOW() - INTERVAL ? SECOND) AS online
	FROM sesi_ujian GROUP BY ujian_id
) s ON s.ujian_id = u.id
LEFT JOIN (
	SELECT su.ujian_id, COUNT(*) AS jml FROM pelanggaran p JOIN sesi_ujian su ON su.id = p.sesi_id GROUP BY su.ujian_id
) pl ON pl.ujian_id = u.id
LEFT JOIN (SELECT ujian_id, COUNT(*) AS jml FROM soal GROUP BY ujian_id) so ON so.ujian_id = u.id
LEFT JOIN (
	SELECT su.ujian_id, COUNT(*) AS jml FROM jawaban j JOIN sesi_ujian su ON su.id = j.sesi_id
	WHERE su.status IN ('sedang_ujian','keluar_paksa') AND j.isi IS NOT NULL AND JSON_TYPE(j.isi) <> 'NULL'
	GROUP BY su.ujian_id
) jw ON jw.ujian_id = u.id
WHERE (NOW() BETWEEN u.mulai AND u.selesai) OR COALESCE(s.mengerjakan, 0) + COALESCE(s.terkunci, 0) > 0
ORDER BY COALESCE(s.terkunci, 0) > 0 DESC,
	(COALESCE(s.mengerjakan, 0) - COALESCE(s.kerja_online, 0)) > 0 DESC,
	u.mulai DESC, u.id DESC`, DetikOnline, DetikOnline)
	if err != nil {
		return nil, fmt.Errorf("laporan: pemantauan: %w", err)
	}
	defer rs.Close()
	hasil := []BarisPantau{}
	for rs.Next() {
		var b BarisPantau
		var dijawab, sedangUjian int
		if err := rs.Scan(&b.UjianID, &b.Judul, &b.Mapel, &b.Mulai, &b.Selesai, &b.Peserta,
			&sedangUjian, &b.Mengerjakan, &b.Terkunci, &b.SelesaiN, &b.Online, &b.Pelanggaran, &b.JumlahSoal, &dijawab); err != nil {
			return nil, fmt.Errorf("laporan: baca pemantauan: %w", err)
		}
		b.BelumMulai = max(0, b.Peserta-sedangUjian-b.Terkunci-b.SelesaiN)
		b.Offline = max(0, sedangUjian-b.Mengerjakan)
		if aktif := sedangUjian + b.Terkunci; aktif > 0 && b.JumlahSoal > 0 {
			b.Progres = min(100, int(math.Round(float64(dijawab)*100/float64(aktif*b.JumlahSoal))))
		}
		hasil = append(hasil, b)
	}
	if err := rs.Err(); err != nil {
		return nil, fmt.Errorf("laporan: pemantauan: %w", err)
	}
	return hasil, nil
}

// FilterPelanggaran menyaring daftar pelanggaran. Dari/Sampai YYYY-MM-DD, inklusif.
type FilterPelanggaran struct {
	UjianID uint64
	KelasID uint64
	Jenis   string
	Dari    string
	Sampai  string
	Halaman int
}

// BarisPelanggaran adalah satu kejadian pelanggaran beserta siswa dan ujiannya.
type BarisPelanggaran struct {
	Waktu     time.Time
	NIS       string
	Siswa     string
	Kelas     string
	UjianID   uint64
	Ujian     string
	Jenis     string
	Perangkat string
}

// JumlahJenis adalah ringkasan satu jenis pada hasil terfilter.
type JumlahJenis struct {
	Jenis  string
	Jumlah int
}

// OpsiUjian dan OpsiKelas mengisi pilihan filter.
type OpsiUjian struct {
	ID    uint64
	Judul string
}

// HalamanPelanggaran adalah satu halaman hasil beserta ringkasan seluruh hasil terfilter.
type HalamanPelanggaran struct {
	Baris         []BarisPelanggaran
	Ringkasan     []JumlahJenis
	Total         int
	Halaman       int
	JumlahHalaman int
}

// DaftarPelanggaran membaca log kecurangan lintas ujian (hanya admin): satu query hitung
// per jenis (total = jumlahnya) dan satu query data.
func (l *Layanan) DaftarPelanggaran(ctx context.Context, p auth.Pelaku, f FilterPelanggaran) (HalamanPelanggaran, error) {
	if err := hanyaAdmin(p); err != nil {
		return HalamanPelanggaran{}, err
	}
	return l.daftarPelanggaran(ctx, p, f)
}

func (l *Layanan) DaftarPelanggaranGuru(ctx context.Context, p auth.Pelaku, f FilterPelanggaran) (HalamanPelanggaran, error) {
	if p.Peran != auth.PeranGuru {
		return HalamanPelanggaran{}, akses.ErrTidakBerwenang
	}
	return l.daftarPelanggaran(ctx, p, f)
}

func (l *Layanan) daftarPelanggaran(ctx context.Context, p auth.Pelaku, f FilterPelanggaran) (HalamanPelanggaran, error) {
	var syarat []string
	var args []any
	if p.Peran == auth.PeranGuru {
		syarat = append(syarat, akses.SyaratUjianGuru("u"))
		args = append(args, p.ID)
	}
	if f.UjianID != 0 {
		syarat = append(syarat, "su.ujian_id = ?")
		args = append(args, f.UjianID)
	}
	if f.KelasID != 0 {
		syarat = append(syarat, "sw.kelas_id = ?")
		args = append(args, f.KelasID)
	}
	if f.Jenis != "" {
		syarat = append(syarat, "pl.jenis = ?")
		args = append(args, f.Jenis)
	}
	var dari, sampai time.Time
	var err error
	if f.Dari != "" {
		if dari, err = parseTanggalLog(f.Dari); err != nil {
			return HalamanPelanggaran{}, err
		}
		syarat = append(syarat, "pl.dicatat_pada >= ?")
		args = append(args, f.Dari+" 00:00:00")
	}
	if f.Sampai != "" {
		if sampai, err = parseTanggalLog(f.Sampai); err != nil {
			return HalamanPelanggaran{}, err
		}
		syarat = append(syarat, "pl.dicatat_pada < DATE_ADD(?, INTERVAL 1 DAY)")
		args = append(args, f.Sampai+" 00:00:00")
	}
	if f.Dari != "" && f.Sampai != "" && sampai.Before(dari) {
		return HalamanPelanggaran{}, fmt.Errorf("laporan: rentang tanggal terbalik: %w", galat.ErrTidakValid)
	}
	where := ""
	if len(syarat) > 0 {
		where = " WHERE " + strings.Join(syarat, " AND ")
	}
	dari2 := ` FROM pelanggaran pl JOIN sesi_ujian su ON su.id = pl.sesi_id
		JOIN siswa sw ON sw.id = su.siswa_id JOIN kelas k ON k.id = sw.kelas_id
		JOIN ujian u ON u.id = su.ujian_id` + where

	h := HalamanPelanggaran{}
	rs, err := l.conn.QueryContext(ctx, "SELECT pl.jenis, COUNT(*)"+dari2+" GROUP BY pl.jenis ORDER BY COUNT(*) DESC, pl.jenis", args...)
	if err != nil {
		return h, fmt.Errorf("laporan: ringkasan pelanggaran: %w", err)
	}
	for rs.Next() {
		var j JumlahJenis
		if err := rs.Scan(&j.Jenis, &j.Jumlah); err != nil {
			rs.Close()
			return h, fmt.Errorf("laporan: baca ringkasan pelanggaran: %w", err)
		}
		h.Total += j.Jumlah
		h.Ringkasan = append(h.Ringkasan, j)
	}
	rs.Close()
	if err := rs.Err(); err != nil {
		return h, fmt.Errorf("laporan: ringkasan pelanggaran: %w", err)
	}
	h.JumlahHalaman = max(1, (h.Total+UkuranHalamanPantau-1)/UkuranHalamanPantau)
	h.Halaman = min(max(f.Halaman, 1), h.JumlahHalaman)

	data := append(append([]any{}, args...), UkuranHalamanPantau, (h.Halaman-1)*UkuranHalamanPantau)
	rs, err = l.conn.QueryContext(ctx, `SELECT pl.dicatat_pada, sw.nis, sw.nama, k.nama, u.id, u.judul, pl.jenis, COALESCE(pl.device_type, '')`+
		dari2+` ORDER BY pl.dicatat_pada DESC, pl.id DESC LIMIT ? OFFSET ?`, data...)
	if err != nil {
		return h, fmt.Errorf("laporan: daftar pelanggaran: %w", err)
	}
	defer rs.Close()
	for rs.Next() {
		var b BarisPelanggaran
		if err := rs.Scan(&b.Waktu, &b.NIS, &b.Siswa, &b.Kelas, &b.UjianID, &b.Ujian, &b.Jenis, &b.Perangkat); err != nil {
			return h, fmt.Errorf("laporan: baca pelanggaran: %w", err)
		}
		h.Baris = append(h.Baris, b)
	}
	return h, rs.Err()
}

// OpsiFilterPelanggaran mengembalikan ujian dan kelas untuk pilihan filter (hanya admin).
func (l *Layanan) OpsiFilterPelanggaran(ctx context.Context, p auth.Pelaku) ([]OpsiUjian, []KelasOpsi, error) {
	if err := hanyaAdmin(p); err != nil {
		return nil, nil, err
	}
	return l.opsiFilterPelanggaran(ctx, p)
}

func (l *Layanan) OpsiFilterPelanggaranGuru(ctx context.Context, p auth.Pelaku) ([]OpsiUjian, []KelasOpsi, error) {
	if p.Peran != auth.PeranGuru {
		return nil, nil, akses.ErrTidakBerwenang
	}
	return l.opsiFilterPelanggaran(ctx, p)
}

func (l *Layanan) opsiFilterPelanggaran(ctx context.Context, p auth.Pelaku) ([]OpsiUjian, []KelasOpsi, error) {
	var uj []OpsiUjian
	batas, args := batasUjian(p, "u")
	rs, err := l.conn.QueryContext(ctx, `SELECT u.id, u.judul FROM ujian u WHERE 1=1`+batas+` ORDER BY u.mulai DESC, u.id DESC LIMIT 200`, args...)
	if err != nil {
		return nil, nil, fmt.Errorf("laporan: opsi ujian: %w", err)
	}
	for rs.Next() {
		var o OpsiUjian
		if err := rs.Scan(&o.ID, &o.Judul); err != nil {
			rs.Close()
			return nil, nil, fmt.Errorf("laporan: baca opsi ujian: %w", err)
		}
		uj = append(uj, o)
	}
	rs.Close()
	if err := rs.Err(); err != nil {
		return nil, nil, fmt.Errorf("laporan: opsi ujian: %w", err)
	}
	var kl []KelasOpsi
	rk, err := l.conn.QueryContext(ctx, `SELECT id, nama FROM kelas ORDER BY nama`)
	if err != nil {
		return nil, nil, fmt.Errorf("laporan: opsi kelas: %w", err)
	}
	defer rk.Close()
	for rk.Next() {
		var o KelasOpsi
		if err := rk.Scan(&o.ID, &o.Nama); err != nil {
			return nil, nil, fmt.Errorf("laporan: baca opsi kelas: %w", err)
		}
		kl = append(kl, o)
	}
	return uj, kl, rk.Err()
}

// BarisHasil adalah satu ujian di layar hasil lintas ujian (LP-05).
type BarisHasil struct {
	UjianID uint64
	Judul   string
	Mapel   string
	Mulai   time.Time
	Status  string // terjadwal | berlangsung | selesai
	Ringkas StatusUjian
}

// HalamanHasil adalah satu halaman daftar ujian beserta ringkasan hasilnya.
type HalamanHasil struct {
	Baris         []BarisHasil
	Total         int
	Halaman       int
	JumlahHalaman int
}

// HasilLintas membaca ringkasan hasil semua ujian (hanya admin), terbaru dulu.
// Angka memakai StatusUjian agar sama dengan beranda dan rekap.
func (l *Layanan) HasilLintas(ctx context.Context, p auth.Pelaku, halaman int) (HalamanHasil, error) {
	if err := hanyaAdmin(p); err != nil {
		return HalamanHasil{}, err
	}
	return l.hasilLintas(ctx, p, halaman)
}

func (l *Layanan) HasilLintasGuru(ctx context.Context, p auth.Pelaku, halaman int) (HalamanHasil, error) {
	if p.Peran != auth.PeranGuru {
		return HalamanHasil{}, akses.ErrTidakBerwenang
	}
	return l.hasilLintas(ctx, p, halaman)
}

func (l *Layanan) hasilLintas(ctx context.Context, p auth.Pelaku, halaman int) (HalamanHasil, error) {
	h := HalamanHasil{}
	batas, args := batasUjian(p, "u")
	if err := l.conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM ujian u WHERE 1=1"+batas, args...).Scan(&h.Total); err != nil {
		return h, fmt.Errorf("laporan: hitung ujian: %w", err)
	}
	h.JumlahHalaman = max(1, (h.Total+UkuranHalamanPantau-1)/UkuranHalamanPantau)
	h.Halaman = min(max(halaman, 1), h.JumlahHalaman)
	rs, err := l.conn.QueryContext(ctx, `SELECT u.id, u.judul, m.nama, u.mulai,
		CASE WHEN NOW() < u.mulai THEN 'terjadwal' WHEN NOW() <= u.selesai THEN 'berlangsung' ELSE 'selesai' END
		FROM ujian u JOIN mapel m ON m.id = u.mapel_id WHERE 1=1`+batas+` ORDER BY u.mulai DESC, u.id DESC LIMIT ? OFFSET ?`,
		append(args, UkuranHalamanPantau, (h.Halaman-1)*UkuranHalamanPantau)...)
	if err != nil {
		return h, fmt.Errorf("laporan: daftar hasil: %w", err)
	}
	var ids []uint64
	for rs.Next() {
		var b BarisHasil
		if err := rs.Scan(&b.UjianID, &b.Judul, &b.Mapel, &b.Mulai, &b.Status); err != nil {
			rs.Close()
			return h, fmt.Errorf("laporan: baca hasil: %w", err)
		}
		ids = append(ids, b.UjianID)
		h.Baris = append(h.Baris, b)
	}
	rs.Close()
	if err := rs.Err(); err != nil {
		return h, fmt.Errorf("laporan: daftar hasil: %w", err)
	}
	status, err := l.StatusUjian(ctx, ids)
	if err != nil {
		return h, err
	}
	for i := range h.Baris {
		h.Baris[i].Ringkas = status[h.Baris[i].UjianID]
	}
	return h, nil
}
