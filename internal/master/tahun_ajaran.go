package master

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"cbt-go/internal/audit"
	"cbt-go/internal/db"
	"cbt-go/internal/peserta"
)

const objekTahunAjaran = "tahun_ajaran"

var polaTahunAjaran = regexp.MustCompile(`^(\d{4})\s*/\s*(\d{4})$`)

// TahunAjaran adalah baris tabel tahun_ajaran.
type TahunAjaran struct {
	ID          uint64
	Nama        string // "2026/2027"
	Semester    string // SemesterGanjil | SemesterGenap
	Aktif       bool
	JumlahUjian int // hanya diisi DaftarTahunAjaran
}

// PetaRombel memetakan satu kelas asal ke kelas tujuan, atau meluluskan
// siswa aktifnya bila Lulus (TujuanID harus 0; hanya kelas TingkatMaks).
type PetaRombel struct {
	AsalID, TujuanID uint64
	Lulus            bool
}

// HasilPetaRombel menghitung siswa yang pindah kelas dan yang diluluskan.
type HasilPetaRombel struct{ Pindah, Lulus int }

func normalisasiTahunAjaran(nama, semester string) (string, string, error) {
	m := polaTahunAjaran.FindStringSubmatch(strings.TrimSpace(nama))
	if m == nil {
		return "", "", fmt.Errorf("%w: tulis tahun ajaran seperti 2026/2027", ErrInputTahunAjaran)
	}
	a, _ := strconv.Atoi(m[1])
	b, _ := strconv.Atoi(m[2])
	if b != a+1 {
		return "", "", fmt.Errorf("%w: tahun kedua harus tahun pertama + 1", ErrInputTahunAjaran)
	}
	if semester != SemesterGanjil && semester != SemesterGenap {
		return "", "", fmt.Errorf("%w: semester harus ganjil atau genap", ErrInputTahunAjaran)
	}
	return m[1] + "/" + m[2], semester, nil
}

func kunciTahunAjaran(ctx context.Context, tx *sql.Tx, id uint64) (TahunAjaran, error) {
	var t TahunAjaran
	err := tx.QueryRowContext(ctx, `SELECT id, nama, semester, aktif FROM tahun_ajaran WHERE id = ? FOR UPDATE`, id).
		Scan(&t.ID, &t.Nama, &t.Semester, &t.Aktif)
	if errors.Is(err, sql.ErrNoRows) {
		return TahunAjaran{}, ErrTahunAjaranTidakAda
	}
	if err != nil {
		return TahunAjaran{}, fmt.Errorf("master: kunci tahun ajaran: %w", err)
	}
	return t, nil
}

func catatTA(ctx context.Context, tx *sql.Tx, pelakuID uint64, aksi audit.Aksi, id uint64, detail map[string]any) error {
	if err := audit.Catat(ctx, tx, audit.Entri{
		PenggunaID: int64(pelakuID), Aksi: aksi, Objek: objekTahunAjaran, ObjekID: int64(id), Detail: detail,
	}); err != nil {
		return fmt.Errorf("master: catat audit %s: %w", aksi, err)
	}
	return nil
}

// aktifkanDiTx mengosongkan yang aktif lalu mengaktifkan id; t sudah terkunci.
func aktifkanDiTx(ctx context.Context, tx *sql.Tx, pelakuID uint64, t TahunAjaran) error {
	var sebelumnya sql.NullInt64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM tahun_ajaran WHERE aktif FOR UPDATE`).Scan(&sebelumnya); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("master: baca tahun ajaran aktif: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE tahun_ajaran SET aktif = FALSE WHERE aktif`); err != nil {
		return fmt.Errorf("master: nonaktifkan tahun ajaran: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE tahun_ajaran SET aktif = TRUE WHERE id = ?`, t.ID); err != nil {
		return fmt.Errorf("master: aktifkan tahun ajaran: %w", err)
	}
	return catatTA(ctx, tx, pelakuID, audit.AksiTahunAjaranAktif, t.ID, map[string]any{
		"nama": t.Nama, "semester": t.Semester, "sebelumnya_id": sebelumnya.Int64,
	})
}

