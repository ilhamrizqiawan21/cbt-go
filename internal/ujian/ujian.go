package ujian

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"unicode/utf8"

	"cbt-go/internal/akses"
	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/db"
)

const objekUjian = "ujian"

const kolomUjian = `id, judul, jenis, tahun_ajaran_id, mapel_id, guru_id, durasi_menit, mulai, selesai, batas_pelanggaran, acak_soal, acak_opsi, COALESCE(token_ujian, ''),
  status_soal, COALESCE(catatan_soal, ''), tenggat_soal, target_pg, target_jodoh, target_essay, huruf_opsi`

// Layanan menjalankan aturan domain ujian di atas database dan pemeriksa akses.
type Layanan struct {
	conn       *sql.DB
	akses      *akses.Pemeriksa
	bobotMapel bool // G-143: BOBOT_SOAL=admin; duplikat menyalin bobot dari mapel
}

// PakaiBobotMapel menyalakan mode bobot dari mapel (BOBOT_SOAL=admin).
func (l *Layanan) PakaiBobotMapel() { l.bobotMapel = true }

// BaruLayanan membuat Layanan ujian dengan koneksi pool conn dan pemeriksa akses a.
func BaruLayanan(conn *sql.DB, a *akses.Pemeriksa) *Layanan {
	return &Layanan{conn: conn, akses: a}
}

// jenisDari menormalkan jenis ujian: kosong -> UH, tak dikenal -> ErrJenisUjian.
func jenisDari(j string) (string, error) {
	j = strings.ToUpper(strings.TrimSpace(j))
	if j == "" {
		return "UH", nil
	}
	if !jenisSah[j] {
		return "", fmt.Errorf("%w: %q", ErrJenisUjian, j)
	}
	return j, nil
}

// tahunAjaranAktif mengembalikan id tahun ajaran aktif, atau nil bila belum ada.
func tahunAjaranAktif(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}) (*uint64, error) {
	var id uint64
	err := q.QueryRowContext(ctx, `SELECT id FROM tahun_ajaran WHERE aktif = TRUE`).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ujian: baca tahun ajaran aktif: %w", err)
	}
	return &id, nil
}

func validasiMasukan(m Masukan) (string, int, error) {
	judul := strings.TrimSpace(m.Judul)
	if n := utf8.RuneCountInString(judul); n < 1 || n > MaksRuneJudul {
		return "", 0, fmt.Errorf("%w: judul harus 1..%d karakter", ErrInputUjian, MaksRuneJudul)
	}
	if m.MapelID == 0 {
		return "", 0, fmt.Errorf("%w: mapel harus dipilih", ErrInputUjian)
	}
	if m.DurasiMenit < MinDurasiMenit || m.DurasiMenit > MaksDurasiMenit {
		return "", 0, fmt.Errorf("%w: durasi harus %d..%d menit", ErrInputUjian, MinDurasiMenit, MaksDurasiMenit)
	}
	if m.Mulai.IsZero() || m.Selesai.IsZero() {
		return "", 0, fmt.Errorf("%w: waktu mulai dan selesai wajib diisi", ErrInputUjian)
	}
	if !m.Selesai.After(m.Mulai) {
		return "", 0, fmt.Errorf("%w: waktu selesai harus setelah waktu mulai", ErrInputUjian)
	}
	batas := m.BatasPelanggaran
	if batas == 0 {
		batas = BawaanBatasPelanggaran
	} else if batas < MinBatasPelanggaran || batas > MaksBatasPelanggaran {
		return "", 0, fmt.Errorf("%w: batas pelanggaran harus %d..%d", ErrInputUjian, MinBatasPelanggaran, MaksBatasPelanggaran)
	}
	return judul, batas, nil
}

