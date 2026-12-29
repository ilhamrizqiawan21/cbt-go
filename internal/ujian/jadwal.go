package ujian

import (
	"context"
	"database/sql"
	"encoding/csv"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"cbt-go/internal/akses"
	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/db"
	"cbt-go/internal/galat"
)

// Jadwal sekaligus (UJ-10, G-144): panitia menempelkan tabel jadwal dari spreadsheet, satu baris
// per mapel per sesi. Kolom tetap: Tanggal, Jam mulai, Jam selesai, Mapel (kode atau nama),
// Jenjang (mis. "7" atau "7,8,9"), Durasi menit (opsional; bawaan = selesai - mulai).
// Satu baris menghasilkan satu ujian per jenjang dengan semua rombel jenjang itu yang punya
// siswa aktif, karena soal tiap jenjang berbeda.

const (
	MaksBarisJadwal = 300
	MaksUjianJadwal = 600
)

var ErrInputJadwal = fmt.Errorf("ujian: jadwal tidak sah: %w", galat.ErrTidakValid) // 400

// GalatJadwal adalah masalah pada satu baris teks jadwal (nomor baris mulai 1).
type GalatJadwal struct {
	Baris int
	Pesan string
}

// RencanaUjian adalah satu ujian yang akan dibuat dari jadwal.
type RencanaUjian struct {
	Baris       int
	Judul       string
	MapelID     uint64
	NamaMapel   string
	Tingkat     int
	KelasIDs    []uint64
	NamaKelas   string
	Mulai       time.Time
	Selesai     time.Time
	DurasiMenit int
}

// PengaturanJadwal berlaku untuk semua ujian dari satu jadwal.
type PengaturanJadwal struct {
	Jenis   string
	Target  TargetSoal
	Tenggat *time.Time
}

type barisJadwalMentah struct {
	baris                      int
	tanggal, mulai, selesai    string
	mapel, jenjang, durasiTeks string
}

