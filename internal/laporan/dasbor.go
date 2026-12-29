package laporan

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"strings"
	"time"
)

// DetikOnline: siswa dianggap online bila terakhir_aktif lebih baru dari ini.
// Sama dengan aturan monitor (3 * sesi.JedaDetak); dijaga oleh tes agar tidak menyimpang.
const DetikOnline = 45

// StatusUjian adalah ringkasan satu ujian untuk beranda: kehadiran peserta,
// kesiapan (soal, kelas), dan hasil. Peserta mengikuti aturan rekap (G-089):
// siswa aktif di kelas ujian_kelas digabung siswa mana pun yang punya sesi.
type StatusUjian struct {
	Peserta       int
	BelumMulai    int // peserta tanpa sesi atau sesi belum_mulai
	Mengerjakan   int // sedang_ujian
	Terkunci      int // keluar_paksa (menunggu buka kunci pengawas)
	Selesai       int
	Putus         int // sedang mengerjakan tanpa detak, tidak termasuk siswa terkunci
	Online        int // sedang_ujian/keluar_paksa dengan detak < DetikOnline
	MenungguEssay int // selesai dengan status_koreksi menunggu_essay
	Pelanggaran   int // semua baris pelanggaran sesi ujian ini
	JumlahSoal    int
	JumlahKelas   int
	NamaKelas     string // "VIII A, VIII B", urut nama
	RataNilai     int    // rata-rata nilai_akhir sesi selesai, dibulatkan
	AdaNilai      bool   // false bila belum ada sesi selesai bernilai
}

// Aktivitas adalah satu baris log_aktivitas untuk beranda admin.
type Aktivitas struct {
	ID           uint64
	Aksi         string
	Objek        string
	ObjekID      uint64
	NamaPengguna string // "" bila pengguna sudah dihapus atau aksi sistem
	Waktu        time.Time
}

// StatusUjian membaca ringkasan untuk ujian-ujian yang diberikan. PEMANGGIL wajib
// hanya mengirim ID yang boleh dilihat pelaku (beranda memakai hasil ujian.Daftar
// yang sudah tersaring peran). ID yang tidak ada tidak muncul di peta.
func (l *Layanan) StatusUjian(ctx context.Context, ids []uint64) (map[uint64]StatusUjian, error) {
	hasil := make(map[uint64]StatusUjian, len(ids))
	if len(ids) == 0 {
		return hasil, nil
	}
	tanda := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	arg := make([]any, len(ids))
	for i, id := range ids {
		arg[i] = id
	}
	dua := append(append([]any{}, arg...), arg...)

	if err := l.bacaPeta(ctx, "ujian ada", `SELECT id, 0 FROM ujian WHERE id IN (`+tanda+`)`, arg, hasil,
		func(s *StatusUjian, n int) {}); err != nil {
		return nil, err
	}
	if err := l.bacaPeta(ctx, "peserta", `SELECT x.ujian_id, COUNT(*) FROM (
		SELECT uk.ujian_id, sw.id AS siswa_id FROM ujian_kelas uk
		JOIN siswa sw ON sw.kelas_id = uk.kelas_id AND sw.aktif
		WHERE uk.ujian_id IN (`+tanda+`)
		UNION
		SELECT ujian_id, siswa_id FROM sesi_ujian WHERE ujian_id IN (`+tanda+`)
	) x GROUP BY x.ujian_id`, dua, hasil, func(s *StatusUjian, n int) { s.Peserta = n }); err != nil {
		return nil, err
	}
	if err := l.bacaPeta(ctx, "soal", `SELECT ujian_id, COUNT(*) FROM soal WHERE ujian_id IN (`+tanda+`) GROUP BY ujian_id`,
		arg, hasil, func(s *StatusUjian, n int) { s.JumlahSoal = n }); err != nil {
		return nil, err
	}
	if err := l.bacaKelasUjian(ctx, tanda, arg, hasil); err != nil {
		return nil, err
	}
	if err := l.bacaPeta(ctx, "pelanggaran", `SELECT s.ujian_id, COUNT(*) FROM pelanggaran p
		JOIN sesi_ujian s ON s.id = p.sesi_id WHERE s.ujian_id IN (`+tanda+`) GROUP BY s.ujian_id`,
		arg, hasil, func(s *StatusUjian, n int) { s.Pelanggaran = n }); err != nil {
		return nil, err
	}

	sesiArg := append([]any{DetikOnline, DetikOnline}, arg...)
	rs, err := l.conn.QueryContext(ctx, `SELECT ujian_id,
		COALESCE(SUM(status = 'sedang_ujian'), 0),
		COALESCE(SUM(status = 'keluar_paksa'), 0),
		COALESCE(SUM(status = 'selesai'), 0),
		COALESCE(SUM(status IN ('sedang_ujian','keluar_paksa') AND terakhir_aktif > NOW() - INTERVAL ? SECOND), 0),
		COALESCE(SUM(status = 'sedang_ujian' AND (terakhir_aktif IS NULL OR terakhir_aktif <= NOW() - INTERVAL ? SECOND)), 0),
		COALESCE(SUM(status = 'selesai' AND status_koreksi = 'menunggu_essay'), 0),
		AVG(CASE WHEN status = 'selesai' THEN nilai_akhir END)
	FROM sesi_ujian WHERE ujian_id IN (`+tanda+`) GROUP BY ujian_id`, sesiArg...)
	if err != nil {
		return nil, fmt.Errorf("laporan: status sesi: %w", err)
	}
	defer rs.Close()
	for rs.Next() {
		var id uint64
		var s StatusUjian
		var rata sql.NullFloat64
		if err := rs.Scan(&id, &s.Mengerjakan, &s.Terkunci, &s.Selesai, &s.Online, &s.Putus, &s.MenungguEssay, &rata); err != nil {
			return nil, fmt.Errorf("laporan: baca status sesi: %w", err)
		}
		cur, ada := hasil[id]
		if !ada {
			continue
		}
		cur.Putus = s.Putus
		cur.Mengerjakan, cur.Terkunci, cur.Selesai, cur.Online, cur.MenungguEssay = s.Mengerjakan, s.Terkunci, s.Selesai, s.Online, s.MenungguEssay
		if rata.Valid {
			cur.RataNilai, cur.AdaNilai = int(math.Round(rata.Float64)), true
		}
		hasil[id] = cur
	}
	if err := rs.Err(); err != nil {
		return nil, fmt.Errorf("laporan: status sesi: %w", err)
	}

	for id, s := range hasil {
		s.BelumMulai = max(s.Peserta-s.Mengerjakan-s.Terkunci-s.Selesai, 0)
		hasil[id] = s
	}
	return hasil, nil
}

