package sesi

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"cbt-go/internal/akses"
	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/db"
	"cbt-go/internal/galat"
	"cbt-go/internal/peserta"
)

// DaftarSusulan memuat peserta aktif ujian yang belum mulai mengerjakan (tanpa sesi atau sesi
// belum_mulai), terurut nama. Hanya yang berwenang atas ujian.
func (l *LayananDB) DaftarSusulan(ctx context.Context, oleh auth.Pelaku, ujianID uint64) ([]Susulan, error) {
	if ujianID == 0 {
		return nil, ErrInputTidakSah
	}
	if err := l.akses.BolehKelolaUjian(ctx, oleh, ujianID); err != nil {
		return nil, err
	}
	rows, err := l.conn.QueryContext(ctx, `SELECT s.id,s.nomor_peserta,s.nama,k.nama,su.id IS NOT NULL,su.susulan_mulai,su.susulan_selesai,su.susulan_catatan
 FROM siswa s JOIN kelas k ON k.id=s.kelas_id
 JOIN ujian_kelas uk ON uk.kelas_id=s.kelas_id AND uk.ujian_id=?
 LEFT JOIN sesi_ujian su ON su.ujian_id=uk.ujian_id AND su.siswa_id=s.id
 WHERE s.aktif=TRUE AND (su.id IS NULL OR su.status='belum_mulai')
 ORDER BY s.nama,s.id`, ujianID)
	if err != nil {
		return nil, fmt.Errorf("sesi: daftar susulan: %w", err)
	}
	defer rows.Close()
	out := []Susulan{}
	for rows.Next() {
		var v Susulan
		var mulai, selesai sql.NullTime
		var catatan sql.NullString
		if err := rows.Scan(&v.SiswaID, &v.NIS, &v.Nama, &v.Kelas, &v.SesiAda, &mulai, &selesai, &catatan); err != nil {
			return nil, fmt.Errorf("sesi: daftar susulan: %w", err)
		}
		if mulai.Valid {
			v.Mulai = &mulai.Time
		}
		if selesai.Valid {
			v.Selesai = &selesai.Time
		}
		v.Catatan = catatan.String
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("sesi: daftar susulan: %w", err)
	}
	return out, nil
}

