// Package master memegang data induk sekolah: mapel dan penugasan guru↔mapel (MS-08a).
// Handler HTTP dan halaman ada di MS-08b.
package master

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/go-sql-driver/mysql"

	"cbt-go/internal/audit"
	"cbt-go/internal/db"
	"cbt-go/internal/galat"
)

var (
	ErrMapelTidakAda    = fmt.Errorf("master: mapel tidak ada: %w", galat.ErrTidakDitemukan)   // 404
	ErrKodeMapelDipakai = fmt.Errorf("master: kode mapel sudah dipakai: %w", galat.ErrKonflik) // 409
	ErrMapelDipakai     = fmt.Errorf("master: mapel masih dipakai: %w", galat.ErrKonflik)      // 409
	// ErrMapelPunyaBankSoal: tidak dipakai ujian, tetapi masih punya butir bank soal (G-137).
	ErrMapelPunyaBankSoal = fmt.Errorf("master: mapel masih punya bank soal: %w", ErrMapelDipakai)
	ErrInputMapel         = fmt.Errorf("master: input mapel tidak sah: %w", galat.ErrTidakValid)     // 400
	ErrKKMTidakSah        = fmt.Errorf("master: KKM harus 0..100: %w", galat.ErrTidakValid)          // 400
	ErrBukanGuru          = fmt.Errorf("master: pengguna bukan guru aktif: %w", galat.ErrTidakValid) // 400
)

const (
	kodeDuplikat      = 1062 // ER_DUP_ENTRY
	kodeFKDirujuk     = 1451 // ER_ROW_IS_REFERENCED_2
	objekMapel        = "mapel"
	maksRuneNamaMapel = 100
)

var polaKodeMapel = regexp.MustCompile(`^[A-Z0-9-]{1,20}$`)

// Mapel adalah baris tabel mapel.
type Mapel struct {
	ID   uint64
	Kode string
	Nama string
	KKM  int // kriteria ketuntasan minimal 0..100 (TA/UJ-07, G-105)
	// Bobot per tipe soal, satuan seratusan (G-143); dipakai hanya bila BOBOT_SOAL=admin.
	Bobot BobotMapel
}

// Layanan menjalankan aturan mapel di atas database.
type Layanan struct{ conn *sql.DB }

// BaruLayanan membuat Layanan untuk koneksi pool conn.
func BaruLayanan(conn *sql.DB) *Layanan { return &Layanan{conn: conn} }

func normalisasi(kode, nama string) (string, string, error) {
	kode = strings.ToUpper(strings.TrimSpace(kode))
	nama = strings.TrimSpace(nama)
	if !polaKodeMapel.MatchString(kode) {
		return "", "", fmt.Errorf("%w: kode harus 1..20 karakter A-Z, 0-9, atau -", ErrInputMapel)
	}
	if n := utf8.RuneCountInString(nama); n < 1 || n > maksRuneNamaMapel {
		return "", "", fmt.Errorf("%w: nama harus 1..%d karakter", ErrInputMapel, maksRuneNamaMapel)
	}
	return kode, nama, nil
}

func nomorMySQL(err error) uint16 {
	var my *mysql.MySQLError
	if errors.As(err, &my) {
		return my.Number
	}
	return 0
}

// kunciMapel mengunci baris mapel di dalam tx; tidak ada -> ErrMapelTidakAda.
func kunciMapel(ctx context.Context, tx *sql.Tx, id uint64) (Mapel, error) {
	var m Mapel
	err := tx.QueryRowContext(ctx, `SELECT id, kode, nama, kkm, CAST(ROUND(bobot_pg*100) AS UNSIGNED), CAST(ROUND(bobot_jodoh*100) AS UNSIGNED), CAST(ROUND(bobot_bs*100) AS UNSIGNED), CAST(ROUND(bobot_essay*100) AS UNSIGNED) FROM mapel WHERE id = ? FOR UPDATE`, id).
		Scan(&m.ID, &m.Kode, &m.Nama, &m.KKM, &m.Bobot.PG, &m.Bobot.Jodoh, &m.Bobot.BS, &m.Bobot.Essay)
	if errors.Is(err, sql.ErrNoRows) {
		return Mapel{}, ErrMapelTidakAda
	}
	if err != nil {
		return Mapel{}, fmt.Errorf("master: kunci mapel: %w", err)
	}
	return m, nil
}

