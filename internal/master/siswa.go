package master

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"cbt-go/internal/audit"
	"cbt-go/internal/db"
	"cbt-go/internal/galat"
	"cbt-go/internal/peserta"
)

var (
	ErrSiswaTidakAda  = fmt.Errorf("master: siswa tidak ada: %w", galat.ErrTidakDitemukan)       // 404
	ErrNISDipakai     = fmt.Errorf("master: NIS sudah dipakai: %w", galat.ErrKonflik)            // 409
	ErrSiswaPunyaSesi = fmt.Errorf("master: siswa sudah punya sesi ujian: %w", galat.ErrKonflik) // 409
	ErrInputSiswa     = fmt.Errorf("master: input siswa tidak sah: %w", galat.ErrTidakValid)     // 400
)

const (
	MaksRuneNamaSiswa = 150
	UkuranHalaman     = 50
	MaksRuneCari      = 100
	kodeFKTidakAda    = 1452 // ER_NO_REFERENCED_ROW_2
	objekSiswa        = "siswa"
)

var (
	polaNIS = regexp.MustCompile(`^[0-9A-Za-z./-]{1,32}$`) // setelah TrimSpace
)

// NISSah melaporkan apakah NIS (sesudah TrimSpace) cocok polaNIS.
func NISSah(nis string) bool {
	return polaNIS.MatchString(strings.TrimSpace(nis))
}

// Siswa adalah baris tabel siswa beserta nama kelasnya.
type Siswa struct {
	ID           uint64
	NIS          string
	NomorPeserta string
	Nama         string
	JenisKelamin string // "", "L", atau "P"
	KelasID      uint64
	NamaKelas    string // diisi DaftarSiswa/AmbilSiswa lewat JOIN
	Aktif        bool
	Lulus        bool
}

// MasukanSiswa adalah isian BuatSiswa dan UbahSiswa.
type MasukanSiswa struct {
	NIS          string
	NomorPeserta *string // nil pada ubah mempertahankan isian lama; string kosong menghapus
	Nama         string  // TrimSpace, 1..150 rune
	JenisKelamin string  // "", "L", "P" (atau "Laki-laki"/"Perempuan" dinormalisasi)
	KelasID      uint64  // kelas wajib ada -> selain itu ErrInputSiswa
}

// FilterSiswa mengatur filter dan paginasi DaftarSiswa.
type FilterSiswa struct {
	KelasID uint64 // 0 = semua
	Cari    string // TrimSpace, maks 100 rune; cocok sebagian nama ATAU NIS
	Halaman int    // mulai 1; < 1 dianggap 1
	Status  string // "" = semua, StatusSiswaAktif, StatusSiswaNonaktif (belum lulus), StatusSiswaLulus
	Urut    string // "" = kelas; selain itu kunci urutanSiswa
	Turun   bool
	// TanpaNomor hanya menampilkan siswa yang nomor pesertanya kosong (MS-10).
	TanpaNomor bool
}

// Nilai FilterSiswa.Status.
const (
	StatusSiswaAktif    = "aktif"
	StatusSiswaNonaktif = "nonaktif"
	StatusSiswaLulus    = "lulus"
)

var syaratStatusSiswa = map[string]string{
	StatusSiswaAktif:    `s.aktif`,
	StatusSiswaNonaktif: `(NOT s.aktif AND s.lulus_pada IS NULL)`,
	StatusSiswaLulus:    `s.lulus_pada IS NOT NULL`,
}

// urutanSiswa adalah peta tertutup kunci urut ke kolom; arah hanya berlaku untuk kolom ini.
var urutanSiswa = map[string][]string{
	"":       {"k.tingkat", "k.nama"},
	"nis":    {"s.nomor_peserta"},
	"nama":   {"s.nama"},
	"status": {"(s.lulus_pada IS NOT NULL)", "(NOT s.aktif)"},
}

