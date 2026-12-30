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
)

// KursiTerisi adalah satu kursi yang sudah ditempati, untuk pemilih kursi di dialog (G-151).
type KursiTerisi struct {
	Kursi   int    `json:"k"`
	Tingkat int    `json:"t"`
	Nama    string `json:"n"`
}

// PetaKursi mengembalikan kursi terisi per ruang, urut nomor kursi.
func (l *Layanan) PetaKursi(ctx context.Context) (map[uint64][]KursiTerisi, error) {
	rows, err := l.conn.QueryContext(ctx, `SELECT p.ruang_id, p.kursi, k.tingkat, s.nama
FROM penempatan_ruang p JOIN siswa s ON s.id = p.siswa_id JOIN kelas k ON k.id = s.kelas_id
ORDER BY p.ruang_id, p.kursi`)
	if err != nil {
		return nil, fmt.Errorf("master: peta kursi: %w", err)
	}
	defer rows.Close()
	out := map[uint64][]KursiTerisi{}
	for rows.Next() {
		var ruangID uint64
		var k KursiTerisi
		if err := rows.Scan(&ruangID, &k.Kursi, &k.Tingkat, &k.Nama); err != nil {
			return nil, fmt.Errorf("master: baca peta kursi: %w", err)
		}
		out[ruangID] = append(out[ruangID], k)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("master: peta kursi: %w", err)
	}
	return out, nil
}

// pasanganSisi membagi aturan sisi ke ruang urut: tiap ruang memasangkan dua jenjang dengan
// kebutuhan kursi tersisa terbanyak; kiri jenjang lebih rendah. Kurang dari dua jenjang = bebas.
func pasanganSisi(bangku []int, siswa map[int]int) [][2]int {
	var jenjang []int
	butuh := map[int]int{}
	for t, n := range siswa {
		if n > 0 {
			jenjang = append(jenjang, t)
			butuh[t] = n
		}
	}
	sort.Ints(jenjang)
	out := make([][2]int, len(bangku))
	if len(jenjang) < 2 {
		return out
	}
	for i, b := range bangku {
		urut := append([]int(nil), jenjang...)
		sort.SliceStable(urut, func(a, c int) bool { return butuh[urut[a]] > butuh[urut[c]] })
		a, c := urut[0], urut[1]
		butuh[a] -= b
		butuh[c] -= b
		out[i] = [2]int{min(a, c), max(a, c)}
	}
	return out
}

// AturSisiOtomatis mengisi aturan sisi semua ruang sesuai jumlah siswa aktif per jenjang.
// Siswa yang sudah duduk tidak dipindah. Mengembalikan jumlah ruang yang diatur.
func (l *Layanan) AturSisiOtomatis(ctx context.Context, pelakuID uint64) (int, error) {
	var jumlah int
	err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `SELECT r.id, r.jumlah_bangku FROM ruang r ORDER BY `+urutRuang+` FOR UPDATE`)
		if err != nil {
			return fmt.Errorf("master: kunci ruang sisi: %w", err)
		}
		var ids []uint64
		var bangku []int
		for rows.Next() {
			var id uint64
			var b int
			if err := rows.Scan(&id, &b); err != nil {
				rows.Close()
				return fmt.Errorf("master: baca ruang sisi: %w", err)
			}
			ids, bangku = append(ids, id), append(bangku, b)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return fmt.Errorf("master: ruang sisi: %w", err)
		}
		siswa := map[int]int{}
		rows, err = tx.QueryContext(ctx, `SELECT k.tingkat, COUNT(*) FROM siswa s JOIN kelas k ON k.id = s.kelas_id WHERE s.aktif = TRUE GROUP BY k.tingkat`)
		if err != nil {
			return fmt.Errorf("master: siswa per tingkat sisi: %w", err)
		}
		for rows.Next() {
			var t, n int
			if err := rows.Scan(&t, &n); err != nil {
				rows.Close()
				return fmt.Errorf("master: baca siswa sisi: %w", err)
			}
			siswa[t] = n
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return fmt.Errorf("master: siswa per tingkat sisi: %w", err)
		}
		for i, p := range pasanganSisi(bangku, siswa) {
			if _, err := tx.ExecContext(ctx, `UPDATE ruang SET tingkat_kiri = ?, tingkat_kanan = ? WHERE id = ?`, nullTingkat(p[0]), nullTingkat(p[1]), ids[i]); err != nil {
				return fmt.Errorf("master: simpan sisi ruang: %w", err)
			}
		}
		jumlah = len(ids)
		return catatRuang(ctx, tx, pelakuID, audit.AksiRuangAturSisi, objekRuang, 0, map[string]any{"ruang": jumlah})
	})
	if err != nil {
		return 0, err
	}
	return jumlah, nil
}

