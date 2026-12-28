package bank

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/db"
)

// BS-12 dan BS-13: memakai bank di ujian (salinan beku, G-114) dan aksi massal.

// maksPilihanBank membatasi jumlah butir sekali aksi: sama dengan batas soal per ujian.
const maksPilihanBank = MaksSoalPerUjian

func validasiDaftarID(id []uint64, nama string) error {
	if len(id) < 1 || len(id) > maksPilihanBank {
		return fmt.Errorf("%w: jumlah %s harus 1..%d", ErrInputSoal, nama, maksPilihanBank)
	}
	terlihat := make(map[uint64]bool, len(id))
	for _, x := range id {
		if x == 0 || terlihat[x] {
			return fmt.Errorf("%w: daftar id %s tidak sah atau duplikat", ErrInputSoal, nama)
		}
		terlihat[x] = true
	}
	return nil
}

func tandaTanya(n int) string { return strings.TrimSuffix(strings.Repeat("?,", n), ",") }

func argsID(id []uint64) []any {
	a := make([]any, len(id))
	for i, x := range id {
		a[i] = x
	}
	return a
}

// AmbilKeUjian menyalin butir bank terpilih ke akhir ujian tujuan menurut urutan pilihan.
// Butir harus milik pelaku (admin: semua) dan semapel dengan ujian. Soal baru menyimpan
// bank_soal_id sebagai penanda asal; mengubah bank sesudahnya tidak mengubah ujian.
func (l *LayananBank) AmbilKeUjian(ctx context.Context, p auth.Pelaku, ujianID uint64, butirID []uint64) ([]Soal, error) {
	if err := staf(p); err != nil {
		return nil, err
	}
	if ujianID == 0 {
		return nil, fmt.Errorf("%w: ujian tujuan tidak sah", ErrInputSoal)
	}
	if err := validasiDaftarID(butirID, "butir"); err != nil {
		return nil, err
	}
	if err := l.s.akses.BolehKelolaUjian(ctx, p, ujianID); err != nil {
		return nil, err
	}

	l.s.muGambar.Lock()
	defer l.s.muGambar.Unlock()
	var salinan []Soal
	err := db.DalamTx(ctx, l.s.conn, func(tx *sql.Tx) error {
		if err := kunciUjianDanCekBerjalan(ctx, tx, p, ujianID); err != nil {
			return err
		}
		var mapelUjian uint64
		if err := tx.QueryRowContext(ctx, `SELECT mapel_id FROM ujian WHERE id = ?`, ujianID).Scan(&mapelUjian); err != nil {
			return fmt.Errorf("bank: mapel ujian tujuan: %w", err)
		}

		cond, condArgs := syaratLihat(p)
		args := append(argsID(butirID), condArgs...)
		rows, err := tx.QueryContext(ctx,
			`SELECT b.id, b.mapel_id, b.tipe, b.pertanyaan, b.arah_teks, b.gambar, b.opsi, b.kunci, CAST(b.bobot*100 AS UNSIGNED)
			 FROM bank_soal b WHERE b.id IN (`+tandaTanya(len(butirID))+`) AND `+cond+` FOR SHARE`, args...)
		if err != nil {
			return fmt.Errorf("bank: baca butir untuk ujian: %w", err)
		}
		type baris struct {
			soalAsalSalin
			mapel uint64
		}
		peta := make(map[uint64]baris, len(butirID))
		for rows.Next() {
			var id uint64
			var b baris
			if err := rows.Scan(&id, &b.mapel, &b.tipe, &b.pertanyaan, &b.arahTeks, &b.gambar, &b.opsi, &b.kunci, &b.bobotSeratus); err != nil {
				rows.Close()
				return fmt.Errorf("bank: pindai butir untuk ujian: %w", err)
			}
			peta[id] = b
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return fmt.Errorf("bank: iterasi butir untuk ujian: %w", err)
		}
		rows.Close()
		if len(peta) != len(butirID) {
			return ErrButirTidakAda
		}
		for _, id := range butirID {
			if peta[id].mapel != mapelUjian {
				return fmt.Errorf("%w: butir bank harus semapel dengan ujian", ErrInputSoal)
			}
		}

		var jumlah, maxUrutan int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(MAX(urutan), 0) FROM soal WHERE ujian_id = ?`, ujianID).Scan(&jumlah, &maxUrutan); err != nil {
			return fmt.Errorf("bank: hitung soal tujuan: %w", err)
		}
		if jumlah+len(butirID) > MaksSoalPerUjian {
			return fmt.Errorf("%w: jumlah soal ujian melebihi batas %d", ErrInputSoal, MaksSoalPerUjian)
		}

		var sb strings.Builder
		ins := make([]any, 0, len(butirID)*10)
		sb.WriteString(`INSERT INTO soal (ujian_id, urutan, tipe, pertanyaan, arah_teks, gambar, opsi, kunci, bobot, bank_soal_id) VALUES `)
		for i, id := range butirID {
			if i > 0 {
				sb.WriteByte(',')
			}
			b := peta[id]
			sb.WriteString(`(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
			ins = append(ins, ujianID, maxUrutan+i+1, string(b.tipe), b.pertanyaan, b.arahTeks, b.gambar, b.opsi, b.kunci, formatBobot(b.bobotSeratus), id)
		}
		if _, err := tx.ExecContext(ctx, sb.String(), ins...); err != nil {
			return fmt.Errorf("bank: sisip soal dari bank: %w", err)
		}
		salinan, err = ambilSoalBaruSalin(ctx, tx, ujianID, maxUrutan)
		if err != nil {
			return err
		}
		if err := audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(p.ID), Aksi: audit.AksiBankSoalAmbil, Objek: "ujian", ObjekID: int64(ujianID),
			Detail: map[string]any{"jumlah": len(salinan)},
		}); err != nil {
			return fmt.Errorf("bank: catat audit %s: %w", audit.AksiBankSoalAmbil, err)
		}
		if err := l.s.selaraskanBobotUjian(ctx, tx, ujianID); err != nil {
			return err
		}
		return l.s.hitungUlangJikaPerlu(ctx, tx, ujianID)
	})
	if err != nil {
		return nil, err
	}
	return salinan, nil
}

