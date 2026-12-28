package sesi

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"time"

	"cbt-go/internal/audit"
	"cbt-go/internal/db"
	"cbt-go/internal/galat"
)

// PIN keluar APK ujian (EB-02, G-124). Satu PIN untuk sekolah, disimpan di tabel
// pengaturan apa adanya (seperti token ujian dan PIN mapel) agar pengawas dapat melihatnya
// di monitor. Keluar dengan PIN mengunci sesi (keluar_paksa): PIN yang bocor tidak memberi
// siswa jalan keluar tanpa pengawas, karena melanjutkan ujian butuh buka kunci.
const (
	KunciPINKeluar   = "pin_keluar_aplikasi"
	PanjangPINKeluar = 6
	// Batas percobaan PIN salah per siswa (di memori proses, pola UJ-06), dipasang apisiswa.
	MaksSalahPINKeluar = 5
	JedaSalahPINKeluar = 5 * time.Minute
)

var ErrPINKeluarSalah = fmt.Errorf("sesi: PIN keluar salah: %w", galat.ErrTerlarang) // 403

// PINKeluar mengembalikan PIN keluar sekolah, membuatnya acak bila belum ada.
func (l *LayananDB) PINKeluar(ctx context.Context) (string, error) {
	baru, err := pinAcak()
	if err != nil {
		return "", err
	}
	if _, err := l.conn.ExecContext(ctx, `INSERT IGNORE INTO pengaturan (kunci, nilai) VALUES (?, ?)`, KunciPINKeluar, baru); err != nil {
		return "", fmt.Errorf("sesi: buat PIN keluar: %w", err)
	}
	var pin string
	if err := l.conn.QueryRowContext(ctx, `SELECT nilai FROM pengaturan WHERE kunci = ?`, KunciPINKeluar).Scan(&pin); err != nil {
		return "", fmt.Errorf("sesi: baca PIN keluar: %w", err)
	}
	return pin, nil
}

// KeluarAplikasi memverifikasi PIN keluar untuk sesi milik siswa ini lalu mengunci sesi
// (sedang_ujian -> keluar_paksa) dan mencatat log_aktivitas, tanpa baris pelanggaran.
// Urutan: pemilik, perangkat, PIN (waktu-konstan), lalu status; PIN benar pada sesi yang
// tidak sedang_ujian -> ErrSesiTidakAktif tanpa perubahan.
func (l *LayananDB) KeluarAplikasi(ctx context.Context, p Perangkat, sesiID uint64, pin string) error {
	if sesiID == 0 || p.DeviceHash == "" {
		return ErrInputTidakSah
	}
	err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		var siswaID, ujianID uint64
		var status Status
		var device sql.NullString
		err := tx.QueryRowContext(ctx, `SELECT siswa_id,ujian_id,status,device_token FROM sesi_ujian WHERE id=? FOR UPDATE`, sesiID).Scan(&siswaID, &ujianID, &status, &device)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && siswaID != p.SiswaID) {
			return ErrSesiTidakAda
		}
		if err != nil {
			return err
		}
		if !device.Valid || device.String != p.DeviceHash {
			return ErrTokenLama
		}
		var benar string
		err = tx.QueryRowContext(ctx, `SELECT nilai FROM pengaturan WHERE kunci = ?`, KunciPINKeluar).Scan(&benar)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrPINKeluarSalah
		}
		if err != nil {
			return err
		}
		if len(pin) != PanjangPINKeluar || subtle.ConstantTimeCompare([]byte(pin), []byte(benar)) != 1 {
			return ErrPINKeluarSalah
		}
		// Status sesudah PIN: siswa yang sudah terkunci tetap butuh PIN untuk keluar (klien
		// melepas kunci APK pada sesi_tidak_aktif).
		if status != StatusSedangUjian || !TransisiSah(status, StatusKeluarPaksa) {
			return ErrSesiTidakAktif
		}
		r, err := tx.ExecContext(ctx, "UPDATE sesi_ujian SET status=? WHERE id=? AND status=?", StatusKeluarPaksa, sesiID, StatusSedangUjian)
		if err != nil {
			return err
		}
		if n, err := r.RowsAffected(); err != nil || n != 1 {
			if err != nil {
				return err
			}
			return ErrSesiTidakAktif
		}
		return audit.Catat(ctx, tx, audit.Entri{Aksi: audit.AksiSesiKeluarAplikasi, Objek: "sesi", ObjekID: int64(sesiID), Detail: map[string]any{"ujian_id": ujianID}})
	})
	if err != nil {
		return fmt.Errorf("sesi: keluar aplikasi: %w", err)
	}
	return nil
}

func pinAcak() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", fmt.Errorf("sesi: acak PIN keluar: %w", err)
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}
