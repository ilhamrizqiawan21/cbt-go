package bank

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"cbt-go/internal/akses"
	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/db"
	"cbt-go/internal/galat"
)

// Bank soal mandiri (G-114, BS-11): butir berdiri sendiri per mapel, tidak terikat ujian.
// Guru hanya melihat dan mengelola butir miliknya; admin semua.

var ErrButirTidakAda = fmt.Errorf("bank: butir bank soal tidak ada: %w", galat.ErrTidakDitemukan) // 404

const (
	MaksTagPerButir     = 10
	MaksRuneTag         = 40
	MaksRunePembahasan  = 5000
	MaksRuneSumber      = 200
	MaksTingkat         = 12
	MaksButirPerPemilik = 5000
	UkuranHalamanBank   = 20
	objekBankSoal       = "bank_soal"
)

// LevelKognitif yang sah (taksonomi Bloom revisi C1-C6). "" = belum diisi.
var LevelKognitif = [6]string{"C1", "C2", "C3", "C4", "C5", "C6"}

// MasukanButir adalah isian Buat dan Ubah butir bank. Isi soal divalidasi sama dengan soal ujian.
type MasukanButir struct {
	MasukanSoal
	MapelID    uint64
	Tingkat    int      // 0 = berlaku untuk semua tingkat; selain itu 1..MaksTingkat
	Level      string   // "" atau C1..C6
	Tag        []string // dinormalkan NormalisasiTag
	Pembahasan string
	Sumber     string
}

// ButirBank adalah satu baris bank_soal beserta nama pemilik, mapel, tag, dan jumlah ujian pemakai.
type ButirBank struct {
	ID           uint64
	PemilikID    uint64
	NamaPemilik  string
	MapelID      uint64
	NamaMapel    string
	Tingkat      int
	Level        string
	Tag          []string
	Pembahasan   string
	Sumber       string
	Tipe         Tipe
	Pertanyaan   string
	ArahTeks     string
	Gambar       string
	Opsi         json.RawMessage
	Kunci        json.RawMessage
	BobotSeratus int
	DipakaiUjian int
	DiubahPada   time.Time
}

// SebagaiSoal mengembalikan isi butir dalam bentuk Soal (tanpa ujian) untuk dipakai ulang tampilan.
func (b ButirBank) SebagaiSoal() Soal {
	return Soal{ID: b.ID, Tipe: b.Tipe, Pertanyaan: b.Pertanyaan, ArahTeks: b.ArahTeks, Gambar: b.Gambar, Opsi: b.Opsi, Kunci: b.Kunci, BobotSeratus: b.BobotSeratus}
}

// SaringBank adalah filter daftar bank. Nilai nol berarti tidak menyaring.
type SaringBank struct {
	MapelID uint64
	Tingkat int // butir tanpa tingkat ikut tampil karena berlaku untuk semua tingkat
	Tipe    Tipe
	Level   string
	Tag     string
	Cari    string // dicocokkan ke pertanyaan, wildcard LIKE di-escape
	Halaman int    // mulai 1
	Ukuran  int    // 0 -> UkuranHalamanBank
}

// HasilBank adalah satu halaman daftar bank beserta total baris yang cocok.
type HasilBank struct {
	Butir []ButirBank
	Total int
}

// PilihanMapel adalah mapel yang boleh dipakai pelaku untuk butir bank.
type PilihanMapel struct {
	ID   uint64
	Nama string
}

// LayananBank mengelola bank_soal. Berbagi mutex dan penyimpan gambar dengan LayananSoal
// agar pemeriksaan rujukan berkas gambar mencakup kedua tabel.
type LayananBank struct{ s *LayananSoal }

// Bank membuat LayananBank di atas layanan soal yang sama (koneksi, akses, gambar, mutex).
func (l *LayananSoal) Bank() *LayananBank { return &LayananBank{s: l} }

// NormalisasiTag merapikan tag: huruf kecil, spasi dirapatkan, kosong dibuang, unik, urut abjad.
func NormalisasiTag(mentah []string) ([]string, error) {
	seen := map[string]bool{}
	out := []string{}
	for _, t := range mentah {
		t = strings.ToLower(strings.Join(strings.Fields(t), " "))
		if t == "" || seen[t] {
			continue
		}
		if utf8.RuneCountInString(t) > MaksRuneTag {
			return nil, fmt.Errorf("%w: tag maksimal %d karakter", ErrInputSoal, MaksRuneTag)
		}
		seen[t] = true
		out = append(out, t)
	}
	if len(out) > MaksTagPerButir {
		return nil, fmt.Errorf("%w: maksimal %d tag per soal", ErrInputSoal, MaksTagPerButir)
	}
	sort.Strings(out)
	return out, nil
}

