package laporan

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"

	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/galat"
)

// BarisLegerUjian adalah satu siswa pada leger nilai per ujian:
// nilai tiap tipe soal (skala 0..100) serta nilai final (rata-rata komponen yang ada;
// dibagi 3 ketika PG, Menjodohkan, dan Essay seluruhnya tersedia).
type BarisLegerUjian struct {
	SiswaID       uint64
	NomorPeserta  string
	Nama          string
	Kelas         string
	Status        string
	StatusKoreksi string
	NilaiPG       *float64
	NilaiJodoh    *float64
	NilaiEssay    *float64
	NilaiFinal    *float64
}

// LegerUjian adalah hasil per ujian dengan rincian nilai PG, Menjodohkan, dan Essay.
type LegerUjian struct {
	UjianID  uint64
	Judul    string
	Mapel    string
	KelasID  uint64
	AdaPG    bool
	AdaJodoh bool
	AdaEssay bool
	Baris    []BarisLegerUjian
}

func bulatkanSatuDesimal(v float64) float64 {
	return math.Round(v*10) / 10
}

func cocokJawabanJodoh(kunciRaw, jawabRaw []byte) bool {
	var kunci, jawab map[string]*string
	if err := json.Unmarshal(kunciRaw, &kunci); err != nil || kunci == nil {
		return false
	}
	if err := json.Unmarshal(jawabRaw, &jawab); err != nil || jawab == nil || len(jawab) != len(kunci) {
		return false
	}
	for k, kv := range kunci {
		if kv == nil {
			return false
		}
		jv, ada := jawab[k]
		if !ada || jv == nil || *jv != *kv {
			return false
		}
	}
	return true
}

func cocokJawabanPG(kunciRaw, jawabRaw []byte) bool {
	var kunci, jawab *string
	if err := json.Unmarshal(kunciRaw, &kunci); err != nil || kunci == nil {
		return false
	}
	if err := json.Unmarshal(jawabRaw, &jawab); err != nil || jawab == nil {
		return false
	}
	return *jawab == *kunci
}

