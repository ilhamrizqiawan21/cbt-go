package sesi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"cbt-go/internal/bank"
	"cbt-go/internal/db"
)

func (l *LayananDB) Sinkron(ctx context.Context, p Perangkat, sesiID uint64, item []ItemJawaban) (HasilSinkron, error) {
	if p.DeviceHash == "" || len(item) > MaksItemSinkron {
		return HasilSinkron{}, ErrInputTidakSah
	}
	out := HasilSinkron{Ack: make([]Ack, len(item))}
	err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var siswaID uint64
		var status Status
		var device sql.NullString
		var dalamGrace sql.NullBool
		err := tx.QueryRowContext(ctx, `SELECT siswa_id, status, device_token, NOW() < batas_waktu + INTERVAL ? SECOND
   FROM sesi_ujian WHERE id = ? FOR UPDATE`, int(MasaTenggangSinkron.Seconds()), sesiID).Scan(&siswaID, &status, &device, &dalamGrace)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && siswaID != p.SiswaID) {
			return ErrSesiTidakAda
		}
		if err != nil {
			return err
		}
		if !device.Valid || device.String != p.DeviceHash {
			return ErrTokenLama
		}
		if status == StatusSelesai {
			return ErrSudahSelesai
		}
		if status != StatusSedangUjian {
			return ErrSesiTidakAktif
		}
		if !dalamGrace.Valid || !dalamGrace.Bool {
			return ErrWaktuHabis
		}

		ids := make([]uint64, 0, len(item))
		unik := make(map[uint64]bool, len(item))
		for i, it := range item {
			out.Ack[i] = Ack{SoalID: it.SoalID, Versi: it.Versi, Status: AckTidakSah}
			if !itemDasarSah(it) {
				continue
			}
			if !unik[it.SoalID] {
				unik[it.SoalID] = true
				ids = append(ids, it.SoalID)
			}
		}
		soal, err := soalSinkron(ctx, tx, sesiID, ids)
		if err != nil {
			return err
		}
		pemenang := make(map[uint64]int, len(ids))
		for i, it := range item {
			if !itemDasarSah(it) {
				continue
			}
			s, ada := soal[it.SoalID]
			if !ada || bank.ValidasiJawaban(s.tipe, s.opsi, it.Isi) != nil {
				continue
			}
			out.Ack[i].Status = AckOK
			if j, ada := pemenang[it.SoalID]; ada {
				if it.Versi <= item[j].Versi {
					out.Ack[i].Status = AckBasi
					continue
				}
				out.Ack[j].Status = AckBasi
			}
			pemenang[it.SoalID] = i
		}
		ids = ids[:0]
		for id := range pemenang {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		tersimpan, err := jawabanSinkron(ctx, tx, sesiID, ids)
		if err != nil {
			return err
		}
		values := make([]string, 0, len(ids))
		args := make([]any, 0, 4*len(ids))
		for _, id := range ids {
			i := pemenang[id]
			it := item[i]
			if lama, ada := tersimpan[id]; ada {
				switch {
				case it.Versi < lama.versi:
					out.Ack[i].Status = AckBasi
					continue
				case it.Versi == lama.versi:
					if !isiJawabanSetara(it.Isi, lama.isi) {
						out.Ack[i].Status = AckKonflik
					}
					continue
				}
			}
			values = append(values, "(?,?,?,?)")
			args = append(args, sesiID, id, string(it.Isi), it.Versi)
		}
		if len(values) > 0 {
			// MySQL mengevaluasi assignment dari kiri: isi harus dibandingkan dengan versi lama.
			_, err = tx.ExecContext(ctx, `INSERT INTO jawaban (sesi_id, soal_id, isi, versi) VALUES `+strings.Join(values, ",")+` AS baru
    ON DUPLICATE KEY UPDATE isi = IF(baru.versi > jawaban.versi, baru.isi, jawaban.isi),
    versi = GREATEST(jawaban.versi, baru.versi)`, args...)
			if err != nil {
				return err
			}
		}
		out.Sesi, err = bacaInfo(ctx, tx, sesiID)
		return err
	})
	if err != nil {
		return HasilSinkron{}, fmt.Errorf("sesi: sinkron: %w", err)
	}
	return out, nil
}

type soalUntukSinkron struct {
	tipe bank.Tipe
	opsi json.RawMessage
}

func soalSinkron(ctx context.Context, tx *sql.Tx, sesiID uint64, ids []uint64) (map[uint64]soalUntukSinkron, error) {
	out := make(map[uint64]soalUntukSinkron, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	args := append([]any{sesiID}, argIDSesi(ids)...)
	rows, err := tx.QueryContext(ctx, `SELECT id, tipe, opsi FROM soal
 WHERE ujian_id = (SELECT ujian_id FROM sesi_ujian WHERE id = ?) AND id IN (`+tandaIDSesi(ids)+`)`, args...)
	if err != nil {
		return nil, fmt.Errorf("baca soal sinkron: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id uint64
		var s soalUntukSinkron
		var opsi sql.NullString
		if err := rows.Scan(&id, &s.tipe, &opsi); err != nil {
			return nil, fmt.Errorf("scan soal sinkron: %w", err)
		}
		if opsi.Valid {
			s.opsi = json.RawMessage(opsi.String)
		}
		out[id] = s
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi soal sinkron: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("tutup soal sinkron: %w", err)
	}
	return out, nil
}

func jawabanSinkron(ctx context.Context, tx *sql.Tx, sesiID uint64, ids []uint64) (map[uint64]jawabanTersimpan, error) {
	out := make(map[uint64]jawabanTersimpan, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	args := append([]any{sesiID}, argIDSesi(ids)...)
	rows, err := tx.QueryContext(ctx, `SELECT soal_id, versi, isi FROM jawaban WHERE sesi_id = ? AND soal_id IN (`+tandaIDSesi(ids)+`)`, args...)
	if err != nil {
		return nil, fmt.Errorf("baca jawaban sinkron: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id uint64
		var v jawabanTersimpan
		var isi []byte
		if err := rows.Scan(&id, &v.versi, &isi); err != nil {
			return nil, fmt.Errorf("scan jawaban sinkron: %w", err)
		}
		v.isi = isi
		out[id] = v
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi jawaban sinkron: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("tutup jawaban sinkron: %w", err)
	}
	return out, nil
}

// JSON MySQL dapat menata ulang kunci objek, sehingga perbandingan memakai isi.
func isiJawabanSetara(a, b json.RawMessage) bool {
	var kiri, kanan any
	return json.Unmarshal(a, &kiri) == nil && json.Unmarshal(b, &kanan) == nil && reflect.DeepEqual(kiri, kanan)
}

func itemDasarSah(it ItemJawaban) bool {
	if it.SoalID == 0 || it.Versi == 0 || len(it.Isi) == 0 || len(it.Isi) > MaksIsiJawaban || !json.Valid(it.Isi) {
		return false
	}
	return true
}
