package penilaian

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"cbt-go/internal/akses"
	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/db"
	"cbt-go/internal/galat"
	"cbt-go/internal/peserta"
)

// ErrInputEssay: masukan skor essay tidak sah (400).
var ErrInputEssay = fmt.Errorf("penilaian: input nilai essay tidak sah: %w", galat.ErrTidakValid)

// MaksMasukanSkor membatasi satu panggilan Simpan (450 siswa x 40 soal essay masih muat).
const MaksMasukanSkor = 20000

// MasukanSkor adalah satu sel papan nilai. SkorSeratus nil mengosongkan skor
// (soal kembali belum dinilai); selain itu 0..bobot soal, satuan seratusan.
type MasukanSkor struct {
	SesiID      uint64
	SoalID      uint64
	SkorSeratus *int
}

// SoalEssay adalah kolom papan nilai.
type SoalEssay struct {
	ID           uint64
	Urutan       int
	Pertanyaan   string
	BobotSeratus int
	Tipe         bank.Tipe // essay_kertas atau essay_ketik
}

// BarisEssay adalah satu siswa (sesi selesai). Skor[soalID] nil/tidak ada = belum dinilai.
type BarisEssay struct {
	SesiID        uint64
	NIS           string
	NomorPeserta  string
	Nama          string
	Kelas         string
	StatusKoreksi string
	NilaiAkhir    *int
	Skor          map[uint64]*int
	Jawaban       map[uint64]string // jawaban ketikan siswa per soal essay_ketik; kosong untuk essay kertas
}

// PapanEssay adalah tabel siswa x soal essay untuk satu ujian.
type PapanEssay struct {
	UjianID uint64
	Judul   string
	Soal    []SoalEssay
	Baris   []BarisEssay
}

// LayananEssay menjalankan aturan input nilai essay kertas (NL-04, G-018).
type LayananEssay struct {
	conn  *sql.DB
	akses *akses.Pemeriksa
}

// BaruLayananEssay membuat LayananEssay.
func BaruLayananEssay(conn *sql.DB, a *akses.Pemeriksa) *LayananEssay {
	return &LayananEssay{conn: conn, akses: a}
}