// Jadwalkan menetapkan jendela susulan untuk beberapa siswa sekaligus, atomik: satu siswa tidak sah
// membatalkan semuanya. Jadwal lama siswa yang sama ditimpa. Mengembalikan jumlah siswa.
func (l *LayananDB) Jadwalkan(ctx context.Context, oleh auth.Pelaku, j JadwalSusulan) (int, error) {
	catatan := strings.TrimSpace(j.Catatan)
	ids := unikID(j.SiswaIDs)
	if j.UjianID == 0 || len(ids) == 0 || len(ids) > MaksSiswaSusulan || utf8.RuneCountInString(catatan) > MaksCatatanSusulan || j.Mulai.IsZero() || j.Selesai.IsZero() {
		return 0, ErrInputTidakSah
	}
	if !j.Selesai.After(j.Mulai) {
		return 0, ErrJendelaSusulan
	}
	if err := akses.WajibAdmin(oleh); err != nil {
		return 0, err
	}
	var catatanDB any
	if catatan != "" {
		catatanDB = catatan
	}
	err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var durasi int
		var pesertaBeku bool
		if err := tx.QueryRowContext(ctx, "SELECT durasi_menit, peserta_beku FROM ujian WHERE id=? FOR SHARE", j.UjianID).Scan(&durasi, &pesertaBeku); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrBukanPeserta
			}
			return err
		}
		if j.Selesai.Sub(j.Mulai) < time.Duration(durasi)*time.Minute {
			return ErrJendelaSusulan
		}
		sah, err := bacaIDSesi(ctx, tx, `SELECT s.id FROM siswa s JOIN ujian_kelas uk ON uk.kelas_id=s.kelas_id AND uk.ujian_id=?
 WHERE s.aktif=TRUE AND s.id IN (`+tandaIDSesi(ids)+`) ORDER BY s.id FOR UPDATE`, append([]any{j.UjianID}, argIDSesi(ids)...)...)
		if err != nil {
			return err
		}
		if len(sah) != len(ids) {
			return ErrBukanPeserta
		}
		rows, err := tx.QueryContext(ctx, `SELECT siswa_id,status FROM sesi_ujian WHERE ujian_id=? AND siswa_id IN (`+tandaIDSesi(ids)+`) ORDER BY siswa_id FOR UPDATE`,
			append([]any{j.UjianID}, argIDSesi(ids)...)...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var sid uint64
			var st Status
			if err := rows.Scan(&sid, &st); err != nil {
				return err
			}
			switch st {
			case StatusBelumMulai:
			case StatusSelesai:
				return ErrSudahSelesai
			default:
				return ErrSusulanTidakBisa
			}
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if err := rows.Close(); err != nil {
			return err
		}
		for _, sid := range ids {
			var raw [8]byte
			if _, err := rand.Read(raw[:]); err != nil {
				return err
			}
			var seed uint64
			for _, b := range raw {
				seed = seed<<8 | uint64(b)
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO sesi_ujian(ujian_id,siswa_id,status,seed_acak,susulan_mulai,susulan_selesai,susulan_catatan,susulan_oleh)
 VALUES (?,?,'belum_mulai',?,?,?,?,?)
 ON DUPLICATE KEY UPDATE susulan_mulai=VALUES(susulan_mulai),susulan_selesai=VALUES(susulan_selesai),susulan_catatan=VALUES(susulan_catatan),susulan_oleh=VALUES(susulan_oleh)`,
				j.UjianID, sid, seed, j.Mulai, j.Selesai, catatanDB, oleh.ID); err != nil {
				return err
			}
			if pesertaBeku {
				if err := peserta.CatatSesi(ctx, tx, j.UjianID, sid); err != nil {
					return err
				}
			}
		}
		return audit.Catat(ctx, tx, audit.Entri{PenggunaID: int64(oleh.ID), Aksi: audit.AksiSesiSusulan, Objek: "ujian", ObjekID: int64(j.UjianID),
			Detail: map[string]any{"jumlah": len(ids), "mulai": j.Mulai.Format("2006-01-02 15:04"), "selesai": j.Selesai.Format("2006-01-02 15:04")}})
	})
	if err != nil {
		for _, sentinel := range []error{ErrBukanPeserta, ErrSudahSelesai, ErrSusulanTidakBisa, ErrJendelaSusulan} {
			if errors.Is(err, sentinel) {
				return 0, sentinel
			}
		}
		return 0, fmt.Errorf("sesi: jadwalkan susulan: %w", err)
	}
	return len(ids), nil
}

// BatalkanSusulan menghapus jadwal susulan satu siswa. Sesi harus belum_mulai dan punya jadwal;
// selain itu ErrSesiTidakAda (404).
func (l *LayananDB) BatalkanSusulan(ctx context.Context, oleh auth.Pelaku, ujianID, siswaID uint64) error {
	if ujianID == 0 || siswaID == 0 {
		return ErrInputTidakSah
	}
	if err := akses.WajibAdmin(oleh); err != nil {
		return err
	}
	err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		r, err := tx.ExecContext(ctx, `UPDATE sesi_ujian SET susulan_mulai=NULL,susulan_selesai=NULL,susulan_catatan=NULL,susulan_oleh=NULL
 WHERE ujian_id=? AND siswa_id=? AND status='belum_mulai' AND susulan_mulai IS NOT NULL`, ujianID, siswaID)
		if err != nil {
			return err
		}
		n, err := r.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrSesiTidakAda
		}
		return audit.Catat(ctx, tx, audit.Entri{PenggunaID: int64(oleh.ID), Aksi: audit.AksiSesiSusulanBatal, Objek: "ujian", ObjekID: int64(ujianID), Detail: map[string]any{"siswa_id": siswaID}})
	})
	if err != nil {
		if errors.Is(err, ErrSesiTidakAda) {
			return ErrSesiTidakAda
		}
		return fmt.Errorf("sesi: batalkan susulan: %w", err)
	}
	return nil
}

// ResetSesi menghapus sesi beserta jawaban, nilai essay, pelanggaran, dan riwayat buka kunci
// (CASCADE) agar siswa bisa mengerjakan dari awal. siswaID 0 = semua peserta ujian. Jadwal susulan ikut
// terhapus. Sesi yang sedang berjalan ikut dihapus: klien siswa akan menerima 404 pada detak berikutnya.
// Hanya admin (SE-07, G-122): guru pengampu tidak boleh menghapus jawaban peserta.
func (l *LayananDB) ResetSesi(ctx context.Context, oleh auth.Pelaku, ujianID, siswaID uint64) (ResetHasil, error) {
	if ujianID == 0 {
		return ResetHasil{}, ErrInputTidakSah
	}
	if err := akses.WajibAdmin(oleh); err != nil {
		return ResetHasil{}, err
	}
	var n int64
	err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		q := "DELETE FROM sesi_ujian WHERE ujian_id=?"
		args := []any{ujianID}
		if siswaID != 0 {
			q += " AND siswa_id=?"
			args = append(args, siswaID)
		}
		r, err := tx.ExecContext(ctx, q, args...)
		if err != nil {
			return err
		}
		if n, err = r.RowsAffected(); err != nil {
			return err
		}
		if siswaID != 0 && n == 0 {
			return ErrSesiTidakAda
		}
		return audit.Catat(ctx, tx, audit.Entri{PenggunaID: int64(oleh.ID), Aksi: audit.AksiSesiReset, Objek: "ujian", ObjekID: int64(ujianID), Detail: map[string]any{"siswa_id": siswaID, "jumlah": n}})
	})
	if err != nil {
		if errors.Is(err, ErrSesiTidakAda) || errors.Is(err, galat.ErrTidakDitemukan) {
			return ResetHasil{}, ErrSesiTidakAda
		}
		return ResetHasil{}, fmt.Errorf("sesi: reset: %w", err)
	}
	return ResetHasil{Jumlah: n}, nil
}

func unikID(in []uint64) []uint64 {
	seen := make(map[uint64]struct{}, len(in))
	out := make([]uint64, 0, len(in))
	for _, id := range in {
		if id == 0 {
			return nil
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}
