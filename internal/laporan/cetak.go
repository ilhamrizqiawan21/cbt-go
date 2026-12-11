package laporan

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
)

// LP-03 (G-103, G-107): lapisan data laporan cetak. Hanya membaca; cetak/PDF/XLSX dan layar menyusul.
// Aturan akses: admin melihat semua ujian; guru hanya ujian mapel yang ia ampu (guru_mapel).

// FilterLeger menyaring ujian yang masuk leger. KelasID wajib. TahunAjaranID 0 dan Jenis "" = semua.
type FilterLeger struct {
	KelasID       uint64
	TahunAjaranID uint64
	Jenis         string
}

// KolomLeger adalah satu ujian (kolom) di leger.
type KolomLeger struct {
	UjianID uint64
	Judul   string
	Mapel   string
	Jenis   string
	KKM     int
}

// BarisLeger adalah satu siswa. Nilai[ujianID] nil = belum ada nilai akhir (belum ikut atau belum selesai).
// Rata nil bila tidak ada satu pun nilai; dibulatkan ke satu desimal dari nilai yang ada.
type BarisLeger struct {
	NIS   string
	Nama  string
	Nilai map[uint64]*int
	Rata  *float64
}

// Leger adalah matriks siswa x ujian satu kelas.
type Leger struct {
	KelasID uint64
	Kelas   string
	Kolom   []KolomLeger
	Baris   []BarisLeger
}

// batasUjian membatasi ujian pada yang boleh dilihat pelaku: admin semua, guru hanya mapel ampuannya.
func batasUjian(p auth.Pelaku, alias string) (string, []any) {
	if p.Peran == auth.PeranAdmin {
		return "", nil
	}
	return " AND " + akses.SyaratUjianGuru(alias), []any{p.ID}
}