// BuatTahunAjaran menambah pasangan (tahun ajaran, semester); lihat kontrak.
func (l *Layanan) BuatTahunAjaran(ctx context.Context, pelakuID uint64, nama, semester string, jadikanAktif bool) (TahunAjaran, error) {
	nama, semester, err := normalisasiTahunAjaran(nama, semester)
	if err != nil {
		return TahunAjaran{}, err
	}
	var t TahunAjaran
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO tahun_ajaran (nama, semester) VALUES (?, ?)`, nama, semester)
		if nomorMySQL(err) == kodeDuplikat {
			return ErrTahunAjaranAda
		}
		if err != nil {
			return fmt.Errorf("master: simpan tahun ajaran: %w", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("master: id tahun ajaran: %w", err)
		}
		t = TahunAjaran{ID: uint64(id), Nama: nama, Semester: semester}
		if err := catatTA(ctx, tx, pelakuID, audit.AksiTahunAjaranBuat, t.ID, map[string]any{"nama": nama, "semester": semester}); err != nil {
			return err
		}
		if jadikanAktif {
			if err := aktifkanDiTx(ctx, tx, pelakuID, t); err != nil {
				return err
			}
			t.Aktif = true
		}
		return nil
	})
	if err != nil {
		return TahunAjaran{}, err
	}
	return t, nil
}

// AktifkanTahunAjaran menjadikan id satu-satunya yang aktif.
func (l *Layanan) AktifkanTahunAjaran(ctx context.Context, pelakuID, id uint64) (TahunAjaran, error) {
	var t TahunAjaran
	err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var err error
		if t, err = kunciTahunAjaran(ctx, tx, id); err != nil {
			return err
		}
		if err := aktifkanDiTx(ctx, tx, pelakuID, t); err != nil {
			return err
		}
		t.Aktif = true
		return nil
	})
	if err != nil {
		return TahunAjaran{}, err
	}
	return t, nil
}

// UbahTahunAjaran memperbaiki nama dan semester tanpa mengubah status aktif maupun ujian di dalamnya.
func (l *Layanan) UbahTahunAjaran(ctx context.Context, pelakuID, id uint64, nama, semester string) (TahunAjaran, error) {
	nama, semester, err := normalisasiTahunAjaran(nama, semester)
	if err != nil {
		return TahunAjaran{}, err
	}
	var t TahunAjaran
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		lama, err := kunciTahunAjaran(ctx, tx, id)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE tahun_ajaran SET nama = ?, semester = ? WHERE id = ?`, nama, semester, id)
		if nomorMySQL(err) == kodeDuplikat {
			return ErrTahunAjaranAda
		}
		if err != nil {
			return fmt.Errorf("master: ubah tahun ajaran: %w", err)
		}
		t = TahunAjaran{ID: id, Nama: nama, Semester: semester, Aktif: lama.Aktif}
		return catatTA(ctx, tx, pelakuID, audit.AksiTahunAjaranUbah, id, map[string]any{
			"nama_lama": lama.Nama, "semester_lama": lama.Semester, "nama": nama, "semester": semester,
		})
	})
	if err != nil {
		return TahunAjaran{}, err
	}
	return t, nil
}

// HapusTahunAjaran menghapus baris yang tidak aktif dan belum dirujuk ujian.
func (l *Layanan) HapusTahunAjaran(ctx context.Context, pelakuID, id uint64) error {
	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		t, err := kunciTahunAjaran(ctx, tx, id)
		if err != nil {
			return err
		}
		var dipakai bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM ujian WHERE tahun_ajaran_id = ?)`, id).Scan(&dipakai); err != nil {
			return fmt.Errorf("master: cek ujian tahun ajaran: %w", err)
		}
		if dipakai {
			return ErrTahunAjaranDipakai
		}
		if t.Aktif {
			return ErrTahunAjaranAktif
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM tahun_ajaran WHERE id = ?`, id)
		if nomorMySQL(err) == kodeFKDirujuk {
			return ErrTahunAjaranDipakai
		}
		if err != nil {
			return fmt.Errorf("master: hapus tahun ajaran: %w", err)
		}
		return catatTA(ctx, tx, pelakuID, audit.AksiTahunAjaranHapus, id, map[string]any{"nama": t.Nama, "semester": t.Semester})
	})
}

