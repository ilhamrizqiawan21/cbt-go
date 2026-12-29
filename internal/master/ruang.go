package master

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"cbt-go/internal/audit"
	"cbt-go/internal/db"
	"cbt-go/internal/galat"
)

// Ruang ujian dan penempatan siswa (RU-01, G-122).
var (
	ErrRuangTidakAda       = fmt.Errorf("master: ruang tidak ada: %w", galat.ErrTidakDitemukan)                        // 404
	ErrNamaRuangDipakai    = fmt.Errorf("master: nama ruang sudah dipakai: %w", galat.ErrKonflik)                      // 409
	ErrInputRuang          = fmt.Errorf("master: input ruang tidak sah: %w", galat.ErrTidakValid)                      // 400
	ErrRuangTerisi         = fmt.Errorf("master: kursi yang akan dihapus masih ditempati siswa: %w", galat.ErrKonflik) // 409
	ErrKapasitasRuang      = fmt.Errorf("master: kursi ruang tidak cukup: %w", galat.ErrKonflik)                       // 409
	ErrPenempatanSaatUjian = fmt.Errorf("master: penempatan ulang ditolak saat ujian berjalan: %w", galat.ErrKonflik)  // 409
	ErrKursiTerisi         = fmt.Errorf("master: kursi tujuan sudah ditempati: %w", galat.ErrKonflik)                  // 409
	ErrKursiTidakSah       = fmt.Errorf("master: nomor kursi di luar ruang: %w", galat.ErrTidakValid)                  // 400
	ErrSiswaTanpaKursi     = fmt.Errorf("master: siswa tidak punya kursi: %w", galat.ErrTidakDitemukan)                // 404
	ErrSiswaTidakAktifUji  = fmt.Errorf("master: siswa tidak aktif tidak bisa diberi kursi: %w", galat.ErrTidakValid)  // 400
)

const (
	MaksRuneNamaRuang = 60
	MaksBangkuRuang   = 100
	objekRuang        = "ruang"
	batchPenempatan   = 500
)

// Ruang adalah baris tabel ruang. Terisi dan Komposisi hanya diisi DaftarRuang.
type Ruang struct {
	ID           uint64
	Nama         string
	JumlahBangku int
	Terisi       int
	Komposisi    []JumlahTingkat // urut tingkat
}

// Kursi adalah jumlah kursi ruang (dua per bangku).
func (r Ruang) Kursi() int { return r.JumlahBangku * 2 }

// JumlahTingkat menghitung siswa satu tingkat di satu ruang.
type JumlahTingkat struct {
	Tingkat int
	Jumlah  int
}

// JumlahKelas menghitung siswa satu kelas di satu ruang.
type JumlahKelas struct {
	KelasID uint64
	Nama    string
	Tingkat int
	Jumlah  int
}

// SiswaKursi adalah siswa beserta kursinya (Kursi 0 = belum ditempatkan).
type SiswaKursi struct {
	SiswaID uint64
	NIS     string
	Nama    string
	Kelas   string
	Tingkat int
	RuangID uint64
	Ruang   string
	Kursi   int
}

// Bangku adalah satu meja di denah; Kiri = kursi ganjil, Kanan = kursi genap.
type Bangku struct {
	Nomor     int
	Kiri      *SiswaKursi
	Kanan     *SiswaKursi
	Sejenjang bool
}

// Denah adalah isi satu ruang per bangku.
type Denah struct {
	Ruang  Ruang
	Bangku []Bangku
}

// RingkasanRuang dipakai kepala halaman ruang dan cek kesiapan (UJ-08).
type RingkasanRuang struct {
	JumlahRuang int
	Kursi       int
	SiswaAktif  int
	Ditempatkan int
	Belum       []SiswaKursi // siswa aktif tanpa kursi, urut kelas lalu nama
}

// HasilPenempatan adalah ringkasan penempatan otomatis.
type HasilPenempatan struct {
	Siswa     int
	Ruang     int
	Sejenjang int
	Sendiri   int
}

const urutRuang = `CHAR_LENGTH(r.nama), r.nama, r.id`

