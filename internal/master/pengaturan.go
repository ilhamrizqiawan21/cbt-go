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

// AmbilPengaturan membaca identitas, profil, dan warna dasar sekolah dengan satu query.
// Kunci yang belum ada memakai nilai bawaan; tidak ada yang ditulis.
func (l *Layanan) AmbilPengaturan(ctx context.Context) (Pengaturan, error) {
	p := Pengaturan{NamaSekolah: NamaSekolahBawaan, WarnaDasar: WarnaDasarBawaan}
	rows, err := l.conn.QueryContext(ctx,
		`SELECT kunci, nilai FROM pengaturan WHERE kunci IN (?, ?, ?, ?, ?, ?, ?)`,
		KunciNamaSekolah, KunciKopLaporan, KunciWarnaDasar,
		KunciNPSN, KunciAlamatSekolah, KunciKepalaSekolah, KunciAkreditasi)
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
		case KunciNPSN:
			p.NPSN = nilai
		case KunciAlamatSekolah:
			p.Alamat = nilai
		case KunciKepalaSekolah:
			p.KepalaSekolah = nilai
		case KunciAkreditasi:
			p.Akreditasi = nilai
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
	gantiBaris := strings.NewReplacer("\r\n", "\n", "\r", "\n")
	nama := strings.TrimSpace(p.NamaSekolah)
	kop := gantiBaris.Replace(strings.TrimSpace(p.KopLaporan))
	npsn := strings.TrimSpace(p.NPSN)
	alamat := gantiBaris.Replace(strings.TrimSpace(p.Alamat))
	kepala := strings.TrimSpace(p.KepalaSekolah)
	akreditasi := strings.TrimSpace(p.Akreditasi)
	if n := utf8.RuneCountInString(nama); n < 1 || n > MaksRuneNamaSekolah {
		return Pengaturan{}, fmt.Errorf("%w: nama sekolah harus 1..%d karakter", ErrInputPengaturan, MaksRuneNamaSekolah)
	}
	if utf8.RuneCountInString(kop) > MaksRuneKopLaporan {
		return Pengaturan{}, fmt.Errorf("%w: kop laporan maksimal %d karakter", ErrInputPengaturan, MaksRuneKopLaporan)
	}
	if utf8.RuneCountInString(npsn) > MaksRuneNPSN {
		return Pengaturan{}, fmt.Errorf("%w: NPSN maksimal %d karakter", ErrInputPengaturan, MaksRuneNPSN)
	}
	if utf8.RuneCountInString(alamat) > MaksRuneAlamatSekolah {
		return Pengaturan{}, fmt.Errorf("%w: alamat sekolah maksimal %d karakter", ErrInputPengaturan, MaksRuneAlamatSekolah)
	}
	if utf8.RuneCountInString(kepala) > MaksRuneKepalaSekolah {
		return Pengaturan{}, fmt.Errorf("%w: nama kepala sekolah maksimal %d karakter", ErrInputPengaturan, MaksRuneKepalaSekolah)
	}
	if utf8.RuneCountInString(akreditasi) > MaksRuneAkreditasi {
		return Pengaturan{}, fmt.Errorf("%w: akreditasi maksimal %d karakter", ErrInputPengaturan, MaksRuneAkreditasi)
	}
	if p.WarnaDasar == "" {
		p.WarnaDasar = WarnaDasarBawaan
	}
	if !WarnaDasarSah(p.WarnaDasar) {
		return Pengaturan{}, fmt.Errorf("%w: warna dasar tidak dikenal", ErrInputPengaturan)
	}
	return Pengaturan{
		NamaSekolah:   nama,
		KopLaporan:    kop,
		WarnaDasar:    p.WarnaDasar,
		NPSN:          npsn,
		Alamat:        alamat,
		KepalaSekolah: kepala,
		Akreditasi:    akreditasi,
	}, nil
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
		opsional := []struct {
			kunci string
			nilai string
		}{
			{KunciNPSN, p.NPSN},
			{KunciAlamatSekolah, p.Alamat},
			{KunciKepalaSekolah, p.KepalaSekolah},
			{KunciAkreditasi, p.Akreditasi},
		}
		for _, item := range opsional {
			if item.nilai == "" {
				if _, err := tx.ExecContext(ctx, `DELETE FROM pengaturan WHERE kunci = ?`, item.kunci); err != nil {
					return fmt.Errorf("master: hapus pengaturan %s: %w", item.kunci, err)
				}
				continue
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO pengaturan (kunci, nilai) VALUES (?, ?) ON DUPLICATE KEY UPDATE nilai = VALUES(nilai)`,
				item.kunci, item.nilai); err != nil {
				return fmt.Errorf("master: simpan pengaturan %s: %w", item.kunci, err)
			}
		}
		if err := audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(pelakuID),
			Aksi:       audit.AksiPengaturanUbah,
			Objek:      objekPengaturan,
			Detail: map[string]any{
				"nama_sekolah": p.NamaSekolah,
				"warna_dasar":  p.WarnaDasar,
				"panjang_kop":  utf8.RuneCountInString(p.KopLaporan),
				"ada_npsn":     p.NPSN != "",
				"ada_alamat":   p.Alamat != "",
				"ada_kepala":   p.KepalaSekolah != "",
				"akreditasi":   p.Akreditasi,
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
