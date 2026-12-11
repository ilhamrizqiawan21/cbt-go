package master

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"

	"cbt-go/internal/audit"
	"cbt-go/internal/db"
	"cbt-go/internal/galat"
)

// Aksi massal yang tersedia pada daftar siswa.
const (
	AksiSiswaAktifkan    = "aktifkan"
	AksiSiswaNonaktifkan = "nonaktifkan"
	AksiSiswaPindahKelas = "pindah_kelas"
	AksiSiswaResetPIN    = "reset_pin"
	AksiSiswaLuluskan    = "luluskan"
)

var (
	ErrAksiMassalInput        = fmt.Errorf("master: input aksi massal tidak sah: %w", galat.ErrTidakValid)
	ErrAksiMassalBatas        = fmt.Errorf("master: jumlah siswa aksi massal melebihi batas: %w", galat.ErrTidakValid)
	ErrSiswaSudahLulus        = fmt.Errorf("master: siswa sudah lulus: %w", galat.ErrKonflik)
	ErrSiswaLulusTingkat      = fmt.Errorf("master: hanya siswa kelas 9 yang dapat diluluskan: %w", galat.ErrTidakValid)
	ErrSiswaMassalSedangUjian = fmt.Errorf("master: siswa sedang ujian: %w", galat.ErrKonflik)
)

// SiswaMassalSedangUjianError membawa nama siswa untuk pesan UI tanpa
// memaksa lapisan HTTP menampilkan detail galat SQL/domain mentah.
type SiswaMassalSedangUjianError struct {
	Nama string
}

func (e *SiswaMassalSedangUjianError) Error() string {
	return fmt.Sprintf("master: siswa sedang ujian: %s", e.Nama)
}

func (e *SiswaMassalSedangUjianError) Unwrap() error { return ErrSiswaMassalSedangUjian }

// HasilAksiMassal berisi PIN mentah yang hanya boleh ditampilkan sekali.
// Untuk aksi selain reset_pin, Siswa kosong.
type HasilAksiMassal struct {
	Siswa []SiswaTerimpor
}

const maksSiswaAksiMassal = 50

