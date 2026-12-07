package master

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"sync"

	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/db"
)

// sebelumTxImpor hanya untuk menguji balapan NIS di tes paket internal.
var sebelumTxImpor func()

var urutanKolomGalat = map[string]int{
	"nis":   1,
	"nama":  2,
	"kelas": 3,
	"pin":   4,
}

type infoKelasImpor struct {
	id   uint64
	nama string
}

// PratinjauImpor memvalidasi baris impor tanpa menulis ke database (maksimal 2 query).
func (l *Layanan) PratinjauImpor(ctx context.Context, baris []BarisImpor) (HasilImpor, error) {
	if len(baris) > MaksBarisImpor {
		return HasilImpor{}, fmt.Errorf("%w: jumlah baris melebihi batas %d", ErrFileImpor, MaksBarisImpor)
	}
	if len(baris) == 0 {
		return HasilImpor{}, nil
	}

	petaKelas, err := l.muatPetaKelasImpor(ctx)
	if err != nil {
		return HasilImpor{}, err
	}

	var hasil HasilImpor
	kandidat := make([]SiswaImpor, 0, len(baris))
	barisGagal := make(map[int]bool)
	pertamaNIS := make(map[string]int, len(baris))
	daftarNIS := make([]string, 0, len(baris))

	for idx, b := range baris {
		adaGalat := false

		nis, _, errNIS := normalisasiSiswa(MasukanSiswa{NIS: b.NIS, Nama: "x", KelasID: 1})
		if errNIS != nil {
			hasil.Galat = append(hasil.Galat, GalatBaris{
				Baris: b.Baris,
				Kolom: "nis",
				Pesan: "NIS harus 1..32 karakter A-Z, 0-9, ., /, atau -",
			})
			adaGalat = true
		} else if barisPertama, duplikat := pertamaNIS[nis]; duplikat {
			hasil.Galat = append(hasil.Galat, GalatBaris{
				Baris: b.Baris,
				Kolom: "nis",
				Pesan: fmt.Sprintf("NIS duplikat dengan baris %d", barisPertama),
			})
			adaGalat = true
		} else {
			pertamaNIS[nis] = b.Baris
			daftarNIS = append(daftarNIS, nis)
		}

		_, nama, errNama := normalisasiSiswa(MasukanSiswa{NIS: "1", Nama: b.Nama, KelasID: 1})
		if errNama != nil {
			hasil.Galat = append(hasil.Galat, GalatBaris{
				Baris: b.Baris,
				Kolom: "nama",
				Pesan: fmt.Sprintf("nama siswa harus 1..%d karakter", MaksRuneNamaSiswa),
			})
			adaGalat = true
		}

		kunciKelas := strings.ToLower(strings.TrimSpace(b.Kelas))
		kelas, adaKelas := petaKelas[kunciKelas]
		if !adaKelas {
			hasil.Galat = append(hasil.Galat, GalatBaris{
				Baris: b.Baris,
				Kolom: "kelas",
				Pesan: "kelas tidak ditemukan",
			})
			adaGalat = true
		}

		pin := strings.TrimSpace(b.PIN)
		if pin != "" && !polaPIN.MatchString(pin) {
			hasil.Galat = append(hasil.Galat, GalatBaris{
				Baris: b.Baris,
				Kolom: "pin",
				Pesan: "PIN harus 6 digit angka",
			})
			adaGalat = true
		}

		if adaGalat {
			barisGagal[idx] = true
			continue
		}
		kandidat = append(kandidat, SiswaImpor{
			Baris:     b.Baris,
			NIS:       nis,
			Nama:      nama,
			KelasID:   kelas.id,
			NamaKelas: kelas.nama,
			PIN:       pin,
		})
	}

	nisAdaDB, err := l.cekNISAdaDiDB(ctx, daftarNIS)
	if err != nil {
		return HasilImpor{}, err
	}

	for _, s := range kandidat {
		if nisAdaDB[s.NIS] {
			hasil.Galat = append(hasil.Galat, GalatBaris{
				Baris: s.Baris,
				Kolom: "nis",
				Pesan: "NIS sudah terdaftar",
			})
			continue
		}
		hasil.Valid = append(hasil.Valid, s)
	}
	_ = barisGagal

	sort.Slice(hasil.Galat, func(i, j int) bool {
		if hasil.Galat[i].Baris != hasil.Galat[j].Baris {
			return hasil.Galat[i].Baris < hasil.Galat[j].Baris
		}
		return urutanKolomGalat[hasil.Galat[i].Kolom] < urutanKolomGalat[hasil.Galat[j].Kolom]
	})

	return hasil, nil
}

