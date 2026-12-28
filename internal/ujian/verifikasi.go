package ujian

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"cbt-go/internal/akses"
	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/db"
	"cbt-go/internal/galat"
)

// Status verifikasi soal (G-144). Nilai sama dengan ENUM ujian.status_soal.
//
//	draf ──ajukan──▶ diajukan ──loloskan──▶ lolos (terkunci untuk guru)
//	  ▲                 │  └──minta revisi──▶ revisi ──ajukan──▶ diajukan
//	  └────tarik────────┘
//
// Admin boleh meloloskan dari draf/diajukan/revisi dan meminta revisi dari diajukan/lolos.
const (
	StatusSoalDraf     = "draf"
	StatusSoalDiajukan = "diajukan"
	StatusSoalRevisi   = "revisi"
	StatusSoalLolos    = "lolos"
)

const (
	MaksRuneCatatanSoal = 500
	MaksTargetSoal      = 200 // sama dengan bank.MaksSoalPerUjian
	MaksUjianAturSoal   = 500 // batas satu kali atur massal
)

var (
	ErrStatusSoal   = fmt.Errorf("ujian: status soal tidak mengizinkan aksi ini: %w", galat.ErrKonflik) // 409
	ErrTenggatSoal  = fmt.Errorf("ujian: tenggat pengisian soal sudah lewat: %w", galat.ErrKonflik)     // 409
	ErrSoalKosong   = fmt.Errorf("ujian: ujian belum punya soal: %w", galat.ErrKonflik)                 // 409
	ErrInputAturan  = fmt.Errorf("ujian: aturan soal tidak sah: %w", galat.ErrTidakValid)               // 400
	ErrCatatanSoal  = fmt.Errorf("ujian: catatan revisi tidak sah: %w", galat.ErrTidakValid)            // 400
	statusSoalLabel = map[string]string{
		StatusSoalDraf:     "Belum diajukan",
		StatusSoalDiajukan: "Menunggu panitia",
		StatusSoalRevisi:   "Perlu revisi",
		StatusSoalLolos:    "Lolos, dikunci",
	}
)

// LabelStatusSoal mengembalikan teks antarmuka untuk status soal.
func LabelStatusSoal(s string) string {
	if l, ok := statusSoalLabel[s]; ok {
		return l
	}
	return s
}

// JumlahSoal adalah hitungan soal ujian per kelompok tipe.
type JumlahSoal struct {
	PG    int
	Jodoh int
	Essay int // essay_kertas + essay_ketik
	BS    int
	Total int
}

// keadaanSoal adalah status ujian yang dibaca dengan FOR UPDATE di dalam transaksi aksi.
type keadaanSoal struct {
	status       string
	tenggatLewat bool
	jumlahSoal   int
}