// Leger membaca nilai akhir semua siswa aktif satu kelas untuk ujian-ujian kelas itu.
func (l *Layanan) Leger(ctx context.Context, p auth.Pelaku, f FilterLeger) (Leger, error) {
	if f.KelasID == 0 || (p.Peran != auth.PeranAdmin && p.Peran != auth.PeranGuru) {
		return Leger{}, galat.ErrTidakValid
	}
	out := Leger{KelasID: f.KelasID, Kolom: []KolomLeger{}, Baris: []BarisLeger{}}
	if err := l.conn.QueryRowContext(ctx, `SELECT nama FROM kelas WHERE id = ?`, f.KelasID).Scan(&out.Kelas); err != nil {
		if err == sql.ErrNoRows {
			return Leger{}, galat.ErrTidakDitemukan
		}
		return Leger{}, fmt.Errorf("laporan: baca kelas: %w", err)
	}
	batas, args := batasUjian(p, "u")
	q := `SELECT u.id, u.judul, m.nama, u.jenis, m.kkm FROM ujian u JOIN mapel m ON m.id = u.mapel_id
 JOIN ujian_kelas uk ON uk.ujian_id = u.id AND uk.kelas_id = ?
 WHERE (? = 0 OR u.tahun_ajaran_id = ?) AND (? = '' OR u.jenis = ?)` + batas + ` ORDER BY u.mulai, u.id`
	qa := append([]any{f.KelasID, f.TahunAjaranID, f.TahunAjaranID, f.Jenis, f.Jenis}, args...)
	rs, err := l.conn.QueryContext(ctx, q, qa...)
	if err != nil {
		return Leger{}, fmt.Errorf("laporan: muat kolom leger: %w", err)
	}
	defer rs.Close()
	for rs.Next() {
		var k KolomLeger
		if err := rs.Scan(&k.UjianID, &k.Judul, &k.Mapel, &k.Jenis, &k.KKM); err != nil {
			return Leger{}, fmt.Errorf("laporan: baca kolom leger: %w", err)
		}
		out.Kolom = append(out.Kolom, k)
	}
	if err := rs.Err(); err != nil {
		return Leger{}, fmt.Errorf("laporan: iterasi kolom leger: %w", err)
	}
	if err := rs.Close(); err != nil {
		return Leger{}, fmt.Errorf("laporan: tutup kolom leger: %w", err)
	}

	idx := map[uint64]int{}
	sw, err := l.conn.QueryContext(ctx, `SELECT id, nis, nama FROM siswa WHERE kelas_id = ? AND aktif = TRUE ORDER BY nama, nis`, f.KelasID)
	if err != nil {
		return Leger{}, fmt.Errorf("laporan: muat siswa leger: %w", err)
	}
	defer sw.Close()
	for sw.Next() {
		var id uint64
		b := BarisLeger{Nilai: map[uint64]*int{}}
		if err := sw.Scan(&id, &b.NIS, &b.Nama); err != nil {
			return Leger{}, fmt.Errorf("laporan: baca siswa leger: %w", err)
		}
		idx[id] = len(out.Baris)
		out.Baris = append(out.Baris, b)
	}
	if err := sw.Err(); err != nil {
		return Leger{}, fmt.Errorf("laporan: iterasi siswa leger: %w", err)
	}
	if err := sw.Close(); err != nil {
		return Leger{}, fmt.Errorf("laporan: tutup siswa leger: %w", err)
	}
	if len(out.Kolom) == 0 || len(out.Baris) == 0 {
		return out, nil
	}

	ids := make([]any, 0, len(out.Kolom))
	tanda := ""
	for i, k := range out.Kolom {
		ids = append(ids, k.UjianID)
		if i > 0 {
			tanda += ","
		}
		tanda += "?"
	}
	nr, err := l.conn.QueryContext(ctx, `SELECT s.siswa_id, s.ujian_id, s.nilai_akhir FROM sesi_ujian s JOIN siswa sw ON sw.id = s.siswa_id
 WHERE s.status = 'selesai' AND s.nilai_akhir IS NOT NULL AND sw.kelas_id = ? AND s.ujian_id IN (`+tanda+`)`, append([]any{f.KelasID}, ids...)...)
	if err != nil {
		return Leger{}, fmt.Errorf("laporan: muat nilai leger: %w", err)
	}
	defer nr.Close()
	for nr.Next() {
		var siswa, ujian uint64
		var nilai int
		if err := nr.Scan(&siswa, &ujian, &nilai); err != nil {
			return Leger{}, fmt.Errorf("laporan: baca nilai leger: %w", err)
		}
		if i, ok := idx[siswa]; ok {
			v := nilai
			out.Baris[i].Nilai[ujian] = &v
		}
	}
	if err := nr.Err(); err != nil {
		return Leger{}, fmt.Errorf("laporan: iterasi nilai leger: %w", err)
	}
	for i := range out.Baris {
		jml, n := 0, 0
		for _, v := range out.Baris[i].Nilai {
			jml += *v
			n++
		}
		if n > 0 {
			r := float64(int(float64(jml)*10/float64(n)+0.5)) / 10 // satu desimal, setengah ke atas
			out.Baris[i].Rata = &r
		}
	}
	return out, nil
}

// BarisRentang adalah ringkasan satu ujian pada rekap ujian.
type BarisRentang struct {
	UjianID   uint64
	Judul     string
	Mapel     string
	Jenis     string
	Mulai     time.Time
	KKM       int
	Peserta   int      // siswa aktif di kelas ujian (tersaring kelas bila KelasID != 0)
	Selesai   int      // sesi selesai bernilai
	Rata      *float64 // nil bila belum ada nilai
	Terendah  *int
	Tertinggi *int
	Tuntas    int    // nilai >= KKM
	Status    string // terjadwal | berlangsung | selesai (jadwal ujian)
	// MenungguEssay: sesi selesai yang essay-nya belum dinilai (tersaring kelas bila KelasID != 0).
	MenungguEssay int
}

// FilterRekapUjian menyaring rekap ujian. Semua bidang opsional: Dari/Sampai zero = tanpa batas,
// KelasID 0 = semua kelas, Jenis "" = semua jenis. Dari dan Sampai berupa tanggal, inklusif.
type FilterRekapUjian struct {
	Dari, Sampai time.Time
	KelasID      uint64
	Jenis        string
}