// HasilIsiKelas adalah ringkasan IsiKelasKeRuang.
type HasilIsiKelas struct {
	Kelas       string
	Ruang       string
	Ditempatkan int
	Sisa        int // siswa kelas itu yang masih belum punya kursi
}

// IsiKelasKeRuang memberi kursi kosong di satu ruang kepada siswa aktif satu kelas yang belum
// punya kursi, urut nomor peserta (G-151). Ruang bersisi hanya memakai sisi jenjang kelas itu;
// ruang bebas memakai sisi pilihan: "kiri", "kanan", atau "semua"/"" (urut nomor kursi).
func (l *Layanan) IsiKelasKeRuang(ctx context.Context, pelakuID, kelasID, ruangID uint64, sisi string) (HasilIsiKelas, error) {
	var hasil HasilIsiKelas
	err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		r, err := kunciRuang(ctx, tx, ruangID)
		if err != nil {
			return err
		}
		var tingkat int
		err = tx.QueryRowContext(ctx, `SELECT nama, tingkat FROM kelas WHERE id = ?`, kelasID).Scan(&hasil.Kelas, &tingkat)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrKelasTidakAda
		}
		if err != nil {
			return fmt.Errorf("master: kelas isi ruang: %w", err)
		}
		hasil.Ruang = r.Nama
		boleh := func(int) bool { return true }
		switch {
		case r.Bersisi() && r.TingkatKiri == tingkat:
			boleh = func(k int) bool { return k%2 == 1 }
		case r.Bersisi() && r.TingkatKanan == tingkat:
			boleh = func(k int) bool { return k%2 == 0 }
		case r.Bersisi():
			return ErrKursiSalahSisi
		case sisi == "kiri":
			boleh = func(k int) bool { return k%2 == 1 }
		case sisi == "kanan":
			boleh = func(k int) bool { return k%2 == 0 }
		case sisi == "" || sisi == "semua":
		default:
			return ErrInputSisi
		}
		terisi := map[int]bool{}
		rows, err := tx.QueryContext(ctx, `SELECT kursi FROM penempatan_ruang WHERE ruang_id = ? FOR UPDATE`, ruangID)
		if err != nil {
			return fmt.Errorf("master: kursi terisi ruang: %w", err)
		}
		for rows.Next() {
			var k int
			if err := rows.Scan(&k); err != nil {
				rows.Close()
				return fmt.Errorf("master: baca kursi terisi: %w", err)
			}
			terisi[k] = true
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return fmt.Errorf("master: kursi terisi ruang: %w", err)
		}
		rows, err = tx.QueryContext(ctx, `SELECT s.id FROM siswa s LEFT JOIN penempatan_ruang p ON p.siswa_id = s.id
WHERE s.kelas_id = ? AND s.aktif = TRUE AND p.siswa_id IS NULL ORDER BY s.nomor_peserta, s.nama, s.id FOR UPDATE`, kelasID)
		if err != nil {
			return fmt.Errorf("master: siswa kelas isi ruang: %w", err)
		}
		var siswa []uint64
		for rows.Next() {
			var id uint64
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return fmt.Errorf("master: baca siswa kelas: %w", err)
			}
			siswa = append(siswa, id)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return fmt.Errorf("master: siswa kelas isi ruang: %w", err)
		}
		var args []any
		i := 0
		for k := 1; k <= r.Kursi() && i < len(siswa); k++ {
			if terisi[k] || !boleh(k) {
				continue
			}
			args = append(args, siswa[i], ruangID, k)
			i++
		}
		hasil.Ditempatkan, hasil.Sisa = i, len(siswa)-i
		if i > 0 {
			q := `INSERT INTO penempatan_ruang (siswa_id, ruang_id, kursi) VALUES ` + strings.TrimSuffix(strings.Repeat("(?, ?, ?),", i), ",")
			_, err := tx.ExecContext(ctx, q, args...)
			if nomorMySQL(err) == kodeDuplikat {
				return ErrKursiTerisi
			}
			if err != nil {
				return fmt.Errorf("master: simpan isi kelas: %w", err)
			}
		}
		return catatRuang(ctx, tx, pelakuID, audit.AksiRuangIsiKelas, objekRuang, ruangID, map[string]any{
			"kelas_id": kelasID, "ditempatkan": hasil.Ditempatkan, "sisa": hasil.Sisa,
		})
	})
	if err != nil {
		return HasilIsiKelas{}, err
	}
	return hasil, nil
}