func pindaiUjian(row interface{ Scan(...any) error }) (Ujian, error) {
	var u Ujian
	var ta sql.NullInt64
	var tenggat sql.NullTime
	err := row.Scan(
		&u.ID, &u.Judul, &u.Jenis, &ta, &u.MapelID, &u.GuruID, &u.DurasiMenit,
		&u.Mulai, &u.Selesai, &u.BatasPelanggaran, &u.AcakSoal, &u.AcakOpsi, &u.Token,
		&u.StatusSoal, &u.CatatanSoal, &tenggat, &u.Target.PG, &u.Target.Jodoh, &u.Target.Essay, &u.HurufOpsi,
	)
	if tenggat.Valid {
		t := tenggat.Time
		u.TenggatSoal = &t
	}
	if ta.Valid {
		v := uint64(ta.Int64)
		u.TahunAjaranID = &v
	}
	return u, err
}

func catat(ctx context.Context, tx *sql.Tx, pelakuID uint64, aksi audit.Aksi, ujianID uint64, detail map[string]any) error {
	if err := audit.Catat(ctx, tx, audit.Entri{
		PenggunaID: int64(pelakuID),
		Aksi:       aksi,
		Objek:      objekUjian,
		ObjekID:    int64(ujianID),
		Detail:     detail,
	}); err != nil {
		return fmt.Errorf("ujian: catat audit %s: %w", aksi, err)
	}
	return nil
}

func fieldBerubah(lama Ujian, judul string, m Masukan, batas int) (selainJudul bool, berubah []string) {
	if lama.Judul != judul {
		berubah = append(berubah, "judul")
	}
	if lama.MapelID != m.MapelID {
		selainJudul = true
		berubah = append(berubah, "mapel_id")
	}
	if lama.DurasiMenit != m.DurasiMenit {
		selainJudul = true
		berubah = append(berubah, "durasi_menit")
	}
	if !lama.Mulai.Equal(m.Mulai) {
		selainJudul = true
		berubah = append(berubah, "mulai")
	}
	if !lama.Selesai.Equal(m.Selesai) {
		selainJudul = true
		berubah = append(berubah, "selesai")
	}
	if lama.BatasPelanggaran != batas {
		selainJudul = true
		berubah = append(berubah, "batas_pelanggaran")
	}
	if lama.AcakSoal != m.AcakSoal {
		selainJudul = true
		berubah = append(berubah, "acak_soal")
	}
	if lama.AcakOpsi != m.AcakOpsi {
		selainJudul = true
		berubah = append(berubah, "acak_opsi")
	}
	if lama.HurufOpsi != m.HurufOpsi {
		selainJudul = true
		berubah = append(berubah, "huruf_opsi")
	}
	return selainJudul, berubah
}

func buatToken() (string, error) {
	maks := big.NewInt(int64(len(AlfabetToken)))
	buf := make([]byte, PanjangToken)
	for i := range buf {
		n, err := rand.Int(rand.Reader, maks)
		if err != nil {
			return "", fmt.Errorf("ujian: buat token: %w", err)
		}
		buf[i] = AlfabetToken[n.Int64()]
	}
	return string(buf), nil
}

// Buat memvalidasi masukan, memeriksa akses mapel, membuat ujian baru (token NULL), dan mencatat audit.
func (l *Layanan) Buat(ctx context.Context, p auth.Pelaku, m Masukan) (Ujian, error) {
	judul, batas, err := validasiMasukan(m)
	if err != nil {
		return Ujian{}, err
	}
	if err := akses.WajibAdmin(p); err != nil {
		return Ujian{}, err
	}

	jenis, err := jenisDari(m.Jenis)
	if err != nil {
		return Ujian{}, err
	}

	var dibuat Ujian
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		dibuat, err = sisipUjian(ctx, tx, p.ID, judul, jenis, batas, m)
		if err != nil {
			return err
		}
		return catat(ctx, tx, p.ID, audit.AksiUjianBuat, dibuat.ID, map[string]any{
			"judul":    judul,
			"mapel_id": m.MapelID,
			"jenis":    jenis,
		})
	})
	if err != nil {
		return Ujian{}, err
	}
	return dibuat, nil
}

