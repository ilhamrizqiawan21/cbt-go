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
)

const objekPengguna = "pengguna"

// UsernameSah melaporkan apakah u, sesudah ToLower(TrimSpace), cocok polaUsername.
func UsernameSah(u string) bool {
	return polaUsername.MatchString(strings.ToLower(strings.TrimSpace(u)))
}

func normalisasiMasukanGuru(m MasukanGuru, cekSandi bool) (username, nama string, err error) {
	username = strings.ToLower(strings.TrimSpace(m.Username))
	nama = strings.TrimSpace(m.Nama)
	if !polaUsername.MatchString(username) {
		return "", "", ErrInputGuru
	}
	rNama := utf8.RuneCountInString(nama)
	if rNama < 1 || rNama > MaksRuneNamaGuru {
		return "", "", ErrInputGuru
	}
	if cekSandi && m.Sandi != "" {
		if len(m.Sandi) < MinPanjangSandiGuru || len(m.Sandi) > auth.MaksPanjangSandi {
			return "", "", ErrInputGuru
		}
	}
	return username, nama, nil
}

func bangkitkanSandi() (string, error) { return bangkitkanSandiPanjang(PanjangSandiBangkit) }

func bangkitkanSandiPanjang(panjang int) (string, error) {
	var b strings.Builder
	b.Grow(panjang)
	batas := big.NewInt(int64(len(AbjadSandi)))
	for i := 0; i < panjang; i++ {
		n, err := rand.Int(rand.Reader, batas)
		if err != nil {
			return "", fmt.Errorf("master: bangkitkan sandi guru: %w", err)
		}
		b.WriteByte(AbjadSandi[n.Int64()])
	}
	return b.String(), nil
}

func muatMapelGuru(ctx context.Context, conn *sql.DB, ids []uint64) (map[uint64][]string, error) {
	hasil := make(map[uint64][]string, len(ids))
	if len(ids) == 0 {
		return hasil, nil
	}
	ph := strings.Repeat(",?", len(ids))[1:]
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	q := fmt.Sprintf(
		`SELECT gm.pengguna_id, m.nama
		 FROM guru_mapel gm
		 JOIN mapel m ON m.id = gm.mapel_id
		 WHERE gm.pengguna_id IN (%s)
		 ORDER BY m.nama ASC, m.id ASC`,
		ph,
	)
	rows, err := conn.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("master: muat mapel guru: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var pid uint64
		var namaMapel string
		if err := rows.Scan(&pid, &namaMapel); err != nil {
			return nil, fmt.Errorf("master: scan mapel guru: %w", err)
		}
		hasil[pid] = append(hasil[pid], namaMapel)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("master: iterasi mapel guru: %w", err)
	}
	return hasil, nil
}

