package laporan

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"cbt-go/internal/analisis"
	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/galat"
)

// AnalisisUjian adalah analisis butir satu ujian dari sesi selesai. Hanya soal pilihan
// ganda dan benar/salah yang dianalisis; essay dan menjodohkan tidak punya satu kunci
// tunggal per butir. Hasil hanya berisi angka bila Cukup.
type AnalisisUjian struct {
	UjianID uint64
	Judul   string
	Mapel   string
	KelasID uint64 // 0 = semua kelas
	Kelas   []KelasOpsi

	JumlahSoal  int // semua soal ujian
	JumlahButir int // soal yang dianalisis
	Dilewati    int // PG/benar-salah dengan kunci atau opsi rusak
	Selesai     int // sesi selesai (setelah filter kelas)
	Cukup       bool
	Hasil       analisis.Hasil
}

const soalAnalisisSQL = `SELECT id, tipe, pertanyaan, opsi, kunci FROM soal WHERE ujian_id = ? ORDER BY urutan, id`

const sesiAnalisisSQL = `SELECT s.id FROM sesi_ujian s JOIN siswa sw ON sw.id = s.siswa_id
LEFT JOIN riwayat_peserta_ujian r ON r.ujian_id = s.ujian_id AND r.siswa_id = s.siswa_id
WHERE s.ujian_id = ? AND s.status = 'selesai' AND (? = 0 OR COALESCE(r.kelas_id, sw.kelas_id) = ?)
ORDER BY s.id`

const jawabanAnalisisSQL = `SELECT j.sesi_id, j.soal_id, j.isi FROM jawaban j
JOIN sesi_ujian s ON s.id = j.sesi_id JOIN siswa sw ON sw.id = s.siswa_id
LEFT JOIN riwayat_peserta_ujian r ON r.ujian_id = s.ujian_id AND r.siswa_id = s.siswa_id
WHERE s.ujian_id = ? AND s.status = 'selesai' AND (? = 0 OR COALESCE(r.kelas_id, sw.kelas_id) = ?)`

// AnalisisButir menganalisis soal pilihan ganda dan benar/salah satu ujian dari sesi
// berstatus selesai, opsional disaring satu kelas. Aturan akses sama dengan Rekap:
// admin semua ujian, guru hanya mapel yang diampu; kelas di luar ujian_kelas atau
// ujian yang tidak ada -> galat.ErrTidakDitemukan. Jawaban kosong atau di luar opsi
// dihitung salah. Soal bernomor menurut urutan di seluruh soal ujian (sama dengan
// halaman soal), bukan urutan di antara soal yang dianalisis.
func (l *Layanan) AnalisisButir(ctx context.Context, p auth.Pelaku, ujianID, kelasID uint64) (AnalisisUjian, error) {
	if err := l.akses.BolehKelolaUjian(ctx, p, ujianID); err != nil {
		return AnalisisUjian{}, err
	}
	out := AnalisisUjian{UjianID: ujianID, KelasID: kelasID, Kelas: []KelasOpsi{}}
	err := l.conn.QueryRowContext(ctx, `SELECT u.judul, m.nama FROM ujian u JOIN mapel m ON m.id = u.mapel_id WHERE u.id = ?`, ujianID).Scan(&out.Judul, &out.Mapel)
	if errors.Is(err, sql.ErrNoRows) {
		return AnalisisUjian{}, galat.ErrTidakDitemukan
	}
	if err != nil {
		return AnalisisUjian{}, fmt.Errorf("laporan: baca ujian analisis: %w", err)
	}
	rk := Rekap{UjianID: ujianID}
	if err := l.bacaKelas(ctx, &rk); err != nil {
		return AnalisisUjian{}, err
	}
	out.Kelas = rk.Kelas
	if kelasID != 0 && !adaKelas(out.Kelas, kelasID) {
		return AnalisisUjian{}, galat.ErrTidakDitemukan
	}

	butir, indeksSoal, err := l.bacaButirAnalisis(ctx, ujianID, &out)
	if err != nil {
		return AnalisisUjian{}, err
	}
	sesi, indeksSesi, err := l.bacaSesiAnalisis(ctx, ujianID, kelasID)
	if err != nil {
		return AnalisisUjian{}, err
	}
	out.JumlahButir, out.Selesai = len(butir), len(sesi)
	if out.JumlahButir == 0 || out.Selesai < analisis.MinPeserta {
		return out, nil
	}

	peserta := make([]analisis.Peserta, len(sesi))
	for i := range peserta {
		peserta[i].Jawaban = make([]string, len(butir))
	}
	rs, err := l.conn.QueryContext(ctx, jawabanAnalisisSQL, ujianID, kelasID, kelasID)
	if err != nil {
		return AnalisisUjian{}, fmt.Errorf("laporan: muat jawaban analisis: %w", err)
	}
	defer rs.Close()
	for rs.Next() {
		var sesiID, soalID uint64
		var isi []byte
		if err := rs.Scan(&sesiID, &soalID, &isi); err != nil {
			return AnalisisUjian{}, fmt.Errorf("laporan: baca jawaban analisis: %w", err)
		}
		si, ok1 := indeksSesi[sesiID]
		bi, ok2 := indeksSoal[soalID]
		if !ok1 || !ok2 {
			continue
		}
		var v *string
		if json.Unmarshal(isi, &v) != nil || v == nil {
			continue
		}
		for _, o := range butir[bi].Opsi {
			if o.ID == *v {
				peserta[si].Jawaban[bi] = *v
				break
			}
		}
	}
	if err := rs.Err(); err != nil {
		return AnalisisUjian{}, fmt.Errorf("laporan: iterasi jawaban analisis: %w", err)
	}

	out.Hasil, err = analisis.Hitung(butir, peserta)
	if err != nil {
		return AnalisisUjian{}, fmt.Errorf("laporan: hitung analisis butir: %w", err)
	}
	out.Cukup = true
	return out, nil
}