func catat(ctx context.Context, tx *sql.Tx, pelakuID uint64, aksi audit.Aksi, mapelID uint64, detail map[string]any) error {
	if err := audit.Catat(ctx, tx, audit.Entri{
		PenggunaID: int64(pelakuID),
		Aksi:       aksi,
		Objek:      objekMapel,
		ObjekID:    int64(mapelID),
		Detail:     detail,
	}); err != nil {
		return fmt.Errorf("master: catat audit %s: %w", aksi, err)
	}
	return nil
}

// Buat menambah mapel baru dan mencatat audit mapel.buat dalam satu transaksi.
func (l *Layanan) Buat(ctx context.Context, pelakuID uint64, kode, nama string) (Mapel, error) {
	kode, nama, err := normalisasi(kode, nama)
	if err != nil {
		return Mapel{}, err
	}
	var m Mapel
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO mapel (kode, nama) VALUES (?, ?)`, kode, nama)
		if nomorMySQL(err) == kodeDuplikat {
			return ErrKodeMapelDipakai
		}
		if err != nil {
			return fmt.Errorf("master: simpan mapel: %w", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("master: id mapel: %w", err)
		}
		m = Mapel{ID: uint64(id), Kode: kode, Nama: nama, KKM: BawaanKKM, Bobot: bobotBawaan}
		return catat(ctx, tx, pelakuID, audit.AksiMapelBuat, m.ID, map[string]any{"kode": kode, "nama": nama})
	})
	if err != nil {
		return Mapel{}, err
	}
	return m, nil
}

// Ubah mengganti kode dan nama mapel; tidak ada -> ErrMapelTidakAda.
func (l *Layanan) Ubah(ctx context.Context, pelakuID, id uint64, kode, nama string) (Mapel, error) {
	kode, nama, err := normalisasi(kode, nama)
	if err != nil {
		return Mapel{}, err
	}
	var sebelum Mapel
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		lama, err := kunciMapel(ctx, tx, id)
		if err != nil {
			return err
		}
		sebelum = lama
		_, err = tx.ExecContext(ctx, `UPDATE mapel SET kode = ?, nama = ? WHERE id = ?`, kode, nama, id)
		if nomorMySQL(err) == kodeDuplikat {
			return ErrKodeMapelDipakai
		}
		if err != nil {
			return fmt.Errorf("master: ubah mapel: %w", err)
		}
		return catat(ctx, tx, pelakuID, audit.AksiMapelUbah, id, map[string]any{
			"kode_lama": lama.Kode, "nama_lama": lama.Nama, "kode": kode, "nama": nama,
		})
	})
	if err != nil {
		return Mapel{}, err
	}
	return Mapel{ID: id, Kode: kode, Nama: nama, KKM: sebelum.KKM, Bobot: sebelum.Bobot}, nil
}

// BawaanKKM adalah KKM mapel baru.
const BawaanKKM = 75

// AturKKM menetapkan KKM mapel (0..100); audit mapel.atur_kkm.
func (l *Layanan) AturKKM(ctx context.Context, pelakuID, id uint64, kkm int) error {
	if kkm < 0 || kkm > 100 {
		return ErrKKMTidakSah
	}
	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		lama, err := kunciMapel(ctx, tx, id)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE mapel SET kkm = ? WHERE id = ?`, kkm, id); err != nil {
			return fmt.Errorf("master: simpan kkm: %w", err)
		}
		return catat(ctx, tx, pelakuID, audit.AksiMapelAturKKM, id, map[string]any{"kkm_lama": lama.KKM, "kkm": kkm})
	})
}