// RekapUjian meringkas ujian yang lolos filter, terbaru dulu. Tanpa filter = semua ujian yang boleh
// dilihat pelaku. Dengan KelasID, hanya ujian yang diikuti kelas itu, dan peserta serta nilai
// dihitung dari kelas itu saja.
func (l *Layanan) RekapUjian(ctx context.Context, p auth.Pelaku, f FilterRekapUjian) ([]BarisRentang, error) {
	if (!f.Dari.IsZero() && !f.Sampai.IsZero() && f.Sampai.Before(f.Dari)) || (p.Peran != auth.PeranAdmin && p.Peran != auth.PeranGuru) {
		return nil, galat.ErrTidakValid
	}
	dari, sampai := "", ""
	if !f.Dari.IsZero() {
		dari = f.Dari.Format(time.DateOnly)
	}
	if !f.Sampai.IsZero() {
		sampai = f.Sampai.Format(time.DateOnly)
	}
	batas, args := batasUjian(p, "u")
	q := `SELECT u.id, u.judul, m.nama, u.jenis, u.mulai, m.kkm,
 (SELECT COUNT(*) FROM siswa sw WHERE sw.aktif = TRUE AND sw.kelas_id IN (SELECT kelas_id FROM ujian_kelas WHERE ujian_id = u.id) AND (? = 0 OR sw.kelas_id = ?)),
 COUNT(s.id), AVG(s.nilai_akhir), MIN(s.nilai_akhir), MAX(s.nilai_akhir), COALESCE(SUM(s.nilai_akhir >= m.kkm), 0),
 CASE WHEN NOW() < u.mulai THEN 'terjadwal' WHEN NOW() <= u.selesai THEN 'berlangsung' ELSE 'selesai' END,
 (SELECT COUNT(*) FROM sesi_ujian s3 JOIN siswa sw3 ON sw3.id = s3.siswa_id WHERE s3.ujian_id = u.id AND s3.status = 'selesai' AND s3.status_koreksi = 'menunggu_essay' AND (? = 0 OR sw3.kelas_id = ?))
 FROM ujian u JOIN mapel m ON m.id = u.mapel_id
 LEFT JOIN (SELECT s2.id, s2.ujian_id, s2.nilai_akhir FROM sesi_ujian s2 JOIN siswa sw2 ON sw2.id = s2.siswa_id
   WHERE s2.status = 'selesai' AND s2.nilai_akhir IS NOT NULL AND (? = 0 OR sw2.kelas_id = ?)) s ON s.ujian_id = u.id
 WHERE (? = '' OR DATE(u.mulai) >= ?) AND (? = '' OR DATE(u.mulai) <= ?) AND (? = '' OR u.jenis = ?)
   AND (? = 0 OR EXISTS (SELECT 1 FROM ujian_kelas uk WHERE uk.ujian_id = u.id AND uk.kelas_id = ?))` + batas + `
 GROUP BY u.id, m.id ORDER BY u.mulai DESC, u.id DESC`
	qa := []any{f.KelasID, f.KelasID, f.KelasID, f.KelasID, f.KelasID, f.KelasID, dari, dari, sampai, sampai, f.Jenis, f.Jenis, f.KelasID, f.KelasID}
	rs, err := l.conn.QueryContext(ctx, q, append(qa, args...)...)
	if err != nil {
		return nil, fmt.Errorf("laporan: rekap ujian: %w", err)
	}
	defer rs.Close()
	out := []BarisRentang{}
	for rs.Next() {
		var b BarisRentang
		var rata sql.NullFloat64
		var min, max sql.NullInt64
		if err := rs.Scan(&b.UjianID, &b.Judul, &b.Mapel, &b.Jenis, &b.Mulai, &b.KKM, &b.Peserta, &b.Selesai, &rata, &min, &max, &b.Tuntas, &b.Status, &b.MenungguEssay); err != nil {
			return nil, fmt.Errorf("laporan: baca rekap ujian: %w", err)
		}
		if rata.Valid {
			v := float64(int(rata.Float64*10+0.5)) / 10
			b.Rata = &v
		}
		b.Terendah, b.Tertinggi = ptr(min), ptr(max)
		out = append(out, b)
	}
	if err := rs.Err(); err != nil {
		return nil, fmt.Errorf("laporan: iterasi rekap ujian: %w", err)
	}
	return out, nil
}

// SiswaBermasalah: satu siswa pada berita acara dengan pelanggaran atau keluar paksa.
type SiswaBermasalah struct {
	NIS         string
	Nama        string
	Kelas       string
	Pelanggaran int
	Status      string
}

