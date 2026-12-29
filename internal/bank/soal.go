package bank

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"unicode/utf8"

	"cbt-go/internal/akses"
	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/db"
	"cbt-go/internal/galat"
	"cbt-go/internal/gambar"
)

var (
	ErrSoalTidakAda       = fmt.Errorf("bank: soal tidak ada: %w", galat.ErrTidakDitemukan)                // 404
	ErrInputSoal          = fmt.Errorf("bank: input soal tidak sah: %w", galat.ErrTidakValid)              // 400
	ErrSoalTerkunci       = fmt.Errorf("bank: soal terkunci, ujian sedang berjalan: %w", galat.ErrKonflik) // 409 (G-010)
	ErrPenghitungTidakAda = errors.New("bank: penghitung ulang nilai belum dipasang")

	// G-144: kunci verifikasi panitia. Membungkus ErrSoalTerkunci agar semua pemanggil lama
	// tetap menjawab 409; halaman memakai PesanTerkunci untuk teks yang tepat.
	ErrSoalDiajukan = fmt.Errorf("bank: soal sedang diperiksa panitia: %w", ErrSoalTerkunci)
	ErrSoalLolos    = fmt.Errorf("bank: soal sudah lolos verifikasi dan dikunci: %w", ErrSoalTerkunci)
	ErrTenggatSoal  = fmt.Errorf("bank: tenggat pengisian soal sudah lewat: %w", ErrSoalTerkunci)
)

// PesanTerkunci memberi teks antarmuka untuk penolakan ErrSoalTerkunci beserta turunannya.
func PesanTerkunci(err error) string {
	switch {
	case errors.Is(err, ErrSoalDiajukan):
		return "Soal sedang diperiksa panitia. Tarik pengajuan dulu bila ingin mengubah."
	case errors.Is(err, ErrSoalLolos):
		return "Soal sudah lolos verifikasi dan dikunci. Hubungi panitia bila perlu perubahan."
	case errors.Is(err, ErrTenggatSoal):
		return "Tenggat pengisian soal sudah lewat. Hubungi panitia bila perlu perubahan."
	default:
		return "Ujian sedang berjalan sehingga soalnya terkunci."
	}
}

const (
	MaksSoalPerUjian   = 200
	MaksRunePertanyaan = 10000
	BawaanBobotSeratus = 200   // 2 poin (PRD §5)
	MaksBobotSeratus   = 10000 // 100 poin
	objekSoal          = "soal"
)

// MasukanSoal adalah isian Buat dan Ubah soal.
type MasukanSoal struct {
	Tipe         Tipe
	Pertanyaan   string          // TrimSpace, 1..MaksRunePertanyaan rune; disimpan polos
	ArahTeks     string          // "ltr" | "rtl"; "" -> "ltr"
	Gambar       string          // Nama berkas baru dari penyimpan gambar.
	HapusGambar  bool            // Ubah tanpa nama baru mempertahankan gambar kecuali diminta hapus.
	Opsi         json.RawMessage // diperiksa bank.Validasi
	Kunci        json.RawMessage
	BobotSeratus int // 0 -> BawaanBobotSeratus; selain itu 1..MaksBobotSeratus
}

// PenghitungUlang menghitung ulang nilai sesi selesai pada ujian dalam transaksi pemanggil.
type PenghitungUlang func(ctx context.Context, tx *sql.Tx, ujianID uint64) error

// LayananSoal menjalankan aturan domain soal dan penguncian saat ujian berjalan.
type LayananSoal struct {
	conn        *sql.DB
	akses       *akses.Pemeriksa
	hitungUlang PenghitungUlang
	gambar      *gambar.Penyimpan
	muGambar    *sync.Mutex
	bobotMapel  bool // G-143: BOBOT_SOAL=admin, bobot dari mapel (bobot_mapel.go)
}

// BaruLayananSoal membuat LayananSoal dengan koneksi pool conn dan pemeriksa akses a.
func BaruLayananSoal(conn *sql.DB, a *akses.Pemeriksa) *LayananSoal {
	return &LayananSoal{conn: conn, akses: a, muGambar: &sync.Mutex{}}
}

// DenganPenghitungUlang memasang penghitung nilai untuk salinan layanan yang baru.
func (l *LayananSoal) DenganPenghitungUlang(h PenghitungUlang) *LayananSoal {
	out := *l
	out.hitungUlang = h
	return &out
}

// DenganGambar memasang penyimpan berkas soal pada salinan layanan.
func (l *LayananSoal) DenganGambar(p *gambar.Penyimpan) *LayananSoal {
	out := *l
	out.gambar = p
	return &out
}