// Tuntas melaporkan apakah nilai (0..100) mencapai KKM.
func Tuntas(nilai float64, kkm int) bool { return nilai >= float64(kkm) }

// Predikat memberi huruf nilai (UJ-08, G-106): D bila di bawah KKM (tidak tuntas),
// selain itu A >= 90, B >= 80, C sisanya. Beda dari CBT-Sekolah yang bisa memberi B
// pada nilai di bawah KKM bila KKM > 80; di sini predikat tidak pernah bertentangan
// dengan ketuntasan.
func Predikat(nilai float64, kkm int) string {
	switch {
	case !Tuntas(nilai, kkm):
		return "D"
	case nilai >= 90:
		return "A"
	case nilai >= 80:
		return "B"
	default:
		return "C"
	}
}

// Hapus menghapus mapel yang belum dipakai ujian; guru_mapel ikut terhapus (CASCADE).
func (l *Layanan) Hapus(ctx context.Context, pelakuID, id uint64) error {
	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		m, err := kunciMapel(ctx, tx, id)
		if err != nil {
			return err
		}
		var dipakai int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM ujian WHERE mapel_id = ?`, id).Scan(&dipakai); err != nil {
			return fmt.Errorf("master: cek ujian mapel: %w", err)
		}
		if dipakai > 0 {
			return ErrMapelDipakai
		}
		var berbank bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM bank_soal WHERE mapel_id = ?)`, id).Scan(&berbank); err != nil {
			return fmt.Errorf("master: cek bank soal mapel: %w", err)
		}
		if berbank {
			return ErrMapelPunyaBankSoal
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM mapel WHERE id = ?`, id)
		if nomorMySQL(err) == kodeFKDirujuk {
			return ErrMapelDipakai
		}
		if err != nil {
			return fmt.Errorf("master: hapus mapel: %w", err)
		}
		return catat(ctx, tx, pelakuID, audit.AksiMapelHapus, id, map[string]any{"kode": m.Kode, "nama": m.Nama})
	})
}

// Daftar mengembalikan semua mapel urut kode.
func (l *Layanan) Daftar(ctx context.Context) ([]Mapel, error) {
	rows, err := l.conn.QueryContext(ctx, `SELECT id, kode, nama, kkm, CAST(ROUND(bobot_pg*100) AS UNSIGNED), CAST(ROUND(bobot_jodoh*100) AS UNSIGNED), CAST(ROUND(bobot_bs*100) AS UNSIGNED), CAST(ROUND(bobot_essay*100) AS UNSIGNED) FROM mapel ORDER BY kode`)
	if err != nil {
		return nil, fmt.Errorf("master: daftar mapel: %w", err)
	}
	defer rows.Close()
	var out []Mapel
	for rows.Next() {
		var m Mapel
		if err := rows.Scan(&m.ID, &m.Kode, &m.Nama, &m.KKM, &m.Bobot.PG, &m.Bobot.Jodoh, &m.Bobot.BS, &m.Bobot.Essay); err != nil {
			return nil, fmt.Errorf("master: baca mapel: %w", err)
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("master: daftar mapel: %w", err)
	}
	return out, nil
}

// Ambil mengembalikan satu mapel; tidak ada -> ErrMapelTidakAda.
func (l *Layanan) Ambil(ctx context.Context, id uint64) (Mapel, error) {
	var m Mapel
	err := l.conn.QueryRowContext(ctx, `SELECT id, kode, nama, kkm, CAST(ROUND(bobot_pg*100) AS UNSIGNED), CAST(ROUND(bobot_jodoh*100) AS UNSIGNED), CAST(ROUND(bobot_bs*100) AS UNSIGNED), CAST(ROUND(bobot_essay*100) AS UNSIGNED) FROM mapel WHERE id = ?`, id).Scan(&m.ID, &m.Kode, &m.Nama, &m.KKM, &m.Bobot.PG, &m.Bobot.Jodoh, &m.Bobot.BS, &m.Bobot.Essay)
	if errors.Is(err, sql.ErrNoRows) {
		return Mapel{}, ErrMapelTidakAda
	}
	if err != nil {
		return Mapel{}, fmt.Errorf("master: ambil mapel: %w", err)
	}
	return m, nil
}

// AturGuru mengganti seluruh guru pengampu mapel dengan guruIDs dalam satu transaksi.
// Semua ID wajib guru aktif; bila tidak -> ErrBukanGuru tanpa perubahan.
func (l *Layanan) AturGuru(ctx context.Context, pelakuID, mapelID uint64, guruIDs []uint64) error {
	return l.aturGuruRombel(ctx, pelakuID, mapelID, guruIDs, nil)
}

func (l *Layanan) AturGuruRombel(ctx context.Context, pelakuID, mapelID uint64, guruIDs []uint64, rombel map[uint64][]uint64) error {
	if rombel == nil {
		rombel = map[uint64][]uint64{}
	}
	return l.aturGuruRombel(ctx, pelakuID, mapelID, guruIDs, rombel)
}

func (l *Layanan) aturGuruRombel(ctx context.Context, pelakuID, mapelID uint64, guruIDs []uint64, rombel map[uint64][]uint64) error {
	ids := slices.Clone(guruIDs)
	slices.Sort(ids)
	ids = slices.Compact(ids)

	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		if _, err := kunciMapel(ctx, tx, mapelID); err != nil {
			return err
		}
		if len(ids) > 0 {
			ph := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
			args := make([]any, len(ids))
			for i, id := range ids {
				args[i] = id
			}
			var cocok int
			// FOR SHARE: status guru tidak boleh berubah sampai penugasan tersimpan.
			if err := tx.QueryRowContext(ctx,
				`SELECT COUNT(*) FROM (SELECT id FROM pengguna WHERE peran = 'guru' AND aktif = TRUE AND id IN (`+ph+`) FOR SHARE) g`,
				args...).Scan(&cocok); err != nil {
				return fmt.Errorf("master: cek guru: %w", err)
			}
			if cocok != len(ids) {
				return ErrBukanGuru
			}
		}
		cakupan := rombel
		if cakupan == nil {
			var err error
			cakupan, err = bacaRombelGuru(ctx, tx, mapelID)
			if err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM guru_mapel WHERE mapel_id = ?`, mapelID); err != nil {
			return fmt.Errorf("master: kosongkan guru mapel: %w", err)
		}
		if len(ids) > 0 {
			ph := strings.TrimSuffix(strings.Repeat("(?,?),", len(ids)), ",")
			args := make([]any, 0, 2*len(ids))
			for _, id := range ids {
				args = append(args, id, mapelID)
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO guru_mapel (pengguna_id, mapel_id) VALUES `+ph, args...); err != nil {
				return fmt.Errorf("master: simpan guru mapel: %w", err)
			}
		}
		tersimpan := make(map[uint64][]uint64)
		for _, id := range ids {
			kelas := slices.Clone(cakupan[id])
			slices.Sort(kelas)
			kelas = slices.Compact(kelas)
			if len(kelas) == 0 {
				continue
			}
			ph := strings.TrimSuffix(strings.Repeat("(?,?,?),", len(kelas)), ",")
			args := make([]any, 0, 3*len(kelas))
			for _, kelasID := range kelas {
				args = append(args, id, mapelID, kelasID)
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO guru_mapel_kelas (pengguna_id, mapel_id, kelas_id) VALUES `+ph, args...); err != nil {
				if nomorMySQL(err) == 1452 {
					return ErrKelasTidakAda
				}
				return fmt.Errorf("master: simpan cakupan rombel guru: %w", err)
			}
			tersimpan[id] = kelas
		}
		return catat(ctx, tx, pelakuID, audit.AksiMapelAturGuru, mapelID, map[string]any{"guru_ids": ids, "rombel": tersimpan})
	})
}