func normalisasiRuang(nama string, bangku int) (string, error) {
	nama = strings.TrimSpace(nama)
	if n := utf8.RuneCountInString(nama); n < 1 || n > MaksRuneNamaRuang {
		return "", fmt.Errorf("%w: nama ruang harus 1..%d karakter", ErrInputRuang, MaksRuneNamaRuang)
	}
	if bangku < 1 || bangku > MaksBangkuRuang {
		return "", fmt.Errorf("%w: jumlah bangku harus 1..%d", ErrInputRuang, MaksBangkuRuang)
	}
	return nama, nil
}

func catatRuang(ctx context.Context, tx *sql.Tx, pelakuID uint64, aksi audit.Aksi, objek string, id uint64, detail map[string]any) error {
	if err := audit.Catat(ctx, tx, audit.Entri{PenggunaID: int64(pelakuID), Aksi: aksi, Objek: objek, ObjekID: int64(id), Detail: detail}); err != nil {
		return fmt.Errorf("master: catat audit %s: %w", aksi, err)
	}
	return nil
}

func kunciRuang(ctx context.Context, tx *sql.Tx, id uint64) (Ruang, error) {
	var r Ruang
	err := tx.QueryRowContext(ctx, `SELECT id, nama, jumlah_bangku FROM ruang WHERE id = ? FOR UPDATE`, id).Scan(&r.ID, &r.Nama, &r.JumlahBangku)
	if errors.Is(err, sql.ErrNoRows) {
		return Ruang{}, ErrRuangTidakAda
	}
	if err != nil {
		return Ruang{}, fmt.Errorf("master: kunci ruang: %w", err)
	}
	return r, nil
}

// BuatRuang menambah ruang ujian.
func (l *Layanan) BuatRuang(ctx context.Context, pelakuID uint64, nama string, bangku int) (Ruang, error) {
	nama, err := normalisasiRuang(nama, bangku)
	if err != nil {
		return Ruang{}, err
	}
	var r Ruang
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO ruang (nama, jumlah_bangku) VALUES (?, ?)`, nama, bangku)
		if nomorMySQL(err) == kodeDuplikat {
			return ErrNamaRuangDipakai
		}
		if err != nil {
			return fmt.Errorf("master: simpan ruang: %w", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("master: id ruang: %w", err)
		}
		r = Ruang{ID: uint64(id), Nama: nama, JumlahBangku: bangku}
		return catatRuang(ctx, tx, pelakuID, audit.AksiRuangBuat, objekRuang, r.ID, map[string]any{"nama": nama, "jumlah_bangku": bangku})
	})
	if err != nil {
		return Ruang{}, err
	}
	return r, nil
}

// UbahRuang mengganti nama dan jumlah bangku. Mengurangi bangku ditolak bila kursi yang
// hilang masih ditempati siswa.
func (l *Layanan) UbahRuang(ctx context.Context, pelakuID, id uint64, nama string, bangku int) (Ruang, error) {
	nama, err := normalisasiRuang(nama, bangku)
	if err != nil {
		return Ruang{}, err
	}
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		lama, err := kunciRuang(ctx, tx, id)
		if err != nil {
			return err
		}
		var terjauh int
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(kursi), 0) FROM penempatan_ruang WHERE ruang_id = ?`, id).Scan(&terjauh); err != nil {
			return fmt.Errorf("master: cek kursi terisi: %w", err)
		}
		if terjauh > bangku*2 {
			return ErrRuangTerisi
		}
		_, err = tx.ExecContext(ctx, `UPDATE ruang SET nama = ?, jumlah_bangku = ? WHERE id = ?`, nama, bangku, id)
		if nomorMySQL(err) == kodeDuplikat {
			return ErrNamaRuangDipakai
		}
		if err != nil {
			return fmt.Errorf("master: ubah ruang: %w", err)
		}
		return catatRuang(ctx, tx, pelakuID, audit.AksiRuangUbah, objekRuang, id, map[string]any{
			"nama_lama": lama.Nama, "bangku_lama": lama.JumlahBangku, "nama": nama, "jumlah_bangku": bangku,
		})
	})
	if err != nil {
		return Ruang{}, err
	}
	return Ruang{ID: id, Nama: nama, JumlahBangku: bangku}, nil
}