// LegerUjian menghitung nilai PG, Menjodohkan, Essay, dan Nilai Final per ujian.
func (l *Layanan) LegerUjian(ctx context.Context, p auth.Pelaku, ujianID, kelasID uint64) (LegerUjian, error) {
	if err := l.akses.BolehKelolaUjian(ctx, p, ujianID); err != nil {
		return LegerUjian{}, err
	}
	out := LegerUjian{UjianID: ujianID, KelasID: kelasID}
	if err := l.conn.QueryRowContext(ctx,
		`SELECT u.judul, m.nama FROM ujian u JOIN mapel m ON m.id = u.mapel_id WHERE u.id = ?`, ujianID).
		Scan(&out.Judul, &out.Mapel); err != nil {
		if err == sql.ErrNoRows {
			return LegerUjian{}, galat.ErrTidakDitemukan
		}
		return LegerUjian{}, fmt.Errorf("laporan: baca ujian leger: %w", err)
	}
	if kelasID != 0 {
		var ada int
		if err := l.conn.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM ujian_kelas WHERE ujian_id = ? AND kelas_id = ?`, ujianID, kelasID).Scan(&ada); err != nil {
			return LegerUjian{}, fmt.Errorf("laporan: cek kelas leger ujian: %w", err)
		}
		if ada == 0 {
			return LegerUjian{}, galat.ErrTidakDitemukan
		}
	}

	// Baca bobot & kunci per soal ujian.
	type infoSoal struct {
		tipe  bank.Tipe
		bobot int
		kunci []byte
	}
	soalMap := map[uint64]infoSoal{}
	var maksPG, maksJodoh, maksEssay int
	sr, err := l.conn.QueryContext(ctx,
		`SELECT id, tipe, CAST(bobot * 100 AS UNSIGNED), kunci FROM soal WHERE ujian_id = ?`, ujianID)
	if err != nil {
		return LegerUjian{}, fmt.Errorf("laporan: muat soal leger ujian: %w", err)
	}
	defer sr.Close()
	for sr.Next() {
		var sid uint64
		var s infoSoal
		var tipeStr string
		if err := sr.Scan(&sid, &tipeStr, &s.bobot, &s.kunci); err != nil {
			return LegerUjian{}, fmt.Errorf("laporan: baca soal leger ujian: %w", err)
		}
		s.tipe = bank.Tipe(tipeStr)
		soalMap[sid] = s
		switch s.tipe {
		case bank.TipePG:
			maksPG += s.bobot
		case bank.TipeMenjodohkan:
			maksJodoh += s.bobot
		case bank.TipeEssayKertas, bank.TipeEssayKetik:
			maksEssay += s.bobot
		}
	}
	if err := sr.Err(); err != nil {
		return LegerUjian{}, fmt.Errorf("laporan: iterasi soal leger ujian: %w", err)
	}
	out.AdaPG = maksPG > 0
	out.AdaJodoh = maksJodoh > 0
	out.AdaEssay = maksEssay > 0

	// Baca peserta + sesi.
	qPeserta := `SELECT sw.id, sw.nomor_peserta, sw.nama, k.nama,
		COALESCE(s.id, 0), COALESCE(s.status, 'belum_ikut'), COALESCE(s.status_koreksi, '')
	FROM (
		SELECT sw.id FROM ujian_kelas uk JOIN siswa sw ON sw.kelas_id = uk.kelas_id AND sw.aktif WHERE uk.ujian_id = ?
		UNION
		SELECT siswa_id FROM sesi_ujian WHERE ujian_id = ?
	) p
	JOIN siswa sw ON sw.id = p.id
	JOIN kelas k ON k.id = sw.kelas_id
	LEFT JOIN sesi_ujian s ON s.ujian_id = ? AND s.siswa_id = sw.id
	WHERE (? = 0 OR sw.kelas_id = ?)
	ORDER BY k.nama, sw.nama, sw.nomor_peserta`
	pr, err := l.conn.QueryContext(ctx, qPeserta, ujianID, ujianID, ujianID, kelasID, kelasID)
	if err != nil {
		return LegerUjian{}, fmt.Errorf("laporan: muat peserta leger ujian: %w", err)
	}
	defer pr.Close()

	sesiKeBaris := map[uint64]int{}
	for pr.Next() {
		var b BarisLegerUjian
		var sesiID uint64
		if err := pr.Scan(&b.SiswaID, &b.NomorPeserta, &b.Nama, &b.Kelas, &sesiID, &b.Status, &b.StatusKoreksi); err != nil {
			return LegerUjian{}, fmt.Errorf("laporan: baca peserta leger ujian: %w", err)
		}
		if sesiID != 0 && b.Status == StatusSelesai {
			sesiKeBaris[sesiID] = len(out.Baris)
		}
		out.Baris = append(out.Baris, b)
	}
	if err := pr.Err(); err != nil {
		return LegerUjian{}, fmt.Errorf("laporan: iterasi peserta leger ujian: %w", err)
	}
	if len(sesiKeBaris) == 0 {
		return out, nil
	}

	// Hitung skor PG & Menjodohkan per sesi selesai.
	skorPG := map[uint64]int{}
	skorJodoh := map[uint64]int{}
	jr, err := l.conn.QueryContext(ctx,
		`SELECT j.sesi_id, j.soal_id, j.isi
		 FROM jawaban j
		 JOIN sesi_ujian s ON s.id = j.sesi_id
		 WHERE s.ujian_id = ? AND s.status = 'selesai'`, ujianID)
	if err != nil {
		return LegerUjian{}, fmt.Errorf("laporan: muat jawaban leger ujian: %w", err)
	}
	defer jr.Close()
	for jr.Next() {
		var sesiID, soalID uint64
		var isi []byte
		if err := jr.Scan(&sesiID, &soalID, &isi); err != nil {
			return LegerUjian{}, fmt.Errorf("laporan: baca jawaban leger ujian: %w", err)
		}
		if _, ada := sesiKeBaris[sesiID]; !ada {
			continue
		}
		info, ok := soalMap[soalID]
		if !ok {
			continue
		}
		switch info.tipe {
		case bank.TipePG:
			if cocokJawabanPG(info.kunci, isi) {
				skorPG[sesiID] += info.bobot
			}
		case bank.TipeMenjodohkan:
			if cocokJawabanJodoh(info.kunci, isi) {
				skorJodoh[sesiID] += info.bobot
			}
		}
	}
	if err := jr.Err(); err != nil {
		return LegerUjian{}, fmt.Errorf("laporan: iterasi jawaban leger ujian: %w", err)
	}

	// Hitung skor essay per sesi selesai.
	skorEssay := map[uint64]int{}
	if out.AdaEssay {
		er, err := l.conn.QueryContext(ctx,
			`SELECT ne.sesi_id, COALESCE(SUM(CAST(ne.skor * 100 AS UNSIGNED)), 0)
			 FROM nilai_essay ne
			 JOIN sesi_ujian s ON s.id = ne.sesi_id
			 JOIN soal q ON q.id = ne.soal_id
			 WHERE s.ujian_id = ? AND s.status = 'selesai' AND q.tipe IN ('essay_kertas', 'essay_ketik')
			 GROUP BY ne.sesi_id`, ujianID)
		if err != nil {
			return LegerUjian{}, fmt.Errorf("laporan: muat nilai essay leger ujian: %w", err)
		}
		defer er.Close()
		for er.Next() {
			var sesiID uint64
			var total int
			if err := er.Scan(&sesiID, &total); err != nil {
				return LegerUjian{}, fmt.Errorf("laporan: baca nilai essay leger ujian: %w", err)
			}
			skorEssay[sesiID] = total
		}
		if err := er.Err(); err != nil {
			return LegerUjian{}, fmt.Errorf("laporan: iterasi nilai essay leger ujian: %w", err)
		}
	}

	// Susun nilai skala 0..100 dan nilai final (rata-rata komponen yang ada; /3 jika lengkap 3 tipe).
	for sesiID, idx := range sesiKeBaris {
		b := &out.Baris[idx]
		jumlah := 0.0
		pembagi := 0
		lengkap := true

		if out.AdaPG {
			v := bulatkanSatuDesimal(float64(skorPG[sesiID]) * 100 / float64(maksPG))
			b.NilaiPG = &v
			jumlah += v
			pembagi++
		}
		if out.AdaJodoh {
			v := bulatkanSatuDesimal(float64(skorJodoh[sesiID]) * 100 / float64(maksJodoh))
			b.NilaiJodoh = &v
			jumlah += v
			pembagi++
		}
		if out.AdaEssay {
			if b.StatusKoreksi == "menunggu_essay" {
				lengkap = false
			} else {
				v := bulatkanSatuDesimal(float64(skorEssay[sesiID]) * 100 / float64(maksEssay))
				b.NilaiEssay = &v
				jumlah += v
				pembagi++
			}
		}
		if lengkap && pembagi > 0 {
			f := bulatkanSatuDesimal(jumlah / float64(pembagi))
			b.NilaiFinal = &f
		}
	}
	return out, nil
}
