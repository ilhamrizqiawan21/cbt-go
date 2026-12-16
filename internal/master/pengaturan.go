package master

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"unicode/utf8"

	"cbt-go/internal/audit"
	"cbt-go/internal/db"
)

const objekPengaturan = "pengaturan"

// AmbilPengaturan membaca identitas dan warna dasar sekolah dengan satu query.
// Kunci yang belum ada memakai nilai bawaan; tidak ada yang ditulis.
func (l *Layanan) AmbilPengaturan(ctx context.Context) (Pengaturan, error) {
	p := Pengaturan{NamaSekolah: NamaSekolahBawaan, WarnaDasar: WarnaDasarBawaan}
	rows, err := l.conn.QueryContext(ctx,
		`SELECT kunci, nilai FROM pengaturan WHERE kunci IN (?, ?, ?)`, KunciNamaSekolah, KunciKopLaporan, KunciWarnaDasar)
	if err != nil {
		return Pengaturan{}, fmt.Errorf("master: ambil pengaturan: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var kunci, nilai string
		if err := rows.Scan(&kunci, &nilai); err != nil {
			return Pengaturan{}, fmt.Errorf("master: baca pengaturan: %w", err)
		}
		switch kunci {
		case KunciNamaSekolah:
			p.NamaSekolah = nilai
		case KunciKopLaporan:
			p.KopLaporan = nilai
		case KunciWarnaDasar:
			if WarnaDasarSah(nilai) {
				p.WarnaDasar = nilai
			}
		}
	}
	if err := rows.Err(); err != nil {
		return Pengaturan{}, fmt.Errorf("master: ambil pengaturan: %w", err)
	}
	return p, nil
}

// WarnaDasarSah menerima hanya warna yang ada di DaftarWarnaDasar.
func WarnaDasarSah(warna string) bool {
	for _, w := range DaftarWarnaDasar {
		if w == warna {
			return true
		}
	}
	return false
}

// NormalisasiPengaturan merapikan dan memvalidasi masukan pengaturan. Dipakai domain dan
// handler agar keduanya menerapkan aturan yang sama.
func NormalisasiPengaturan(p Pengaturan) (Pengaturan, error) {
	nama := strings.TrimSpace(p.NamaSekolah)
	kop := strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(strings.TrimSpace(p.KopLaporan))
	if n := utf8.RuneCountInString(nama); n < 1 || n > MaksRuneNamaSekolah {
		return Pengaturan{}, fmt.Errorf("%w: nama sekolah harus 1..%d karakter", ErrInputPengaturan, MaksRuneNamaSekolah)
	}
	if utf8.RuneCountInString(kop) > MaksRuneKopLaporan {
		return Pengaturan{}, fmt.Errorf("%w: kop laporan maksimal %d karakter", ErrInputPengaturan, MaksRuneKopLaporan)
	}
	if p.WarnaDasar == "" {
		p.WarnaDasar = WarnaDasarBawaan
	}
	if !WarnaDasarSah(p.WarnaDasar) {
		return Pengaturan{}, fmt.Errorf("%w: warna dasar tidak dikenal", ErrInputPengaturan)
	}
	return Pengaturan{NamaSekolah: nama, KopLaporan: kop, WarnaDasar: p.WarnaDasar}, nil
}

// UbahPengaturan menyimpan pengaturan dan audit dalam satu transaksi.
func (l *Layanan) UbahPengaturan(ctx context.Context, pelakuID uint64, p Pengaturan) (Pengaturan, error) {
	p, err := NormalisasiPengaturan(p)
	if err != nil {
		return Pengaturan{}, err
	}
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO pengaturan (kunci, nilai) VALUES (?, ?), (?, ?), (?, ?)
			 ON DUPLICATE KEY UPDATE nilai = VALUES(nilai)`,
			KunciNamaSekolah, p.NamaSekolah, KunciKopLaporan, p.KopLaporan, KunciWarnaDasar, p.WarnaDasar)
		if err != nil {
			return fmt.Errorf("master: simpan pengaturan: %w", err)
		}
		if err := audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(pelakuID),
			Aksi:       audit.AksiPengaturanUbah,
			Objek:      objekPengaturan,
			Detail: map[string]any{
				"nama_sekolah": p.NamaSekolah,
				"warna_dasar":  p.WarnaDasar,
				"panjang_kop":  utf8.RuneCountInString(p.KopLaporan),
			},
		}); err != nil {
			return fmt.Errorf("master: catat audit %s: %w", audit.AksiPengaturanUbah, err)
		}
		return nil
	})
	if err != nil {
		return Pengaturan{}, err
	}
	return p, nil
}