func (l *Layanan) muatPetaKelasImpor(ctx context.Context) (map[string]infoKelasImpor, error) {
	rows, err := l.conn.QueryContext(ctx, `SELECT id, nama FROM kelas`)
	if err != nil {
		return nil, fmt.Errorf("master: muat kelas impor: %w", err)
	}
	defer rows.Close()

	peta := make(map[string]infoKelasImpor)
	for rows.Next() {
		var id uint64
		var nama string
		if err := rows.Scan(&id, &nama); err != nil {
			return nil, fmt.Errorf("master: scan kelas impor: %w", err)
		}
		peta[strings.ToLower(strings.TrimSpace(nama))] = infoKelasImpor{id: id, nama: nama}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("master: iterasi kelas impor: %w", err)
	}
	return peta, nil
}

func (l *Layanan) cekNISAdaDiDB(ctx context.Context, daftarNIS []string) (map[string]bool, error) {
	ada := make(map[string]bool)
	if len(daftarNIS) == 0 {
		return ada, nil
	}

	var sb strings.Builder
	args := make([]any, len(daftarNIS))
	sb.WriteString(`SELECT nis FROM siswa WHERE nis IN (`)
	for i, nis := range daftarNIS {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteByte('?')
		args[i] = nis
	}
	sb.WriteByte(')')

	rows, err := l.conn.QueryContext(ctx, sb.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("master: cek NIS impor: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var nis string
		if err := rows.Scan(&nis); err != nil {
			return nil, fmt.Errorf("master: scan NIS impor: %w", err)
		}
		ada[nis] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("master: iterasi NIS impor: %w", err)
	}
	return ada, nil
}

// SimpanImpor memvalidasi, membangkitkan/menghash PIN sebelum transaksi, lalu menyimpan
// seluruh siswa dan satu baris audit secara atomik.
func (l *Layanan) SimpanImpor(ctx context.Context, pelakuID uint64, baris []BarisImpor, f FormatImpor) ([]SiswaTerimpor, HasilImpor, error) {
	hasil, err := l.PratinjauImpor(ctx, baris)
	if err != nil {
		return nil, hasil, err
	}
	if len(hasil.Galat) > 0 {
		return nil, hasil, ErrImporBerGalat
	}
	if len(hasil.Valid) == 0 {
		return nil, hasil, nil
	}

	pinMentah := make([]string, len(hasil.Valid))
	for i, s := range hasil.Valid {
		pin := s.PIN
		if pin == "" {
			pin, err = bangkitkanPIN()
			if err != nil {
				return nil, hasil, err
			}
		}
		pinMentah[i] = pin
	}

	hashes, err := hashPINParalel(ctx, pinMentah)
	if err != nil {
		return nil, hasil, err
	}

	if sebelumTxImpor != nil {
		sebelumTxImpor()
	}

	idByNIS := make(map[string]uint64, len(hasil.Valid))
	if err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		const maksBatch = 500
		for awal := 0; awal < len(hasil.Valid); awal += maksBatch {
			akhir := awal + maksBatch
			if akhir > len(hasil.Valid) {
				akhir = len(hasil.Valid)
			}
			if err := sisipBatchSiswa(ctx, tx, hasil.Valid[awal:akhir], hashes[awal:akhir]); err != nil {
				return err
			}
		}

		if err := muatIDSiswaTx(ctx, tx, hasil.Valid, idByNIS); err != nil {
			return err
		}

		if err := audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(pelakuID),
			Aksi:       audit.AksiSiswaImpor,
			Objek:      objekSiswa,
			Detail: map[string]any{
				"jumlah": len(hasil.Valid),
				"format": string(f),
			},
		}); err != nil {
			return fmt.Errorf("master: catat audit impor siswa: %w", err)
		}
		return nil
	}); err != nil {
		return nil, hasil, err
	}

	terimpor := make([]SiswaTerimpor, len(hasil.Valid))
	for i, s := range hasil.Valid {
		terimpor[i] = SiswaTerimpor{
			ID:        idByNIS[s.NIS],
			NIS:       s.NIS,
			Nama:      s.Nama,
			NamaKelas: s.NamaKelas,
			PIN:       pinMentah[i],
		}
	}
	return terimpor, hasil, nil
}