func (l *LayananSoal) gambarTanpaRujukan(ctx context.Context, tx *sql.Tx, nama string) (string, error) {
	if l.gambar == nil || !gambar.NamaSah(nama) {
		return "", nil
	}
	var dirujuk bool
	// Berkas dipakai bersama soal ujian dan bank soal (G-114): hapus hanya bila tak dirujuk keduanya.
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM soal WHERE gambar = ?) OR EXISTS(SELECT 1 FROM bank_soal WHERE gambar = ?)`, nama, nama,
	).Scan(&dirujuk); err != nil {
		return "", fmt.Errorf("bank: cek rujukan gambar: %w", err)
	}
	if dirujuk {
		return "", nil
	}
	return nama, nil
}

func (l *LayananSoal) hapusGambarSesudahCommit(ctx context.Context, nama string) {
	if nama != "" {
		if err := l.gambar.Hapus(nama); err != nil {
			slog.ErrorContext(ctx, "hapus gambar setelah commit", "gambar", nama, "err", err)
		}
	}
}

type masukanTervalidasi struct {
	pertanyaan string
	arahTeks   string
	bobot      int
	opsiDB     sql.NullString
	kunciDB    sql.NullString
	opsiBytes  json.RawMessage
	kunciBytes json.RawMessage
}

func compactJSON(raw json.RawMessage) (sql.NullString, json.RawMessage, error) {
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil {
		return sql.NullString{}, nil, err
	}
	s := buf.String()
	return sql.NullString{String: s, Valid: true}, json.RawMessage(s), nil
}

func validasiMasukanSoal(m MasukanSoal) (masukanTervalidasi, error) {
	if m.Gambar != "" && (!gambar.NamaSah(m.Gambar) || m.HapusGambar) {
		return masukanTervalidasi{}, fmt.Errorf("%w: gambar tidak sah", ErrInputSoal)
	}
	pertanyaan := strings.TrimSpace(m.Pertanyaan)
	if n := utf8.RuneCountInString(pertanyaan); n < 1 || n > MaksRunePertanyaan {
		return masukanTervalidasi{}, fmt.Errorf("%w: pertanyaan harus 1..%d karakter", ErrInputSoal, MaksRunePertanyaan)
	}
	arah := m.ArahTeks
	if arah == "" {
		arah = "ltr"
	} else if arah != "ltr" && arah != "rtl" {
		return masukanTervalidasi{}, fmt.Errorf("%w: arah teks harus ltr atau rtl", ErrInputSoal)
	}
	bobot := m.BobotSeratus
	if bobot == 0 {
		bobot = BawaanBobotSeratus
	} else if bobot < 1 || bobot > MaksBobotSeratus {
		return masukanTervalidasi{}, fmt.Errorf("%w: bobot harus 1..%d", ErrInputSoal, MaksBobotSeratus)
	}

	if err := Validasi(m.Tipe, m.Opsi, m.Kunci); err != nil {
		return masukanTervalidasi{}, fmt.Errorf("%w: %w", ErrInputSoal, err)
	}

	out := masukanTervalidasi{
		pertanyaan: pertanyaan,
		arahTeks:   arah,
		bobot:      bobot,
	}
	if !m.Tipe.EssayDinilaiGuru() {
		var err error
		out.opsiDB, out.opsiBytes, err = compactJSON(m.Opsi)
		if err != nil {
			return masukanTervalidasi{}, fmt.Errorf("%w: %w", ErrInputSoal, err)
		}
		out.kunciDB, out.kunciBytes, err = compactJSON(m.Kunci)
		if err != nil {
			return masukanTervalidasi{}, fmt.Errorf("%w: %w", ErrInputSoal, err)
		}
	}
	return out, nil
}

func formatBobot(bobot int) string {
	return fmt.Sprintf("%d.%02d", bobot/100, bobot%100)
}

// kunciUjianDanCekBerjalan mengunci baris ujian lalu menolak perubahan soal bila ujian sedang
// berjalan, atau (khusus guru, G-144) bila soal sudah diajukan/lolos atau tenggat sudah lewat.
func kunciUjianDanCekBerjalan(ctx context.Context, tx *sql.Tx, p auth.Pelaku, ujianID uint64) error {
	var status string
	var tenggatLewat bool
	err := tx.QueryRowContext(ctx,
		`SELECT status_soal, COALESCE(tenggat_soal <= NOW(), FALSE) FROM ujian WHERE id = ? FOR UPDATE`, ujianID,
	).Scan(&status, &tenggatLewat)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrSoalTidakAda
	}
	if err != nil {
		return fmt.Errorf("bank: kunci ujian: %w", err)
	}

	var berjalan bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM sesi_ujian WHERE ujian_id = ? AND status IN ('sedang_ujian', 'keluar_paksa'))`,
		ujianID,
	).Scan(&berjalan); err != nil {
		return fmt.Errorf("bank: cek sesi berjalan: %w", err)
	}
	if berjalan {
		return ErrSoalTerkunci
	}
	if p.Peran == auth.PeranAdmin {
		return nil
	}
	switch {
	case status == "diajukan":
		return ErrSoalDiajukan
	case status == "lolos":
		return ErrSoalLolos
	case tenggatLewat:
		return ErrTenggatSoal
	}
	return nil
}

