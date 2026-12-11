package master

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"unicode/utf8"

	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/db"
	"cbt-go/internal/galat"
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
	polaPIN = regexp.MustCompile(`^[0-9]{6}$`)
)

// NISSah melaporkan apakah NIS (sesudah TrimSpace) cocok polaNIS.
func NISSah(nis string) bool {
	return polaNIS.MatchString(strings.TrimSpace(nis))
}

// PINSah melaporkan apakah PIN cocok polaPIN (6 angka).
func PINSah(pin string) bool {
	return polaPIN.MatchString(pin)
}

// Siswa adalah baris tabel siswa beserta nama kelasnya.
type Siswa struct {
	ID        uint64
	NIS       string
	Nama      string
	KelasID   uint64
	NamaKelas string // diisi DaftarSiswa/AmbilSiswa lewat JOIN
	Aktif     bool
	Lulus     bool
}

// MasukanSiswa adalah isian BuatSiswa dan UbahSiswa.
type MasukanSiswa struct {
	NIS     string
	Nama    string // TrimSpace, 1..150 rune
	KelasID uint64 // kelas wajib ada -> selain itu ErrInputSiswa
	PIN     string // "" -> dibangkitkan; selain itu wajib ^[0-9]{6}$
}

// FilterSiswa mengatur filter dan paginasi DaftarSiswa.
type FilterSiswa struct {
	KelasID uint64 // 0 = semua
	Cari    string // TrimSpace, maks 100 rune; cocok sebagian nama ATAU NIS
	Halaman int    // mulai 1; < 1 dianggap 1
}

// HalamanSiswa berisi daftar siswa satu halaman dan total seluruh baris sesuai filter.
type HalamanSiswa struct {
	Siswa []Siswa
	Total int // jumlah seluruh baris sesuai filter
}

func normalisasiSiswa(m MasukanSiswa) (nis, nama string, err error) {
	nis = strings.TrimSpace(m.NIS)
	if !polaNIS.MatchString(nis) {
		return "", "", fmt.Errorf("%w: NIS harus 1..32 karakter A-Z, 0-9, ., /, atau -", ErrInputSiswa)
	}
	nama = strings.TrimSpace(m.Nama)
	if n := utf8.RuneCountInString(nama); n < 1 || n > MaksRuneNamaSiswa {
		return "", "", fmt.Errorf("%w: nama siswa harus 1..%d karakter", ErrInputSiswa, MaksRuneNamaSiswa)
	}
	if m.KelasID == 0 {
		return "", "", fmt.Errorf("%w: kelas wajib dipilih", ErrInputSiswa)
	}
	return nis, nama, nil
}

func bangkitkanPIN() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", fmt.Errorf("master: bangkitkan PIN: %w", err)
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func kunciSiswa(ctx context.Context, tx *sql.Tx, id uint64) (Siswa, error) {
	var s Siswa
	err := tx.QueryRowContext(ctx,
		`SELECT id, nis, nama, kelas_id, aktif, lulus_pada IS NOT NULL FROM siswa WHERE id = ? FOR UPDATE`, id,
	).Scan(&s.ID, &s.NIS, &s.Nama, &s.KelasID, &s.Aktif, &s.Lulus)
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

// BuatSiswa membuat siswa baru, menghitung hash PIN di luar transaksi, dan mengembalikan PIN mentah sekali.
func (l *Layanan) BuatSiswa(ctx context.Context, pelakuID uint64, m MasukanSiswa) (Siswa, string, error) {
	nis, nama, err := normalisasiSiswa(m)
	if err != nil {
		return Siswa{}, "", err
	}

	pin := m.PIN
	if pin == "" {
		pin, err = bangkitkanPIN()
		if err != nil {
			return Siswa{}, "", err
		}
	} else if !polaPIN.MatchString(pin) {
		return Siswa{}, "", fmt.Errorf("%w: PIN harus 6 digit angka", ErrInputSiswa)
	}

	// Hash dihitung sebelum membuka transaksi agar argon2 tidak menahan kunci DB.
	pinHash, err := auth.Hash(pin)
	if err != nil {
		return Siswa{}, "", fmt.Errorf("master: hash PIN siswa: %w", err)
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

		res, err := tx.ExecContext(ctx,
			`INSERT INTO siswa (nis, nama, kelas_id, pin_hash, aktif) VALUES (?, ?, ?, ?, TRUE)`,
			nis, nama, m.KelasID, pinHash,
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
			ID:        uint64(id),
			NIS:       nis,
			Nama:      nama,
			KelasID:   m.KelasID,
			NamaKelas: namaKelas,
			Aktif:     true,
		}
		return catatSiswa(ctx, tx, pelakuID, audit.AksiSiswaBuat, s.ID, map[string]any{
			"nis":      nis,
			"nama":     nama,
			"kelas_id": m.KelasID,
		})
	})
	if err != nil {
		return Siswa{}, "", err
	}
	return s, pin, nil
}