// sisipUjian menulis satu baris ujian (token NULL) dari masukan yang sudah divalidasi. TahunAjaranID 0 = tahun ajaran aktif.
func sisipUjian(ctx context.Context, tx *sql.Tx, pembuatID uint64, judul, jenis string, batas int, m Masukan) (Ujian, error) {
	var ta *uint64
	if m.TahunAjaranID != 0 {
		var ada uint64
		if err := tx.QueryRowContext(ctx, `SELECT id FROM tahun_ajaran WHERE id = ?`, m.TahunAjaranID).Scan(&ada); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return Ujian{}, fmt.Errorf("%w: tahun ajaran tidak ada", ErrInputUjian)
			}
			return Ujian{}, fmt.Errorf("ujian: cek tahun ajaran: %w", err)
		}
		ta = &m.TahunAjaranID
	} else {
		var err error
		if ta, err = tahunAjaranAktif(ctx, tx); err != nil {
			return Ujian{}, err
		}
	}
	res, err := tx.ExecContext(ctx,
		`INSERT INTO ujian (judul, jenis, tahun_ajaran_id, mapel_id, guru_id, durasi_menit, mulai, selesai, batas_pelanggaran, acak_soal, acak_opsi, huruf_opsi)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		judul, jenis, ta, m.MapelID, pembuatID, m.DurasiMenit, m.Mulai, m.Selesai, batas, m.AcakSoal, m.AcakOpsi, m.HurufOpsi,
	)
	if err != nil {
		return Ujian{}, fmt.Errorf("ujian: insert: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Ujian{}, fmt.Errorf("ujian: id baru: %w", err)
	}
	return Ujian{
		ID:               uint64(id),
		Judul:            judul,
		Jenis:            jenis,
		TahunAjaranID:    ta,
		MapelID:          m.MapelID,
		GuruID:           pembuatID,
		DurasiMenit:      m.DurasiMenit,
		Mulai:            m.Mulai,
		Selesai:          m.Selesai,
		BatasPelanggaran: batas,
		AcakSoal:         m.AcakSoal,
		AcakOpsi:         m.AcakOpsi,
		HurufOpsi:        m.HurufOpsi,
		StatusSoal:       StatusSoalDraf,
	}, nil
}

// Ubah memperbarui ujian setelah memeriksa otorisasi dan larangan ubah jadwal/aturan saat sesi berjalan.
func (l *Layanan) Ubah(ctx context.Context, p auth.Pelaku, id uint64, m Masukan) (Ujian, error) {
	judul, batas, err := validasiMasukan(m)
	if err != nil {
		return Ujian{}, err
	}
	jenis, err := jenisDari(m.Jenis)
	if err != nil {
		return Ujian{}, err
	}
	if err := akses.WajibAdmin(p); err != nil {
		return Ujian{}, err
	}

	var hasil Ujian
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		lama, err := pindaiUjian(tx.QueryRowContext(ctx,
			`SELECT `+kolomUjian+` FROM ujian WHERE id = ? FOR UPDATE`, id,
		))
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUjianTidakAda
		}
		if err != nil {
			return fmt.Errorf("ujian: kunci untuk ubah: %w", err)
		}

		ta := lama.TahunAjaranID
		if m.TahunAjaranID != 0 {
			var ada uint64
			if err := tx.QueryRowContext(ctx, `SELECT id FROM tahun_ajaran WHERE id = ?`, m.TahunAjaranID).Scan(&ada); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return fmt.Errorf("%w: tahun ajaran tidak ada", ErrInputUjian)
				}
				return fmt.Errorf("ujian: cek tahun ajaran: %w", err)
			}
			ta = &m.TahunAjaranID
		}

		selainJudul, berubah := fieldBerubah(lama, judul, m, batas)
		// Jenis dan tahun ajaran hanya label: tidak memengaruhi sesi berjalan.
		if lama.Jenis != jenis {
			berubah = append(berubah, "jenis")
		}
		if (lama.TahunAjaranID == nil) != (ta == nil) || (ta != nil && *lama.TahunAjaranID != *ta) {
			berubah = append(berubah, "tahun_ajaran_id")
		}
		if selainJudul {
			var adaBerjalan bool
			if err := tx.QueryRowContext(ctx,
				`SELECT EXISTS(SELECT 1 FROM sesi_ujian WHERE ujian_id = ? AND status IN ('sedang_ujian', 'keluar_paksa'))`,
				id,
			).Scan(&adaBerjalan); err != nil {
				return fmt.Errorf("ujian: cek sesi berjalan: %w", err)
			}
			if adaBerjalan {
				return ErrUjianBerjalan
			}
		}

		if _, err := tx.ExecContext(ctx,
			`UPDATE ujian SET judul = ?, jenis = ?, tahun_ajaran_id = ?, mapel_id = ?, durasi_menit = ?, mulai = ?, selesai = ?, batas_pelanggaran = ?, acak_soal = ?, acak_opsi = ?, huruf_opsi = ?
			 WHERE id = ?`,
			judul, jenis, ta, m.MapelID, m.DurasiMenit, m.Mulai, m.Selesai, batas, m.AcakSoal, m.AcakOpsi, m.HurufOpsi, id,
		); err != nil {
			return fmt.Errorf("ujian: update: %w", err)
		}

		if err := catat(ctx, tx, p.ID, audit.AksiUjianUbah, id, map[string]any{
			"field": berubah,
		}); err != nil {
			return err
		}

		hasil = Ujian{
			ID:               id,
			Judul:            judul,
			Jenis:            jenis,
			TahunAjaranID:    ta,
			MapelID:          m.MapelID,
			GuruID:           lama.GuruID,
			DurasiMenit:      m.DurasiMenit,
			Mulai:            m.Mulai,
			Selesai:          m.Selesai,
			BatasPelanggaran: batas,
			AcakSoal:         m.AcakSoal,
			AcakOpsi:         m.AcakOpsi,
			HurufOpsi:        m.HurufOpsi,
			Token:            lama.Token,
			StatusSoal:       lama.StatusSoal,
			CatatanSoal:      lama.CatatanSoal,
			TenggatSoal:      lama.TenggatSoal,
			Target:           lama.Target,
		}
		return nil
	})
	if err != nil {
		return Ujian{}, err
	}
	return hasil, nil
}

// Hapus menghapus ujian bila belum memiliki baris sesi_ujian apa pun.
func (l *Layanan) Hapus(ctx context.Context, p auth.Pelaku, id uint64) error {
	if err := akses.WajibAdmin(p); err != nil {
		return err
	}

	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var ada uint64
		err := tx.QueryRowContext(ctx, `SELECT id FROM ujian WHERE id = ? FOR UPDATE`, id).Scan(&ada)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUjianTidakAda
		}
		if err != nil {
			return fmt.Errorf("ujian: kunci untuk hapus: %w", err)
		}

		var punyaSesi bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS(SELECT 1 FROM sesi_ujian WHERE ujian_id = ?)`, id,
		).Scan(&punyaSesi); err != nil {
			return fmt.Errorf("ujian: cek sesi sebelum hapus: %w", err)
		}
		if punyaSesi {
			return ErrUjianDipakai
		}

		if _, err := tx.ExecContext(ctx, `DELETE FROM ujian WHERE id = ?`, id); err != nil {
			return fmt.Errorf("ujian: delete: %w", err)
		}

		return catat(ctx, tx, p.ID, audit.AksiUjianHapus, id, nil)
	})
}

