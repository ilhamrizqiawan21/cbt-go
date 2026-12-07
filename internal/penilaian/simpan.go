package penilaian

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"

	"cbt-go/internal/bank"
	"cbt-go/internal/db"
)

const tulisNilaiSQL = `UPDATE sesi_ujian SET skor_otomatis=?,skor_essay=?,nilai_akhir=?,status_koreksi=? WHERE id=? AND status='selesai'`

// HitungSesi memakai transaksi dan kunci sesi milik pemanggil; tidak melakukan commit.
func HitungSesi(ctx context.Context, tx *sql.Tx, sesiID uint64) error {
	var ujianID uint64
	var status string
	if err := tx.QueryRowContext(ctx, "SELECT ujian_id,status FROM sesi_ujian WHERE id=?", sesiID).Scan(&ujianID, &status); err != nil {
		return fmt.Errorf("penilaian: baca sesi: %w", err)
	}
	if status != "selesai" {
		return fmt.Errorf("penilaian: sesi %d: %w", sesiID, ErrSesiBelumSelesai)
	}
	soal, err := bacaSoalNilai(ctx, tx, ujianID)
	if err != nil {
		return err
	}
	jawaban, err := bacaJawabanNilai(ctx, tx, "SELECT sesi_id,soal_id,isi FROM jawaban WHERE sesi_id=?", sesiID)
	if err != nil {
		return err
	}
	essay, err := bacaEssayNilai(ctx, tx, "SELECT sesi_id,soal_id,CAST(skor*100 AS UNSIGNED) FROM nilai_essay WHERE sesi_id=?", sesiID)
	if err != nil {
		return err
	}
	stmt, err := tx.PrepareContext(ctx, tulisNilaiSQL)
	if err != nil {
		return fmt.Errorf("penilaian: siapkan penulisan nilai: %w", err)
	}
	defer stmt.Close()
	if err := tulisNilaiSesi(ctx, stmt, sesiID, soal, jawaban[sesiID], essay[sesiID]); err != nil {
		return err
	}
	if err := stmt.Close(); err != nil {
		return fmt.Errorf("penilaian: tutup penulisan nilai: %w", err)
	}
	return nil
}