// UbahSiswa mengubah NIS, nama, kelas, dan status aktif siswa; PIN tidak berubah.
func (l *Layanan) UbahSiswa(ctx context.Context, pelakuID, id uint64, m MasukanSiswa, aktif bool) (Siswa, error) {
	nis, nama, err := normalisasiSiswa(m)
	if err != nil {
		return Siswa{}, err
	}

	var hasil Siswa
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		lama, err := kunciSiswa(ctx, tx, id)
		if err != nil {
			return err
		}
		if lama.Lulus && (aktif || m.KelasID != lama.KelasID) {
			return ErrSiswaSudahLulus
		}

		var namaKelas string
		err = tx.QueryRowContext(ctx, `SELECT nama FROM kelas WHERE id = ? FOR SHARE`, m.KelasID).Scan(&namaKelas)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: kelas tidak ditemukan", ErrInputSiswa)
		}
		if err != nil {
			return fmt.Errorf("master: cek kelas siswa: %w", err)
		}

		_, err = tx.ExecContext(ctx,
			`UPDATE siswa SET nis = ?, nama = ?, kelas_id = ?, aktif = ? WHERE id = ?`,
			nis, nama, m.KelasID, aktif, id,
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

		hasil = Siswa{
			ID:        id,
			NIS:       nis,
			Nama:      nama,
			KelasID:   m.KelasID,
			NamaKelas: namaKelas,
			Aktif:     aktif,
			Lulus:     lama.Lulus,
		}
		return catatSiswa(ctx, tx, pelakuID, audit.AksiSiswaUbah, id, map[string]any{
			"nis":      nis,
			"nama":     nama,
			"kelas_id": m.KelasID,
			"aktif":    aktif,
		})
	})
	if err != nil {
		return Siswa{}, err
	}
	return hasil, nil
}

// ResetPIN membangkitkan PIN baru, memperbarui hash, menghapus sesi_login siswa, dan mengembalikan PIN baru sekali.
func (l *Layanan) ResetPIN(ctx context.Context, pelakuID, id uint64) (string, error) {
	pinBaru, err := bangkitkanPIN()
	if err != nil {
		return "", err
	}
	// Hash dihitung sebelum membuka transaksi agar argon2 tidak menahan kunci DB.
	pinHash, err := auth.Hash(pinBaru)
	if err != nil {
		return "", fmt.Errorf("master: hash reset PIN: %w", err)
	}

	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		if _, err := kunciSiswa(ctx, tx, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE siswa SET pin_hash = ? WHERE id = ?`, pinHash, id); err != nil {
			return fmt.Errorf("master: simpan reset PIN: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM sesi_login WHERE siswa_id = ?`, id); err != nil {
			return fmt.Errorf("master: hapus sesi login siswa: %w", err)
		}
		return catatSiswa(ctx, tx, pelakuID, audit.AksiSiswaResetPIN, id, nil)
	})
	if err != nil {
		return "", err
	}
	return pinBaru, nil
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
		`SELECT s.id, s.nis, s.nama, s.kelas_id, k.nama, s.aktif, s.lulus_pada IS NOT NULL
		 FROM siswa s
		 JOIN kelas k ON k.id = s.kelas_id
		 WHERE s.id = ?`,
		id,
	).Scan(&s.ID, &s.NIS, &s.Nama, &s.KelasID, &s.NamaKelas, &s.Aktif, &s.Lulus)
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
		klausa = append(klausa, `(s.nama LIKE ? ESCAPE '\\' OR s.nis LIKE ? ESCAPE '\\')`)
		args = append(args, pola, pola)
	}

	whereSQL := ""
	if len(klausa) > 0 {
		whereSQL = " WHERE " + strings.Join(klausa, " AND ")
	}

	var total int
	if err := l.conn.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM siswa s`+whereSQL,
		args...,
	).Scan(&total); err != nil {
		return HalamanSiswa{}, fmt.Errorf("master: hitung siswa: %w", err)
	}

	offset := (halaman - 1) * UkuranHalaman
	argsSelect := append(append([]any(nil), args...), UkuranHalaman, offset)
	rows, err := l.conn.QueryContext(ctx,
		`SELECT s.id, s.nis, s.nama, s.kelas_id, k.nama, s.aktif, s.lulus_pada IS NOT NULL
		 FROM siswa s
		 JOIN kelas k ON k.id = s.kelas_id`+whereSQL+`
		 ORDER BY k.tingkat, k.nama, s.nama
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
		if err := rows.Scan(&s.ID, &s.NIS, &s.Nama, &s.KelasID, &s.NamaKelas, &s.Aktif, &s.Lulus); err != nil {
			return HalamanSiswa{}, fmt.Errorf("master: baca siswa: %w", err)
		}
		daftar = append(daftar, s)
	}
	if err := rows.Err(); err != nil {
		return HalamanSiswa{}, fmt.Errorf("master: daftar siswa: %w", err)
	}
	return HalamanSiswa{Siswa: daftar, Total: total}, nil
}