// HapusRuang menghapus ruang; siswa di dalamnya kehilangan kursi (dicatat di audit).
func (l *Layanan) HapusRuang(ctx context.Context, pelakuID, id uint64) error {
	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		r, err := kunciRuang(ctx, tx, id)
		if err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `DELETE FROM penempatan_ruang WHERE ruang_id = ?`, id)
		if err != nil {
			return fmt.Errorf("master: lepas penempatan ruang: %w", err)
		}
		dilepas, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("master: hitung penempatan dilepas: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM ruang WHERE id = ?`, id); err != nil {
			return fmt.Errorf("master: hapus ruang: %w", err)
		}
		return catatRuang(ctx, tx, pelakuID, audit.AksiRuangHapus, objekRuang, id, map[string]any{"nama": r.Nama, "siswa_dilepas": dilepas})
	})
}

// AmbilRuang mengembalikan satu ruang tanpa hitungan isi.
func (l *Layanan) AmbilRuang(ctx context.Context, id uint64) (Ruang, error) {
	var r Ruang
	err := l.conn.QueryRowContext(ctx, `SELECT id, nama, jumlah_bangku FROM ruang WHERE id = ?`, id).Scan(&r.ID, &r.Nama, &r.JumlahBangku)
	if errors.Is(err, sql.ErrNoRows) {
		return Ruang{}, ErrRuangTidakAda
	}
	if err != nil {
		return Ruang{}, fmt.Errorf("master: ambil ruang: %w", err)
	}
	return r, nil
}