// SimpanDariUjian menyimpan soal ujian terpilih sebagai butir bank milik pelaku (mapel = mapel ujian,
// tanpa tingkat/level/tag). Ujian asal hanya dibaca sehingga boleh sedang berjalan.
// Hasilnya mengikuti urutan pilihan.
func (l *LayananBank) SimpanDariUjian(ctx context.Context, p auth.Pelaku, ujianID uint64, soalID []uint64) ([]ButirBank, error) {
	if err := staf(p); err != nil {
		return nil, err
	}
	if ujianID == 0 {
		return nil, fmt.Errorf("%w: ujian asal tidak sah", ErrInputSoal)
	}
	if err := validasiDaftarID(soalID, "soal"); err != nil {
		return nil, err
	}
	if err := l.s.akses.BolehKelolaUjian(ctx, p, ujianID); err != nil {
		return nil, err
	}

	l.s.muGambar.Lock()
	defer l.s.muGambar.Unlock()
	baru := make([]uint64, 0, len(soalID))
	err := db.DalamTx(ctx, l.s.conn, func(tx *sql.Tx) error {
		var mapelUjian uint64
		if err := tx.QueryRowContext(ctx, `SELECT mapel_id FROM ujian WHERE id = ?`, ujianID).Scan(&mapelUjian); err != nil {
			return fmt.Errorf("bank: mapel ujian asal: %w", err)
		}
		rows, err := tx.QueryContext(ctx,
			`SELECT id, tipe, pertanyaan, arah_teks, gambar, opsi, kunci, CAST(bobot*100 AS UNSIGNED)
			 FROM soal WHERE ujian_id = ? AND id IN (`+tandaTanya(len(soalID))+`)`, append([]any{ujianID}, argsID(soalID)...)...)
		if err != nil {
			return fmt.Errorf("bank: baca soal untuk bank: %w", err)
		}
		peta := make(map[uint64]soalAsalSalin, len(soalID))
		for rows.Next() {
			var id uint64
			var s soalAsalSalin
			if err := rows.Scan(&id, &s.tipe, &s.pertanyaan, &s.arahTeks, &s.gambar, &s.opsi, &s.kunci, &s.bobotSeratus); err != nil {
				rows.Close()
				return fmt.Errorf("bank: pindai soal untuk bank: %w", err)
			}
			peta[id] = s
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return fmt.Errorf("bank: iterasi soal untuk bank: %w", err)
		}
		rows.Close()
		if len(peta) != len(soalID) {
			return fmt.Errorf("%w: soal bukan milik ujian ini", ErrInputSoal)
		}

		var kunci uint64
		if err := tx.QueryRowContext(ctx, `SELECT id FROM pengguna WHERE id = ? FOR UPDATE`, p.ID).Scan(&kunci); err != nil {
			return fmt.Errorf("bank: kunci pemilik: %w", err)
		}
		var punya int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM bank_soal WHERE pemilik_id = ?`, p.ID).Scan(&punya); err != nil {
			return fmt.Errorf("bank: hitung butir pemilik: %w", err)
		}
		if punya+len(soalID) > MaksButirPerPemilik {
			return fmt.Errorf("%w: maksimal %d butir bank per pengguna", ErrInputSoal, MaksButirPerPemilik)
		}
		for _, id := range soalID {
			s := peta[id]
			res, err := tx.ExecContext(ctx,
				`INSERT INTO bank_soal (pemilik_id, mapel_id, tipe, pertanyaan, arah_teks, gambar, opsi, kunci, bobot) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				p.ID, mapelUjian, string(s.tipe), s.pertanyaan, s.arahTeks, s.gambar, s.opsi, s.kunci, formatBobot(s.bobotSeratus))
			if err != nil {
				return fmt.Errorf("bank: simpan soal ke bank: %w", err)
			}
			bid, err := res.LastInsertId()
			if err != nil {
				return fmt.Errorf("bank: id butir baru: %w", err)
			}
			baru = append(baru, uint64(bid))
		}
		if err := audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(p.ID), Aksi: audit.AksiBankSoalSimpan, Objek: "ujian", ObjekID: int64(ujianID),
			Detail: map[string]any{"jumlah": len(baru)},
		}); err != nil {
			return fmt.Errorf("bank: catat audit %s: %w", audit.AksiBankSoalSimpan, err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := make([]ButirBank, 0, len(baru))
	for _, id := range baru {
		b, err := l.Ambil(ctx, p, id)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, nil
}

// UbahMassal adalah perubahan atribut serentak (BS-13). Field nil = tidak diubah.
// Tingkat 0 = semua tingkat; Level "" = kosongkan.
type UbahMassal struct {
	Tingkat   *int
	Level     *string
	TambahTag []string
	HapusTag  []string
}

// kunciButirMassal mengunci butir yang boleh dikelola pelaku; satu saja yang bukan haknya membatalkan semuanya.
func kunciButirMassal(ctx context.Context, tx *sql.Tx, p auth.Pelaku, id []uint64) error {
	cond, condArgs := syaratLihat(p)
	rows, err := tx.QueryContext(ctx,
		`SELECT b.id FROM bank_soal b WHERE b.id IN (`+tandaTanya(len(id))+`) AND `+cond+` ORDER BY b.id FOR UPDATE`,
		append(argsID(id), condArgs...)...)
	if err != nil {
		return fmt.Errorf("bank: kunci butir massal: %w", err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		n++
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("bank: iterasi kunci butir massal: %w", err)
	}
	if n != len(id) {
		return ErrButirTidakAda
	}
	return nil
}

// UbahMassal mengubah tingkat, level, dan tag banyak butir dalam satu transaksi, semua-atau-tidak-sama-sekali.
// Mengembalikan jumlah butir yang diubah.
func (l *LayananBank) UbahMassal(ctx context.Context, p auth.Pelaku, butirID []uint64, u UbahMassal) (int, error) {
	if err := staf(p); err != nil {
		return 0, err
	}
	if err := validasiDaftarID(butirID, "butir"); err != nil {
		return 0, err
	}
	if u.Tingkat != nil && (*u.Tingkat < 0 || *u.Tingkat > MaksTingkat) {
		return 0, fmt.Errorf("%w: tingkat harus 1..%d", ErrInputSoal, MaksTingkat)
	}
	if u.Level != nil && !LevelSah(*u.Level) {
		return 0, fmt.Errorf("%w: level kognitif harus C1..C6", ErrInputSoal)
	}
	tambah, err := NormalisasiTag(u.TambahTag)
	if err != nil {
		return 0, err
	}
	hapus, err := NormalisasiTag(u.HapusTag)
	if err != nil {
		return 0, err
	}
	if u.Tingkat == nil && u.Level == nil && len(tambah) == 0 && len(hapus) == 0 {
		return 0, fmt.Errorf("%w: tidak ada perubahan yang dipilih", ErrInputSoal)
	}

	err = db.DalamTx(ctx, l.s.conn, func(tx *sql.Tx) error {
		if err := kunciButirMassal(ctx, tx, p, butirID); err != nil {
			return err
		}
		in, idArgs := tandaTanya(len(butirID)), argsID(butirID)
		if u.Tingkat != nil {
			if _, err := tx.ExecContext(ctx, `UPDATE bank_soal SET tingkat = ? WHERE id IN (`+in+`)`, append([]any{nullTingkat(*u.Tingkat)}, idArgs...)...); err != nil {
				return fmt.Errorf("bank: ubah tingkat massal: %w", err)
			}
		}
		if u.Level != nil {
			if _, err := tx.ExecContext(ctx, `UPDATE bank_soal SET level_kognitif = ? WHERE id IN (`+in+`)`, append([]any{nullKosong(*u.Level)}, idArgs...)...); err != nil {
				return fmt.Errorf("bank: ubah level massal: %w", err)
			}
		}
		if len(hapus) > 0 {
			if _, err := tx.ExecContext(ctx,
				`DELETE FROM bank_soal_tag WHERE bank_soal_id IN (`+in+`) AND tag IN (`+tandaTanya(len(hapus))+`)`,
				append(append([]any{}, idArgs...), stringsKeAny(hapus)...)...); err != nil {
				return fmt.Errorf("bank: hapus tag massal: %w", err)
			}
		}
		if len(tambah) > 0 {
			var sb strings.Builder
			args := make([]any, 0, len(butirID)*len(tambah)*2)
			sb.WriteString(`INSERT IGNORE INTO bank_soal_tag (bank_soal_id, tag) VALUES `)
			pertama := true
			for _, id := range butirID {
				for _, t := range tambah {
					if !pertama {
						sb.WriteByte(',')
					}
					pertama = false
					sb.WriteString(`(?, ?)`)
					args = append(args, id, t)
				}
			}
			if _, err := tx.ExecContext(ctx, sb.String(), args...); err != nil {
				return fmt.Errorf("bank: tambah tag massal: %w", err)
			}
			var lebih int
			if err := tx.QueryRowContext(ctx,
				`SELECT COUNT(*) FROM (SELECT bank_soal_id FROM bank_soal_tag WHERE bank_soal_id IN (`+in+`) GROUP BY bank_soal_id HAVING COUNT(*) > ?) x`,
				append(append([]any{}, idArgs...), MaksTagPerButir)...).Scan(&lebih); err != nil {
				return fmt.Errorf("bank: periksa batas tag: %w", err)
			}
			if lebih > 0 {
				return fmt.Errorf("%w: %d butir akan melebihi %d tag", ErrInputSoal, lebih, MaksTagPerButir)
			}
		}
		return audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(p.ID), Aksi: audit.AksiBankSoalMassal, Objek: objekBankSoal,
			Detail: map[string]any{"aksi": "ubah", "jumlah": len(butirID)},
		})
	})
	if err != nil {
		return 0, err
	}
	return len(butirID), nil
}

func stringsKeAny(s []string) []any {
	a := make([]any, len(s))
	for i, x := range s {
		a[i] = x
	}
	return a
}

// HapusMassal menghapus banyak butir; berkas gambar dihapus hanya bila tak lagi dirujuk.
func (l *LayananBank) HapusMassal(ctx context.Context, p auth.Pelaku, butirID []uint64) (int, error) {
	if err := staf(p); err != nil {
		return 0, err
	}
	if err := validasiDaftarID(butirID, "butir"); err != nil {
		return 0, err
	}
	l.s.muGambar.Lock()
	defer l.s.muGambar.Unlock()
	var berkas []string
	err := db.DalamTx(ctx, l.s.conn, func(tx *sql.Tx) error {
		if err := kunciButirMassal(ctx, tx, p, butirID); err != nil {
			return err
		}
		in, idArgs := tandaTanya(len(butirID)), argsID(butirID)
		rows, err := tx.QueryContext(ctx, `SELECT DISTINCT gambar FROM bank_soal WHERE id IN (`+in+`) AND gambar IS NOT NULL`, idArgs...)
		if err != nil {
			return fmt.Errorf("bank: baca gambar butir massal: %w", err)
		}
		var nama []string
		for rows.Next() {
			var g string
			if err := rows.Scan(&g); err != nil {
				rows.Close()
				return fmt.Errorf("bank: pindai gambar massal: %w", err)
			}
			nama = append(nama, g)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return fmt.Errorf("bank: iterasi gambar massal: %w", err)
		}
		rows.Close()
		if _, err := tx.ExecContext(ctx, `DELETE FROM bank_soal WHERE id IN (`+in+`)`, idArgs...); err != nil {
			return fmt.Errorf("bank: hapus butir massal: %w", err)
		}
		for _, g := range nama {
			b, err := l.s.gambarTanpaRujukan(ctx, tx, g)
			if err != nil {
				return err
			}
			if b != "" {
				berkas = append(berkas, b)
			}
		}
		return audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(p.ID), Aksi: audit.AksiBankSoalMassal, Objek: objekBankSoal,
			Detail: map[string]any{"aksi": "hapus", "jumlah": len(butirID)},
		})
	})
	if err != nil {
		return 0, err
	}
	for _, b := range berkas {
		l.s.hapusGambarSesudahCommit(ctx, b)
	}
	return len(butirID), nil
}