// DaftarGuru mengembalikan semua guru urut nama lalu id beserta mapel yang diampu.
func (l *Layanan) DaftarGuru(ctx context.Context) ([]Guru, error) {
	rows, err := l.conn.QueryContext(
		ctx,
		`SELECT id, username, nama, COALESCE(nip, ''), aktif
		 FROM pengguna
		 WHERE peran = 'guru'
		 ORDER BY nama ASC, id ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("master: daftar guru: %w", err)
	}
	defer rows.Close()

	var daftar []Guru
	var ids []uint64
	for rows.Next() {
		var g Guru
		if err := rows.Scan(&g.ID, &g.Username, &g.Nama, &g.NIP, &g.Aktif); err != nil {
			return nil, fmt.Errorf("master: scan guru: %w", err)
		}
		g.Mapel = []string{}
		daftar = append(daftar, g)
		ids = append(ids, g.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("master: iterasi guru: %w", err)
	}
	if len(daftar) == 0 {
		return []Guru{}, nil
	}

	mapelPerGuru, err := muatMapelGuru(ctx, l.conn, ids)
	if err != nil {
		return nil, err
	}
	for i := range daftar {
		if m := mapelPerGuru[daftar[i].ID]; len(m) > 0 {
			daftar[i].Mapel = m
		}
	}
	return daftar, nil
}

// AmbilGuru mengambil satu akun guru berdasar id (id admin -> ErrGuruTidakAda).
func (l *Layanan) AmbilGuru(ctx context.Context, id uint64) (Guru, error) {
	var g Guru
	err := l.conn.QueryRowContext(
		ctx,
		`SELECT id, username, nama, COALESCE(nip, ''), aktif FROM pengguna WHERE id = ? AND peran = 'guru'`,
		id,
	).Scan(&g.ID, &g.Username, &g.Nama, &g.NIP, &g.Aktif)
	if errors.Is(err, sql.ErrNoRows) {
		return Guru{}, ErrGuruTidakAda
	}
	if err != nil {
		return Guru{}, fmt.Errorf("master: ambil guru: %w", err)
	}
	mapelMap, err := muatMapelGuru(ctx, l.conn, []uint64{g.ID})
	if err != nil {
		return Guru{}, err
	}
	if m := mapelMap[g.ID]; len(m) > 0 {
		g.Mapel = m
	} else {
		g.Mapel = []string{}
	}
	return g, nil
}

// BuatGuru membuat akun guru baru dengan sandi diisi atau dibangkitkan dan mengembalikan sandi mentah sekali.
func (l *Layanan) BuatGuru(ctx context.Context, pelakuID uint64, m MasukanGuru) (Guru, string, error) {
	username, nama, err := normalisasiMasukanGuru(m, true)
	if err != nil {
		return Guru{}, "", err
	}
	nip, _, err := nipMasukan(m)
	if err != nil {
		return Guru{}, "", err
	}
	sandi := m.Sandi
	if sandi == "" {
		sandi, err = bangkitkanSandi()
		if err != nil {
			return Guru{}, "", err
		}
	}
	hash, err := auth.Hash(sandi)
	if err != nil {
		return Guru{}, "", fmt.Errorf("master: hash sandi guru: %w", err)
	}

	var id uint64
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(
			ctx,
			`INSERT INTO pengguna (username, password_hash, nama, nip, peran, aktif) VALUES (?, ?, ?, NULLIF(?, ''), 'guru', 1)`,
			username, hash, nama, nip,
		)
		if err != nil {
			if nomorMySQL(err) == kodeDuplikat {
				return ErrUsernameDipakai
			}
			return fmt.Errorf("master: insert guru: %w", err)
		}
		lastID, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("master: ambil id guru: %w", err)
		}
		id = uint64(lastID)

		return audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(pelakuID),
			Aksi:       audit.AksiGuruBuat,
			Objek:      objekPengguna,
			ObjekID:    int64(id),
			Detail: map[string]any{
				"username": username,
				"nama":     nama,
				"nip":      nip,
			},
		})
	})
	if err != nil {
		return Guru{}, "", err
	}
	return Guru{
		NIP:      nip,
		ID:       id,
		Username: username,
		Nama:     nama,
		Aktif:    true,
		Mapel:    []string{},
	}, sandi, nil
}

// UbahGuru mengubah username, nama, dan status aktif guru; menonaktifkan menghapus semua sesi_login guru.
func (l *Layanan) UbahGuru(ctx context.Context, pelakuID, id uint64, m MasukanGuru, aktif bool) (Guru, error) {
	username, nama, err := normalisasiMasukanGuru(m, false)
	if err != nil {
		return Guru{}, err
	}
	nip, ubahNIP, err := nipMasukan(m)
	if err != nil {
		return Guru{}, err
	}

	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var aktifLama bool
		err := tx.QueryRowContext(
			ctx,
			`SELECT aktif FROM pengguna WHERE id = ? AND peran = 'guru' FOR UPDATE`,
			id,
		).Scan(&aktifLama)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrGuruTidakAda
		}
		if err != nil {
			return fmt.Errorf("master: kunci guru ubah: %w", err)
		}

		if _, err := tx.ExecContext(
			ctx,
			`UPDATE pengguna SET username = ?, nama = ?, aktif = ?, nip = IF(?, NULLIF(?, ''), nip) WHERE id = ? AND peran = 'guru'`,
			username, nama, aktif, ubahNIP, nip, id,
		); err != nil {
			if nomorMySQL(err) == kodeDuplikat {
				return ErrUsernameDipakai
			}
			return fmt.Errorf("master: update guru: %w", err)
		}

		if aktifLama && !aktif {
			if _, err := tx.ExecContext(ctx, `DELETE FROM sesi_login WHERE pengguna_id = ?`, id); err != nil {
				return fmt.Errorf("master: hapus sesi_login guru nonaktif: %w", err)
			}
		}

		detail := map[string]any{"username": username, "nama": nama, "aktif": aktif}
		if ubahNIP {
			detail["nip"] = nip
		}
		return audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(pelakuID),
			Aksi:       audit.AksiGuruUbah,
			Objek:      objekPengguna,
			ObjekID:    int64(id),
			Detail:     detail,
		})
	})
	if err != nil {
		return Guru{}, err
	}
	return l.AmbilGuru(ctx, id)
}

// polaNIP: huruf/angka dengan pemisah . - spasi, tanpa awalan pemisah (NIP 18 digit, NUPTK 16 digit, NPK bervariasi).
var polaNIP = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 .\-]*$`)

// NormalisasiNIP merapikan spasi dan memeriksa nomor identitas; "" berarti dikosongkan.
func NormalisasiNIP(nip string) (string, error) {
	nip = strings.Join(strings.Fields(nip), " ")
	if nip == "" {
		return "", nil
	}
	if len(nip) < 5 || len(nip) > MaksPanjangNIP || !polaNIP.MatchString(nip) {
		return "", ErrInputGuru
	}
	return nip, nil
}

// nipMasukan menormalkan MasukanGuru.NIP; ubah=false bila tidak diisi pemanggil.
func nipMasukan(m MasukanGuru) (nip string, ubah bool, err error) {
	if m.NIP == nil {
		return "", false, nil
	}
	nip, err = NormalisasiNIP(*m.NIP)
	return nip, true, err
}

// UbahProfilGuru mengubah nama dan NIP/NUPTK/NPK akun guru oleh guru itu sendiri (username dan status tidak berubah).
func (l *Layanan) UbahProfilGuru(ctx context.Context, id uint64, nama, nip string) (Guru, error) {
	nama = strings.TrimSpace(nama)
	if n := utf8.RuneCountInString(nama); n < 1 || n > MaksRuneNamaGuru {
		return Guru{}, ErrInputGuru
	}
	nip, err := NormalisasiNIP(nip)
	if err != nil {
		return Guru{}, err
	}
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var ada int
		if err := tx.QueryRowContext(ctx, `SELECT 1 FROM pengguna WHERE id = ? AND peran = 'guru' FOR UPDATE`, id).Scan(&ada); errors.Is(err, sql.ErrNoRows) {
			return ErrGuruTidakAda
		} else if err != nil {
			return fmt.Errorf("master: kunci profil guru: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE pengguna SET nama = ?, nip = NULLIF(?, '') WHERE id = ? AND peran = 'guru'`, nama, nip, id); err != nil {
			return fmt.Errorf("master: update profil guru: %w", err)
		}
		return audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(id),
			Aksi:       audit.AksiGuruUbah,
			Objek:      objekPengguna,
			ObjekID:    int64(id),
			Detail:     map[string]any{"nama": nama, "nip": nip, "mandiri": true},
		})
	})
	if err != nil {
		return Guru{}, err
	}
	return l.AmbilGuru(ctx, id)
}