// urutSiswaSQL menyusun ORDER BY dari peta tertutup; seri dipecah kelas, nama, lalu id.
func urutSiswaSQL(kunci string, turun bool) (string, bool) {
	kolom, ada := urutanSiswa[kunci]
	if !ada {
		return "", false
	}
	arah := ""
	if turun {
		arah = " DESC"
	}
	return strings.Join(kolom, arah+", ") + arah + ", k.tingkat, k.nama, s.nama, s.id", true
}

// HalamanSiswa berisi daftar siswa satu halaman dan total seluruh baris sesuai filter.
type HalamanSiswa struct {
	Siswa []Siswa
	Total int // jumlah seluruh baris sesuai filter
	// TanpaNomor adalah jumlah siswa aktif tanpa nomor peserta di seluruh sekolah, tidak
	// ikut filter; siswa ini tidak bisa login ujian (MS-10).
	TanpaNomor int
}

// NomorPesertaSah menerima isian kosong atau pengenal teks dengan pola yang sama seperti NIS.
func NomorPesertaSah(nomor string) bool {
	return strings.TrimSpace(nomor) == "" || NISSah(nomor)
}

// NormalisasiJenisKelamin mengubah masukan jenis kelamin menjadi "", "L", atau "P".
func NormalisasiJenisKelamin(jk string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(jk)) {
	case "":
		return "", true
	case "l", "laki-laki", "laki":
		return "L", true
	case "p", "perempuan":
		return "P", true
	default:
		return "", false
	}
}

func normalisasiSiswa(m MasukanSiswa) (nis, nama, jk string, err error) {
	if m.NomorPeserta != nil && !NomorPesertaSah(*m.NomorPeserta) {
		return "", "", "", fmt.Errorf("%w: nomor peserta tidak sah", ErrInputSiswa)
	}
	nis = strings.TrimSpace(m.NIS)
	if !polaNIS.MatchString(nis) && !(nis == "" && m.NomorPeserta != nil && NISSah(*m.NomorPeserta)) {
		return "", "", "", fmt.Errorf("%w: NIS harus 1..32 karakter A-Z, 0-9, ., /, atau -", ErrInputSiswa)
	}
	nama = strings.TrimSpace(m.Nama)
	if n := utf8.RuneCountInString(nama); n < 1 || n > MaksRuneNamaSiswa {
		return "", "", "", fmt.Errorf("%w: nama siswa harus 1..%d karakter", ErrInputSiswa, MaksRuneNamaSiswa)
	}
	var jkSah bool
	jk, jkSah = NormalisasiJenisKelamin(m.JenisKelamin)
	if !jkSah {
		return "", "", "", fmt.Errorf("%w: jenis kelamin harus L atau P", ErrInputSiswa)
	}
	if m.KelasID == 0 {
		return "", "", "", fmt.Errorf("%w: kelas wajib dipilih", ErrInputSiswa)
	}
	return nis, nama, jk, nil
}

func kunciSiswa(ctx context.Context, tx *sql.Tx, id uint64) (Siswa, error) {
	var s Siswa
	err := tx.QueryRowContext(ctx,
		`SELECT id, nis, nomor_peserta, nama, jenis_kelamin, kelas_id, aktif, lulus_pada IS NOT NULL FROM siswa WHERE id = ? FOR UPDATE`, id,
	).Scan(&s.ID, &s.NIS, &s.NomorPeserta, &s.Nama, &s.JenisKelamin, &s.KelasID, &s.Aktif, &s.Lulus)
	if errors.Is(err, sql.ErrNoRows) {
		return Siswa{}, ErrSiswaTidakAda
	}
	if err != nil {
		return Siswa{}, fmt.Errorf("master: kunci siswa: %w", err)
	}
	return s, nil
}

func catatSiswa(ctx context.Context, tx *sql.Tx, pelakuID uint64, aksi audit.Aksi, siswaID uint64, detail map[string]any) error {
	if err := audit.Catat(ctx, tx, audit.Entri{
		PenggunaID: int64(pelakuID),
		Aksi:       aksi,
		Objek:      objekSiswa,
		ObjekID:    int64(siswaID),
		Detail:     detail,
	}); err != nil {
		return fmt.Errorf("master: catat audit %s: %w", aksi, err)
	}
	return nil
}