// AksiMassalSiswa menjalankan satu aksi pada paling banyak 50 siswa dalam satu
// transaksi. Semua siswa dikunci sekaligus sehingga ID asing menggagalkan
// seluruh aksi tanpa perubahan.
func (l *Layanan) AksiMassalSiswa(ctx context.Context, pelakuID uint64, ids []uint64, aksi string, kelasID uint64) (HasilAksiMassal, error) {
	ids, err := validasiIDMassal(ids)
	if err != nil {
		return HasilAksiMassal{}, err
	}
	if aksi != AksiSiswaAktifkan && aksi != AksiSiswaNonaktifkan && aksi != AksiSiswaPindahKelas && aksi != AksiSiswaResetPIN && aksi != AksiSiswaLuluskan {
		return HasilAksiMassal{}, fmt.Errorf("%w: aksi %q", ErrAksiMassalInput, aksi)
	}
	if aksi == AksiSiswaPindahKelas && kelasID == 0 {
		return HasilAksiMassal{}, fmt.Errorf("%w: kelas tujuan wajib dipilih", ErrAksiMassalInput)
	}

	// Argon2 mahal dan tidak boleh menahan kunci DB. PIN dibangkitkan dan di-hash
	// sebelum tx, seperti SimpanImpor.
	pinMentah := make(map[uint64]string)
	pinHash := make(map[uint64]string)
	if aksi == AksiSiswaResetPIN {
		mentah := make([]string, len(ids))
		for i := range ids {
			mentah[i], err = bangkitkanPIN()
			if err != nil {
				return HasilAksiMassal{}, err
			}
			pinMentah[ids[i]] = mentah[i]
		}
		hashes, err := hashPINParalel(ctx, mentah)
		if err != nil {
			return HasilAksiMassal{}, err
		}
		for i, id := range ids {
			pinHash[id] = hashes[i]
		}
	}

	var hasil HasilAksiMassal
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		if aksi == AksiSiswaPindahKelas {
			var ada uint64
			err := tx.QueryRowContext(ctx, `SELECT id FROM kelas WHERE id = ? FOR SHARE`, kelasID).Scan(&ada)
			if errors.Is(err, sql.ErrNoRows) {
				return ErrKelasTidakAda
			}
			if err != nil {
				return fmt.Errorf("master: cek kelas tujuan aksi massal: %w", err)
			}
		}

		ph := placeholders(len(ids))
		args := make([]any, len(ids))
		for i, id := range ids {
			args[i] = id
		}
		rows, err := tx.QueryContext(ctx,
			`SELECT s.id, s.nis, s.nama, s.kelas_id, k.nama, s.aktif, k.tingkat, s.lulus_pada IS NOT NULL
			 FROM siswa s JOIN kelas k ON k.id = s.kelas_id
			 WHERE s.id IN (`+ph+`) ORDER BY s.id FOR UPDATE`, args...)
		if err != nil {
			return fmt.Errorf("master: kunci siswa massal: %w", err)
		}
		terpilih := make([]Siswa, 0, len(ids))
		for rows.Next() {
			var s Siswa
			var tingkat int
			if err := rows.Scan(&s.ID, &s.NIS, &s.Nama, &s.KelasID, &s.NamaKelas, &s.Aktif, &tingkat, &s.Lulus); err != nil {
				_ = rows.Close()
				return fmt.Errorf("master: baca siswa massal: %w", err)
			}
			if aksi == AksiSiswaLuluskan && tingkat != TingkatMaks {
				_ = rows.Close()
				return ErrSiswaLulusTingkat
			}
			if s.Lulus && (aksi == AksiSiswaAktifkan || aksi == AksiSiswaPindahKelas) {
				_ = rows.Close()
				return ErrSiswaSudahLulus
			}
			terpilih = append(terpilih, s)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return fmt.Errorf("master: iterasi siswa massal: %w", err)
		}
		_ = rows.Close()
		if len(terpilih) != len(ids) {
			return ErrSiswaTidakAda
		}

		cabutAkses := aksi == AksiSiswaNonaktifkan || aksi == AksiSiswaLuluskan
		if cabutAkses {
			var nama string
			err := tx.QueryRowContext(ctx,
				`SELECT s.nama
				 FROM sesi_ujian u JOIN siswa s ON s.id = u.siswa_id
				 WHERE u.siswa_id IN (`+ph+`) AND u.status IN ('sedang_ujian','keluar_paksa')
				 ORDER BY s.id LIMIT 1 FOR UPDATE`, args...).Scan(&nama)
			if err == nil {
				return &SiswaMassalSedangUjianError{Nama: nama}
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("master: cek sesi siswa massal: %w", err)
			}
		}

		switch aksi {
		case AksiSiswaLuluskan:
			if _, err := tx.ExecContext(ctx, `UPDATE siswa SET aktif = FALSE, lulus_pada = NOW() WHERE lulus_pada IS NULL AND id IN (`+ph+`)`, args...); err != nil {
				return fmt.Errorf("master: luluskan siswa massal: %w", err)
			}
		case AksiSiswaAktifkan, AksiSiswaNonaktifkan:
			aktif := aksi == AksiSiswaAktifkan
			if _, err := tx.ExecContext(ctx, `UPDATE siswa SET aktif = ? WHERE id IN (`+ph+`)`, append([]any{aktif}, args...)...); err != nil {
				return fmt.Errorf("master: ubah status siswa massal: %w", err)
			}
		case AksiSiswaPindahKelas:
			if _, err := tx.ExecContext(ctx, `UPDATE siswa SET kelas_id = ? WHERE id IN (`+ph+`)`, append([]any{kelasID}, args...)...); err != nil {
				return fmt.Errorf("master: pindah kelas siswa massal: %w", err)
			}
		case AksiSiswaResetPIN:
			var kasus strings.Builder
			kasus.WriteString("CASE id")
			updateArgs := make([]any, 0, len(ids)*2+len(ids))
			for _, id := range ids {
				kasus.WriteString(" WHEN ? THEN ?")
				updateArgs = append(updateArgs, id, pinHash[id])
			}
			kasus.WriteString(" ELSE pin_hash END")
			updateArgs = append(updateArgs, args...)
			if _, err := tx.ExecContext(ctx, `UPDATE siswa SET pin_hash = `+kasus.String()+` WHERE id IN (`+ph+`)`, updateArgs...); err != nil {
				return fmt.Errorf("master: reset PIN siswa massal: %w", err)
			}
		}

		if cabutAkses || aksi == AksiSiswaResetPIN {
			if _, err := tx.ExecContext(ctx, `DELETE FROM sesi_login WHERE siswa_id IN (`+ph+`)`, args...); err != nil {
				return fmt.Errorf("master: hapus sesi login siswa massal: %w", err)
			}
		}

		if err := audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(pelakuID),
			Aksi:       audit.AksiSiswaMassal,
			Objek:      objekSiswa,
			Detail: map[string]any{
				"aksi":   aksi,
				"jumlah": len(ids),
				"ids":    ids,
			},
		}); err != nil {
			return fmt.Errorf("master: catat audit %s: %w", audit.AksiSiswaMassal, err)
		}

		if aksi == AksiSiswaResetPIN {
			hasil.Siswa = make([]SiswaTerimpor, len(terpilih))
			for i, s := range terpilih {
				hasil.Siswa[i] = SiswaTerimpor{ID: s.ID, NIS: s.NIS, Nama: s.Nama, NamaKelas: s.NamaKelas, PIN: pinMentah[s.ID]}
			}
		}
		return nil
	})
	if err != nil {
		return HasilAksiMassal{}, err
	}
	return hasil, nil
}

func validasiIDMassal(ids []uint64) ([]uint64, error) {
	if len(ids) == 0 {
		return nil, fmt.Errorf("%w: pilih sedikitnya satu siswa", ErrAksiMassalInput)
	}
	if len(ids) > maksSiswaAksiMassal {
		return nil, ErrAksiMassalBatas
	}
	ids = append([]uint64(nil), ids...)
	for _, id := range ids {
		if id == 0 {
			return nil, fmt.Errorf("%w: ID siswa tidak sah", ErrAksiMassalInput)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for i := 1; i < len(ids); i++ {
		if ids[i] == ids[i-1] {
			return nil, fmt.Errorf("%w: siswa dipilih lebih dari sekali", ErrAksiMassalInput)
		}
	}
	return ids, nil
}

func placeholders(n int) string {
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}