func hashPINParalel(ctx context.Context, pin []string) ([]string, error) {
	hashes := make([]string, len(pin))
	ch := make(chan int)
	var wg sync.WaitGroup
	var onceErr sync.Once
	var firstErr error

	pekerja := PekerjaHashImpor
	if len(pin) < pekerja {
		pekerja = len(pin)
	}
	wg.Add(pekerja)
	for p := 0; p < pekerja; p++ {
		go func() {
			defer wg.Done()
			for idx := range ch {
				if ctx.Err() != nil {
					onceErr.Do(func() { firstErr = ctx.Err() })
					continue
				}
				h, err := auth.Hash(pin[idx])
				if err != nil {
					onceErr.Do(func() { firstErr = fmt.Errorf("master: hash PIN impor: %w", err) })
					continue
				}
				hashes[idx] = h
			}
		}()
	}

kirim:
	for i := range pin {
		select {
		case <-ctx.Done():
			onceErr.Do(func() { firstErr = ctx.Err() })
			break kirim
		case ch <- i:
		}
	}
	close(ch)
	wg.Wait()

	if firstErr != nil {
		return nil, firstErr
	}
	return hashes, nil
}

func sisipBatchSiswa(ctx context.Context, tx *sql.Tx, batch []SiswaImpor, hashes []string) error {
	var sb strings.Builder
	args := make([]any, 0, len(batch)*4)
	sb.WriteString(`INSERT INTO siswa (nis, nama, kelas_id, pin_hash) VALUES `)
	for i, s := range batch {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(`(?,?,?,?)`)
		args = append(args, s.NIS, s.Nama, s.KelasID, hashes[i])
	}
	if _, err := tx.ExecContext(ctx, sb.String(), args...); err != nil {
		switch nomorMySQL(err) {
		case kodeDuplikat:
			return ErrNISDipakai
		case kodeFKTidakAda:
			return ErrInputSiswa
		default:
			return fmt.Errorf("master: simpan impor siswa: %w", err)
		}
	}
	return nil
}

func muatIDSiswaTx(ctx context.Context, tx *sql.Tx, valid []SiswaImpor, out map[string]uint64) error {
	var sb strings.Builder
	args := make([]any, len(valid))
	sb.WriteString(`SELECT id, nis FROM siswa WHERE nis IN (`)
	for i, s := range valid {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteByte('?')
		args[i] = s.NIS
	}
	sb.WriteByte(')')

	rows, err := tx.QueryContext(ctx, sb.String(), args...)
	if err != nil {
		return fmt.Errorf("master: ambil ID siswa impor: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id uint64
		var nis string
		if err := rows.Scan(&id, &nis); err != nil {
			return fmt.Errorf("master: scan ID siswa impor: %w", err)
		}
		out[nis] = id
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("master: iterasi ID siswa impor: %w", err)
	}
	return nil
}