// Papan membaca soal essay dan sesi selesai beserta skor tersimpan. Hanya admin
// atau guru pengampu mapel ujian.
func (l *LayananEssay) Papan(ctx context.Context, p auth.Pelaku, ujianID uint64) (PapanEssay, error) {
	if err := l.akses.BolehKelolaUjian(ctx, p, ujianID); err != nil {
		return PapanEssay{}, err
	}
	out := PapanEssay{UjianID: ujianID, Soal: []SoalEssay{}, Baris: []BarisEssay{}}
	if err := l.conn.QueryRowContext(ctx, `SELECT judul FROM ujian WHERE id=?`, ujianID).Scan(&out.Judul); errors.Is(err, sql.ErrNoRows) {
		return PapanEssay{}, galat.ErrTidakDitemukan
	} else if err != nil {
		return PapanEssay{}, fmt.Errorf("penilaian: baca ujian: %w", err)
	}

	rs, err := l.conn.QueryContext(ctx, `SELECT id,urutan,pertanyaan,CAST(bobot*100 AS UNSIGNED),tipe FROM soal WHERE ujian_id=? AND tipe IN ('essay_kertas','essay_ketik') ORDER BY urutan,id`, ujianID)
	if err != nil {
		return PapanEssay{}, fmt.Errorf("penilaian: muat soal essay: %w", err)
	}
	defer rs.Close()
	for rs.Next() {
		var s SoalEssay
		if err := rs.Scan(&s.ID, &s.Urutan, &s.Pertanyaan, &s.BobotSeratus, &s.Tipe); err != nil {
			return PapanEssay{}, fmt.Errorf("penilaian: baca soal essay: %w", err)
		}
		out.Soal = append(out.Soal, s)
	}
	if err := rs.Err(); err != nil {
		return PapanEssay{}, fmt.Errorf("penilaian: iterasi soal essay: %w", err)
	}

	// Kelas dari peta peserta ujian (riwayat), sama dengan rekap (HO-359 #6).
	rb, err := l.conn.QueryContext(ctx, `SELECT s.id,sw.nis,sw.nomor_peserta,sw.nama,k.nama,s.status_koreksi,s.nilai_akhir
		FROM sesi_ujian s JOIN siswa sw ON sw.id=s.siswa_id
		LEFT JOIN (`+peserta.PetaSQL+`) r ON r.ujian_id=s.ujian_id AND r.siswa_id=s.siswa_id
		JOIN kelas k ON k.id=COALESCE(r.kelas_id,sw.kelas_id)
		WHERE s.ujian_id=? AND s.status='selesai' ORDER BY k.nama,sw.nama,s.id`, ujianID)
	if err != nil {
		return PapanEssay{}, fmt.Errorf("penilaian: muat sesi selesai: %w", err)
	}
	defer rb.Close()
	idx := map[uint64]int{}
	for rb.Next() {
		var b BarisEssay
		var akhir sql.NullInt64
		if err := rb.Scan(&b.SesiID, &b.NIS, &b.NomorPeserta, &b.Nama, &b.Kelas, &b.StatusKoreksi, &akhir); err != nil {
			return PapanEssay{}, fmt.Errorf("penilaian: baca sesi selesai: %w", err)
		}
		if akhir.Valid {
			v := int(akhir.Int64)
			b.NilaiAkhir = &v
		}
		b.Skor = map[uint64]*int{}
		b.Jawaban = map[uint64]string{}
		idx[b.SesiID] = len(out.Baris)
		out.Baris = append(out.Baris, b)
	}
	if err := rb.Err(); err != nil {
		return PapanEssay{}, fmt.Errorf("penilaian: iterasi sesi selesai: %w", err)
	}

	rj, err := l.conn.QueryContext(ctx, `SELECT j.sesi_id,j.soal_id,j.isi FROM jawaban j JOIN soal q ON q.id=j.soal_id JOIN sesi_ujian s ON s.id=j.sesi_id
		WHERE s.ujian_id=? AND s.status='selesai' AND q.tipe='essay_ketik'`, ujianID)
	if err != nil {
		return PapanEssay{}, fmt.Errorf("penilaian: muat jawaban essay: %w", err)
	}
	defer rj.Close()
	for rj.Next() {
		var sesiID, soalID uint64
		var isi []byte
		if err := rj.Scan(&sesiID, &soalID, &isi); err != nil {
			return PapanEssay{}, fmt.Errorf("penilaian: baca jawaban essay: %w", err)
		}
		var teks *string
		if json.Unmarshal(isi, &teks) == nil && teks != nil {
			if i, ok := idx[sesiID]; ok {
				out.Baris[i].Jawaban[soalID] = *teks
			}
		}
	}
	if err := rj.Err(); err != nil {
		return PapanEssay{}, fmt.Errorf("penilaian: iterasi jawaban essay: %w", err)
	}

	rn, err := l.conn.QueryContext(ctx, `SELECT n.sesi_id,n.soal_id,CAST(LEAST(n.skor,q.bobot)*100 AS UNSIGNED)
        FROM nilai_essay n JOIN sesi_ujian s ON s.id=n.sesi_id JOIN soal q ON q.id=n.soal_id AND q.ujian_id=s.ujian_id
        WHERE s.ujian_id=? AND s.status='selesai' AND q.tipe IN ('essay_kertas','essay_ketik')`, ujianID)
	if err != nil {
		return PapanEssay{}, fmt.Errorf("penilaian: muat skor essay: %w", err)
	}
	defer rn.Close()
	for rn.Next() {
		var sesiID, soalID uint64
		var skor int
		if err := rn.Scan(&sesiID, &soalID, &skor); err != nil {
			return PapanEssay{}, fmt.Errorf("penilaian: baca skor essay: %w", err)
		}
		if i, ok := idx[sesiID]; ok {
			v := skor
			out.Baris[i].Skor[soalID] = &v
		}
	}
	if err := rn.Err(); err != nil {
		return PapanEssay{}, fmt.Errorf("penilaian: iterasi skor essay: %w", err)
	}
	return out, nil
}

