package ujian

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
)

// Tingkat masalah kesiapan: Bahaya membuat ujian tidak bisa berjalan; Peringatan perlu
// diperiksa tetapi tidak menghalangi siswa mulai.
const (
	MasalahBahaya     = "bahaya"
	MasalahPeringatan = "peringatan"
)

// Masalah adalah satu temuan cek kesiapan (UJ-08, G-122). Kode stabil untuk tes dan tautan aksi.
type Masalah struct {
	Kode    string // tanpa_soal | belum_lolos | tanpa_rombel | tanpa_nomor | pin | bentrok | tanpa_pengampu
	Tingkat string // MasalahBahaya | MasalahPeringatan
	Teks    string
}

// Kesiapan adalah hasil cek satu ujian yang belum selesai.
type Kesiapan struct {
	UjianID    uint64
	Judul      string
	Mapel      string
	Mulai      time.Time
	Selesai    time.Time
	JumlahSoal int
	Rombel     int
	Peserta    int // siswa aktif di rombel peserta
	TanpaNomor int // peserta aktif tanpa nomor peserta; tidak bisa login (MS-10)
	Masalah    []Masalah
}

// Siap bernilai true bila tidak ada masalah berat.
func (k Kesiapan) Siap() bool {
	for _, m := range k.Masalah {
		if m.Tingkat == MasalahBahaya {
			return false
		}
	}
	return true
}