// LevelSah melaporkan apakah level kosong atau salah satu C1..C6.
func LevelSah(level string) bool {
	if level == "" {
		return true
	}
	for _, l := range LevelKognitif {
		if level == l {
			return true
		}
	}
	return false
}

type butirTervalidasi struct {
	masukanTervalidasi
	tag        []string
	pembahasan string
	sumber     string
}

func validasiMasukanButir(m MasukanButir) (butirTervalidasi, error) {
	v, err := validasiMasukanSoal(m.MasukanSoal)
	if err != nil {
		return butirTervalidasi{}, err
	}
	if m.MapelID == 0 {
		return butirTervalidasi{}, fmt.Errorf("%w: mapel wajib dipilih", ErrInputSoal)
	}
	if m.Tingkat < 0 || m.Tingkat > MaksTingkat {
		return butirTervalidasi{}, fmt.Errorf("%w: tingkat harus 1..%d", ErrInputSoal, MaksTingkat)
	}
	if !LevelSah(m.Level) {
		return butirTervalidasi{}, fmt.Errorf("%w: level kognitif harus C1..C6", ErrInputSoal)
	}
	tag, err := NormalisasiTag(m.Tag)
	if err != nil {
		return butirTervalidasi{}, err
	}
	pembahasan := strings.TrimSpace(m.Pembahasan)
	if utf8.RuneCountInString(pembahasan) > MaksRunePembahasan {
		return butirTervalidasi{}, fmt.Errorf("%w: pembahasan maksimal %d karakter", ErrInputSoal, MaksRunePembahasan)
	}
	sumber := strings.TrimSpace(m.Sumber)
	if utf8.RuneCountInString(sumber) > MaksRuneSumber {
		return butirTervalidasi{}, fmt.Errorf("%w: sumber maksimal %d karakter", ErrInputSoal, MaksRuneSumber)
	}
	return butirTervalidasi{masukanTervalidasi: v, tag: tag, pembahasan: pembahasan, sumber: sumber}, nil
}

func staf(p auth.Pelaku) error {
	if p.Peran != auth.PeranAdmin && p.Peran != auth.PeranGuru {
		return akses.ErrTidakBerwenang
	}
	return nil
}

// syaratLihat membatasi baris bank_soal alias b ke milik pelaku, kecuali admin.
func syaratLihat(p auth.Pelaku) (string, []any) {
	if p.Peran == auth.PeranAdmin {
		return "TRUE", nil
	}
	return "b.pemilik_id = ?", []any{p.ID}
}

func escapeLike(s string) string {
	return strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(s)
}

func nullKosong(s string) sql.NullString { return sql.NullString{String: s, Valid: s != ""} }

func nullTingkat(t int) sql.NullInt64 { return sql.NullInt64{Int64: int64(t), Valid: t > 0} }

const kolomButir = `b.id, b.pemilik_id, p.nama, b.mapel_id, m.nama, COALESCE(b.tingkat, 0), COALESCE(b.level_kognitif, ''),
 COALESCE(b.pembahasan, ''), COALESCE(b.sumber, ''), b.tipe, b.pertanyaan, b.arah_teks, COALESCE(b.gambar, ''),
 b.opsi, b.kunci, CAST(b.bobot*100 AS UNSIGNED), b.diubah_pada,
 (SELECT COUNT(DISTINCT s.ujian_id) FROM soal s WHERE s.bank_soal_id = b.id)
 FROM bank_soal b JOIN pengguna p ON p.id = b.pemilik_id JOIN mapel m ON m.id = b.mapel_id`

type pemindai interface{ Scan(dest ...any) error }

func pindaiButir(r pemindai) (ButirBank, error) {
	var b ButirBank
	var opsi, kunci sql.NullString
	err := r.Scan(&b.ID, &b.PemilikID, &b.NamaPemilik, &b.MapelID, &b.NamaMapel, &b.Tingkat, &b.Level,
		&b.Pembahasan, &b.Sumber, &b.Tipe, &b.Pertanyaan, &b.ArahTeks, &b.Gambar,
		&opsi, &kunci, &b.BobotSeratus, &b.DiubahPada, &b.DipakaiUjian)
	if opsi.Valid {
		b.Opsi = json.RawMessage(opsi.String)
	}
	if kunci.Valid {
		b.Kunci = json.RawMessage(kunci.String)
	}
	b.Tag = []string{}
	return b, err
}

