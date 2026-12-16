package bank

import (
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"

	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/db"
)

// Impor menyimpan butir hasil BacaButir ke bank milik pelaku pada satu mapel (BS-14).
// Semua-atau-tidak-sama-sekali: satu butir tidak sah membatalkan semuanya.
func (l *LayananBank) Impor(ctx context.Context, p auth.Pelaku, mapelID uint64, masukan []MasukanButir, format FormatBerkas) (int, error) {
	if err := staf(p); err != nil {
		return 0, err
	}
	if len(masukan) < 1 || len(masukan) > MaksBarisImporBank {
		return 0, fmt.Errorf("%w: jumlah butir impor harus 1..%d", ErrInputSoal, MaksBarisImporBank)
	}
	valid := make([]butirTervalidasi, len(masukan))
	for i := range masukan {
		masukan[i].MapelID = mapelID
		v, err := validasiMasukanButir(masukan[i])
		if err != nil {
			return 0, fmt.Errorf("butir ke-%d: %w", i+1, err)
		}
		valid[i] = v
	}
	if err := l.s.akses.BolehKelolaMapel(ctx, p, mapelID); err != nil {
		return 0, err
	}

	err := db.DalamTx(ctx, l.s.conn, func(tx *sql.Tx) error {
		var kunci uint64
		if err := tx.QueryRowContext(ctx, `SELECT id FROM pengguna WHERE id = ? FOR UPDATE`, p.ID).Scan(&kunci); err != nil {
			return fmt.Errorf("bank: kunci pemilik: %w", err)
		}
		var jumlah int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM bank_soal WHERE pemilik_id = ?`, p.ID).Scan(&jumlah); err != nil {
			return fmt.Errorf("bank: hitung butir pemilik: %w", err)
		}
		if jumlah+len(masukan) > MaksButirPerPemilik {
			return fmt.Errorf("%w: maksimal %d butir bank per pengguna", ErrInputSoal, MaksButirPerPemilik)
		}
		for i, m := range masukan {
			v := valid[i]
			res, err := tx.ExecContext(ctx,
				`INSERT INTO bank_soal (pemilik_id, mapel_id, tingkat, tipe, pertanyaan, arah_teks, opsi, kunci, bobot, level_kognitif, pembahasan, sumber)
				 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				p.ID, mapelID, nullTingkat(m.Tingkat), string(m.Tipe), v.pertanyaan, v.arahTeks, v.opsiDB, v.kunciDB,
				formatBobot(v.bobot), nullKosong(m.Level), nullKosong(v.pembahasan), nullKosong(v.sumber))
			if err != nil {
				return fmt.Errorf("bank: impor butir ke-%d: %w", i+1, err)
			}
			id, err := res.LastInsertId()
			if err != nil {
				return fmt.Errorf("bank: id butir impor: %w", err)
			}
			if err := simpanTag(ctx, tx, uint64(id), v.tag); err != nil {
				return err
			}
		}
		return audit.Catat(ctx, tx, audit.Entri{
			PenggunaID: int64(p.ID), Aksi: audit.AksiBankSoalImpor, Objek: objekBankSoal,
			Detail: map[string]any{"jumlah": len(masukan), "format": string(format), "mapel_id": mapelID},
		})
	})
	if err != nil {
		return 0, err
	}
	return len(masukan), nil
}

// DaftarSemua mengambil seluruh butir yang cocok dengan saringan (tanpa batas halaman) untuk ekspor dan cetak.
func (l *LayananBank) DaftarSemua(ctx context.Context, p auth.Pelaku, f SaringBank) ([]ButirBank, error) {
	f.Ukuran = 100
	var semua []ButirBank
	for f.Halaman = 1; ; f.Halaman++ {
		h, err := l.Daftar(ctx, p, f)
		if err != nil {
			return nil, err
		}
		semua = append(semua, h.Butir...)
		if len(semua) >= h.Total || len(h.Butir) == 0 || len(semua) >= MaksButirPerPemilik*2 {
			return semua, nil
		}
	}
}