// Kesiapan memeriksa semua ujian yang jadwal selesainya belum lewat, urut jadwal mulai.
// Hanya admin (penyusun jadwal, UJ-07).
func (l *Layanan) Kesiapan(ctx context.Context, p auth.Pelaku) ([]Kesiapan, error) {
	if err := akses.WajibAdmin(p); err != nil {
		return nil, err
	}
	rows, err := l.conn.QueryContext(ctx, `SELECT u.id, u.judul, m.nama, u.mulai, u.selesai,
  (SELECT COUNT(*) FROM soal s WHERE s.ujian_id = u.id),
  (SELECT COUNT(*) FROM ujian_kelas uk WHERE uk.ujian_id = u.id),
  (SELECT COUNT(*) FROM ujian_kelas uk JOIN siswa sw ON sw.kelas_id = uk.kelas_id AND sw.aktif WHERE uk.ujian_id = u.id),
  (SELECT COUNT(*) FROM ujian_kelas uk JOIN siswa sw ON sw.kelas_id = uk.kelas_id AND sw.aktif AND sw.nomor_peserta = '' WHERE uk.ujian_id = u.id),
  EXISTS(SELECT 1 FROM guru_mapel gm JOIN pengguna g ON g.id = gm.pengguna_id AND g.aktif WHERE gm.mapel_id = u.mapel_id),
  u.status_soal
FROM ujian u JOIN mapel m ON m.id = u.mapel_id
WHERE u.selesai > NOW()
ORDER BY u.mulai, u.id`)
	if err != nil {
		return nil, fmt.Errorf("ujian: kesiapan: %w", err)
	}
	var out []Kesiapan
	indeks := map[uint64]int{}
	for rows.Next() {
		var k Kesiapan
		var adaPengampu bool
		var statusSoal string
		if err := rows.Scan(&k.UjianID, &k.Judul, &k.Mapel, &k.Mulai, &k.Selesai, &k.JumlahSoal, &k.Rombel, &k.Peserta, &k.TanpaNomor, &adaPengampu, &statusSoal); err != nil {
			rows.Close()
			return nil, fmt.Errorf("ujian: baca kesiapan: %w", err)
		}
		if k.JumlahSoal == 0 {
			k.Masalah = append(k.Masalah, Masalah{"tanpa_soal", MasalahBahaya, "Belum ada soal. Siswa tidak bisa memulai ujian ini."})
		}
		if k.JumlahSoal > 0 && statusSoal != StatusSoalLolos {
			k.Masalah = append(k.Masalah, Masalah{"belum_lolos", MasalahPeringatan, "Soal belum lolos verifikasi panitia (" + LabelStatusSoal(statusSoal) + ")."})
		}
		if k.Rombel == 0 {
			k.Masalah = append(k.Masalah, Masalah{"tanpa_rombel", MasalahBahaya, "Belum ada rombel peserta."})
		}
		if k.TanpaNomor > 0 {
			k.Masalah = append(k.Masalah, Masalah{"tanpa_nomor", MasalahBahaya, fmt.Sprintf(
				"%d dari %d peserta belum punya nomor peserta dan tidak bisa masuk ujian.", k.TanpaNomor, k.Peserta)})
		}
		if !adaPengampu {
			k.Masalah = append(k.Masalah, Masalah{"tanpa_pengampu", MasalahPeringatan, "Mapel ini belum punya guru pengampu aktif untuk mengisi soal dan menilai essay."})
		}
		indeks[k.UjianID] = len(out)
		out = append(out, k)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ujian: kesiapan: %w", err)
	}
	if len(out) == 0 {
		return out, nil
	}

	// PIN login siswa per mapel dan jenjang (pin_mapel) untuk setiap jenjang peserta.
	pin, err := l.conn.QueryContext(ctx, `SELECT DISTINCT uk.ujian_id, k.tingkat
FROM ujian_kelas uk JOIN ujian u ON u.id = uk.ujian_id JOIN kelas k ON k.id = uk.kelas_id
LEFT JOIN pin_mapel pm ON pm.mapel_id = u.mapel_id AND pm.tingkat = k.tingkat
WHERE u.selesai > NOW() AND pm.pin IS NULL ORDER BY uk.ujian_id, k.tingkat`)
	if err != nil {
		return nil, fmt.Errorf("ujian: kesiapan pin: %w", err)
	}
	tanpaPIN := map[uint64][]string{}
	for pin.Next() {
		var id uint64
		var tingkat int
		if err := pin.Scan(&id, &tingkat); err != nil {
			pin.Close()
			return nil, fmt.Errorf("ujian: baca kesiapan pin: %w", err)
		}
		tanpaPIN[id] = append(tanpaPIN[id], fmt.Sprint(tingkat))
	}
	pin.Close()
	if err := pin.Err(); err != nil {
		return nil, fmt.Errorf("ujian: kesiapan pin: %w", err)
	}
	for id, tingkat := range tanpaPIN {
		if i, ada := indeks[id]; ada {
			out[i].Masalah = append(out[i].Masalah, Masalah{"pin", MasalahBahaya,
				"PIN mapel untuk kelas " + strings.Join(tingkat, ", ") + " belum dibuat. Siswa jenjang itu tidak bisa masuk."})
		}
	}

	// Jadwal bentrok: rombel yang sama ikut dua ujian dengan jendela waktu bertumpuk.
	bt, err := l.conn.QueryContext(ctx, `SELECT a.ujian_id, ub.judul, k.nama
FROM ujian_kelas a JOIN ujian_kelas b ON b.kelas_id = a.kelas_id AND b.ujian_id <> a.ujian_id
JOIN ujian ua ON ua.id = a.ujian_id JOIN ujian ub ON ub.id = b.ujian_id JOIN kelas k ON k.id = a.kelas_id
WHERE ua.selesai > NOW() AND ua.mulai < ub.selesai AND ub.mulai < ua.selesai
ORDER BY a.ujian_id, ub.mulai, k.nama`)
	if err != nil {
		return nil, fmt.Errorf("ujian: kesiapan bentrok: %w", err)
	}
	bentrok := map[uint64]map[string][]string{}
	for bt.Next() {
		var id uint64
		var judul, kelas string
		if err := bt.Scan(&id, &judul, &kelas); err != nil {
			bt.Close()
			return nil, fmt.Errorf("ujian: baca kesiapan bentrok: %w", err)
		}
		if bentrok[id] == nil {
			bentrok[id] = map[string][]string{}
		}
		bentrok[id][judul] = append(bentrok[id][judul], kelas)
	}
	bt.Close()
	if err := bt.Err(); err != nil {
		return nil, fmt.Errorf("ujian: kesiapan bentrok: %w", err)
	}
	for id, lawan := range bentrok {
		i, ada := indeks[id]
		if !ada {
			continue
		}
		judul := make([]string, 0, len(lawan))
		for j := range lawan {
			judul = append(judul, j)
		}
		sort.Strings(judul)
		for _, j := range judul {
			out[i].Masalah = append(out[i].Masalah, Masalah{"bentrok", MasalahPeringatan,
				"Jadwal bertumpuk dengan " + j + " untuk kelas " + strings.Join(lawan[j], ", ") + "."})
		}
	}
	for i := range out {
		sort.SliceStable(out[i].Masalah, func(a, b int) bool {
			return out[i].Masalah[a].Tingkat == MasalahBahaya && out[i].Masalah[b].Tingkat != MasalahBahaya
		})
	}
	return out, nil
}
