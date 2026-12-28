package bank

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/db"
)

type soalAsalSalin struct {
	tipe         Tipe
	pertanyaan   string
	arahTeks     string
	gambar       sql.NullString
	opsi         sql.NullString
	kunci        sql.NullString
	bobotSeratus int
}

// Salin menyalin soal terpilih dari ujian asal ke akhir ujian tujuan dalam satu
// transaksi dan mengembalikan salinan baru, urut menurut urutan di tujuan.
func (l *LayananSoal) Salin(ctx context.Context, p auth.Pelaku, asalID, tujuanID uint64, soalID []uint64) ([]Soal, error) {
	if err := validasiMasukanSalin(asalID, tujuanID, soalID); err != nil {
		return nil, err
	}

	if err := l.akses.BolehKelolaUjian(ctx, p, asalID); err != nil {
		return nil, err
	}
	if err := l.akses.BolehKelolaUjian(ctx, p, tujuanID); err != nil {
		return nil, err
	}

	if err := l.cekUjianSatuMapel(ctx, asalID, tujuanID); err != nil {
		return nil, err
	}

	// Serialisasi dengan penghapusan berkas yang mungkin dirujuk soal asal.
	l.muGambar.Lock()
	defer l.muGambar.Unlock()
	var salinan []Soal
	if err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		if err := kunciUjianDanCekBerjalan(ctx, tx, p, tujuanID); err != nil {
			return err
		}

		sumber, err := ambilSoalAsalSalin(ctx, tx, asalID, soalID)
		if err != nil {
			return err
		}

		var jmlTujuan, maxUrutan int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*), COALESCE(MAX(urutan), 0) FROM soal WHERE ujian_id = ?`,
			tujuanID,
		).Scan(&jmlTujuan, &maxUrutan); err != nil {
			return fmt.Errorf("bank: hitung soal tujuan: %w", err)
		}
		if jmlTujuan+len(sumber) > MaksSoalPerUjian {
			return fmt.Errorf("%w: jumlah soal ujian tujuan melebihi batas %d", ErrInputSoal, MaksSoalPerUjian)
		}

		if err := sisipMassalSoalSalin(ctx, tx, tujuanID, maxUrutan, sumber); err != nil {
			return err
		}

		salinan, err = ambilSoalBaruSalin(ctx, tx, tujuanID, maxUrutan)
		if err != nil {
			return err
		}

		if err := audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(p.ID),
			Aksi:       audit.AksiSoalSalin,
			Objek:      "ujian",
			ObjekID:    int64(tujuanID),
			Detail: map[string]any{
				"asal_id": asalID,
				"jumlah":  len(salinan),
			},
		}); err != nil {
			return fmt.Errorf("bank: catat audit %s: %w", audit.AksiSoalSalin, err)
		}
		if err := l.selaraskanBobotUjian(ctx, tx, tujuanID); err != nil {
			return err
		}
		return l.hitungUlangJikaPerlu(ctx, tx, tujuanID)
	}); err != nil {
		return nil, err
	}

	return salinan, nil
}

func validasiMasukanSalin(asalID, tujuanID uint64, soalID []uint64) error {
	if asalID == 0 || tujuanID == 0 || asalID == tujuanID {
		return fmt.Errorf("%w: ujian asal dan tujuan harus berbeda", ErrInputSoal)
	}
	if len(soalID) < 1 || len(soalID) > MaksSoalPerUjian {
		return fmt.Errorf("%w: jumlah soal disalin harus 1..%d", ErrInputSoal, MaksSoalPerUjian)
	}
	terlihat := make(map[uint64]bool, len(soalID))
	for _, id := range soalID {
		if id == 0 || terlihat[id] {
			return fmt.Errorf("%w: daftar id soal tidak sah atau duplikat", ErrInputSoal)
		}
		terlihat[id] = true
	}
	return nil
}

func (l *LayananSoal) cekUjianSatuMapel(ctx context.Context, asalID, tujuanID uint64) error {
	rows, err := l.conn.QueryContext(ctx,
		`SELECT id, mapel_id FROM ujian WHERE id IN (?, ?)`,
		asalID, tujuanID,
	)
	if err != nil {
		return fmt.Errorf("bank: cek mapel ujian salin: %w", err)
	}
	defer rows.Close()

	mapelByUjian := make(map[uint64]uint64, 2)
	for rows.Next() {
		var id, mapelID uint64
		if err := rows.Scan(&id, &mapelID); err != nil {
			return fmt.Errorf("bank: scan mapel ujian salin: %w", err)
		}
		mapelByUjian[id] = mapelID
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("bank: iterasi mapel ujian salin: %w", err)
	}

	mapelAsal, adaAsal := mapelByUjian[asalID]
	mapelTujuan, adaTujuan := mapelByUjian[tujuanID]
	if !adaAsal || !adaTujuan {
		return ErrSoalTidakAda
	}
	if mapelAsal != mapelTujuan {
		return ErrSalinBedaMapel
	}
	return nil
}

func ambilSoalAsalSalin(ctx context.Context, tx *sql.Tx, asalID uint64, soalID []uint64) ([]soalAsalSalin, error) {
	var sb strings.Builder
	args := make([]any, 0, 1+len(soalID))
	sb.WriteString(`SELECT tipe, pertanyaan, arah_teks, gambar, opsi, kunci, CAST(bobot*100 AS UNSIGNED) FROM soal WHERE ujian_id = ? AND id IN (`)
	args = append(args, asalID)
	for i, id := range soalID {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteByte('?')
		args = append(args, id)
	}
	sb.WriteString(`) ORDER BY urutan ASC, id ASC`)

	rows, err := tx.QueryContext(ctx, sb.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("bank: ambil soal asal salin: %w", err)
	}
	defer rows.Close()

	sumber := make([]soalAsalSalin, 0, len(soalID))
	for rows.Next() {
		var s soalAsalSalin
		if err := rows.Scan(&s.tipe, &s.pertanyaan, &s.arahTeks, &s.gambar, &s.opsi, &s.kunci, &s.bobotSeratus); err != nil {
			return nil, fmt.Errorf("bank: scan soal asal salin: %w", err)
		}
		sumber = append(sumber, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("bank: iterasi soal asal salin: %w", err)
	}
	if len(sumber) != len(soalID) {
		return nil, fmt.Errorf("%w: soal bukan milik ujian asal", ErrInputSoal)
	}
	return sumber, nil
}

func sisipMassalSoalSalin(ctx context.Context, tx *sql.Tx, tujuanID uint64, maxUrutan int, sumber []soalAsalSalin) error {
	var sb strings.Builder
	args := make([]any, 0, len(sumber)*9)
	sb.WriteString(`INSERT INTO soal (ujian_id, urutan, tipe, pertanyaan, arah_teks, gambar, opsi, kunci, bobot) VALUES `)
	for i, s := range sumber {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(`(?, ?, ?, ?, ?, ?, ?, ?, ?)`)
		args = append(args,
			tujuanID,
			maxUrutan+i+1,
			string(s.tipe),
			s.pertanyaan,
			s.arahTeks,
			s.gambar,
			s.opsi,
			s.kunci,
			formatBobot(s.bobotSeratus),
		)
	}
	if _, err := tx.ExecContext(ctx, sb.String(), args...); err != nil {
		return fmt.Errorf("bank: sisip salinan soal: %w", err)
	}
	return nil
}

func ambilSoalBaruSalin(ctx context.Context, tx *sql.Tx, tujuanID uint64, maxUrutanLama int) ([]Soal, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT id, ujian_id, urutan, tipe, pertanyaan, arah_teks, COALESCE(gambar, ''), opsi, kunci, CAST(bobot*100 AS UNSIGNED)
		 FROM soal
		 WHERE ujian_id = ? AND urutan > ?
		 ORDER BY urutan ASC, id ASC`,
		tujuanID, maxUrutanLama,
	)
	if err != nil {
		return nil, fmt.Errorf("bank: ambil salinan soal: %w", err)
	}
	defer rows.Close()

	var out []Soal
	for rows.Next() {
		var s Soal
		var opsi, kunci sql.NullString
		if err := rows.Scan(
			&s.ID, &s.UjianID, &s.Urutan, &s.Tipe, &s.Pertanyaan,
			&s.ArahTeks, &s.Gambar, &opsi, &kunci, &s.BobotSeratus,
		); err != nil {
			return nil, fmt.Errorf("bank: scan salinan soal: %w", err)
		}
		if opsi.Valid {
			s.Opsi = json.RawMessage(opsi.String)
		}
		if kunci.Valid {
			s.Kunci = json.RawMessage(kunci.String)
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("bank: iterasi salinan soal: %w", err)
	}
	return out, nil
}
