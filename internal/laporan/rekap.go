package laporan

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/peserta"
)

// Agregat pelanggaran hanya membaca sesi ujian ini.
const rekapBarisSQL = `SELECT s.id, sw.id, sw.nis, sw.nomor_peserta, sw.nama, k.nama, COALESCE(s.status, 'belum_ikut'),
	CAST(ROUND(s.skor_otomatis*100) AS SIGNED), CAST(ROUND(s.skor_essay*100) AS SIGNED),
	s.nilai_akhir, s.status_koreksi, s.cara_selesai, COALESCE(p.n, 0)
FROM (` + peserta.PetaSQL + `) r
JOIN siswa sw ON sw.id = r.siswa_id
JOIN kelas k ON k.id = r.kelas_id
LEFT JOIN sesi_ujian s ON s.siswa_id = r.siswa_id AND s.ujian_id = r.ujian_id
LEFT JOIN (
	SELECT pl.sesi_id, COUNT(*) AS n
	FROM pelanggaran pl JOIN sesi_ujian s2 ON s2.id = pl.sesi_id
	WHERE s2.ujian_id = ?
	GROUP BY pl.sesi_id
) p ON p.sesi_id = s.id
WHERE r.ujian_id = ? AND (? = 0 OR r.kelas_id = ?)
ORDER BY k.nama, sw.nama, sw.nis`

// Rekap membaca rekap nilai satu ujian (lihat kontrak di kontrak.go).
func (l *Layanan) Rekap(ctx context.Context, p auth.Pelaku, ujianID, kelasID uint64) (Rekap, error) {
	if err := l.akses.BolehKelolaUjian(ctx, p, ujianID); err != nil {
		return Rekap{}, err
	}
	out := Rekap{UjianID: ujianID, KelasID: kelasID, Kelas: []KelasOpsi{}, Baris: []BarisRekap{}}
	err := l.conn.QueryRowContext(ctx, `SELECT u.judul, m.nama FROM ujian u JOIN mapel m ON m.id = u.mapel_id WHERE u.id = ?`, ujianID).Scan(&out.Judul, &out.Mapel)
	if errors.Is(err, sql.ErrNoRows) {
		return Rekap{}, galat.ErrTidakDitemukan
	}
	if err != nil {
		return Rekap{}, fmt.Errorf("laporan: baca ujian: %w", err)
	}

	if err := l.bacaKelas(ctx, &out); err != nil {
		return Rekap{}, err
	}
	if kelasID != 0 && !adaKelas(out.Kelas, kelasID) {
		return Rekap{}, galat.ErrTidakDitemukan
	}

	rs, err := l.conn.QueryContext(ctx, rekapBarisSQL, ujianID, ujianID, kelasID, kelasID)
	if err != nil {
		return Rekap{}, fmt.Errorf("laporan: muat rekap: %w", err)
	}
	defer rs.Close()
	for rs.Next() {
		b, err := scanBaris(rs)
		if err != nil {
			return Rekap{}, err
		}
		out.Baris = append(out.Baris, b)
	}
	if err := rs.Err(); err != nil {
		return Rekap{}, fmt.Errorf("laporan: iterasi rekap: %w", err)
	}
	return out, nil
}

func (l *Layanan) bacaKelas(ctx context.Context, out *Rekap) error {
	rs, err := l.conn.QueryContext(ctx, `SELECT k.id, k.nama FROM kelas k JOIN (
		SELECT kelas_id FROM ujian_kelas WHERE ujian_id = ?
		UNION SELECT kelas_id FROM riwayat_peserta_ujian WHERE ujian_id = ?
	) uk ON uk.kelas_id = k.id ORDER BY k.nama`, out.UjianID, out.UjianID)
	if err != nil {
		return fmt.Errorf("laporan: muat kelas ujian: %w", err)
	}
	defer rs.Close()
	for rs.Next() {
		var k KelasOpsi
		if err := rs.Scan(&k.ID, &k.Nama); err != nil {
			return fmt.Errorf("laporan: baca kelas ujian: %w", err)
		}
		out.Kelas = append(out.Kelas, k)
	}
	if err := rs.Err(); err != nil {
		return fmt.Errorf("laporan: iterasi kelas ujian: %w", err)
	}
	return nil
}

func adaKelas(daftar []KelasOpsi, id uint64) bool {
	for _, k := range daftar {
		if k.ID == id {
			return true
		}
	}
	return false
}

func scanBaris(rs *sql.Rows) (BarisRekap, error) {
	var (
		b                 BarisRekap
		sesi              sql.NullInt64
		pg, essay, akhir  sql.NullInt64
		koreksi, caraSesi sql.NullString
	)
	if err := rs.Scan(&sesi, &b.SiswaID, &b.NIS, &b.NomorPeserta, &b.Nama, &b.Kelas, &b.Status, &pg, &essay, &akhir, &koreksi, &caraSesi, &b.Pelanggaran); err != nil {
		return BarisRekap{}, fmt.Errorf("laporan: baca baris rekap: %w", err)
	}
	if sesi.Valid {
		id := uint64(sesi.Int64)
		b.SesiID = &id
	}
	if b.Status != StatusSelesai {
		return b, nil // nilai sisa pada sesi yang belum selesai tidak ditampilkan
	}
	b.SkorPGSeratus, b.SkorEssaySeratus, b.NilaiAkhir = ptr(pg), ptr(essay), ptr(akhir)
	b.StatusKoreksi, b.CaraSelesai = koreksi.String, caraSesi.String
	return b, nil
}

func ptr(v sql.NullInt64) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int64)
	return &n
}