// Ambil membaca satu ujian setelah memastikan pelaku berwenang mengelolanya.
func (l *Layanan) Ambil(ctx context.Context, p auth.Pelaku, id uint64) (Ujian, error) {
	if err := l.akses.BolehKelolaUjian(ctx, p, id); err != nil {
		return Ujian{}, err
	}

	u, err := pindaiUjian(l.conn.QueryRowContext(ctx,
		`SELECT `+kolomUjian+` FROM ujian WHERE id = ?`, id,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return Ujian{}, ErrUjianTidakAda
	}
	if err != nil {
		return Ujian{}, fmt.Errorf("ujian: ambil: %w", err)
	}
	return u, nil
}

// Daftar mengembalikan daftar ujian sesuai peran pelaku (admin: semua; guru: mapel ampuannya).
func (l *Layanan) Daftar(ctx context.Context, p auth.Pelaku) ([]Ujian, error) {
	return l.DaftarSaring(ctx, p, Filter{})
}

// DaftarSaring seperti Daftar, ditambah saringan tahun ajaran dan jenis (UJ-06).
func (l *Layanan) DaftarSaring(ctx context.Context, p auth.Pelaku, f Filter) ([]Ujian, error) {
	jenis := ""
	if f.Jenis != "" {
		var err error
		if jenis, err = jenisDari(f.Jenis); err != nil {
			return nil, err
		}
	}
	var rows *sql.Rows
	var err error
	switch p.Peran {
	case auth.PeranAdmin:
		rows, err = l.conn.QueryContext(ctx,
			`SELECT `+kolomUjian+` FROM ujian
			 WHERE (? = 0 OR tahun_ajaran_id = ?) AND (? = '' OR jenis = ?)
			 ORDER BY mulai DESC, id DESC`,
			f.TahunAjaranID, f.TahunAjaranID, jenis, jenis,
		)
	case auth.PeranGuru:
		rows, err = l.conn.QueryContext(ctx,
			`SELECT u.id, u.judul, u.jenis, u.tahun_ajaran_id, u.mapel_id, u.guru_id, u.durasi_menit, u.mulai, u.selesai, u.batas_pelanggaran, u.acak_soal, u.acak_opsi, COALESCE(u.token_ujian, ''),
			   u.status_soal, COALESCE(u.catatan_soal, ''), u.tenggat_soal, u.target_pg, u.target_jodoh, u.target_essay, u.huruf_opsi
			 FROM ujian u
			 JOIN guru_mapel gm ON gm.mapel_id = u.mapel_id
			 WHERE gm.pengguna_id = ? AND `+akses.SyaratRombelUjian("u")+` AND (? = 0 OR u.tahun_ajaran_id = ?) AND (? = '' OR u.jenis = ?)
			 ORDER BY u.mulai DESC, u.id DESC`,
			p.ID, f.TahunAjaranID, f.TahunAjaranID, jenis, jenis,
		)
	default:
		return nil, akses.ErrTidakBerwenang
	}
	if err != nil {
		return nil, fmt.Errorf("ujian: daftar: %w", err)
	}
	defer rows.Close()

	var hasil []Ujian
	for rows.Next() {
		u, err := pindaiUjian(rows)
		if err != nil {
			return nil, fmt.Errorf("ujian: pindai daftar: %w", err)
		}
		hasil = append(hasil, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ujian: iterasi daftar: %w", err)
	}
	return hasil, nil
}

// AturToken menerbitkan token acak baru (aktif=true) atau menonaktifkan token (aktif=false).
func (l *Layanan) AturToken(ctx context.Context, p auth.Pelaku, id uint64, aktif bool) (string, error) {
	if err := akses.WajibAdmin(p); err != nil {
		return "", err
	}

	var token string
	if aktif {
		var err error
		token, err = buatToken()
		if err != nil {
			return "", err
		}
	}

	err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var ada uint64
		err := tx.QueryRowContext(ctx, `SELECT id FROM ujian WHERE id = ? FOR UPDATE`, id).Scan(&ada)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUjianTidakAda
		}
		if err != nil {
			return fmt.Errorf("ujian: kunci untuk atur token: %w", err)
		}

		nilaiToken := sql.NullString{String: token, Valid: aktif}
		if _, err := tx.ExecContext(ctx, `UPDATE ujian SET token_ujian = ? WHERE id = ?`, nilaiToken, id); err != nil {
			return fmt.Errorf("ujian: simpan token: %w", err)
		}

		return catat(ctx, tx, p.ID, audit.AksiUjianAturToken, id, map[string]any{
			"aktif": aktif,
		})
	})
	if err != nil {
		return "", err
	}
	return token, nil
}