// bacaKelasUjian mengisi jumlah dan nama kelas peserta tiap ujian.
func (l *Layanan) bacaKelasUjian(ctx context.Context, tanda string, arg []any, peta map[uint64]StatusUjian) error {
	rs, err := l.conn.QueryContext(ctx, `SELECT uk.ujian_id, COUNT(*), GROUP_CONCAT(k.nama ORDER BY k.nama SEPARATOR ', ')
		FROM ujian_kelas uk JOIN kelas k ON k.id = uk.kelas_id
		WHERE uk.ujian_id IN (`+tanda+`) GROUP BY uk.ujian_id`, arg...)
	if err != nil {
		return fmt.Errorf("laporan: dasbor kelas: %w", err)
	}
	defer rs.Close()
	for rs.Next() {
		var id uint64
		var n int
		var nama string
		if err := rs.Scan(&id, &n, &nama); err != nil {
			return fmt.Errorf("laporan: baca dasbor kelas: %w", err)
		}
		if s, ada := peta[id]; ada {
			s.JumlahKelas, s.NamaKelas = n, nama
			peta[id] = s
		}
	}
	if err := rs.Err(); err != nil {
		return fmt.Errorf("laporan: dasbor kelas: %w", err)
	}
	return nil
}

// bacaPeta menjalankan query (id, angka) dan menerapkan angka ke entri peta.
// Query "ujian ada" (ubah no-op) yang membuat entri; query lain hanya mengisi entri yang ada.
func (l *Layanan) bacaPeta(ctx context.Context, nama, q string, arg []any, peta map[uint64]StatusUjian, ubah func(*StatusUjian, int)) error {
	rs, err := l.conn.QueryContext(ctx, q, arg...)
	if err != nil {
		return fmt.Errorf("laporan: dasbor %s: %w", nama, err)
	}
	defer rs.Close()
	buat := nama == "ujian ada"
	for rs.Next() {
		var id uint64
		var n int
		if err := rs.Scan(&id, &n); err != nil {
			return fmt.Errorf("laporan: baca dasbor %s: %w", nama, err)
		}
		s, ada := peta[id]
		if !ada && !buat {
			continue
		}
		ubah(&s, n)
		peta[id] = s
	}
	if err := rs.Err(); err != nil {
		return fmt.Errorf("laporan: dasbor %s: %w", nama, err)
	}
	return nil
}

// AktivitasTerbaru membaca log aktivitas terbaru (hanya untuk admin). Login dan logout
// (AU-14) disaring karena membanjiri daftar tanpa memberi informasi kerja.
func (l *Layanan) AktivitasTerbaru(ctx context.Context, batas int) ([]Aktivitas, error) {
	if batas <= 0 {
		return nil, nil
	}
	rs, err := l.conn.QueryContext(ctx, `SELECT l.id, l.aksi, COALESCE(l.objek, ''), COALESCE(l.objek_id, 0),
		COALESCE(p.nama, ''), l.dibuat_pada
	FROM log_aktivitas l LEFT JOIN pengguna p ON p.id = l.pengguna_id
	WHERE l.aksi NOT LIKE 'login.%' AND l.aksi NOT IN ('logout', 'pengguna.masuk')
	ORDER BY l.dibuat_pada DESC, l.id DESC LIMIT ?`, batas)
	if err != nil {
		return nil, fmt.Errorf("laporan: aktivitas terbaru: %w", err)
	}
	defer rs.Close()
	var out []Aktivitas
	for rs.Next() {
		var a Aktivitas
		if err := rs.Scan(&a.ID, &a.Aksi, &a.Objek, &a.ObjekID, &a.NamaPengguna, &a.Waktu); err != nil {
			return nil, fmt.Errorf("laporan: baca aktivitas: %w", err)
		}
		out = append(out, a)
	}
	if err := rs.Err(); err != nil {
		return nil, fmt.Errorf("laporan: aktivitas terbaru: %w", err)
	}
	return out, nil
}