// pecahTeksJadwal memecah teks tempelan (tab, titik koma, atau koma) menjadi baris mentah.
// Baris kosong dan baris judul kolom ("Tanggal ...") dilewati.
func pecahTeksJadwal(teks string) ([]barisJadwalMentah, []GalatJadwal) {
	var out []barisJadwalMentah
	var gal []GalatJadwal
	for i, baris := range strings.Split(strings.ReplaceAll(teks, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(baris) == "" {
			continue
		}
		sel, pesan := pecahSel(baris)
		if pesan != "" {
			gal = append(gal, GalatJadwal{i + 1, pesan})
			continue
		}
		if len(out) == 0 && len(gal) == 0 && strings.EqualFold(strings.TrimSpace(sel[0]), "tanggal") {
			continue
		}
		if len(sel) < 5 {
			gal = append(gal, GalatJadwal{i + 1, "Kolom kurang. Urutan kolom: Tanggal, Jam mulai, Jam selesai, Mapel, Jenjang, Durasi (opsional)."})
			continue
		}
		b := barisJadwalMentah{baris: i + 1, tanggal: sel[0], mulai: sel[1], selesai: sel[2], mapel: sel[3], jenjang: sel[4]}
		if len(sel) > 5 {
			b.durasiTeks = sel[5]
		}
		out = append(out, b)
	}
	return out, gal
}

// pesanKomaGanda: baris berpemisah koma dengan dua angka di akhir bisa berarti jenjang "7,8"
// atau jenjang 7 dengan durasi 8 menit; ditolak agar tidak salah tebak.
const pesanKomaGanda = `Baris ini bisa dibaca dua cara (jenjang "7,8" atau jenjang dan durasi). Tulis jenjang dalam tanda kutip, misalnya "7,8", atau salin langsung dari spreadsheet (pemisah tab).`

// pecahSel memecah satu baris; pesan tidak kosong bila baris ditolak.
func pecahSel(baris string) ([]string, string) {
	pemisah := "\t"
	if !strings.Contains(baris, "\t") {
		pemisah = ";"
		if !strings.Contains(baris, ";") {
			pemisah = ","
		}
	}
	sel := strings.Split(baris, pemisah)
	if pemisah == "," {
		r := csv.NewReader(strings.NewReader(baris))
		r.FieldsPerRecord, r.LazyQuotes, r.TrimLeadingSpace = -1, true, true
		rekam, err := r.Read()
		switch {
		case err == nil && len(rekam) < len(sel):
			// Ada sel berkutip yang memuat koma, misalnya "7,8".
			sel = rekam
		case len(sel) > 6 && semuaAngka(sel[4:]):
			// Tanpa kutip, lebih dari satu angka sesudah mapel: semuanya jenjang.
			sel = append(sel[:4:4], strings.Join(sel[4:], " "))
		case len(sel) == 6 && semuaAngka(sel[4:]):
			return nil, pesanKomaGanda
		}
	}
	for i := range sel {
		sel[i] = strings.TrimSpace(strings.Trim(strings.TrimSpace(sel[i]), `"`))
	}
	return sel, ""
}

func semuaAngka(sel []string) bool {
	for _, s := range sel {
		if _, err := strconv.Atoi(strings.TrimSpace(s)); err != nil {
			return false
		}
	}
	return true
}

var formatTanggalJadwal = []string{"2006-01-02", "02/01/2006", "2/1/2006", "02-01-2006", "2-1-2006", "02.01.2006"}

func bacaTanggalJam(tanggal, jam string, loc *time.Location) (time.Time, bool) {
	jam = strings.ReplaceAll(strings.TrimSpace(jam), ".", ":")
	if strings.Count(jam, ":") == 2 {
		jam = jam[:strings.LastIndex(jam, ":")]
	}
	if len(jam) == 4 && jam[1] == ':' {
		jam = "0" + jam
	}
	for _, f := range formatTanggalJadwal {
		if t, err := time.ParseInLocation(f+" 15:04", strings.TrimSpace(tanggal)+" "+jam, loc); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func bacaJenjang(s string) ([]int, bool) {
	ganti := strings.NewReplacer(",", " ", ";", " ", "/", " ", "-", " ", "dan", " ")
	var out []int
	sudah := map[int]bool{}
	for _, f := range strings.Fields(ganti.Replace(strings.ToLower(s))) {
		n, err := strconv.Atoi(strings.TrimPrefix(f, "kelas"))
		if err != nil || n < 1 || n > 13 {
			return nil, false
		}
		if !sudah[n] {
			sudah[n] = true
			out = append(out, n)
		}
	}
	sort.Ints(out)
	return out, len(out) > 0
}

type mapelJadwal struct {
	id   uint64
	nama string
}

type kelasJadwal struct {
	id   uint64
	nama string
}

func (l *Layanan) muatAcuanJadwal(ctx context.Context) (map[string]mapelJadwal, map[int][]kelasJadwal, error) {
	mapel := map[string]mapelJadwal{}
	perNama := map[string][]mapelJadwal{}
	rows, err := l.conn.QueryContext(ctx, `SELECT id, kode, nama FROM mapel ORDER BY id`)
	if err != nil {
		return nil, nil, fmt.Errorf("ujian: muat mapel jadwal: %w", err)
	}
	for rows.Next() {
		var m mapelJadwal
		var kode string
		if err := rows.Scan(&m.id, &kode, &m.nama); err != nil {
			rows.Close()
			return nil, nil, fmt.Errorf("ujian: baca mapel jadwal: %w", err)
		}
		mapel[strings.ToLower(kode)] = m
		perNama[strings.ToLower(m.nama)] = append(perNama[strings.ToLower(m.nama)], m)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("ujian: iterasi mapel jadwal: %w", err)
	}
	// Kode selalu menang. Nama yang dipakai lebih dari satu mapel ditandai id 0 (ambigu).
	for nama, daftar := range perNama {
		if _, ada := mapel[nama]; ada {
			continue
		}
		m := daftar[0]
		if len(daftar) > 1 {
			m = mapelJadwal{nama: m.nama}
		}
		mapel[nama] = m
	}

	kelas := map[int][]kelasJadwal{}
	rk, err := l.conn.QueryContext(ctx, `SELECT k.id, k.nama, k.tingkat FROM kelas k
WHERE EXISTS (SELECT 1 FROM siswa s WHERE s.kelas_id = k.id AND s.aktif) ORDER BY k.tingkat, k.nama`)
	if err != nil {
		return nil, nil, fmt.Errorf("ujian: muat kelas jadwal: %w", err)
	}
	defer rk.Close()
	for rk.Next() {
		var k kelasJadwal
		var tingkat int
		if err := rk.Scan(&k.id, &k.nama, &tingkat); err != nil {
			return nil, nil, fmt.Errorf("ujian: baca kelas jadwal: %w", err)
		}
		kelas[tingkat] = append(kelas[tingkat], k)
	}
	if err := rk.Err(); err != nil {
		return nil, nil, fmt.Errorf("ujian: iterasi kelas jadwal: %w", err)
	}
	return mapel, kelas, nil
}

// SiapkanJadwal (admin) membaca teks jadwal menjadi rencana ujian tanpa menulis apa pun.
// Galat per baris dikembalikan agar panitia bisa memperbaiki sebelum menyimpan.
func (l *Layanan) SiapkanJadwal(ctx context.Context, p auth.Pelaku, teks, jenis string) ([]RencanaUjian, []GalatJadwal, error) {
	if err := akses.WajibAdmin(p); err != nil {
		return nil, nil, err
	}
	jenis, err := jenisDari(jenis)
	if err != nil {
		return nil, nil, err
	}
	mentah, galatBaris := pecahTeksJadwal(teks)
	if len(mentah)+len(galatBaris) == 0 {
		return nil, []GalatJadwal{{0, "Tempel jadwal dulu: satu baris per mapel."}}, nil
	}
	if len(mentah)+len(galatBaris) > MaksBarisJadwal {
		return nil, []GalatJadwal{{0, fmt.Sprintf("Paling banyak %d baris sekali simpan.", MaksBarisJadwal)}}, nil
	}
	mapel, kelas, err := l.muatAcuanJadwal(ctx)
	if err != nil {
		return nil, nil, err
	}
	var detik int64
	if err := l.conn.QueryRowContext(ctx, `SELECT UNIX_TIMESTAMP()`).Scan(&detik); err != nil {
		return nil, nil, fmt.Errorf("ujian: jam db jadwal: %w", err)
	}
	sekarang := time.Unix(detik, 0)
	var rencana []RencanaUjian
	kunci := map[string]int{}
	for _, b := range mentah {
		r, g := susunRencana(b, jenis, mapel, kelas)
		galatBaris = append(galatBaris, g...)
		if len(r) > 0 && !r[0].Selesai.After(sekarang) {
			galatBaris = append(galatBaris, GalatJadwal{b.baris, "Jadwal ini sudah lewat. Periksa tanggal dan tahunnya."})
			continue
		}
		for _, x := range r {
			k := fmt.Sprintf("%d|%d|%d", x.MapelID, x.Tingkat, x.Mulai.Unix())
			if lain, ada := kunci[k]; ada {
				galatBaris = append(galatBaris, GalatJadwal{b.baris, fmt.Sprintf("%s kelas %d sudah ada di baris %d.", x.NamaMapel, x.Tingkat, lain)})
				continue
			}
			kunci[k] = b.baris
			rencana = append(rencana, x)
		}
	}
	if len(rencana) > MaksUjianJadwal {
		galatBaris = append(galatBaris, GalatJadwal{0, fmt.Sprintf("Jadwal menghasilkan %d ujian; paling banyak %d sekali simpan.", len(rencana), MaksUjianJadwal)})
	}
	if err := l.tandaiSudahAda(ctx, rencana, &galatBaris); err != nil {
		return nil, nil, err
	}
	sort.SliceStable(galatBaris, func(i, j int) bool { return galatBaris[i].Baris < galatBaris[j].Baris })
	return rencana, galatBaris, nil
}

func susunRencana(b barisJadwalMentah, jenis string, mapel map[string]mapelJadwal, kelas map[int][]kelasJadwal) ([]RencanaUjian, []GalatJadwal) {
	var gal []GalatJadwal
	tambah := func(pesan string) { gal = append(gal, GalatJadwal{b.baris, pesan}) }
	mulai, okM := bacaTanggalJam(b.tanggal, b.mulai, zonaJadwal)
	selesai, okS := bacaTanggalJam(b.tanggal, b.selesai, zonaJadwal)
	if !okM || !okS {
		tambah("Tanggal atau jam tidak terbaca. Contoh: 30/12/2026 dan 07:30.")
	} else if !selesai.After(mulai) {
		tambah("Jam selesai harus sesudah jam mulai.")
	}
	m, okMapel := mapel[strings.ToLower(b.mapel)]
	if !okMapel {
		tambah(fmt.Sprintf("Mapel %q tidak ditemukan. Pakai kode atau nama seperti di menu Mapel.", b.mapel))
	} else if m.id == 0 {
		okMapel = false
		tambah(fmt.Sprintf("Nama mapel %q dipakai lebih dari satu mapel. Pakai kode mapelnya.", b.mapel))
	}
	jenjang, okJ := bacaJenjang(b.jenjang)
	if !okJ {
		tambah(fmt.Sprintf("Jenjang %q tidak terbaca. Contoh: 7 atau 7,8,9.", b.jenjang))
	}
	durasi := int(selesai.Sub(mulai).Minutes())
	if s := strings.TrimSpace(b.durasiTeks); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < MinDurasiMenit || n > MaksDurasiMenit {
			tambah(fmt.Sprintf("Durasi harus %d sampai %d menit.", MinDurasiMenit, MaksDurasiMenit))
		}
		durasi = n
	}
	if okM && okS && selesai.After(mulai) && (durasi < MinDurasiMenit || durasi > MaksDurasiMenit) {
		tambah(fmt.Sprintf("Durasi harus %d sampai %d menit.", MinDurasiMenit, MaksDurasiMenit))
	}
	if len(gal) > 0 {
		return nil, gal
	}
	var out []RencanaUjian
	for _, t := range jenjang {
		daftar := kelas[t]
		if len(daftar) == 0 {
			tambah(fmt.Sprintf("Belum ada rombel kelas %d yang punya siswa aktif.", t))
			continue
		}
		r := RencanaUjian{Baris: b.baris, MapelID: m.id, NamaMapel: m.nama, Tingkat: t, Mulai: mulai, Selesai: selesai, DurasiMenit: durasi}
		nama := make([]string, 0, len(daftar))
		for _, k := range daftar {
			r.KelasIDs = append(r.KelasIDs, k.id)
			nama = append(nama, k.nama)
		}
		r.NamaKelas = strings.Join(nama, ", ")
		r.Judul = potongJudul(fmt.Sprintf("%s %s Kelas %d", jenis, m.nama, t))
		out = append(out, r)
	}
	return out, gal
}

func potongJudul(s string) string {
	if utf8.RuneCountInString(s) <= MaksRuneJudul {
		return s
	}
	return string([]rune(s)[:MaksRuneJudul])
}

// tandaiSudahAda menolak rencana yang bentrok dengan ujian yang sudah ada (mapel dan jam mulai
// sama, dengan salah satu rombel rencana) agar simpan dua kali tidak menggandakan jadwal.
func (l *Layanan) tandaiSudahAda(ctx context.Context, rencana []RencanaUjian, gal *[]GalatJadwal) error {
	for _, r := range rencana {
		ada, err := jadwalSudahAda(ctx, l.conn, r)
		if err != nil {
			return err
		}
		if ada {
			*gal = append(*gal, GalatJadwal{r.Baris, fmt.Sprintf("%s kelas %d pada jam itu sudah ada di daftar ujian.", r.NamaMapel, r.Tingkat)})
		}
	}
	return nil
}

type pembacaBaris interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func jadwalSudahAda(ctx context.Context, q pembacaBaris, r RencanaUjian) (bool, error) {
	args := []any{r.MapelID, r.Mulai}
	for _, k := range r.KelasIDs {
		args = append(args, k)
	}
	ph := strings.TrimSuffix(strings.Repeat("?,", len(r.KelasIDs)), ",")
	var ada bool
	err := q.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM ujian u JOIN ujian_kelas uk ON uk.ujian_id = u.id
WHERE u.mapel_id = ? AND u.mulai = ? AND uk.kelas_id IN (`+ph+`))`, args...).Scan(&ada)
	if err != nil {
		return false, fmt.Errorf("ujian: cek jadwal ganda: %w", err)
	}
	return ada, nil
}

// kunciMapelJadwal mengunci baris mapel rencana (urut id) agar dua simpan jadwal bersamaan untuk
// mapel yang sama berjalan bergantian; pemeriksaan jadwal ganda lalu diulang di dalam transaksi.
func kunciMapelJadwal(ctx context.Context, tx *sql.Tx, rencana []RencanaUjian) error {
	ids := make([]any, 0, len(rencana))
	sudah := map[uint64]bool{}
	for _, r := range rencana {
		if !sudah[r.MapelID] {
			sudah[r.MapelID] = true
			ids = append(ids, r.MapelID)
		}
	}
	ph := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	rows, err := tx.QueryContext(ctx, `SELECT id FROM mapel WHERE id IN (`+ph+`) ORDER BY id FOR UPDATE`, ids...)
	if err != nil {
		return fmt.Errorf("ujian: kunci mapel jadwal: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("ujian: kunci mapel jadwal: %w", err)
	}
	return nil
}

// SimpanJadwal (admin) membaca ulang teks lalu membuat semua ujian dalam satu transaksi.
// Ada galat satu baris saja = tidak ada yang disimpan (ErrInputJadwal).
func (l *Layanan) SimpanJadwal(ctx context.Context, p auth.Pelaku, teks string, a PengaturanJadwal) (int, error) {
	rencana, gal, err := l.SiapkanJadwal(ctx, p, teks, a.Jenis)
	if err != nil {
		return 0, err
	}
	if len(gal) > 0 || len(rencana) == 0 {
		return 0, fmt.Errorf("%w: %d baris bermasalah", ErrInputJadwal, len(gal))
	}
	if err := validasiAturan([]uint64{1}, AturanSoal{UbahTarget: true, Target: a.Target}); err != nil {
		return 0, err
	}
	jenis, _ := jenisDari(a.Jenis)
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		if err := kunciMapelJadwal(ctx, tx, rencana); err != nil {
			return err
		}
		for _, r := range rencana {
			ada, err := jadwalSudahAda(ctx, tx, r)
			if err != nil {
				return err
			}
			if ada {
				return fmt.Errorf("%w: baris %d sudah ada", ErrInputJadwal, r.Baris)
			}
		}
		for _, r := range rencana {
			if err := sisipRencana(ctx, tx, p, jenis, r, a); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return len(rencana), nil
}

func sisipRencana(ctx context.Context, tx *sql.Tx, p auth.Pelaku, jenis string, r RencanaUjian, a PengaturanJadwal) error {
	m := Masukan{Judul: r.Judul, Jenis: jenis, MapelID: r.MapelID, DurasiMenit: r.DurasiMenit, Mulai: r.Mulai, Selesai: r.Selesai,
		AcakSoal: true, AcakOpsi: true}
	judul, batas, err := validasiMasukan(m)
	if err != nil {
		return fmt.Errorf("%w: baris %d", err, r.Baris)
	}
	u, err := sisipUjian(ctx, tx, p.ID, judul, jenis, batas, m)
	if err != nil {
		return err
	}
	ph := strings.TrimSuffix(strings.Repeat("(?,?),", len(r.KelasIDs)), ",")
	args := make([]any, 0, 2*len(r.KelasIDs))
	for _, k := range r.KelasIDs {
		args = append(args, u.ID, k)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO ujian_kelas (ujian_id, kelas_id) VALUES `+ph, args...); err != nil {
		return fmt.Errorf("ujian: simpan rombel jadwal: %w", err)
	}
	var tenggat any
	if a.Tenggat != nil {
		tenggat = *a.Tenggat
	}
	if _, err := tx.ExecContext(ctx, `UPDATE ujian SET target_pg = ?, target_jodoh = ?, target_essay = ?, tenggat_soal = ? WHERE id = ?`,
		a.Target.PG, a.Target.Jodoh, a.Target.Essay, tenggat, u.ID); err != nil {
		return fmt.Errorf("ujian: simpan target jadwal: %w", err)
	}
	return catat(ctx, tx, p.ID, audit.AksiUjianBuat, u.ID, map[string]any{
		"judul": judul, "mapel_id": r.MapelID, "jenis": jenis, "sumber": "jadwal", "kelas_ids": r.KelasIDs,
	})
}

var zonaJadwal = func() *time.Location {
	if loc, err := time.LoadLocation("Asia/Jakarta"); err == nil {
		return loc
	}
	return time.FixedZone("WIB", 7*3600)
}()