func (l *LayananSoal) hitungUlangJikaPerlu(ctx context.Context, tx *sql.Tx, ujianID uint64) error {
	var adaSelesai bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM sesi_ujian WHERE ujian_id = ? AND status = 'selesai')`,
		ujianID,
	).Scan(&adaSelesai); err != nil {
		return fmt.Errorf("bank: cek sesi selesai untuk hitung ulang: %w", err)
	}
	if !adaSelesai {
		return nil
	}
	if l.hitungUlang == nil {
		return fmt.Errorf("bank: hitung ulang nilai ujian: %w", ErrPenghitungTidakAda)
	}
	if err := l.hitungUlang(ctx, tx, ujianID); err != nil {
		return fmt.Errorf("bank: hitung ulang nilai ujian: %w", err)
	}
	return nil
}

func catatSoal(ctx context.Context, tx *sql.Tx, pelakuID uint64, aksi audit.Aksi, objekID uint64, detail map[string]any) error {
	if err := audit.Catat(ctx, tx, audit.Entri{
		PenggunaID: int64(pelakuID),
		Aksi:       aksi,
		Objek:      objekSoal,
		ObjekID:    int64(objekID),
		Detail:     detail,
	}); err != nil {
		return fmt.Errorf("bank: catat audit %s: %w", aksi, err)
	}
	return nil
}

func (l *LayananSoal) ujianDariSoal(ctx context.Context, soalID uint64) (uint64, error) {
	var ujianID uint64
	err := l.conn.QueryRowContext(ctx, `SELECT ujian_id FROM soal WHERE id = ?`, soalID).Scan(&ujianID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrSoalTidakAda
	}
	if err != nil {
		return 0, fmt.Errorf("bank: cari ujian soal: %w", err)
	}
	return ujianID, nil
}

// Buat menambah soal di urutan terakhir ujian setelah memastikan ujian tidak sedang berjalan.
func (l *LayananSoal) Buat(ctx context.Context, p auth.Pelaku, ujianID uint64, m MasukanSoal) (Soal, error) {
	v, err := validasiMasukanSoal(m)
	if err != nil {
		return Soal{}, err
	}
	if err := l.akses.BolehKelolaUjian(ctx, p, ujianID); err != nil {
		return Soal{}, err
	}

	l.muGambar.Lock()
	defer l.muGambar.Unlock()
	var dibuat Soal
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		if err := kunciUjianDanCekBerjalan(ctx, tx, p, ujianID); err != nil {
			return err
		}

		var jumlah, maksUrutan int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*), COALESCE(MAX(urutan), 0) FROM soal WHERE ujian_id = ?`,
			ujianID,
		).Scan(&jumlah, &maksUrutan); err != nil {
			return fmt.Errorf("bank: hitung soal ujian: %w", err)
		}
		if jumlah >= MaksSoalPerUjian {
			return fmt.Errorf("%w: maksimal %d soal per ujian", ErrInputSoal, MaksSoalPerUjian)
		}

		urutan := maksUrutan + 1
		if l.bobotMapel {
			if v.bobot, err = bobotMapelUntuk(ctx, tx, ujianID, m.Tipe); err != nil {
				return err
			}
		}
		res, err := tx.ExecContext(ctx,
			`INSERT INTO soal (ujian_id, urutan, tipe, pertanyaan, arah_teks, gambar, opsi, kunci, bobot)
			 VALUES (?, ?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?)`,
			ujianID, urutan, string(m.Tipe), v.pertanyaan, v.arahTeks, m.Gambar, v.opsiDB, v.kunciDB, formatBobot(v.bobot),
		)
		if err != nil {
			return fmt.Errorf("bank: simpan soal: %w", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("bank: id soal baru: %w", err)
		}

		dibuat = Soal{
			ID:           uint64(id),
			UjianID:      ujianID,
			Urutan:       urutan,
			Tipe:         m.Tipe,
			Pertanyaan:   v.pertanyaan,
			ArahTeks:     v.arahTeks,
			Gambar:       m.Gambar,
			Opsi:         v.opsiBytes,
			Kunci:        v.kunciBytes,
			BobotSeratus: v.bobot,
		}
		if err := catatSoal(ctx, tx, p.ID, audit.AksiSoalBuat, dibuat.ID, map[string]any{
			"ujian_id": ujianID,
			"tipe":     string(m.Tipe),
			"urutan":   urutan,
		}); err != nil {
			return err
		}
		return l.hitungUlangJikaPerlu(ctx, tx, ujianID)
	})
	if err != nil {
		return Soal{}, err
	}
	return dibuat, nil
}