var labelAksi = map[string]string{
	"soal.buat":            "menambah soal",
	"soal.ubah":            "mengubah soal",
	"soal.hapus":           "menghapus soal",
	"soal.atur_urutan":     "mengatur urutan soal",
	"soal.salin":           "menyalin soal",
	"bank_soal.buat":       "menambah butir bank soal",
	"bank_soal.ubah":       "mengubah butir bank soal",
	"bank_soal.hapus":      "menghapus butir bank soal",
	"bank_soal.ambil":      "mengambil soal dari bank ke ujian",
	"bank_soal.simpan":     "menyimpan soal ujian ke bank soal",
	"bank_soal.massal":     "mengubah banyak butir bank soal",
	"bank_soal.impor":      "mengimpor butir bank soal",
	"sesi.buka_kunci":      "membuka kunci siswa",
	"nilai.essay":          "menyimpan nilai essay",
	"sesi.tambah_waktu":    "menambah waktu ujian",
	"sesi.paksa_selesai":   "menyelesaikan paksa sesi siswa",
	"siswa.reset_pin":      "mereset PIN siswa",
	"guru.buat":            "menambah guru",
	"guru.ubah":            "mengubah data guru",
	"guru.reset_sandi":     "mereset sandi guru",
	"guru.hapus":           "menghapus guru",
	"pengaturan.ubah":      "mengubah pengaturan sekolah",
	"admin.dibuat":         "membuat akun admin",
	"mapel.buat":           "menambah mapel",
	"mapel.ubah":           "mengubah mapel",
	"mapel.hapus":          "menghapus mapel",
	"mapel.atur_guru":      "mengatur guru pengampu",
	"ujian.duplikat":       "menduplikat ujian",
	"guru.impor":           "mengimpor guru",
	"ruang.lepas":          "mengosongkan kursi siswa",
	"ruang.kosongkan":      "mengosongkan semua kursi ujian",
	"pengawas.atur":        "mengatur pengawas ruang",
	"pengumuman.tarik":     "menarik pengumuman",
	"pengumuman.kirim":     "mengirim pengumuman",
	"ujian.buat":           "membuat ujian",
	"ujian.ubah":           "mengubah ujian",
	"ujian.hapus":          "menghapus ujian",
	"ujian.atur_token":     "mengatur token ujian",
	"ujian.atur_kelas":     "mengatur kelas peserta ujian",
	"ujian.ajukan_soal":    "mengajukan soal ke panitia",
	"ujian.tarik_soal":     "menarik pengajuan soal",
	"ujian.loloskan_soal":  "meloloskan soal ujian",
	"ujian.revisi_soal":    "meminta revisi soal",
	"ujian.atur_soal":      "mengatur tenggat dan target soal",
	"kelas.buat":           "menambah kelas",
	"kelas.ubah":           "mengubah kelas",
	"kelas.hapus":          "menghapus kelas",
	"siswa.buat":           "menambah siswa",
	"siswa.ubah":           "mengubah data siswa",
	"siswa.hapus":          "menghapus siswa",
	"siswa.massal":         "mengubah siswa secara massal",
	"siswa.kartu_ulang":    "mencetak ulang kartu login",
	"siswa.impor":          "mengimpor siswa",
	"tahun_ajaran.buat":    "menambah tahun ajaran",
	"tahun_ajaran.ubah":    "mengubah tahun ajaran",
	"tahun_ajaran.aktif":   "mengaktifkan tahun ajaran",
	"tahun_ajaran.hapus":   "menghapus tahun ajaran",
	"pengguna.ganti_sandi": "mengganti sandi",
	"pengguna.reset_sandi": "mereset sandi",
	"login.berhasil":       "masuk",
	"login.gagal":          "gagal masuk",
	"login.terkunci":       "terkunci sementara karena gagal masuk berulang",
	"logout":               "keluar",
}

// LabelAksi mengubah nama aksi log menjadi frasa kerja bahasa Indonesia.
// Aksi tanpa label tampil apa adanya agar tidak hilang dari daftar.
func LabelAksi(aksi string) string {
	if s, ok := labelAksi[aksi]; ok {
		return s
	}
	return aksi
}