func (l *LayananBank) muatTag(ctx context.Context, butir []ButirBank) error {
	if len(butir) == 0 {
		return nil
	}
	tanda := strings.TrimSuffix(strings.Repeat("?,", len(butir)), ",")
	args := make([]any, len(butir))
	indeks := make(map[uint64]int, len(butir))
	for i, b := range butir {
		args[i] = b.ID
		indeks[b.ID] = i
	}
	rows, err := l.s.conn.QueryContext(ctx,
		`SELECT bank_soal_id, tag FROM bank_soal_tag WHERE bank_soal_id IN (`+tanda+`) ORDER BY tag`, args...)
	if err != nil {
		return fmt.Errorf("bank: baca tag: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id uint64
		var tag string
		if err := rows.Scan(&id, &tag); err != nil {
			return fmt.Errorf("bank: pindai tag: %w", err)
		}
		butir[indeks[id]].Tag = append(butir[indeks[id]].Tag, tag)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("bank: iterasi tag: %w", err)
	}
	return nil
}

// syaratSaring menyusun klausa WHERE (alias b) dari hak lihat pelaku dan saringan.
func syaratSaring(p auth.Pelaku, f SaringBank) (string, []any) {
	lihat, args := syaratLihat(p)
	where := ` WHERE ` + lihat
	if f.MapelID > 0 {
		where += ` AND b.mapel_id = ?`
		args = append(args, f.MapelID)
	}
	if f.Tingkat > 0 {
		where += ` AND (b.tingkat = ? OR b.tingkat IS NULL)`
		args = append(args, f.Tingkat)
	}
	if f.Tipe != "" {
		where += ` AND b.tipe = ?`
		args = append(args, string(f.Tipe))
	}
	if f.Level != "" {
		where += ` AND b.level_kognitif = ?`
		args = append(args, f.Level)
	}
	if tag := strings.ToLower(strings.Join(strings.Fields(f.Tag), " ")); tag != "" {
		where += ` AND EXISTS (SELECT 1 FROM bank_soal_tag t WHERE t.bank_soal_id = b.id AND t.tag = ?)`
		args = append(args, tag)
	}
	if cari := strings.TrimSpace(f.Cari); cari != "" {
		where += ` AND b.pertanyaan LIKE ? ESCAPE '!'`
		args = append(args, "%"+escapeLike(cari)+"%")
	}
	return where, args
}

// HitungPerTipe menghitung butir yang boleh dilihat pelaku per tipe soal, dengan
// saringan f selain Tipe, supaya rincian tetap utuh saat daftar disaring per tipe.
func (l *LayananBank) HitungPerTipe(ctx context.Context, p auth.Pelaku, f SaringBank) (map[Tipe]int, error) {
	if err := staf(p); err != nil {
		return nil, err
	}
	f.Tipe = ""
	where, args := syaratSaring(p, f)
	rows, err := l.s.conn.QueryContext(ctx, `SELECT b.tipe, COUNT(*) FROM bank_soal b`+where+` GROUP BY b.tipe`, args...)
	if err != nil {
		return nil, fmt.Errorf("bank: hitung per tipe: %w", err)
	}
	defer rows.Close()
	hasil := map[Tipe]int{}
	for rows.Next() {
		var t Tipe
		var n int
		if err := rows.Scan(&t, &n); err != nil {
			return nil, fmt.Errorf("bank: baca hitung per tipe: %w", err)
		}
		hasil[t] = n
	}
	return hasil, rows.Err()
}

// Daftar mengembalikan satu halaman butir yang boleh dilihat pelaku, terbaru dulu.
func (l *LayananBank) Daftar(ctx context.Context, p auth.Pelaku, f SaringBank) (HasilBank, error) {
	if err := staf(p); err != nil {
		return HasilBank{}, err
	}
	if f.Tipe != "" && !tipeSah(f.Tipe) || !LevelSah(f.Level) || f.Tingkat < 0 || f.Tingkat > MaksTingkat {
		return HasilBank{}, fmt.Errorf("%w: saringan tidak sah", ErrInputSoal)
	}
	ukuran := f.Ukuran
	if ukuran <= 0 || ukuran > 100 {
		ukuran = UkuranHalamanBank
	}
	halaman := f.Halaman
	if halaman < 1 {
		halaman = 1
	}

	where, args := syaratSaring(p, f)

	var hasil HasilBank
	if err := l.s.conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM bank_soal b`+where, args...).Scan(&hasil.Total); err != nil {
		return HasilBank{}, fmt.Errorf("bank: hitung bank soal: %w", err)
	}
	rows, err := l.s.conn.QueryContext(ctx,
		`SELECT `+kolomButir+where+` ORDER BY b.id DESC LIMIT ? OFFSET ?`,
		append(args, ukuran, (halaman-1)*ukuran)...)
	if err != nil {
		return HasilBank{}, fmt.Errorf("bank: daftar bank soal: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		b, err := pindaiButir(rows)
		if err != nil {
			return HasilBank{}, fmt.Errorf("bank: baca butir: %w", err)
		}
		hasil.Butir = append(hasil.Butir, b)
	}
	if err := rows.Err(); err != nil {
		return HasilBank{}, fmt.Errorf("bank: iterasi butir: %w", err)
	}
	if err := l.muatTag(ctx, hasil.Butir); err != nil {
		return HasilBank{}, err
	}
	return hasil, nil
}

// Ambil mengembalikan satu butir; butir milik guru lain dilaporkan tidak ada.
func (l *LayananBank) Ambil(ctx context.Context, p auth.Pelaku, id uint64) (ButirBank, error) {
	if err := staf(p); err != nil {
		return ButirBank{}, err
	}
	lihat, args := syaratLihat(p)
	b, err := pindaiButir(l.s.conn.QueryRowContext(ctx,
		`SELECT `+kolomButir+` WHERE b.id = ? AND `+lihat, append([]any{id}, args...)...))
	if errors.Is(err, sql.ErrNoRows) {
		return ButirBank{}, ErrButirTidakAda
	}
	if err != nil {
		return ButirBank{}, fmt.Errorf("bank: ambil butir: %w", err)
	}
	daftar := []ButirBank{b}
	if err := l.muatTag(ctx, daftar); err != nil {
		return ButirBank{}, err
	}
	return daftar[0], nil
}

// Tag mengembalikan tag yang dipakai butir yang boleh dilihat pelaku, urut abjad.
func (l *LayananBank) Tag(ctx context.Context, p auth.Pelaku) ([]string, error) {
	if err := staf(p); err != nil {
		return nil, err
	}
	lihat, args := syaratLihat(p)
	rows, err := l.s.conn.QueryContext(ctx,
		`SELECT DISTINCT t.tag FROM bank_soal_tag t JOIN bank_soal b ON b.id = t.bank_soal_id WHERE `+lihat+` ORDER BY t.tag LIMIT 500`, args...)
	if err != nil {
		return nil, fmt.Errorf("bank: daftar tag: %w", err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, fmt.Errorf("bank: pindai tag: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("bank: iterasi tag: %w", err)
	}
	return out, nil
}

// Mapel mengembalikan mapel yang boleh dipakai pelaku: admin semua, guru yang diampu.
func (l *LayananBank) Mapel(ctx context.Context, p auth.Pelaku) ([]PilihanMapel, error) {
	if err := staf(p); err != nil {
		return nil, err
	}
	q := `SELECT m.id, m.nama FROM mapel m ORDER BY m.nama`
	var args []any
	if p.Peran == auth.PeranGuru {
		q = `SELECT m.id, m.nama FROM mapel m JOIN guru_mapel gm ON gm.mapel_id = m.id WHERE gm.pengguna_id = ? ORDER BY m.nama`
		args = []any{p.ID}
	}
	rows, err := l.s.conn.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("bank: daftar mapel: %w", err)
	}
	defer rows.Close()
	out := []PilihanMapel{}
	for rows.Next() {
		var m PilihanMapel
		if err := rows.Scan(&m.ID, &m.Nama); err != nil {
			return nil, fmt.Errorf("bank: pindai mapel: %w", err)
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("bank: iterasi mapel: %w", err)
	}
	return out, nil
}

// Tingkat mengembalikan tingkat kelas yang ada di sekolah (dari tabel kelas), urut naik.
func (l *LayananBank) Tingkat(ctx context.Context) ([]int, error) {
	rows, err := l.s.conn.QueryContext(ctx, `SELECT DISTINCT tingkat FROM kelas WHERE tingkat BETWEEN 1 AND ? ORDER BY tingkat`, MaksTingkat)
	if err != nil {
		return nil, fmt.Errorf("bank: daftar tingkat: %w", err)
	}
	defer rows.Close()
	out := []int{}
	for rows.Next() {
		var t int
		if err := rows.Scan(&t); err != nil {
			return nil, fmt.Errorf("bank: pindai tingkat: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("bank: iterasi tingkat: %w", err)
	}
	return out, nil
}

func simpanTag(ctx context.Context, tx *sql.Tx, id uint64, tag []string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM bank_soal_tag WHERE bank_soal_id = ?`, id); err != nil {
		return fmt.Errorf("bank: hapus tag lama: %w", err)
	}
	for _, t := range tag {
		if _, err := tx.ExecContext(ctx, `INSERT INTO bank_soal_tag (bank_soal_id, tag) VALUES (?, ?)`, id, t); err != nil {
			return fmt.Errorf("bank: simpan tag: %w", err)
		}
	}
	return nil
}