// DaftarTahunAjaran: nama DESC, semester genap dulu, dengan JumlahUjian.
func (l *Layanan) DaftarTahunAjaran(ctx context.Context) ([]TahunAjaran, error) {
	rows, err := l.conn.QueryContext(ctx,
		`SELECT t.id, t.nama, t.semester, t.aktif, COUNT(u.id)
		 FROM tahun_ajaran t LEFT JOIN ujian u ON u.tahun_ajaran_id = t.id
		 GROUP BY t.id, t.nama, t.semester, t.aktif
		 ORDER BY t.nama DESC, t.semester DESC`)
	if err != nil {
		return nil, fmt.Errorf("master: daftar tahun ajaran: %w", err)
	}
	defer rows.Close()
	var out []TahunAjaran
	for rows.Next() {
		var t TahunAjaran
		if err := rows.Scan(&t.ID, &t.Nama, &t.Semester, &t.Aktif, &t.JumlahUjian); err != nil {
			return nil, fmt.Errorf("master: baca tahun ajaran: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("master: daftar tahun ajaran: %w", err)
	}
	return out, nil
}

// TahunAjaranAktif mengembalikan nil, nil bila belum ada yang aktif.
func (l *Layanan) TahunAjaranAktif(ctx context.Context) (*TahunAjaran, error) {
	var t TahunAjaran
	err := l.conn.QueryRowContext(ctx, `SELECT id, nama, semester, aktif FROM tahun_ajaran WHERE aktif`).
		Scan(&t.ID, &t.Nama, &t.Semester, &t.Aktif)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("master: tahun ajaran aktif: %w", err)
	}
	return &t, nil
}

// PetakanRombel memindahkan atau meluluskan siswa aktif per kelas asal; lihat kontrak.
func (l *Layanan) PetakanRombel(ctx context.Context, pelakuID uint64, peta []PetaRombel) (HasilPetaRombel, error) {
	var pindahan []PetaRombel
	var lulusan []any
	asalAda := map[uint64]bool{}
	for _, p := range peta {
		if p.AsalID == 0 || (p.Lulus && p.TujuanID != 0) || (!p.Lulus && p.TujuanID == 0) {
			return HasilPetaRombel{}, fmt.Errorf("%w: kelas asal dan tujuan wajib", ErrPetaRombelInput)
		}
		if asalAda[p.AsalID] {
			return HasilPetaRombel{}, fmt.Errorf("%w: kelas asal terpilih dua kali", ErrPetaRombelInput)
		}
		asalAda[p.AsalID] = true
		switch {
		case p.Lulus:
			lulusan = append(lulusan, p.AsalID)
		case p.AsalID != p.TujuanID:
			pindahan = append(pindahan, p)
		}
	}
	if len(pindahan) == 0 && len(lulusan) == 0 {
		return HasilPetaRombel{}, fmt.Errorf("%w: belum ada kelas yang dipindahkan", ErrPetaRombelInput)
	}

	var hasil HasilPetaRombel
	err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		ids := map[uint64]bool{}
		asal := append([]any(nil), lulusan...)
		for _, p := range pindahan {
			ids[p.AsalID], ids[p.TujuanID] = true, true
			asal = append(asal, p.AsalID)
		}
		for _, id := range lulusan {
			ids[id.(uint64)] = true
		}
		var semua []any
		var kelasTerdampak []uint64
		for id := range ids {
			semua = append(semua, id)
			kelasTerdampak = append(kelasTerdampak, id)
		}
		var ada int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM kelas WHERE id IN (`+placeholders(len(semua))+`) FOR SHARE`, semua...).Scan(&ada); err != nil {
			return fmt.Errorf("master: cek kelas peta: %w", err)
		}
		if ada != len(semua) {
			return fmt.Errorf("%w: ada kelas yang tidak dikenal", ErrPetaRombelInput)
		}
		phL := placeholders(len(lulusan))
		if len(lulusan) > 0 {
			var bukanPuncak int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM kelas WHERE tingkat <> ? AND id IN (`+phL+`)`,
				append([]any{TingkatMaks}, lulusan...)...).Scan(&bukanPuncak); err != nil {
				return fmt.Errorf("master: cek tingkat kelas lulus: %w", err)
			}
			if bukanPuncak > 0 {
				return ErrSiswaLulusTingkat
			}
		}

		phA := placeholders(len(asal))
		var sedang int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM sesi_ujian su JOIN siswa s ON s.id = su.siswa_id
			 WHERE su.status IN ('sedang_ujian','keluar_paksa') AND s.aktif AND s.kelas_id IN (`+phA+`)`, asal...).Scan(&sedang); err != nil {
			return fmt.Errorf("master: cek sesi peta: %w", err)
		}
		if sedang > 0 {
			return ErrPetaRombelSedangUjian
		}

		if err := peserta.BekukanKelas(ctx, tx, kelasTerdampak); err != nil {
			return err
		}

		// Luluskan dulu: kelas puncak dikosongkan sebelum menerima pindahan (8A->9A).
		if len(lulusan) > 0 {
			if _, err := tx.ExecContext(ctx,
				`DELETE FROM sesi_login WHERE siswa_id IN (
				   SELECT id FROM siswa WHERE aktif AND lulus_pada IS NULL AND kelas_id IN (`+phL+`))`, lulusan...); err != nil {
				return fmt.Errorf("master: hapus sesi login lulusan: %w", err)
			}
			res, err := tx.ExecContext(ctx,
				`UPDATE siswa SET aktif = FALSE, lulus_pada = NOW() WHERE aktif AND lulus_pada IS NULL AND kelas_id IN (`+phL+`)`, lulusan...)
			if err != nil {
				return fmt.Errorf("master: luluskan rombel: %w", err)
			}
			n, err := res.RowsAffected()
			if err != nil {
				return fmt.Errorf("master: hitung lulusan: %w", err)
			}
			hasil.Lulus = int(n)
		}

		pasangan := make([]string, 0, len(pindahan))
		if len(pindahan) > 0 {
			caseSQL := "CASE kelas_id"
			var args, asalPindah []any
			for _, p := range pindahan {
				caseSQL += " WHEN ? THEN ?"
				args = append(args, p.AsalID, p.TujuanID)
				asalPindah = append(asalPindah, p.AsalID)
				pasangan = append(pasangan, fmt.Sprintf("%d>%d", p.AsalID, p.TujuanID))
			}
			caseSQL += " END"
			args = append(args, asalPindah...)
			res, err := tx.ExecContext(ctx, `UPDATE siswa SET kelas_id = `+caseSQL+` WHERE aktif AND kelas_id IN (`+placeholders(len(asalPindah))+`)`, args...)
			if err != nil {
				return fmt.Errorf("master: petakan rombel: %w", err)
			}
			n, err := res.RowsAffected()
			if err != nil {
				return fmt.Errorf("master: hitung rombel: %w", err)
			}
			hasil.Pindah = int(n)
		}
		return catatTA(ctx, tx, pelakuID, audit.AksiSiswaPetaRombel, 0, map[string]any{
			"jumlah": hasil.Pindah, "pasangan": pasangan, "lulus": hasil.Lulus, "kelas_lulus": lulusan,
		})
	})
	if err != nil {
		return HasilPetaRombel{}, err
	}
	return hasil, nil
}