// BuatSiswa membuat siswa baru. Siswa masuk ujian dengan NIS + PIN mapel (pin_mapel), bukan PIN sendiri.
func (l *Layanan) BuatSiswa(ctx context.Context, pelakuID uint64, m MasukanSiswa) (Siswa, error) {
	nis, nama, jk, err := normalisasiSiswa(m)
	if err != nil {
		return Siswa{}, err
	}

	nomor := ""
	if m.NomorPeserta != nil {
		nomor = strings.TrimSpace(*m.NomorPeserta)
	}
	if nis == "" {
		nis = rand.Text()
	}
	var s Siswa
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var namaKelas string
		err := tx.QueryRowContext(ctx, `SELECT nama FROM kelas WHERE id = ? FOR SHARE`, m.KelasID).Scan(&namaKelas)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: kelas tidak ditemukan", ErrInputSiswa)
		}
		if err != nil {
			return fmt.Errorf("master: cek kelas siswa: %w", err)
		}

		if err := peserta.BekukanKelas(ctx, tx, []uint64{m.KelasID}); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx,
			`INSERT INTO siswa (nis, nomor_peserta, nama, jenis_kelamin, kelas_id, aktif) VALUES (?, ?, ?, ?, ?, TRUE)`,
			nis, nomor, nama, jk, m.KelasID,
		)
		switch nomorMySQL(err) {
		case kodeDuplikat:
			return ErrNISDipakai
		case kodeFKTidakAda:
			return fmt.Errorf("%w: kelas tidak ditemukan", ErrInputSiswa)
		}
		if err != nil {
			return fmt.Errorf("master: simpan siswa: %w", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("master: id siswa: %w", err)
		}

		s = Siswa{
			ID:           uint64(id),
			NIS:          nis,
			NomorPeserta: nomor,
			Nama:         nama,
			JenisKelamin: jk,
			KelasID:      m.KelasID,
			NamaKelas:    namaKelas,
			Aktif:        true,
		}
		return catatSiswa(ctx, tx, pelakuID, audit.AksiSiswaBuat, s.ID, map[string]any{
			"nis":           nis,
			"nomor_peserta": nomor,
			"nama":          nama,
			"jenis_kelamin": jk,
			"kelas_id":      m.KelasID,
		})
	})
	if err != nil {
		return Siswa{}, err
	}
	return s, nil
}