// Ubah mengganti isi soal (urutan tetap) bila ujian tidak sedang berjalan.
func (l *LayananSoal) Ubah(ctx context.Context, p auth.Pelaku, soalID uint64, m MasukanSoal) (Soal, error) {
	v, err := validasiMasukanSoal(m)
	if err != nil {
		return Soal{}, err
	}
	ujianID, err := l.ujianDariSoal(ctx, soalID)
	if err != nil {
		return Soal{}, err
	}
	if err := l.akses.BolehKelolaUjian(ctx, p, ujianID); err != nil {
		return Soal{}, err
	}

	l.muGambar.Lock()
	defer l.muGambar.Unlock()
	var berkasDihapus string
	var hasil Soal
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		if err := kunciUjianDanCekBerjalan(ctx, tx, p, ujianID); err != nil {
			return err
		}

		var urutan, bobotLama int
		var gambarLama string
		err := tx.QueryRowContext(ctx,
			`SELECT urutan, COALESCE(gambar, ''), CAST(ROUND(bobot * 100) AS UNSIGNED) FROM soal WHERE id = ? AND ujian_id = ? FOR UPDATE`,
			soalID, ujianID,
		).Scan(&urutan, &gambarLama, &bobotLama)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrSoalTidakAda
		}
		if err != nil {
			return fmt.Errorf("bank: kunci soal untuk ubah: %w", err)
		}

		if l.bobotMapel {
			// Guru tidak mengisi bobot; ujian belum berjalan diselaraskan ulang di bawah.
			v.bobot = bobotLama
		}
		gambarBaru := gambarLama
		if m.Gambar != "" || m.HapusGambar {
			gambarBaru = m.Gambar
		}

		if _, err := tx.ExecContext(ctx,
			`UPDATE soal SET tipe = ?, pertanyaan = ?, arah_teks = ?, gambar = NULLIF(?, ''), opsi = ?, kunci = ?, bobot = ? WHERE id = ?`,
			string(m.Tipe), v.pertanyaan, v.arahTeks, gambarBaru, v.opsiDB, v.kunciDB, formatBobot(v.bobot), soalID,
		); err != nil {
			return fmt.Errorf("bank: ubah soal: %w", err)
		}

		hasil = Soal{
			ID:           soalID,
			UjianID:      ujianID,
			Urutan:       urutan,
			Tipe:         m.Tipe,
			Pertanyaan:   v.pertanyaan,
			ArahTeks:     v.arahTeks,
			Gambar:       gambarBaru,
			Opsi:         v.opsiBytes,
			Kunci:        v.kunciBytes,
			BobotSeratus: v.bobot,
		}
		if err := catatSoal(ctx, tx, p.ID, audit.AksiSoalUbah, soalID, map[string]any{
			"tipe": string(m.Tipe),
		}); err != nil {
			return err
		}
		if gambarLama != gambarBaru {
			berkasDihapus, err = l.gambarTanpaRujukan(ctx, tx, gambarLama)
			if err != nil {
				return err
			}
		}
		if err := l.selaraskanBobotUjian(ctx, tx, ujianID); err != nil {
			return err
		}
		return l.hitungUlangJikaPerlu(ctx, tx, ujianID)
	})
	if err != nil {
		return Soal{}, err
	}
	l.hapusGambarSesudahCommit(ctx, berkasDihapus)
	return hasil, nil
}