// AmbilBanyak mengembalikan butir terpilih menurut urutan pilihan, lengkap dengan tag (cetak BS-15).
// Satu butir yang bukan hak pelaku membatalkan seluruhnya dengan ErrButirTidakAda.
func (l *LayananBank) AmbilBanyak(ctx context.Context, p auth.Pelaku, butirID []uint64) ([]ButirBank, error) {
	if err := staf(p); err != nil {
		return nil, err
	}
	if err := validasiDaftarID(butirID, "butir"); err != nil {
		return nil, err
	}
	cond, condArgs := syaratLihat(p)
	rows, err := l.s.conn.QueryContext(ctx,
		`SELECT `+kolomButir+` WHERE b.id IN (`+tandaTanya(len(butirID))+`) AND `+cond,
		append(argsID(butirID), condArgs...)...)
	if err != nil {
		return nil, fmt.Errorf("bank: ambil banyak butir: %w", err)
	}
	defer rows.Close()
	peta := make(map[uint64]ButirBank, len(butirID))
	for rows.Next() {
		b, err := pindaiButir(rows)
		if err != nil {
			return nil, fmt.Errorf("bank: baca butir terpilih: %w", err)
		}
		peta[b.ID] = b
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("bank: iterasi butir terpilih: %w", err)
	}
	if len(peta) != len(butirID) {
		return nil, ErrButirTidakAda
	}
	out := make([]ButirBank, len(butirID))
	for i, id := range butirID {
		out[i] = peta[id]
	}
	if err := l.muatTag(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}