// UbahSiswa mengubah NIS, nama, kelas, dan status aktif siswa. Menonaktifkan ditolak selama siswa
// masih ujian dan mencabut sesi login, sama dengan aksi massal (G-137).
func (l *Layanan) UbahSiswa(ctx context.Context, pelakuID, id uint64, m MasukanSiswa, aktif bool) (Siswa, error) {
	nis, nama, jk, err := normalisasiSiswa(m)
	if err != nil {
		return Siswa{}, err
	}

	var hasil Siswa
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		lama, err := kunciSiswa(ctx, tx, id)
		if err != nil {
			return err
		}
		if m.NIS == "" {
			nis = lama.NIS
		}
		nomor := lama.NomorPeserta
		if m.NomorPeserta != nil {
			nomor = strings.TrimSpace(*m.NomorPeserta)
		}
		if lama.Lulus && (aktif || m.KelasID != lama.KelasID) {
			return ErrSiswaSudahLulus
		}
		dinonaktifkan := lama.Aktif && !aktif
		if dinonaktifkan {
			if err := tolakSedangUjian(ctx, tx, []any{id}); err != nil {
				return err
			}
		}

		var namaKelas string
		err = tx.QueryRowContext(ctx, `SELECT nama FROM kelas WHERE id = ? FOR SHARE`, m.KelasID).Scan(&namaKelas)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: kelas tidak ditemukan", ErrInputSiswa)
		}
		if err != nil {
			return fmt.Errorf("master: cek kelas siswa: %w", err)
		}

		if lama.KelasID != m.KelasID || lama.Aktif != aktif {
			if err := peserta.BekukanKelas(ctx, tx, []uint64{lama.KelasID, m.KelasID}); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx,
			`UPDATE siswa SET nis = ?, nomor_peserta = ?, nama = ?, jenis_kelamin = ?, kelas_id = ?, aktif = ? WHERE id = ?`,
			nis, nomor, nama, jk, m.KelasID, aktif, id,
		)
		switch nomorMySQL(err) {
		case kodeDuplikat:
			return ErrNISDipakai
		case kodeFKTidakAda:
			return fmt.Errorf("%w: kelas tidak ditemukan", ErrInputSiswa)
		}
		if err != nil {
			return fmt.Errorf("master: ubah siswa: %w", err)
		}
		if dinonaktifkan {
			if err := cabutLoginSiswa(ctx, tx, []any{id}); err != nil {
				return err
			}
		}

		hasil = Siswa{
			ID:           id,
			NIS:          nis,
			NomorPeserta: nomor,
			Nama:         nama,
			JenisKelamin: jk,
			KelasID:      m.KelasID,
			NamaKelas:    namaKelas,
			Aktif:        aktif,
			Lulus:        lama.Lulus,
		}
		return catatSiswa(ctx, tx, pelakuID, audit.AksiSiswaUbah, id, map[string]any{
			"nis":           nis,
			"nomor_peserta": nomor,
			"nama":          nama,
			"jenis_kelamin": jk,
			"kelas_id":      m.KelasID,
			"aktif":         aktif,
		})
	})
	if err != nil {
		return Siswa{}, err
	}
	return hasil, nil
}