func bacaKeadaanSoal(ctx context.Context, tx *sql.Tx, id uint64) (keadaanSoal, error) {
	var k keadaanSoal
	err := tx.QueryRowContext(ctx,
		`SELECT status_soal, COALESCE(tenggat_soal <= NOW(), FALSE) FROM ujian WHERE id = ? FOR UPDATE`, id,
	).Scan(&k.status, &k.tenggatLewat)
	if errors.Is(err, sql.ErrNoRows) {
		return k, ErrUjianTidakAda
	}
	if err != nil {
		return k, fmt.Errorf("ujian: baca status soal: %w", err)
	}
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM soal WHERE ujian_id = ?`, id).Scan(&k.jumlahSoal); err != nil {
		return k, fmt.Errorf("ujian: hitung soal: %w", err)
	}
	return k, nil
}

// ubahStatusSoal menjalankan satu transisi status di dalam transaksi dengan pemeriksaan
// cek, lalu menulis status baru, catatan (nil = tidak diubah), dan audit.
func (l *Layanan) ubahStatusSoal(ctx context.Context, p auth.Pelaku, id uint64, aksi audit.Aksi,
	baru string, catatan *string, cek func(keadaanSoal) error, detail map[string]any) error {
	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		k, err := bacaKeadaanSoal(ctx, tx, id)
		if err != nil {
			return err
		}
		if err := cek(k); err != nil {
			return err
		}
		if catatan == nil {
			_, err = tx.ExecContext(ctx, `UPDATE ujian SET status_soal = ? WHERE id = ?`, baru, id)
		} else {
			_, err = tx.ExecContext(ctx, `UPDATE ujian SET status_soal = ?, catatan_soal = NULLIF(?, '') WHERE id = ?`, baru, *catatan, id)
		}
		if err != nil {
			return fmt.Errorf("ujian: simpan status soal: %w", err)
		}
		if detail == nil {
			detail = map[string]any{}
		}
		detail["dari"], detail["ke"] = k.status, baru
		return catat(ctx, tx, p.ID, aksi, id, detail)
	})
}

// AjukanSoal: guru pengampu (atau admin) menyerahkan soal ke panitia. Hanya dari draf atau
// revisi, minimal satu soal, dan bagi guru sebelum tenggat.
func (l *Layanan) AjukanSoal(ctx context.Context, p auth.Pelaku, id uint64) error {
	if err := l.akses.BolehKelolaUjian(ctx, p, id); err != nil {
		return err
	}
	return l.ubahStatusSoal(ctx, p, id, audit.AksiUjianAjukanSoal, StatusSoalDiajukan, nil, func(k keadaanSoal) error {
		if k.status != StatusSoalDraf && k.status != StatusSoalRevisi {
			return ErrStatusSoal
		}
		if p.Peran != auth.PeranAdmin && k.tenggatLewat {
			return ErrTenggatSoal
		}
		if k.jumlahSoal == 0 {
			return ErrSoalKosong
		}
		return nil
	}, nil)
}

// TarikPengajuan mengembalikan soal yang masih menunggu panitia ke draf agar bisa diubah lagi.
func (l *Layanan) TarikPengajuan(ctx context.Context, p auth.Pelaku, id uint64) error {
	if err := l.akses.BolehKelolaUjian(ctx, p, id); err != nil {
		return err
	}
	return l.ubahStatusSoal(ctx, p, id, audit.AksiUjianTarikSoal, StatusSoalDraf, nil, func(k keadaanSoal) error {
		if k.status != StatusSoalDiajukan {
			return ErrStatusSoal
		}
		if p.Peran != auth.PeranAdmin && k.tenggatLewat {
			return ErrTenggatSoal
		}
		return nil
	}, nil)
}

// LoloskanSoal (admin): soal dianggap final dan terkunci untuk guru. Catatan revisi dihapus.
func (l *Layanan) LoloskanSoal(ctx context.Context, p auth.Pelaku, id uint64) error {
	if err := akses.WajibAdmin(p); err != nil {
		return err
	}
	kosong := ""
	return l.ubahStatusSoal(ctx, p, id, audit.AksiUjianLoloskanSoal, StatusSoalLolos, &kosong, func(k keadaanSoal) error {
		if k.status == StatusSoalLolos {
			return ErrStatusSoal
		}
		if k.jumlahSoal == 0 {
			return ErrSoalKosong
		}
		return nil
	}, nil)
}

// MintaRevisi (admin): soal yang diajukan atau sudah lolos dikembalikan ke guru dengan catatan wajib.
func (l *Layanan) MintaRevisi(ctx context.Context, p auth.Pelaku, id uint64, catatan string) error {
	if err := akses.WajibAdmin(p); err != nil {
		return err
	}
	catatan = strings.TrimSpace(catatan)
	if n := utf8.RuneCountInString(catatan); n < 1 || n > MaksRuneCatatanSoal {
		return fmt.Errorf("%w: catatan wajib diisi, paling banyak %d karakter", ErrCatatanSoal, MaksRuneCatatanSoal)
	}
	return l.ubahStatusSoal(ctx, p, id, audit.AksiUjianRevisiSoal, StatusSoalRevisi, &catatan, func(k keadaanSoal) error {
		if k.status != StatusSoalDiajukan && k.status != StatusSoalLolos {
			return ErrStatusSoal
		}
		return nil
	}, map[string]any{"catatan": catatan})
}

// AturanSoal adalah isian atur massal. Field yang Ubah* = false tidak disentuh.
type AturanSoal struct {
	UbahTenggat bool
	Tenggat     *time.Time // nil = hapus tenggat
	UbahTarget  bool
	Target      TargetSoal
}

func validasiAturan(ids []uint64, a AturanSoal) error {
	if !a.UbahTenggat && !a.UbahTarget {
		return fmt.Errorf("%w: pilih tenggat atau target yang akan diubah", ErrInputAturan)
	}
	if len(ids) == 0 {
		return fmt.Errorf("%w: centang minimal satu ujian", ErrInputAturan)
	}
	if len(ids) > MaksUjianAturSoal {
		return fmt.Errorf("%w: paling banyak %d ujian sekaligus", ErrInputAturan, MaksUjianAturSoal)
	}
	for _, v := range []int{a.Target.PG, a.Target.Jodoh, a.Target.Essay} {
		if v < 0 || v > MaksTargetSoal {
			return fmt.Errorf("%w: target soal harus 0..%d", ErrInputAturan, MaksTargetSoal)
		}
	}
	return nil
}

// AturSoalMassal (admin) mengatur tenggat dan/atau target soal untuk beberapa ujian sekaligus.
// Mengembalikan jumlah ujian yang diperbarui; id yang tidak ada membatalkan seluruh perubahan.
func (l *Layanan) AturSoalMassal(ctx context.Context, p auth.Pelaku, ids []uint64, a AturanSoal) (int, error) {
	if err := akses.WajibAdmin(p); err != nil {
		return 0, err
	}
	if err := validasiAturan(ids, a); err != nil {
		return 0, err
	}
	unik := make([]uint64, 0, len(ids))
	sudah := make(map[uint64]bool, len(ids))
	for _, id := range ids {
		if id != 0 && !sudah[id] {
			sudah[id] = true
			unik = append(unik, id)
		}
	}
	// Urutan kunci baris tetap agar dua pengaturan massal bersamaan tidak saling deadlock.
	slices.Sort(unik)
	err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		for _, id := range unik {
			if err := aturSatuSoal(ctx, tx, p, id, a); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return len(unik), nil
}

func aturSatuSoal(ctx context.Context, tx *sql.Tx, p auth.Pelaku, id uint64, a AturanSoal) error {
	var ada uint64
	err := tx.QueryRowContext(ctx, `SELECT id FROM ujian WHERE id = ? FOR UPDATE`, id).Scan(&ada)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrUjianTidakAda
	}
	if err != nil {
		return fmt.Errorf("ujian: kunci ujian atur soal: %w", err)
	}
	detail := map[string]any{}
	if a.UbahTenggat {
		var t any
		if a.Tenggat != nil {
			t = *a.Tenggat
			detail["tenggat"] = a.Tenggat.Format("2006-01-02 15:04")
		} else {
			detail["tenggat"] = nil
		}
		if _, err := tx.ExecContext(ctx, `UPDATE ujian SET tenggat_soal = ? WHERE id = ?`, t, id); err != nil {
			return fmt.Errorf("ujian: simpan tenggat soal: %w", err)
		}
	}
	if a.UbahTarget {
		if _, err := tx.ExecContext(ctx, `UPDATE ujian SET target_pg = ?, target_jodoh = ?, target_essay = ? WHERE id = ?`,
			a.Target.PG, a.Target.Jodoh, a.Target.Essay, id); err != nil {
			return fmt.Errorf("ujian: simpan target soal: %w", err)
		}
		detail["target"] = []int{a.Target.PG, a.Target.Jodoh, a.Target.Essay}
	}
	return catat(ctx, tx, p.ID, audit.AksiUjianAturSoal, id, detail)
}

// HitungSoal mengembalikan jumlah soal ujian per kelompok tipe. Akses sama dengan Ambil.
func (l *Layanan) HitungSoal(ctx context.Context, p auth.Pelaku, id uint64) (JumlahSoal, error) {
	if err := l.akses.BolehKelolaUjian(ctx, p, id); err != nil {
		return JumlahSoal{}, err
	}
	var j JumlahSoal
	err := l.conn.QueryRowContext(ctx, `SELECT `+kolomHitungSoal+` FROM soal s WHERE s.ujian_id = ?`, id).
		Scan(&j.PG, &j.Jodoh, &j.Essay, &j.BS, &j.Total)
	if err != nil {
		return JumlahSoal{}, fmt.Errorf("ujian: hitung soal per tipe: %w", err)
	}
	return j, nil
}

// kolomHitungSoal menghitung soal alias s per kelompok: PG, menjodohkan, essay, benar-salah, total.
const kolomHitungSoal = `COALESCE(SUM(s.tipe = 'pg'), 0), COALESCE(SUM(s.tipe = 'menjodohkan'), 0),
  COALESCE(SUM(s.tipe IN ('essay_kertas', 'essay_ketik')), 0), COALESCE(SUM(s.tipe = 'benar_salah'), 0), COUNT(s.id)`

// BarisVerifikasi adalah satu ujian di papan verifikasi panitia.
type BarisVerifikasi struct {
	Ujian
	NamaMapel string
	Pengampu  string // nama guru pengampu mapel, dipisah koma
	Kelas     string // nama rombel peserta, dipisah koma
	Jumlah    JumlahSoal
}

// Lengkap bernilai true bila semua target terpenuhi (tanpa target: minimal satu soal).
func (b BarisVerifikasi) Lengkap() bool {
	if !b.Target.Ada() {
		return b.Jumlah.Total > 0
	}
	return b.Jumlah.PG >= b.Target.PG && b.Jumlah.Jodoh >= b.Target.Jodoh && b.Jumlah.Essay >= b.Target.Essay
}

// DaftarVerifikasi (admin) memuat ujian yang belum selesai, urut jadwal mulai. status "" = semua.
func (l *Layanan) DaftarVerifikasi(ctx context.Context, p auth.Pelaku, status string) ([]BarisVerifikasi, error) {
	if err := akses.WajibAdmin(p); err != nil {
		return nil, err
	}
	if _, ok := statusSoalLabel[status]; status != "" && !ok {
		return nil, fmt.Errorf("%w: status %q", ErrInputAturan, status)
	}
	rows, err := l.conn.QueryContext(ctx, `SELECT `+kolomUjianU+`, m.nama,
  COALESCE((SELECT GROUP_CONCAT(DISTINCT pg.nama ORDER BY pg.nama SEPARATOR ', ')
    FROM guru_mapel gm JOIN pengguna pg ON pg.id = gm.pengguna_id WHERE gm.mapel_id = u.mapel_id), ''),
  COALESCE((SELECT GROUP_CONCAT(k.nama ORDER BY k.tingkat, k.nama SEPARATOR ', ')
    FROM ujian_kelas uk JOIN kelas k ON k.id = uk.kelas_id WHERE uk.ujian_id = u.id), ''),
  h.pg, h.jodoh, h.essay, h.bs, h.total
FROM ujian u JOIN mapel m ON m.id = u.mapel_id
JOIN (SELECT u2.id, COALESCE(SUM(s.tipe = 'pg'), 0) AS pg, COALESCE(SUM(s.tipe = 'menjodohkan'), 0) AS jodoh,
        COALESCE(SUM(s.tipe IN ('essay_kertas', 'essay_ketik')), 0) AS essay,
        COALESCE(SUM(s.tipe = 'benar_salah'), 0) AS bs, COUNT(s.id) AS total
      FROM ujian u2 LEFT JOIN soal s ON s.ujian_id = u2.id
      WHERE u2.selesai > NOW() GROUP BY u2.id) h ON h.id = u.id
WHERE (? = '' OR u.status_soal = ?)
ORDER BY u.mulai, m.nama, u.id`, status, status)
	if err != nil {
		return nil, fmt.Errorf("ujian: daftar verifikasi: %w", err)
	}
	defer rows.Close()
	var out []BarisVerifikasi
	for rows.Next() {
		var b BarisVerifikasi
		u, err := pindaiUjian(pemindaiTambahan{rows, []any{&b.NamaMapel, &b.Pengampu, &b.Kelas,
			&b.Jumlah.PG, &b.Jumlah.Jodoh, &b.Jumlah.Essay, &b.Jumlah.BS, &b.Jumlah.Total}})
		if err != nil {
			return nil, fmt.Errorf("ujian: baca baris verifikasi: %w", err)
		}
		b.Ujian = u
		out = append(out, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ujian: iterasi verifikasi: %w", err)
	}
	return out, nil
}

// kolomUjianU adalah kolomUjian dengan alias u (dipakai di join).
const kolomUjianU = `u.id, u.judul, u.jenis, u.tahun_ajaran_id, u.mapel_id, u.guru_id, u.durasi_menit, u.mulai, u.selesai,
  u.batas_pelanggaran, u.acak_soal, u.acak_opsi, COALESCE(u.token_ujian, ''),
  u.status_soal, COALESCE(u.catatan_soal, ''), u.tenggat_soal, u.target_pg, u.target_jodoh, u.target_essay, u.huruf_opsi`

// pemindaiTambahan menyambung kolom tambahan sesudah kolom ujian ke satu Scan.
type pemindaiTambahan struct {
	rows   *sql.Rows
	ekstra []any
}

func (s pemindaiTambahan) Scan(dest ...any) error {
	return s.rows.Scan(append(dest, s.ekstra...)...)
}