// Hapus menghapus soal dan merapatkan urutan soal sesudahnya dalam satu transaksi.
func (l *LayananSoal) Hapus(ctx context.Context, p auth.Pelaku, soalID uint64) error {
	ujianID, err := l.ujianDariSoal(ctx, soalID)
	if err != nil {
		return err
	}
	if err := l.akses.BolehKelolaUjian(ctx, p, ujianID); err != nil {
		return err
	}

	l.muGambar.Lock()
	defer l.muGambar.Unlock()
	var berkasDihapus string
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		if err := kunciUjianDanCekBerjalan(ctx, tx, p, ujianID); err != nil {
			return err
		}

		var urutan int
		var tipe, nama string
		err := tx.QueryRowContext(ctx,
			`SELECT urutan, tipe, COALESCE(gambar, '') FROM soal WHERE id = ? AND ujian_id = ? FOR UPDATE`,
			soalID, ujianID,
		).Scan(&urutan, &tipe, &nama)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrSoalTidakAda
		}
		if err != nil {
			return fmt.Errorf("bank: kunci soal untuk hapus: %w", err)
		}

		if _, err := tx.ExecContext(ctx, `DELETE FROM soal WHERE id = ?`, soalID); err != nil {
			return fmt.Errorf("bank: hapus soal: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE soal SET urutan = urutan - 1 WHERE ujian_id = ? AND urutan > ?`,
			ujianID, urutan,
		); err != nil {
			return fmt.Errorf("bank: rapatkan urutan soal: %w", err)
		}

		if err := catatSoal(ctx, tx, p.ID, audit.AksiSoalHapus, soalID, map[string]any{
			"ujian_id": ujianID,
			"tipe":     tipe,
		}); err != nil {
			return err
		}
		berkasDihapus, err = l.gambarTanpaRujukan(ctx, tx, nama)
		if err != nil {
			return err
		}
		return l.hitungUlangJikaPerlu(ctx, tx, ujianID)
	})
	if err != nil {
		return err
	}
	l.hapusGambarSesudahCommit(ctx, berkasDihapus)
	return nil
}

// AturUrutan menetapkan urutan baru untuk seluruh soal pada ujian; urutanID harus permutasi tepat.
func (l *LayananSoal) AturUrutan(ctx context.Context, p auth.Pelaku, ujianID uint64, urutanID []uint64) error {
	seenInput := make(map[uint64]bool, len(urutanID))
	for _, id := range urutanID {
		if seenInput[id] {
			return fmt.Errorf("%w: id soal duplikat dalam urutan", ErrInputSoal)
		}
		seenInput[id] = true
	}

	if err := l.akses.BolehKelolaUjian(ctx, p, ujianID); err != nil {
		return err
	}

	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		if err := kunciUjianDanCekBerjalan(ctx, tx, p, ujianID); err != nil {
			return err
		}

		rows, err := tx.QueryContext(ctx, `SELECT id FROM soal WHERE ujian_id = ? FOR UPDATE`, ujianID)
		if err != nil {
			return fmt.Errorf("bank: baca id soal: %w", err)
		}
		ada := map[uint64]bool{}
		for rows.Next() {
			var id uint64
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return fmt.Errorf("bank: pindai id soal: %w", err)
			}
			ada[id] = true
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return fmt.Errorf("bank: iterasi id soal: %w", err)
		}
		rows.Close()

		if len(urutanID) != len(ada) {
			return fmt.Errorf("%w: jumlah soal tidak cocok dengan ujian", ErrInputSoal)
		}
		for _, id := range urutanID {
			if !ada[id] {
				return fmt.Errorf("%w: soal %d bukan milik ujian ini", ErrInputSoal, id)
			}
		}

		for i, id := range urutanID {
			if _, err := tx.ExecContext(ctx,
				`UPDATE soal SET urutan = ? WHERE id = ? AND ujian_id = ?`,
				i+1, id, ujianID,
			); err != nil {
				return fmt.Errorf("bank: ubah urutan soal: %w", err)
			}
		}

		return catatSoal(ctx, tx, p.ID, audit.AksiSoalAturUrutan, ujianID, map[string]any{
			"jumlah": len(urutanID),
		})
	})
}

// Daftar mengembalikan seluruh soal ujian (termasuk kunci dan bobot) untuk staf berwenang, urut urutan.
func (l *LayananSoal) Daftar(ctx context.Context, p auth.Pelaku, ujianID uint64) ([]Soal, error) {
	if err := l.akses.BolehKelolaUjian(ctx, p, ujianID); err != nil {
		return nil, err
	}

	rows, err := l.conn.QueryContext(ctx,
		`SELECT id, ujian_id, urutan, tipe, pertanyaan, arah_teks, COALESCE(gambar, ''), opsi, kunci, CAST(bobot*100 AS UNSIGNED)
		 FROM soal
		 WHERE ujian_id = ?
		 ORDER BY urutan ASC, id ASC`,
		ujianID,
	)
	if err != nil {
		return nil, fmt.Errorf("bank: daftar soal: %w", err)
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
			return nil, fmt.Errorf("bank: baca soal: %w", err)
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
		return nil, fmt.Errorf("bank: iterasi soal: %w", err)
	}
	return out, nil
}
