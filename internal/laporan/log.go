package laporan

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
)

// UkuranHalamanLog adalah jumlah baris per halaman layar log aktivitas (LP-04).
const UkuranHalamanLog = 50

const maksRuneRingkasan = 120

// kelompokLog adalah awalan aksi yang boleh dipakai sebagai filter. Daftar tertutup
// sekaligus menjadi validasi (nilai bebas tidak pernah masuk ke SQL).
var kelompokLog = []string{"ujian", "soal", "siswa", "guru", "kelas", "mapel", "sesi", "nilai", "pengaturan", "pengguna", "admin", "login", "logout"}

// KelompokLog mengembalikan awalan aksi yang valid untuk filter, berurutan tetap.
func KelompokLog() []string { return append([]string(nil), kelompokLog...) }

// FilterLog menyaring layar log. Dari/Sampai berformat YYYY-MM-DD (kosong = tanpa batas),
// keduanya inklusif. PenggunaID 0 = semua pelaku.
type FilterLog struct {
	PenggunaID uint64
	Kelompok   string
	Dari       string
	Sampai     string
	Halaman    int
}

// BarisLog adalah satu entri log_aktivitas. Ringkasan hanya memuat nilai skalar detail
// yang aman, maksimal 120 karakter; escape HTML adalah tugas template.
type BarisLog struct {
	ID           uint64
	Waktu        time.Time
	PenggunaID   uint64
	NamaPengguna string // "" bila pelaku sudah dihapus atau aksi tanpa pelaku
	Aksi         string
	Objek        string
	ObjekID      uint64
	IP           string
	Ringkasan    string
}

// HalamanLog adalah satu halaman hasil. Halaman dijepit ke rentang yang ada.
type HalamanLog struct {
	Baris         []BarisLog
	Total         int
	Halaman       int
	JumlahHalaman int
}

// OpsiPelaku adalah pengguna staf untuk pilihan filter pelaku.
type OpsiPelaku struct {
	ID   uint64
	Nama string
}

func hanyaAdmin(p auth.Pelaku) error {
	if p.Peran != auth.PeranAdmin {
		return akses.ErrTidakBerwenang
	}
	return nil
}

func parseTanggalLog(s string) (time.Time, error) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("laporan: tanggal %q bukan YYYY-MM-DD: %w", s, galat.ErrTidakValid)
	}
	return t, nil
}

// syaratLog menyusun klausa WHERE dari filter. denganKelompok=false mengabaikan filter
// kelompok (dipakai kartu ringkasan agar jumlah per kelompok tetap terlihat saat satu dipilih).
func syaratLog(f FilterLog, denganKelompok bool) (string, []any, error) {
	var syarat []string
	var args []any
	if f.PenggunaID != 0 {
		syarat = append(syarat, "l.pengguna_id = ?")
		args = append(args, f.PenggunaID)
	}
	if f.Kelompok != "" {
		ada := false
		for _, k := range kelompokLog {
			ada = ada || k == f.Kelompok
		}
		if !ada {
			return "", nil, fmt.Errorf("laporan: kelompok aksi %q tidak dikenal: %w", f.Kelompok, galat.ErrTidakValid)
		}
		if denganKelompok {
			if f.Kelompok == "logout" {
				syarat = append(syarat, "l.aksi = 'logout'")
			} else {
				syarat = append(syarat, "l.aksi LIKE ?")
				args = append(args, f.Kelompok+".%")
			}
		}
	}
	var dari, sampai time.Time
	var err error
	if f.Dari != "" {
		if dari, err = parseTanggalLog(f.Dari); err != nil {
			return "", nil, err
		}
		syarat = append(syarat, "l.dibuat_pada >= ?")
		args = append(args, f.Dari+" 00:00:00")
	}
	if f.Sampai != "" {
		if sampai, err = parseTanggalLog(f.Sampai); err != nil {
			return "", nil, err
		}
		syarat = append(syarat, "l.dibuat_pada < DATE_ADD(?, INTERVAL 1 DAY)")
		args = append(args, f.Sampai+" 00:00:00")
	}
	if f.Dari != "" && f.Sampai != "" && sampai.Before(dari) {
		return "", nil, fmt.Errorf("laporan: rentang tanggal terbalik: %w", galat.ErrTidakValid)
	}
	if len(syarat) == 0 {
		return "", args, nil
	}
	return " WHERE " + strings.Join(syarat, " AND "), args, nil
}

// RingkasKelompok adalah jumlah aktivitas satu kelompok aksi.
type RingkasKelompok struct {
	Kelompok string
	Jumlah   int
}