// sel mengubah butir menjadi nilai sel menurut KolomBank (kebalikan uraikanBaris).
func (b ButirBank) sel() []string {
	var a, bb, c, d, e, kunci, pasang, pengecoh string
	var opsiPG []OpsiPG
	switch b.Tipe {
	case TipePG:
		_ = json.Unmarshal(b.Opsi, &opsiPG)
		teks := make([]string, 5)
		for i, o := range opsiPG {
			if i < 5 {
				teks[i] = o.Teks
			}
		}
		a, bb, c, d, e = teks[0], teks[1], teks[2], teks[3], teks[4]
		_ = json.Unmarshal(b.Kunci, &kunci)
	case TipeBenarSalah:
		_ = json.Unmarshal(b.Kunci, &kunci)
	case TipeMenjodohkan:
		var o OpsiJodoh
		var k KunciJodoh
		_ = json.Unmarshal(b.Opsi, &o)
		_ = json.Unmarshal(b.Kunci, &k)
		kanan := map[string]string{}
		terpakai := map[string]bool{}
		for _, x := range o.Kanan {
			kanan[x.ID] = x.Teks
		}
		var baris []string
		for _, kiri := range o.Kiri {
			baris = append(baris, kiri.Teks+" => "+kanan[k[kiri.ID]])
			terpakai[k[kiri.ID]] = true
		}
		pasang = strings.Join(baris, "\n")
		var sisa []string
		for _, x := range o.Kanan {
			if !terpakai[x.ID] {
				sisa = append(sisa, x.Teks)
			}
		}
		pengecoh = strings.Join(sisa, "\n")
	}
	tingkat := ""
	if b.Tingkat > 0 {
		tingkat = strconv.Itoa(b.Tingkat)
	}
	return []string{
		string(b.Tipe), b.Pertanyaan, b.ArahTeks, formatBobotSel(b.BobotSeratus),
		a, bb, c, d, e, kunci, pasang, pengecoh,
		tingkat, b.Level, strings.Join(b.Tag, ", "), b.Sumber, b.Pembahasan,
	}
}

func formatBobotSel(seratus int) string {
	s := formatBobot(seratus)
	s = strings.TrimSuffix(s, "00")
	s = strings.TrimSuffix(s, ".")
	if strings.Contains(s, ".") {
		s = strings.TrimSuffix(s, "0")
	}
	return s
}

// contohTemplate: satu baris contoh per tipe yang didukung impor.
var contohTemplate = []ButirBank{
	{Tipe: TipePG, Pertanyaan: "Hasil dari 12 x 3 adalah ...", ArahTeks: "ltr", BobotSeratus: 200,
		Opsi: json.RawMessage(`[{"id":"A","teks":"32"},{"id":"B","teks":"36"},{"id":"C","teks":"38"},{"id":"D","teks":"42"}]`), Kunci: json.RawMessage(`"B"`),
		Tingkat: 7, Level: "C2", Tag: []string{"perkalian"}, Sumber: "Buku paket", Pembahasan: "12 x 3 = 36."},
	{Tipe: TipeMenjodohkan, Pertanyaan: "Pasangkan ibu kota dengan negaranya.", ArahTeks: "ltr", BobotSeratus: 300,
		Opsi:  json.RawMessage(`{"kiri":[{"id":"k1","teks":"Indonesia"},{"id":"k2","teks":"Jepang"}],"kanan":[{"id":"n1","teks":"Jakarta"},{"id":"n2","teks":"Tokyo"},{"id":"x1","teks":"Seoul"}]}`),
		Kunci: json.RawMessage(`{"k1":"n1","k2":"n2"}`), Tingkat: 8, Level: "C1"},
	{Tipe: TipeEssayKertas, Pertanyaan: "Jelaskan proses fotosintesis.", ArahTeks: "ltr", BobotSeratus: 500, Tingkat: 9, Level: "C4"},
}

// TulisTemplateButir menulis header beserta satu contoh baris tiap tipe.
func TulisTemplateButir(w io.Writer, f FormatBerkas) error {
	return TulisButir(w, f, contohTemplate)
}

// TulisButir menulis butir sebagai CSV (UTF-8 BOM, pemisah koma) atau XLSX. Gambar tidak ikut diekspor.
// CSV melindungi sel berawalan = + - @ dengan apostrof; XLSX menulis semua sel sebagai teks.
func TulisButir(w io.Writer, f FormatBerkas, butir []ButirBank) error {
	switch f {
	case FormatCSV:
		if _, err := w.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
			return fmt.Errorf("bank: tulis BOM: %w", err)
		}
		cw := csv.NewWriter(w)
		if err := cw.Write(KolomBank); err != nil {
			return fmt.Errorf("bank: tulis header CSV: %w", err)
		}
		for _, b := range butir {
			s := b.sel()
			for i := range s {
				s[i] = amanSel(s[i])
			}
			if err := cw.Write(s); err != nil {
				return fmt.Errorf("bank: tulis baris CSV: %w", err)
			}
		}
		cw.Flush()
		return cw.Error()
	case FormatXLSX:
		xf := excelize.NewFile()
		defer func() { _ = xf.Close() }()
		sheet := xf.GetSheetName(0)
		tulis := func(baris int, nilai []string) error {
			for i, v := range nilai {
				sel, err := excelize.CoordinatesToCellName(i+1, baris)
				if err != nil {
					return fmt.Errorf("bank: nama sel: %w", err)
				}
				if err := xf.SetCellStr(sheet, sel, v); err != nil {
					return fmt.Errorf("bank: tulis sel: %w", err)
				}
			}
			return nil
		}
		if err := tulis(1, KolomBank); err != nil {
			return err
		}
		for i, b := range butir {
			if err := tulis(i+2, b.sel()); err != nil {
				return err
			}
		}
		if _, err := xf.WriteTo(w); err != nil {
			return fmt.Errorf("bank: tulis XLSX: %w", err)
		}
		return nil
	}
	return fmt.Errorf("%w: format tidak dikenal", ErrBerkasBank)
}