// HitungUlangUjian mengunci sesi selesai berurutan dan menulis seluruh nilai dalam satu transaksi.
func HitungUlangUjian(ctx context.Context, conn *sql.DB, ujianID uint64) (int, error) {
	jumlah := 0
	err := db.DalamTx(ctx, conn, func(tx *sql.Tx) error {
		ids, err := kunciSesiNilai(ctx, tx, ujianID)
		if err != nil {
			return err
		}
		if len(ids) == 0 {
			return nil
		}
		soal, err := bacaSoalNilai(ctx, tx, ujianID)
		if err != nil {
			return err
		}
		jawaban, err := bacaJawabanNilai(ctx, tx, `SELECT j.sesi_id,j.soal_id,j.isi FROM jawaban j JOIN sesi_ujian s ON s.id=j.sesi_id WHERE s.ujian_id=? AND s.status='selesai'`, ujianID)
		if err != nil {
			return err
		}
		essay, err := bacaEssayNilai(ctx, tx, `SELECT n.sesi_id,n.soal_id,CAST(n.skor*100 AS UNSIGNED) FROM nilai_essay n JOIN sesi_ujian s ON s.id=n.sesi_id WHERE s.ujian_id=? AND s.status='selesai'`, ujianID)
		if err != nil {
			return err
		}
		stmt, err := tx.PrepareContext(ctx, tulisNilaiSQL)
		if err != nil {
			return fmt.Errorf("penilaian: siapkan penulisan nilai: %w", err)
		}
		defer stmt.Close()
		for _, id := range ids {
			if err := tulisNilaiSesi(ctx, stmt, id, soal, jawaban[id], essay[id]); err != nil {
				return err
			}
		}
		if err := stmt.Close(); err != nil {
			return fmt.Errorf("penilaian: tutup penulisan nilai: %w", err)
		}
		jumlah = len(ids)
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("penilaian: hitung ulang ujian: %w", err)
	}
	return jumlah, nil
}

func kunciSesiNilai(ctx context.Context, tx *sql.Tx, ujianID uint64) ([]uint64, error) {
	rows, err := tx.QueryContext(ctx, "SELECT id FROM sesi_ujian WHERE ujian_id=? AND status='selesai' ORDER BY id FOR UPDATE", ujianID)
	if err != nil {
		return nil, fmt.Errorf("penilaian: kunci sesi: %w", err)
	}
	defer rows.Close()
	var ids []uint64
	for rows.Next() {
		var id uint64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("penilaian: baca ID sesi: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("penilaian: iterasi sesi: %w", err)
	}
	return ids, nil
}
func bacaSoalNilai(ctx context.Context, tx *sql.Tx, ujianID uint64) ([]Butir, error) {
	rows, err := tx.QueryContext(ctx, "SELECT id,tipe,kunci,CAST(bobot*100 AS UNSIGNED) FROM soal WHERE ujian_id=? ORDER BY urutan,id", ujianID)
	if err != nil {
		return nil, fmt.Errorf("penilaian: muat soal: %w", err)
	}
	defer rows.Close()
	var out []Butir
	for rows.Next() {
		var b Butir
		var kunci []byte
		if err := rows.Scan(&b.SoalID, &b.Tipe, &kunci, &b.BobotSeratus); err != nil {
			return nil, fmt.Errorf("penilaian: baca soal: %w", err)
		}
		b.Kunci = kunci
		out = append(out, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("penilaian: iterasi soal: %w", err)
	}
	return out, nil
}
func bacaJawabanNilai(ctx context.Context, tx *sql.Tx, query string, id uint64) (map[uint64]map[uint64]json.RawMessage, error) {
	rows, err := tx.QueryContext(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("penilaian: muat jawaban: %w", err)
	}
	defer rows.Close()
	out := make(map[uint64]map[uint64]json.RawMessage)
	for rows.Next() {
		var sesiID, soalID uint64
		var isi []byte
		if err := rows.Scan(&sesiID, &soalID, &isi); err != nil {
			return nil, fmt.Errorf("penilaian: baca jawaban: %w", err)
		}
		if out[sesiID] == nil {
			out[sesiID] = make(map[uint64]json.RawMessage)
		}
		out[sesiID][soalID] = isi
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("penilaian: iterasi jawaban: %w", err)
	}
	return out, nil
}
func bacaEssayNilai(ctx context.Context, tx *sql.Tx, query string, id uint64) (map[uint64]map[uint64]int, error) {
	rows, err := tx.QueryContext(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("penilaian: muat nilai essay: %w", err)
	}
	defer rows.Close()
	out := make(map[uint64]map[uint64]int)
	for rows.Next() {
		var sesiID, soalID uint64
		var skor int
		if err := rows.Scan(&sesiID, &soalID, &skor); err != nil {
			return nil, fmt.Errorf("penilaian: baca nilai essay: %w", err)
		}
		if out[sesiID] == nil {
			out[sesiID] = make(map[uint64]int)
		}
		out[sesiID][soalID] = skor
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("penilaian: iterasi nilai essay: %w", err)
	}
	return out, nil
}
func desimalNilai(v int) string { return fmt.Sprintf("%d.%02d", v/100, v%100) }
func tulisNilaiSesi(ctx context.Context, stmt *sql.Stmt, id uint64, soal []Butir, jawaban map[uint64]json.RawMessage, essay map[uint64]int) error {
	butir := slices.Clone(soal)
	lengkap := true
	for i := range butir {
		butir[i].Jawaban = jawaban[butir[i].SoalID]
		if butir[i].Tipe == bank.TipeEssayKertas {
			if _, ada := essay[butir[i].SoalID]; !ada {
				lengkap = false
			}
		}
	}
	hasil, err := Hitung(butir)
	if err != nil {
		return fmt.Errorf("penilaian: hitung sesi %d: %w", id, err)
	}
	skorEssay := 0
	for _, v := range essay {
		skorEssay += v
	}
	var essayDB any
	if len(essay) > 0 {
		essayDB = desimalNilai(skorEssay)
	}
	koreksi := "final"
	if hasil.AdaEssay && !lengkap {
		koreksi = "menunggu_essay"
	}
	if _, err := stmt.ExecContext(ctx, desimalNilai(hasil.SkorOtomatisSeratus), essayDB, NilaiAkhir(hasil.SkorOtomatisSeratus+skorEssay, hasil.MaksSeratus), koreksi, id); err != nil {
		return fmt.Errorf("penilaian: simpan nilai sesi %d: %w", id, err)
	}
	return nil
}