// HapusSiswa menghapus siswa bila belum memiliki baris sesi_ujian apa pun.
func (l *Layanan) HapusSiswa(ctx context.Context, pelakuID, id uint64) error {
	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		s, err := kunciSiswa(ctx, tx, id)
		if err != nil {
			return err
		}

		if s.Lulus {
			return ErrSiswaSudahLulus
		}
		var punyaSesi bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS(SELECT 1 FROM sesi_ujian WHERE siswa_id = ?)`, id,
		).Scan(&punyaSesi); err != nil {
			return fmt.Errorf("master: cek sesi siswa: %w", err)
		}
		if punyaSesi {
			return ErrSiswaPunyaSesi
		}

		_, err = tx.ExecContext(ctx, `DELETE FROM siswa WHERE id = ?`, id)
		if nomorMySQL(err) == kodeFKDirujuk {
			return ErrSiswaPunyaSesi
		}
		if err != nil {
			return fmt.Errorf("master: hapus siswa: %w", err)
		}
		return catatSiswa(ctx, tx, pelakuID, audit.AksiSiswaHapus, id, map[string]any{
			"nis":  s.NIS,
			"nama": s.Nama,
		})
	})
}

// AmbilSiswa mengembalikan satu siswa beserta nama kelasnya; tidak ada -> ErrSiswaTidakAda.
func (l *Layanan) AmbilSiswa(ctx context.Context, id uint64) (Siswa, error) {
	var s Siswa
	err := l.conn.QueryRowContext(ctx,
		`SELECT s.id, s.nis, s.nomor_peserta, s.nama, s.jenis_kelamin, s.kelas_id, k.nama, s.aktif, s.lulus_pada IS NOT NULL
		 FROM siswa s
		 JOIN kelas k ON k.id = s.kelas_id
		 WHERE s.id = ?`,
		id,
	).Scan(&s.ID, &s.NIS, &s.NomorPeserta, &s.Nama, &s.JenisKelamin, &s.KelasID, &s.NamaKelas, &s.Aktif, &s.Lulus)
	if errors.Is(err, sql.ErrNoRows) {
		return Siswa{}, ErrSiswaTidakAda
	}
	if err != nil {
		return Siswa{}, fmt.Errorf("master: ambil siswa: %w", err)
	}
	return s, nil
}

var escaperLike = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// DaftarSiswa mengembalikan satu halaman daftar siswa sesuai filter (maksimal dua query: COUNT + SELECT).
func (l *Layanan) DaftarSiswa(ctx context.Context, f FilterSiswa) (HalamanSiswa, error) {
	halaman := f.Halaman
	if halaman < 1 {
		halaman = 1
	}
	cari := strings.TrimSpace(f.Cari)
	if utf8.RuneCountInString(cari) > MaksRuneCari {
		return HalamanSiswa{}, fmt.Errorf("%w: kata kunci pencarian maksimal %d karakter", ErrInputSiswa, MaksRuneCari)
	}

	var klausa []string
	var args []any
	if f.KelasID > 0 {
		klausa = append(klausa, `s.kelas_id = ?`)
		args = append(args, f.KelasID)
	}
	if cari != "" {
		pola := "%" + escaperLike.Replace(cari) + "%"
		klausa = append(klausa, `(s.nama LIKE ? ESCAPE '\\' OR s.nomor_peserta LIKE ? ESCAPE '\\')`)
		args = append(args, pola, pola)
	}

	if f.Status != "" {
		syarat, ada := syaratStatusSiswa[f.Status]
		if !ada {
			return HalamanSiswa{}, fmt.Errorf("%w: status tidak dikenal", ErrInputSiswa)
		}
		klausa = append(klausa, syarat)
	}
	if f.TanpaNomor {
		klausa = append(klausa, sqlTanpaNomor("s"))
	}
	urutSQL, ada := urutSiswaSQL(f.Urut, f.Turun)
	if !ada {
		return HalamanSiswa{}, fmt.Errorf("%w: kolom urut tidak dikenal", ErrInputSiswa)
	}

	whereSQL := ""
	if len(klausa) > 0 {
		whereSQL = " WHERE " + strings.Join(klausa, " AND ")
	}

	var total, tanpaNomor int
	if err := l.conn.QueryRowContext(ctx,
		`SELECT COUNT(*), (SELECT COUNT(*) FROM siswa t WHERE t.aktif AND `+sqlTanpaNomor("t")+`) FROM siswa s`+whereSQL,
		args...,
	).Scan(&total, &tanpaNomor); err != nil {
		return HalamanSiswa{}, fmt.Errorf("master: hitung siswa: %w", err)
	}

	offset := (halaman - 1) * UkuranHalaman
	argsSelect := append(append([]any(nil), args...), UkuranHalaman, offset)
	rows, err := l.conn.QueryContext(ctx,
		`SELECT s.id, s.nis, s.nomor_peserta, s.nama, s.jenis_kelamin, s.kelas_id, k.nama, s.aktif, s.lulus_pada IS NOT NULL
		 FROM siswa s
		 JOIN kelas k ON k.id = s.kelas_id`+whereSQL+`
		 ORDER BY `+urutSQL+`
		 LIMIT ? OFFSET ?`,
		argsSelect...,
	)
	if err != nil {
		return HalamanSiswa{}, fmt.Errorf("master: daftar siswa: %w", err)
	}
	defer rows.Close()

	var daftar []Siswa
	for rows.Next() {
		var s Siswa
		if err := rows.Scan(&s.ID, &s.NIS, &s.NomorPeserta, &s.Nama, &s.JenisKelamin, &s.KelasID, &s.NamaKelas, &s.Aktif, &s.Lulus); err != nil {
			return HalamanSiswa{}, fmt.Errorf("master: baca siswa: %w", err)
		}
		daftar = append(daftar, s)
	}
	if err := rows.Err(); err != nil {
		return HalamanSiswa{}, fmt.Errorf("master: daftar siswa: %w", err)
	}
	return HalamanSiswa{Siswa: daftar, Total: total, TanpaNomor: tanpaNomor}, nil
}

// sqlTanpaNomor adalah syarat "nomor peserta kosong" untuk alias tabel siswa; sama dengan
// login siswa yang mencari NULLIF(nomor_peserta, ”) (MS-10).
func sqlTanpaNomor(alias string) string {
	return alias + `.nomor_peserta = ''`
}