func (l *Layanan) bacaButirAnalisis(ctx context.Context, ujianID uint64, out *AnalisisUjian) ([]analisis.Butir, map[uint64]int, error) {
	rs, err := l.conn.QueryContext(ctx, soalAnalisisSQL, ujianID)
	if err != nil {
		return nil, nil, fmt.Errorf("laporan: muat soal analisis: %w", err)
	}
	defer rs.Close()
	var butir []analisis.Butir
	indeks := map[uint64]int{}
	nomor := 0
	for rs.Next() {
		var (
			id         uint64
			tipe, teks string
			opsi, kunc []byte
		)
		if err := rs.Scan(&id, &tipe, &teks, &opsi, &kunc); err != nil {
			return nil, nil, fmt.Errorf("laporan: baca soal analisis: %w", err)
		}
		nomor++
		out.JumlahSoal++
		t := bank.Tipe(tipe)
		if t != bank.TipePG && t != bank.TipeBenarSalah {
			continue
		}
		b, ok := susunButir(t, id, nomor, teks, opsi, kunc)
		if !ok {
			out.Dilewati++
			continue
		}
		indeks[id] = len(butir)
		butir = append(butir, b)
	}
	if err := rs.Err(); err != nil {
		return nil, nil, fmt.Errorf("laporan: iterasi soal analisis: %w", err)
	}
	return butir, indeks, nil
}

// susunButir membentuk butir dari kolom soal. false bila kunci atau opsi tidak sah.
func susunButir(t bank.Tipe, id uint64, nomor int, teks string, opsiJSON, kunciJSON []byte) (analisis.Butir, bool) {
	var kunci *string
	if json.Unmarshal(kunciJSON, &kunci) != nil || kunci == nil {
		return analisis.Butir{}, false
	}
	b := analisis.Butir{SoalID: id, Nomor: nomor, Teks: teks, Kunci: *kunci}
	if t == bank.TipeBenarSalah {
		b.Opsi = []analisis.Opsi{{ID: bank.KunciBenar, Teks: "Benar"}, {ID: bank.KunciSalah, Teks: "Salah"}}
	} else {
		var opsi []bank.OpsiPG
		if json.Unmarshal(opsiJSON, &opsi) != nil {
			return analisis.Butir{}, false
		}
		for _, o := range opsi {
			teksOpsi := o.Teks
			if teksOpsi == "" && o.Gambar != "" {
				teksOpsi = "(gambar)"
			}
			b.Opsi = append(b.Opsi, analisis.Opsi{ID: o.ID, Teks: teksOpsi})
		}
	}
	if len(b.Opsi) < 2 {
		return analisis.Butir{}, false
	}
	for _, o := range b.Opsi {
		if o.ID == b.Kunci {
			return b, true
		}
	}
	return analisis.Butir{}, false
}

func (l *Layanan) bacaSesiAnalisis(ctx context.Context, ujianID, kelasID uint64) ([]uint64, map[uint64]int, error) {
	rs, err := l.conn.QueryContext(ctx, sesiAnalisisSQL, ujianID, kelasID, kelasID)
	if err != nil {
		return nil, nil, fmt.Errorf("laporan: muat sesi analisis: %w", err)
	}
	defer rs.Close()
	var sesi []uint64
	indeks := map[uint64]int{}
	for rs.Next() {
		var id uint64
		if err := rs.Scan(&id); err != nil {
			return nil, nil, fmt.Errorf("laporan: baca sesi analisis: %w", err)
		}
		indeks[id] = len(sesi)
		sesi = append(sesi, id)
	}
	if err := rs.Err(); err != nil {
		return nil, nil, fmt.Errorf("laporan: iterasi sesi analisis: %w", err)
	}
	return sesi, indeks, nil
}
