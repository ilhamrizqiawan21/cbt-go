package sesi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"cbt-go/internal/bank"
)

type jawabanTersimpan struct {
	isi   json.RawMessage
	versi uint32
}

// Muat mengembalikan soal sesi siswa sesuai urutan seed dan opsi teracak, tanpa kunci.
func (l *LayananDB) Muat(ctx context.Context, p Perangkat, sesiID uint64) (Muatan, error) {
	if p.DeviceHash == "" {
		return Muatan{}, ErrInputTidakSah
	}

	var (
		siswaID     uint64
		status      Status
		deviceToken sql.NullString
		seedAcak    uint64
		ujianID     uint64
		acakSoal    bool
		acakOpsi    bool
		hurufOpsi   bool
	)
	err := l.conn.QueryRowContext(ctx,
		`SELECT s.siswa_id, s.status, s.device_token, s.seed_acak, s.ujian_id, u.acak_soal, u.acak_opsi, u.huruf_opsi
		 FROM sesi_ujian s
		 JOIN ujian u ON u.id = s.ujian_id
		 WHERE s.id = ?`,
		sesiID,
	).Scan(&siswaID, &status, &deviceToken, &seedAcak, &ujianID, &acakSoal, &acakOpsi, &hurufOpsi)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && siswaID != p.SiswaID) {
		return Muatan{}, ErrSesiTidakAda
	}
	if err != nil {
		return Muatan{}, fmt.Errorf("sesi: muat: %w", err)
	}

	if !deviceToken.Valid || deviceToken.String != p.DeviceHash {
		return Muatan{}, ErrTokenLama
	}
	switch status {
	case StatusSelesai:
		return Muatan{}, ErrSudahSelesai
	case StatusBelumMulai:
		return Muatan{}, ErrSesiTidakAktif
	}

	info, err := bacaInfo(ctx, l.conn, sesiID)
	if err != nil {
		return Muatan{}, fmt.Errorf("sesi: muat: %w", err)
	}
	if status == StatusKeluarPaksa {
		return Muatan{Info: info, Soal: nil}, nil
	}

	idUrutAsli, soalByID, err := l.bacaSoalUjianSiswa(ctx, ujianID)
	if err != nil {
		return Muatan{}, err
	}
	jawabanBySoal, err := l.bacaJawabanSesi(ctx, sesiID)
	if err != nil {
		return Muatan{}, err
	}

	urutanSiswa := UrutkanSoal(seedAcak, idUrutAsli, acakSoal)
	daftar := make([]SoalSesi, len(urutanSiswa))
	for i, id := range urutanSiswa {
		ss := soalByID[id]
		ss.Urutan = i + 1

		tanpaHuruf, err := TanpaHurufSoal(hurufOpsi, ss)
		if err != nil {
			return Muatan{}, fmt.Errorf("sesi: muat: %w", err)
		}
		opsiAcak, err := acakOpsiSoalSiswa(seedAcak, ss.Tipe, ss.ID, ss.Opsi, acakOpsi)
		if err != nil {
			return Muatan{}, fmt.Errorf("sesi: muat: %w", err)
		}
		ss.Opsi = opsiAcak

		var jwb jawabanTersimpan
		if ada, ok := jawabanBySoal[ss.ID]; ok {
			jwb = ada
		}
		daftar[i] = SoalSesi{
			SoalSiswa:  ss,
			Jawaban:    jwb.isi,
			Versi:      jwb.versi,
			TanpaHuruf: tanpaHuruf,
		}
	}

	return Muatan{Info: info, Soal: daftar}, nil
}

func (l *LayananDB) bacaSoalUjianSiswa(ctx context.Context, ujianID uint64) ([]uint64, map[uint64]bank.SoalSiswa, error) {
	rows, err := l.conn.QueryContext(ctx,
		`SELECT id, tipe, pertanyaan, arah_teks, COALESCE(gambar, ''), opsi
		 FROM soal
		 WHERE ujian_id = ?
		 ORDER BY urutan ASC, id ASC`,
		ujianID,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("sesi: muat: %w", err)
	}
	defer rows.Close()

	var idUrut []uint64
	peta := make(map[uint64]bank.SoalSiswa)
	for rows.Next() {
		var s bank.SoalSiswa
		var opsi sql.NullString
		if err := rows.Scan(&s.ID, &s.Tipe, &s.Pertanyaan, &s.ArahTeks, &s.Gambar, &opsi); err != nil {
			return nil, nil, fmt.Errorf("sesi: muat: %w", err)
		}
		if opsi.Valid {
			s.Opsi = json.RawMessage(opsi.String)
		}
		idUrut = append(idUrut, s.ID)
		peta[s.ID] = s
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("sesi: muat: %w", err)
	}
	return idUrut, peta, nil
}

func (l *LayananDB) bacaJawabanSesi(ctx context.Context, sesiID uint64) (map[uint64]jawabanTersimpan, error) {
	rows, err := l.conn.QueryContext(ctx,
		`SELECT soal_id, isi, versi FROM jawaban WHERE sesi_id = ?`,
		sesiID,
	)
	if err != nil {
		return nil, fmt.Errorf("sesi: muat: %w", err)
	}
	defer rows.Close()

	peta := make(map[uint64]jawabanTersimpan)
	for rows.Next() {
		var soalID uint64
		var isi string
		var versi uint32
		if err := rows.Scan(&soalID, &isi, &versi); err != nil {
			return nil, fmt.Errorf("sesi: muat: %w", err)
		}
		peta[soalID] = jawabanTersimpan{
			isi:   json.RawMessage(isi),
			versi: versi,
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("sesi: muat: %w", err)
	}
	return peta, nil
}

// TanpaHurufSoal membaca opsi PG soal s lalu menerapkan TanpaHurufPG; tipe lain selalu false.
func TanpaHurufSoal(hurufOpsi bool, s bank.SoalSiswa) (bool, error) {
	if hurufOpsi || s.Tipe != bank.TipePG {
		return false, nil
	}
	var opsi []bank.OpsiPG
	if err := json.Unmarshal(s.Opsi, &opsi); err != nil {
		return false, fmt.Errorf("baca opsi pg soal %d: %w", s.ID, err)
	}
	return TanpaHurufPG(false, s.Pertanyaan, opsi), nil
}

func acakOpsiSoalSiswa(seed uint64, tipe bank.Tipe, soalID uint64, raw json.RawMessage, acak bool) (json.RawMessage, error) {
	switch tipe {
	case bank.TipePG:
		var opsi []bank.OpsiPG
		if err := json.Unmarshal(raw, &opsi); err != nil {
			return nil, fmt.Errorf("baca opsi pg soal %d: %w", soalID, err)
		}
		teracak := AcakOpsiPG(seed, soalID, opsi, acak && !opsiMerujukHuruf(opsi))
		b, err := json.Marshal(teracak)
		if err != nil {
			return nil, fmt.Errorf("encode opsi pg soal %d: %w", soalID, err)
		}
		return json.RawMessage(b), nil

	case bank.TipeMenjodohkan:
		var opsi bank.OpsiJodoh
		if err := json.Unmarshal(raw, &opsi); err != nil {
			return nil, fmt.Errorf("baca opsi menjodohkan soal %d: %w", soalID, err)
		}
		teracak := AcakKanan(seed, soalID, opsi, acak)
		b, err := json.Marshal(teracak)
		if err != nil {
			return nil, fmt.Errorf("encode opsi menjodohkan soal %d: %w", soalID, err)
		}
		return json.RawMessage(b), nil

	default:
		return nil, nil
	}
}