// BeritaAcara adalah data berita acara pelaksanaan ujian (kop sekolah diambil pemanggil dari pengaturan).
type BeritaAcara struct {
	UjianID     uint64
	Judul       string
	Mapel       string
	Jenis       string
	Mulai       time.Time
	Selesai     time.Time
	DurasiMenit int
	Peserta     int // siswa aktif di kelas ujian (tersaring kelas bila KelasID != 0)
	Hadir       int // punya sesi selain belum_mulai
	TidakHadir  int // Peserta - Hadir (tidak negatif)
	Pelanggaran int // total baris pelanggaran
	Bermasalah  []SiswaBermasalah
}

// BeritaAcara menyusun berita acara satu ujian; kelasID 0 = semua kelas peserta.
func (l *Layanan) BeritaAcara(ctx context.Context, p auth.Pelaku, ujianID, kelasID uint64) (BeritaAcara, error) {
	if err := l.akses.BolehKelolaUjian(ctx, p, ujianID); err != nil {
		return BeritaAcara{}, err
	}
	var b BeritaAcara
	b.UjianID = ujianID
	b.Bermasalah = []SiswaBermasalah{}
	err := l.conn.QueryRowContext(ctx, `SELECT u.judul, m.nama, u.jenis, u.mulai, u.selesai, u.durasi_menit FROM ujian u JOIN mapel m ON m.id = u.mapel_id WHERE u.id = ?`, ujianID).
		Scan(&b.Judul, &b.Mapel, &b.Jenis, &b.Mulai, &b.Selesai, &b.DurasiMenit)
	if err == sql.ErrNoRows {
		return BeritaAcara{}, galat.ErrTidakDitemukan
	}
	if err != nil {
		return BeritaAcara{}, fmt.Errorf("laporan: baca ujian berita acara: %w", err)
	}
	if kelasID != 0 {
		var ada int
		if err := l.conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM ujian_kelas WHERE ujian_id = ? AND kelas_id = ?`, ujianID, kelasID).Scan(&ada); err != nil {
			return BeritaAcara{}, fmt.Errorf("laporan: cek kelas berita acara: %w", err)
		}
		if ada == 0 {
			return BeritaAcara{}, galat.ErrTidakDitemukan
		}
	}
	if err := l.conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM siswa sw WHERE sw.aktif = TRUE AND sw.kelas_id IN (SELECT kelas_id FROM ujian_kelas WHERE ujian_id = ?) AND (? = 0 OR sw.kelas_id = ?)`,
		ujianID, kelasID, kelasID).Scan(&b.Peserta); err != nil {
		return BeritaAcara{}, fmt.Errorf("laporan: hitung peserta: %w", err)
	}
	rs, err := l.conn.QueryContext(ctx, `SELECT sw.nis, sw.nama, k.nama, s.status, COUNT(pl.id)
 FROM sesi_ujian s JOIN siswa sw ON sw.id = s.siswa_id JOIN kelas k ON k.id = sw.kelas_id LEFT JOIN pelanggaran pl ON pl.sesi_id = s.id
 WHERE s.ujian_id = ? AND s.status <> 'belum_mulai' AND (? = 0 OR sw.kelas_id = ?)
 GROUP BY s.id, sw.id, k.id ORDER BY k.nama, sw.nama, sw.nis`, ujianID, kelasID, kelasID)
	if err != nil {
		return BeritaAcara{}, fmt.Errorf("laporan: muat sesi berita acara: %w", err)
	}
	defer rs.Close()
	for rs.Next() {
		var v SiswaBermasalah
		if err := rs.Scan(&v.NIS, &v.Nama, &v.Kelas, &v.Status, &v.Pelanggaran); err != nil {
			return BeritaAcara{}, fmt.Errorf("laporan: baca sesi berita acara: %w", err)
		}
		b.Hadir++
		b.Pelanggaran += v.Pelanggaran
		if v.Pelanggaran > 0 || v.Status == StatusKeluarPaksa {
			b.Bermasalah = append(b.Bermasalah, v)
		}
	}
	if err := rs.Err(); err != nil {
		return BeritaAcara{}, fmt.Errorf("laporan: iterasi sesi berita acara: %w", err)
	}
	if b.TidakHadir = b.Peserta - b.Hadir; b.TidakHadir < 0 {
		b.TidakHadir = 0
	}
	sort.SliceStable(b.Bermasalah, func(i, j int) bool { return b.Bermasalah[i].Pelanggaran > b.Bermasalah[j].Pelanggaran })
	return b, nil
}