// GuruMapel mengembalikan ID guru pengampu mapel, urut id.
func (l *Layanan) GuruMapel(ctx context.Context, mapelID uint64) ([]uint64, error) {
	return l.daftarID(ctx, `SELECT pengguna_id FROM guru_mapel WHERE mapel_id = ? ORDER BY pengguna_id`, mapelID)
}

// MapelGuru mengembalikan ID mapel yang diampu guru, urut id. Dipakai AU-05.
func (l *Layanan) MapelGuru(ctx context.Context, guruID uint64) ([]uint64, error) {
	return l.daftarID(ctx, `SELECT mapel_id FROM guru_mapel WHERE pengguna_id = ? ORDER BY mapel_id`, guruID)
}

func (l *Layanan) daftarID(ctx context.Context, q string, arg uint64) ([]uint64, error) {
	rows, err := l.conn.QueryContext(ctx, q, arg)
	if err != nil {
		return nil, fmt.Errorf("master: daftar id: %w", err)
	}
	defer rows.Close()
	var out []uint64
	for rows.Next() {
		var id uint64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("master: baca id: %w", err)
		}
		out = append(out, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("master: daftar id: %w", err)
	}
	return out, nil
}

// KodeMapelSah melaporkan apakah kode, sesudah ToUpper(TrimSpace), cocok polaKodeMapel.
func KodeMapelSah(kode string) bool {
	return polaKodeMapel.MatchString(strings.ToUpper(strings.TrimSpace(kode)))
}