func catatButir(ctx context.Context, tx *sql.Tx, pelakuID uint64, aksi audit.Aksi, id, mapelID uint64, tipe Tipe) error {
	if err := audit.Catat(ctx, tx, audit.Entri{
		PenggunaID: int64(pelakuID),
		Aksi:       aksi,
		Objek:      objekBankSoal,
		ObjekID:    int64(id),
		Detail:     map[string]any{"mapel_id": mapelID, "tipe": string(tipe)},
	}); err != nil {
		return fmt.Errorf("bank: catat audit %s: %w", aksi, err)
	}
	return nil
}

// Buat menambah butir milik pelaku. Guru wajib mengampu mapel butir.
func (l *LayananBank) Buat(ctx context.Context, p auth.Pelaku, m MasukanButir) (ButirBank, error) {
	if err := staf(p); err != nil {
		return ButirBank{}, err
	}
	v, err := validasiMasukanButir(m)
	if err != nil {
		return ButirBank{}, err
	}
	if err := l.s.akses.BolehKelolaMapel(ctx, p, m.MapelID); err != nil {
		return ButirBank{}, err
	}

	l.s.muGambar.Lock()
	defer l.s.muGambar.Unlock()
	var id uint64
	err = db.DalamTx(ctx, l.s.conn, func(tx *sql.Tx) error {
		// Kunci baris pengguna agar batas jumlah butir per pemilik tidak terlewati oleh simpan paralel.
		var kunci uint64
		if err := tx.QueryRowContext(ctx, `SELECT id FROM pengguna WHERE id = ? FOR UPDATE`, p.ID).Scan(&kunci); err != nil {
			return fmt.Errorf("bank: kunci pemilik: %w", err)
		}
		var jumlah int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM bank_soal WHERE pemilik_id = ?`, p.ID).Scan(&jumlah); err != nil {
			return fmt.Errorf("bank: hitung butir pemilik: %w", err)
		}
		if jumlah >= MaksButirPerPemilik {
			return fmt.Errorf("%w: maksimal %d butir bank per pengguna", ErrInputSoal, MaksButirPerPemilik)
		}
		res, err := tx.ExecContext(ctx,
			`INSERT INTO bank_soal (pemilik_id, mapel_id, tingkat, tipe, pertanyaan, arah_teks, gambar, opsi, kunci, bobot, level_kognitif, pembahasan, sumber)
			 VALUES (?, ?, ?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?, ?, ?)`,
			p.ID, m.MapelID, nullTingkat(m.Tingkat), string(m.Tipe), v.pertanyaan, v.arahTeks, m.Gambar, v.opsiDB, v.kunciDB,
			formatBobot(v.bobot), nullKosong(m.Level), nullKosong(v.pembahasan), nullKosong(v.sumber))
		if err != nil {
			return fmt.Errorf("bank: simpan butir: %w", err)
		}
		baru, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("bank: id butir baru: %w", err)
		}
		id = uint64(baru)
		if err := simpanTag(ctx, tx, id, v.tag); err != nil {
			return err
		}
		return catatButir(ctx, tx, p.ID, audit.AksiBankSoalBuat, id, m.MapelID, m.Tipe)
	})
	if err != nil {
		return ButirBank{}, err
	}
	return l.Ambil(ctx, p, id)
}

// kunciButir mengunci baris butir yang boleh dikelola pelaku; milik guru lain dilaporkan tidak ada.
func kunciButir(ctx context.Context, tx *sql.Tx, p auth.Pelaku, id uint64) (pemilik, mapel uint64, tipe Tipe, gambar string, err error) {
	err = tx.QueryRowContext(ctx,
		`SELECT pemilik_id, mapel_id, tipe, COALESCE(gambar, '') FROM bank_soal WHERE id = ? FOR UPDATE`, id,
	).Scan(&pemilik, &mapel, &tipe, &gambar)
	if errors.Is(err, sql.ErrNoRows) || err == nil && p.Peran != auth.PeranAdmin && pemilik != p.ID {
		return 0, 0, "", "", ErrButirTidakAda
	}
	if err != nil {
		return 0, 0, "", "", fmt.Errorf("bank: kunci butir: %w", err)
	}
	return pemilik, mapel, tipe, gambar, nil
}

// Ubah mengganti isi dan data butir. Memindah ke mapel lain butuh hak atas mapel tujuan.
// Soal ujian yang pernah diambil dari butir ini tidak berubah (salinan beku, G-114).
func (l *LayananBank) Ubah(ctx context.Context, p auth.Pelaku, id uint64, m MasukanButir) (ButirBank, error) {
	if err := staf(p); err != nil {
		return ButirBank{}, err
	}
	v, err := validasiMasukanButir(m)
	if err != nil {
		return ButirBank{}, err
	}

	l.s.muGambar.Lock()
	defer l.s.muGambar.Unlock()
	var berkasDihapus string
	err = db.DalamTx(ctx, l.s.conn, func(tx *sql.Tx) error {
		_, mapelLama, _, gambarLama, err := kunciButir(ctx, tx, p, id)
		if err != nil {
			return err
		}
		if m.MapelID != mapelLama {
			if err := l.s.akses.BolehKelolaMapel(ctx, p, m.MapelID); err != nil {
				return err
			}
		}
		gambarBaru := gambarLama
		if m.Gambar != "" || m.HapusGambar {
			gambarBaru = m.Gambar
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE bank_soal SET mapel_id = ?, tingkat = ?, tipe = ?, pertanyaan = ?, arah_teks = ?, gambar = NULLIF(?, ''),
			 opsi = ?, kunci = ?, bobot = ?, level_kognitif = ?, pembahasan = ?, sumber = ? WHERE id = ?`,
			m.MapelID, nullTingkat(m.Tingkat), string(m.Tipe), v.pertanyaan, v.arahTeks, gambarBaru, v.opsiDB, v.kunciDB,
			formatBobot(v.bobot), nullKosong(m.Level), nullKosong(v.pembahasan), nullKosong(v.sumber), id,
		); err != nil {
			return fmt.Errorf("bank: ubah butir: %w", err)
		}
		if err := simpanTag(ctx, tx, id, v.tag); err != nil {
			return err
		}
		if err := catatButir(ctx, tx, p.ID, audit.AksiBankSoalUbah, id, m.MapelID, m.Tipe); err != nil {
			return err
		}
		if gambarLama != gambarBaru {
			berkasDihapus, err = l.s.gambarTanpaRujukan(ctx, tx, gambarLama)
		}
		return err
	})
	if err != nil {
		return ButirBank{}, err
	}
	l.s.hapusGambarSesudahCommit(ctx, berkasDihapus)
	return l.Ambil(ctx, p, id)
}