// DaftarRuang mengembalikan semua ruang (urut nama alami) beserta isi per tingkat.
func (l *Layanan) DaftarRuang(ctx context.Context) ([]Ruang, error) {
	rows, err := l.conn.QueryContext(ctx, `SELECT r.id, r.nama, r.jumlah_bangku FROM ruang r ORDER BY `+urutRuang)
	if err != nil {
		return nil, fmt.Errorf("master: daftar ruang: %w", err)
	}
	var out []Ruang
	indeks := map[uint64]int{}
	for rows.Next() {
		var r Ruang
		if err := rows.Scan(&r.ID, &r.Nama, &r.JumlahBangku); err != nil {
			rows.Close()
			return nil, fmt.Errorf("master: baca ruang: %w", err)
		}
		indeks[r.ID] = len(out)
		out = append(out, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("master: daftar ruang: %w", err)
	}

	isi, err := l.conn.QueryContext(ctx, `SELECT p.ruang_id, k.tingkat, COUNT(*)
FROM penempatan_ruang p JOIN siswa s ON s.id = p.siswa_id JOIN kelas k ON k.id = s.kelas_id
GROUP BY p.ruang_id, k.tingkat ORDER BY p.ruang_id, k.tingkat`)
	if err != nil {
		return nil, fmt.Errorf("master: isi ruang: %w", err)
	}
	defer isi.Close()
	for isi.Next() {
		var ruangID uint64
		var jt JumlahTingkat
		if err := isi.Scan(&ruangID, &jt.Tingkat, &jt.Jumlah); err != nil {
			return nil, fmt.Errorf("master: baca isi ruang: %w", err)
		}
		if i, ada := indeks[ruangID]; ada {
			out[i].Terisi += jt.Jumlah
			out[i].Komposisi = append(out[i].Komposisi, jt)
		}
	}
	if err := isi.Err(); err != nil {
		return nil, fmt.Errorf("master: isi ruang: %w", err)
	}
	return out, nil
}

// KomposisiKelasRuang mengembalikan daftar kelas beserta jumlah siswa di tiap ruang,
// urut tingkat lalu nama kelas.
func (l *Layanan) KomposisiKelasRuang(ctx context.Context) (map[uint64][]JumlahKelas, error) {
	rows, err := l.conn.QueryContext(ctx, `SELECT p.ruang_id, k.id, k.nama, k.tingkat, COUNT(*)
FROM penempatan_ruang p
JOIN siswa s ON s.id = p.siswa_id
JOIN kelas k ON k.id = s.kelas_id
GROUP BY p.ruang_id, k.id, k.nama, k.tingkat
ORDER BY p.ruang_id, k.tingkat, k.nama`)
	if err != nil {
		return nil, fmt.Errorf("master: komposisi kelas ruang: %w", err)
	}
	defer rows.Close()
	hasil := map[uint64][]JumlahKelas{}
	for rows.Next() {
		var ruangID uint64
		var jk JumlahKelas
		if err := rows.Scan(&ruangID, &jk.KelasID, &jk.Nama, &jk.Tingkat, &jk.Jumlah); err != nil {
			return nil, fmt.Errorf("master: baca komposisi kelas ruang: %w", err)
		}
		hasil[ruangID] = append(hasil[ruangID], jk)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("master: komposisi kelas ruang: %w", err)
	}
	return hasil, nil
}

const kolomSiswaKursi = `s.id, s.nomor_peserta, s.nama, k.nama, k.tingkat, COALESCE(p.ruang_id, 0), COALESCE(r.nama, ''), COALESCE(p.kursi, 0)`

func pindaiSiswaKursi(rows *sql.Rows) ([]SiswaKursi, error) {
	defer rows.Close()
	var out []SiswaKursi
	for rows.Next() {
		var s SiswaKursi
		if err := rows.Scan(&s.SiswaID, &s.NIS, &s.Nama, &s.Kelas, &s.Tingkat, &s.RuangID, &s.Ruang, &s.Kursi); err != nil {
			return nil, fmt.Errorf("master: baca siswa kursi: %w", err)
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("master: siswa kursi: %w", err)
	}
	return out, nil
}

// DenahRuang mengembalikan isi ruang per bangku, termasuk bangku kosong.
func (l *Layanan) DenahRuang(ctx context.Context, id uint64) (Denah, error) {
	r, err := l.AmbilRuang(ctx, id)
	if err != nil {
		return Denah{}, err
	}
	rows, err := l.conn.QueryContext(ctx, `SELECT `+kolomSiswaKursi+`
FROM penempatan_ruang p JOIN ruang r ON r.id = p.ruang_id JOIN siswa s ON s.id = p.siswa_id JOIN kelas k ON k.id = s.kelas_id
WHERE p.ruang_id = ? ORDER BY p.kursi`, id)
	if err != nil {
		return Denah{}, fmt.Errorf("master: denah ruang: %w", err)
	}
	isi, err := pindaiSiswaKursi(rows)
	if err != nil {
		return Denah{}, err
	}
	d := Denah{Ruang: r, Bangku: make([]Bangku, r.JumlahBangku)}
	for i := range d.Bangku {
		d.Bangku[i].Nomor = i + 1
	}
	for i := range isi {
		s := &isi[i]
		b := (s.Kursi + 1) / 2
		if b < 1 || b > r.JumlahBangku {
			continue
		}
		if s.Kursi%2 == 1 {
			d.Bangku[b-1].Kiri = s
		} else {
			d.Bangku[b-1].Kanan = s
		}
		r.Terisi++
	}
	for i := range d.Bangku {
		b := &d.Bangku[i]
		b.Sejenjang = b.Kiri != nil && b.Kanan != nil && b.Kiri.Tingkat == b.Kanan.Tingkat
	}
	d.Ruang.Terisi = r.Terisi
	return d, nil
}

// Ringkasan menghitung kapasitas, siswa aktif, dan siswa aktif yang belum punya kursi.
func (l *Layanan) Ringkasan(ctx context.Context) (RingkasanRuang, error) {
	var out RingkasanRuang
	if err := l.conn.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(jumlah_bangku), 0) * 2 FROM ruang`).Scan(&out.JumlahRuang, &out.Kursi); err != nil {
		return out, fmt.Errorf("master: kapasitas ruang: %w", err)
	}
	if err := l.conn.QueryRowContext(ctx, `SELECT COUNT(*), COUNT(p.siswa_id) FROM siswa s LEFT JOIN penempatan_ruang p ON p.siswa_id = s.id WHERE s.aktif = TRUE`).
		Scan(&out.SiswaAktif, &out.Ditempatkan); err != nil {
		return out, fmt.Errorf("master: hitung siswa ruang: %w", err)
	}
	rows, err := l.conn.QueryContext(ctx, `SELECT `+kolomSiswaKursi+`
FROM siswa s JOIN kelas k ON k.id = s.kelas_id LEFT JOIN penempatan_ruang p ON p.siswa_id = s.id LEFT JOIN ruang r ON r.id = p.ruang_id
WHERE s.aktif = TRUE AND p.siswa_id IS NULL ORDER BY k.tingkat, k.nama, s.nama, s.id`)
	if err != nil {
		return out, fmt.Errorf("master: siswa belum ditempatkan: %w", err)
	}
	if out.Belum, err = pindaiSiswaKursi(rows); err != nil {
		return out, err
	}
	return out, nil
}

// adaUjianBerjalan memeriksa sesi yang sedang dikerjakan atau terkunci.
func adaUjianBerjalan(ctx context.Context, tx *sql.Tx) (bool, error) {
	var ada bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sesi_ujian WHERE status IN ('sedang_ujian', 'keluar_paksa'))`).Scan(&ada)
	if err != nil {
		return false, fmt.Errorf("master: cek ujian berjalan: %w", err)
	}
	return ada, nil
}