// Simpan menulis atau mengosongkan skor essay lalu menghitung ulang sesi yang
// tersentuh, semuanya satu transaksi: salah satu masukan tidak sah membatalkan
// semuanya. Sesi harus selesai dan soal harus essay_kertas milik ujian yang sama.
func (l *LayananEssay) Simpan(ctx context.Context, p auth.Pelaku, ujianID uint64, masukan []MasukanSkor) error {
	if len(masukan) == 0 {
		return fmt.Errorf("%w: tidak ada skor", ErrInputEssay)
	}
	if len(masukan) > MaksMasukanSkor {
		return fmt.Errorf("%w: maksimal %d skor per simpan", ErrInputEssay, MaksMasukanSkor)
	}
	type kunciSel struct{ sesi, soal uint64 }
	lihat := make(map[kunciSel]struct{}, len(masukan))
	for _, m := range masukan {
		if m.SkorSeratus != nil && *m.SkorSeratus < 0 {
			return fmt.Errorf("%w: skor tidak boleh negatif", ErrInputEssay)
		}
		k := kunciSel{m.SesiID, m.SoalID}
		if _, dup := lihat[k]; dup {
			return fmt.Errorf("%w: sel ganda", ErrInputEssay)
		}
		lihat[k] = struct{}{}
	}
	if err := l.akses.BolehKelolaUjian(ctx, p, ujianID); err != nil {
		return err
	}

	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var ada uint64
		if err := tx.QueryRowContext(ctx, `SELECT id FROM ujian WHERE id=? FOR UPDATE`, ujianID).Scan(&ada); errors.Is(err, sql.ErrNoRows) {
			return galat.ErrTidakDitemukan
		} else if err != nil {
			return fmt.Errorf("penilaian: kunci ujian: %w", err)
		}
		sesiSelesai, err := kunciSesiNilai(ctx, tx, ujianID)
		if err != nil {
			return err
		}
		bobot, err := bobotEssay(ctx, tx, ujianID)
		if err != nil {
			return err
		}
		set := make(map[uint64]struct{}, len(sesiSelesai))
		for _, id := range sesiSelesai {
			set[id] = struct{}{}
		}

		tulis, err := tx.PrepareContext(ctx, `INSERT INTO nilai_essay (sesi_id,soal_id,skor,dinilai_oleh) VALUES (?,?,?,?) AS baru
			ON DUPLICATE KEY UPDATE skor=baru.skor, dinilai_oleh=baru.dinilai_oleh, dinilai_pada=CURRENT_TIMESTAMP`)
		if err != nil {
			return fmt.Errorf("penilaian: siapkan simpan skor: %w", err)
		}
		defer tulis.Close()
		hapus, err := tx.PrepareContext(ctx, `DELETE FROM nilai_essay WHERE sesi_id=? AND soal_id=?`)
		if err != nil {
			return fmt.Errorf("penilaian: siapkan hapus skor: %w", err)
		}
		defer hapus.Close()

		tersentuh := map[uint64]struct{}{}
		dikosongkan := 0
		for _, m := range masukan {
			if _, ok := set[m.SesiID]; !ok {
				return fmt.Errorf("%w: sesi %d bukan sesi selesai ujian ini", ErrInputEssay, m.SesiID)
			}
			maks, ok := bobot[m.SoalID]
			if !ok {
				return fmt.Errorf("%w: soal %d bukan essay kertas ujian ini", ErrInputEssay, m.SoalID)
			}
			if m.SkorSeratus == nil {
				if _, err := hapus.ExecContext(ctx, m.SesiID, m.SoalID); err != nil {
					return fmt.Errorf("penilaian: kosongkan skor: %w", err)
				}
				dikosongkan++
			} else {
				if *m.SkorSeratus > maks {
					return fmt.Errorf("%w: skor melebihi bobot soal %d", ErrInputEssay, m.SoalID)
				}
				if _, err := tulis.ExecContext(ctx, m.SesiID, m.SoalID, desimalNilai(*m.SkorSeratus), p.ID); err != nil {
					return fmt.Errorf("penilaian: simpan skor: %w", err)
				}
			}
			tersentuh[m.SesiID] = struct{}{}
		}

		ids := make([]uint64, 0, len(tersentuh))
		for id := range tersentuh {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		if err := HitungBanyak(ctx, tx, ids); err != nil {
			return err
		}
		return audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(p.ID),
			Aksi:       audit.AksiNilaiEssay,
			Objek:      "ujian",
			ObjekID:    int64(ujianID),
			Detail:     map[string]any{"jumlah": len(masukan), "dikosongkan": dikosongkan, "sesi": len(ids)},
		})
	})
}

func bobotEssay(ctx context.Context, tx *sql.Tx, ujianID uint64) (map[uint64]int, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id,CAST(bobot*100 AS UNSIGNED) FROM soal WHERE ujian_id=? AND tipe IN (?,?)`, ujianID, string(bank.TipeEssayKertas), string(bank.TipeEssayKetik))
	if err != nil {
		return nil, fmt.Errorf("penilaian: muat bobot essay: %w", err)
	}
	defer rows.Close()
	out := map[uint64]int{}
	for rows.Next() {
		var id uint64
		var b int
		if err := rows.Scan(&id, &b); err != nil {
			return nil, fmt.Errorf("penilaian: baca bobot essay: %w", err)
		}
		out[id] = b
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("penilaian: iterasi bobot essay: %w", err)
	}
	return out, nil
}