// Hapus menghapus butir. Soal ujian yang berasal darinya tetap ada (bank_soal_id menjadi NULL).
func (l *LayananBank) Hapus(ctx context.Context, p auth.Pelaku, id uint64) error {
	if err := staf(p); err != nil {
		return err
	}
	l.s.muGambar.Lock()
	defer l.s.muGambar.Unlock()
	var berkasDihapus string
	err := db.DalamTx(ctx, l.s.conn, func(tx *sql.Tx) error {
		_, mapel, tipe, nama, err := kunciButir(ctx, tx, p, id)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM bank_soal WHERE id = ?`, id); err != nil {
			return fmt.Errorf("bank: hapus butir: %w", err)
		}
		if err := catatButir(ctx, tx, p.ID, audit.AksiBankSoalHapus, id, mapel, tipe); err != nil {
			return err
		}
		berkasDihapus, err = l.s.gambarTanpaRujukan(ctx, tx, nama)
		return err
	})
	if err != nil {
		return err
	}
	l.s.hapusGambarSesudahCommit(ctx, berkasDihapus)
	return nil
}

func tipeSah(t Tipe) bool {
	switch t {
	case TipePG, TipeMenjodohkan, TipeEssayKertas, TipeBenarSalah, TipeEssayKetik:
		return true
	}
	return false
}