// PengampuSemua mengembalikan daftar pengampu per mapel_id dalam satu query.
func (l *Layanan) PengampuSemua(ctx context.Context) (map[uint64][]Pengampu, error) {
	rows, err := l.conn.QueryContext(
		ctx,
		`SELECT gm.mapel_id, p.id, p.nama, p.aktif
		 FROM guru_mapel gm
		 JOIN pengguna p ON p.id = gm.pengguna_id
		 WHERE p.peran = 'guru'
		 ORDER BY p.nama ASC, p.id ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("master: pengampu semua: %w", err)
	}
	defer rows.Close()

	hasil := make(map[uint64][]Pengampu)
	for rows.Next() {
		var mapelID uint64
		var g Pengampu
		if err := rows.Scan(&mapelID, &g.ID, &g.Nama, &g.Aktif); err != nil {
			return nil, fmt.Errorf("master: scan pengampu semua: %w", err)
		}
		hasil[mapelID] = append(hasil[mapelID], g)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("master: iterasi pengampu semua: %w", err)
	}
	return hasil, nil
}

func (l *Layanan) RombelGuruMapel(ctx context.Context, mapelID uint64) (map[uint64][]uint64, error) {
	return bacaRombelGuru(ctx, l.conn, mapelID)
}

func bacaRombelGuru(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, mapelID uint64) (map[uint64][]uint64, error) {
	rows, err := q.QueryContext(ctx, `SELECT pengguna_id, kelas_id FROM guru_mapel_kelas WHERE mapel_id = ? ORDER BY pengguna_id, kelas_id`, mapelID)
	if err != nil {
		return nil, fmt.Errorf("master: baca cakupan rombel guru: %w", err)
	}
	defer rows.Close()
	hasil := make(map[uint64][]uint64)
	for rows.Next() {
		var guruID, kelasID uint64
		if err := rows.Scan(&guruID, &kelasID); err != nil {
			return nil, fmt.Errorf("master: pindai cakupan rombel guru: %w", err)
		}
		hasil[guruID] = append(hasil[guruID], kelasID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("master: iterasi cakupan rombel guru: %w", err)
	}
	return hasil, nil
}