// TempatkanOtomatis mengganti seluruh penempatan: semua siswa aktif diberi kursi dengan
// teman sebangku beda jenjang (susunPenempatan). Ditolak saat ada ujian berjalan.
func (l *Layanan) TempatkanOtomatis(ctx context.Context, pelakuID uint64) (HasilPenempatan, error) {
	var hasil HasilPenempatan
	err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		berjalan, err := adaUjianBerjalan(ctx, tx)
		if err != nil {
			return err
		}
		if berjalan {
			return ErrPenempatanSaatUjian
		}
		rows, err := tx.QueryContext(ctx, `SELECT r.id, r.jumlah_bangku FROM ruang r ORDER BY `+urutRuang+` FOR UPDATE`)
		if err != nil {
			return fmt.Errorf("master: kunci ruang penempatan: %w", err)
		}
		var ruang []ruangSusun
		for rows.Next() {
			var r ruangSusun
			if err := rows.Scan(&r.ID, &r.Bangku); err != nil {
				rows.Close()
				return fmt.Errorf("master: baca ruang penempatan: %w", err)
			}
			ruang = append(ruang, r)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return fmt.Errorf("master: ruang penempatan: %w", err)
		}

		rows, err = tx.QueryContext(ctx, `SELECT s.id, k.tingkat FROM siswa s JOIN kelas k ON k.id = s.kelas_id
WHERE s.aktif = TRUE ORDER BY k.tingkat, k.nama, s.nama, s.id FOR SHARE`)
		if err != nil {
			return fmt.Errorf("master: siswa penempatan: %w", err)
		}
		var peserta []pesertaSusun
		for rows.Next() {
			var p pesertaSusun
			if err := rows.Scan(&p.SiswaID, &p.Tingkat); err != nil {
				rows.Close()
				return fmt.Errorf("master: baca siswa penempatan: %w", err)
			}
			peserta = append(peserta, p)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return fmt.Errorf("master: siswa penempatan: %w", err)
		}

		kursi, ringkas, err := susunPenempatan(ruang, peserta)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM penempatan_ruang`); err != nil {
			return fmt.Errorf("master: kosongkan penempatan: %w", err)
		}
		for awal := 0; awal < len(kursi); awal += batchPenempatan {
			akhir := min(awal+batchPenempatan, len(kursi))
			args := make([]any, 0, 3*(akhir-awal))
			for _, k := range kursi[awal:akhir] {
				args = append(args, k.SiswaID, k.RuangID, k.Kursi)
			}
			q := `INSERT INTO penempatan_ruang (siswa_id, ruang_id, kursi) VALUES ` + strings.TrimSuffix(strings.Repeat("(?, ?, ?),", akhir-awal), ",")
			if _, err := tx.ExecContext(ctx, q, args...); err != nil {
				return fmt.Errorf("master: simpan penempatan: %w", err)
			}
		}
		terpakai := map[uint64]bool{}
		for _, k := range kursi {
			terpakai[k.RuangID] = true
		}
		hasil = HasilPenempatan{Siswa: len(kursi), Ruang: len(terpakai), Sejenjang: ringkas.Sejenjang, Sendiri: ringkas.Sendiri}
		return catatRuang(ctx, tx, pelakuID, audit.AksiRuangTempatkan, objekRuang, 0, map[string]any{
			"siswa": hasil.Siswa, "ruang": hasil.Ruang, "sejenjang": hasil.Sejenjang, "sendiri": hasil.Sendiri,
		})
	})
	if err != nil {
		return HasilPenempatan{}, err
	}
	return hasil, nil
}

// PindahKursi memindah siswa aktif ke kursi tertentu. Bila kursi tujuan ditempati dan siswa
// sudah punya kursi, keduanya bertukar; bila siswa belum punya kursi, kursi tujuan harus kosong.
func (l *Layanan) PindahKursi(ctx context.Context, pelakuID, siswaID, ruangID uint64, kursi int) error {
	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		r, err := kunciRuang(ctx, tx, ruangID)
		if err != nil {
			return err
		}
		if kursi < 1 || kursi > r.Kursi() {
			return ErrKursiTidakSah
		}
		var aktif bool
		err = tx.QueryRowContext(ctx, `SELECT aktif FROM siswa WHERE id = ? FOR UPDATE`, siswaID).Scan(&aktif)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrSiswaTidakAda
		}
		if err != nil {
			return fmt.Errorf("master: kunci siswa kursi: %w", err)
		}
		if !aktif {
			return ErrSiswaTidakAktifUji
		}
		var asalRuang uint64
		var asalKursi int
		err = tx.QueryRowContext(ctx, `SELECT ruang_id, kursi FROM penempatan_ruang WHERE siswa_id = ? FOR UPDATE`, siswaID).Scan(&asalRuang, &asalKursi)
		punyaKursi := err == nil
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("master: kursi asal: %w", err)
		}
		if punyaKursi && asalRuang == ruangID && asalKursi == kursi {
			return nil
		}
		var penghuni uint64
		err = tx.QueryRowContext(ctx, `SELECT siswa_id FROM penempatan_ruang WHERE ruang_id = ? AND kursi = ? FOR UPDATE`, ruangID, kursi).Scan(&penghuni)
		terisi := err == nil
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("master: kursi tujuan: %w", err)
		}
		if terisi && !punyaKursi {
			return ErrKursiTerisi
		}
		ids := []any{siswaID}
		if terisi {
			ids = append(ids, penghuni)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM penempatan_ruang WHERE siswa_id IN (?`+strings.Repeat(", ?", len(ids)-1)+`)`, ids...); err != nil {
			return fmt.Errorf("master: lepas kursi: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO penempatan_ruang (siswa_id, ruang_id, kursi) VALUES (?, ?, ?)`, siswaID, ruangID, kursi); err != nil {
			return fmt.Errorf("master: simpan kursi: %w", err)
		}
		var tukar uint64
		if terisi {
			tukar = penghuni
			if _, err := tx.ExecContext(ctx, `INSERT INTO penempatan_ruang (siswa_id, ruang_id, kursi) VALUES (?, ?, ?)`, penghuni, asalRuang, asalKursi); err != nil {
				return fmt.Errorf("master: tukar kursi: %w", err)
			}
		}
		return catatRuang(ctx, tx, pelakuID, audit.AksiRuangPindah, "siswa", siswaID, map[string]any{"ruang_id": ruangID, "kursi": kursi, "tukar_dengan": tukar})
	})
}

// JumlahRuang menghitung seluruh ruang tanpa memuat penempatan siswa.
func (l *Layanan) JumlahRuang(ctx context.Context) (int, error) {
	var n int
	if err := l.conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM ruang").Scan(&n); err != nil {
		return 0, fmt.Errorf("master: hitung ruang: %w", err)
	}
	return n, nil
}