// RingkasanLog menghitung aktivitas per kelompok aksi dengan filter pelaku dan tanggal
// (filter kelompok diabaikan), terbanyak dulu lalu menurut urutan KelompokLog (hanya admin).
func (l *Layanan) RingkasanLog(ctx context.Context, p auth.Pelaku, f FilterLog) ([]RingkasKelompok, error) {
	if err := hanyaAdmin(p); err != nil {
		return nil, err
	}
	where, args, err := syaratLog(f, false)
	if err != nil {
		return nil, err
	}
	rs, err := l.conn.QueryContext(ctx, `SELECT IF(l.aksi = 'logout', 'logout', SUBSTRING_INDEX(l.aksi, '.', 1)), COUNT(*)
	FROM log_aktivitas l`+where+` GROUP BY 1`, args...)
	if err != nil {
		return nil, fmt.Errorf("laporan: ringkasan log: %w", err)
	}
	defer rs.Close()
	urutan := map[string]int{}
	for i, k := range kelompokLog {
		urutan[k] = i
	}
	var out []RingkasKelompok
	for rs.Next() {
		var r RingkasKelompok
		if err := rs.Scan(&r.Kelompok, &r.Jumlah); err != nil {
			return nil, fmt.Errorf("laporan: pindai ringkasan log: %w", err)
		}
		if _, dikenal := urutan[r.Kelompok]; dikenal {
			out = append(out, r)
		}
	}
	if err := rs.Err(); err != nil {
		return nil, fmt.Errorf("laporan: ringkasan log: %w", err)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Jumlah != out[j].Jumlah {
			return out[i].Jumlah > out[j].Jumlah
		}
		return urutan[out[i].Kelompok] < urutan[out[j].Kelompok]
	})
	return out, nil
}

// DaftarLog membaca log aktivitas (hanya admin): satu query hitung dan satu query data.
func (l *Layanan) DaftarLog(ctx context.Context, p auth.Pelaku, f FilterLog) (HalamanLog, error) {
	if err := hanyaAdmin(p); err != nil {
		return HalamanLog{}, err
	}
	where, args, err := syaratLog(f, true)
	if err != nil {
		return HalamanLog{}, err
	}

	var total int
	if err := l.conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM log_aktivitas l"+where, args...).Scan(&total); err != nil {
		return HalamanLog{}, fmt.Errorf("laporan: hitung log: %w", err)
	}
	jumlah := (total + UkuranHalamanLog - 1) / UkuranHalamanLog
	if jumlah < 1 {
		jumlah = 1
	}
	hal := f.Halaman
	if hal < 1 {
		hal = 1
	}
	if hal > jumlah {
		hal = jumlah
	}
	out := HalamanLog{Total: total, Halaman: hal, JumlahHalaman: jumlah}
	if total == 0 {
		return out, nil
	}

	argsData := append(append([]any(nil), args...), UkuranHalamanLog, (hal-1)*UkuranHalamanLog)
	rs, err := l.conn.QueryContext(ctx, `SELECT l.id, l.dibuat_pada, COALESCE(l.pengguna_id, 0), COALESCE(p.nama, ''),
		l.aksi, COALESCE(l.objek, ''), COALESCE(l.objek_id, 0), l.ip, COALESCE(CAST(l.detail AS CHAR), '')
	FROM log_aktivitas l LEFT JOIN pengguna p ON p.id = l.pengguna_id`+where+`
	ORDER BY l.dibuat_pada DESC, l.id DESC LIMIT ? OFFSET ?`, argsData...)
	if err != nil {
		return HalamanLog{}, fmt.Errorf("laporan: baca log: %w", err)
	}
	defer rs.Close()
	for rs.Next() {
		var b BarisLog
		var detail string
		if err := rs.Scan(&b.ID, &b.Waktu, &b.PenggunaID, &b.NamaPengguna, &b.Aksi, &b.Objek, &b.ObjekID, &b.IP, &detail); err != nil {
			return HalamanLog{}, fmt.Errorf("laporan: pindai log: %w", err)
		}
		b.Ringkasan = ringkasDetail(detail)
		out.Baris = append(out.Baris, b)
	}
	if err := rs.Err(); err != nil {
		return HalamanLog{}, fmt.Errorf("laporan: baca log: %w", err)
	}
	return out, nil
}

// PelakuLog mengembalikan pengguna staf untuk pilihan filter pelaku (hanya admin).
func (l *Layanan) PelakuLog(ctx context.Context, p auth.Pelaku) ([]OpsiPelaku, error) {
	if err := hanyaAdmin(p); err != nil {
		return nil, err
	}
	rs, err := l.conn.QueryContext(ctx, "SELECT id, nama FROM pengguna ORDER BY nama, id")
	if err != nil {
		return nil, fmt.Errorf("laporan: daftar pelaku log: %w", err)
	}
	defer rs.Close()
	var out []OpsiPelaku
	for rs.Next() {
		var o OpsiPelaku
		if err := rs.Scan(&o.ID, &o.Nama); err != nil {
			return nil, fmt.Errorf("laporan: pindai pelaku log: %w", err)
		}
		out = append(out, o)
	}
	return out, rs.Err()
}

// ringkasDetail menyusun "kunci: nilai" dari nilai skalar JSON detail, kunci terurut,
// tanpa kunci rahasia. JSON rusak atau kosong menghasilkan string kosong.
func ringkasDetail(raw string) string {
	if raw == "" {
		return ""
	}
	dec := json.NewDecoder(bytes.NewReader([]byte(raw)))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		return ""
	}
	kunci := make([]string, 0, len(m))
	for k := range m {
		if !audit.KunciRahasia(k) {
			kunci = append(kunci, k)
		}
	}
	sort.Strings(kunci)
	var bagian []string
	for _, k := range kunci {
		switch v := m[k].(type) {
		case string:
			bagian = append(bagian, k+": "+v)
		case json.Number:
			bagian = append(bagian, k+": "+v.String())
		case bool:
			bagian = append(bagian, fmt.Sprintf("%s: %t", k, v))
		}
	}
	s := strings.Join(bagian, ", ")
	if r := []rune(s); len(r) > maksRuneRingkasan {
		s = string(r[:maksRuneRingkasan-1]) + "…"
	}
	return s
}