// ResetSandiGuru membangkitkan sandi baru, menghapus semua sesi_login guru di tx yang sama, dan mengembalikan sandi sekali.
func (l *Layanan) ResetSandiGuru(ctx context.Context, pelakuID, id uint64) (Guru, string, error) {
	sandi, err := bangkitkanSandi()
	if err != nil {
		return Guru{}, "", err
	}
	hash, err := auth.Hash(sandi)
	if err != nil {
		return Guru{}, "", fmt.Errorf("master: hash reset sandi guru: %w", err)
	}

	var g Guru
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(
			ctx,
			`SELECT username, nama, aktif FROM pengguna WHERE id = ? AND peran = 'guru' FOR UPDATE`,
			id,
		).Scan(&g.Username, &g.Nama, &g.Aktif)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrGuruTidakAda
		}
		if err != nil {
			return fmt.Errorf("master: kunci guru reset: %w", err)
		}

		if _, err := tx.ExecContext(
			ctx,
			`UPDATE pengguna SET password_hash = ? WHERE id = ? AND peran = 'guru'`,
			hash, id,
		); err != nil {
			return fmt.Errorf("master: update sandi guru: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM sesi_login WHERE pengguna_id = ?`, id); err != nil {
			return fmt.Errorf("master: hapus sesi_login reset guru: %w", err)
		}

		return audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(pelakuID),
			Aksi:       audit.AksiGuruResetSandi,
			Objek:      objekPengguna,
			ObjekID:    int64(id),
			Detail: map[string]any{
				"username": g.Username,
			},
		})
	})
	if err != nil {
		return Guru{}, "", err
	}
	g.ID = id
	g.Mapel = []string{}
	return g, sandi, nil
}

// HapusGuru menghapus akun guru bila tidak dirujuk data ujian/penilaian/buka kunci.
func (l *Layanan) HapusGuru(ctx context.Context, pelakuID, id uint64) error {
	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var username string
		err := tx.QueryRowContext(
			ctx,
			`SELECT username FROM pengguna WHERE id = ? AND peran = 'guru' FOR UPDATE`,
			id,
		).Scan(&username)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrGuruTidakAda
		}
		if err != nil {
			return fmt.Errorf("master: kunci guru hapus: %w", err)
		}

		if _, err := tx.ExecContext(ctx, `DELETE FROM pengguna WHERE id = ? AND peran = 'guru'`, id); err != nil {
			if nomorMySQL(err) == kodeFKDirujuk {
				return ErrGuruDipakai
			}
			return fmt.Errorf("master: delete guru: %w", err)
		}

		return audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(pelakuID),
			Aksi:       audit.AksiGuruHapus,
			Objek:      objekPengguna,
			ObjekID:    int64(id),
			Detail: map[string]any{
				"username": username,
			},
		})
	})
}
