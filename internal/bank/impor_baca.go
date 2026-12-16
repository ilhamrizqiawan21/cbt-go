package bank

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"

	"cbt-go/internal/galat"
)

// BS-14: impor dan ekspor butir bank soal dari XLSX/CSV. Pembaca berkas murni (tanpa DB).
// Satu baris = satu butir. Mapel dipilih di formulir impor, bukan di berkas.

// FormatBerkas adalah jenis berkas impor/ekspor bank.
type FormatBerkas string

const (
	FormatCSV  FormatBerkas = "csv"
	FormatXLSX FormatBerkas = "xlsx"
)

// Batas impor bank. Sel dibaca sebagai teks polos; rumus tidak dievaluasi.
const (
	MaksBarisImporBank  = 500
	MaksUkuranImporBank = 2 << 20
	maksUnzipImporBank  = 32 << 20
)

// ErrBerkasBank: berkas tidak terbaca, header salah, terlalu besar, atau terlalu banyak baris. 400.
var ErrBerkasBank = fmt.Errorf("bank: berkas impor tidak sah: %w", galat.ErrTidakValid)

// KolomBank adalah header berkas impor/ekspor, urutan template. Urutan di berkas bebas, tidak peka huruf besar/kecil.
var KolomBank = []string{"tipe", "pertanyaan", "arah", "bobot", "a", "b", "c", "d", "e", "kunci", "pasangan", "pengecoh", "tingkat", "level", "tag", "sumber", "pembahasan"}

// BarisBank adalah satu baris berkas yang sudah diuraikan dan divalidasi bentuknya.
// Bila Galat tidak kosong, Masukan tidak boleh dipakai. MapelID pada Masukan belum terisi.
type BarisBank struct {
	Nomor   int // nomor baris di berkas, header = 1
	Masukan MasukanButir
	Kolom   string
	Galat   string
}

// BacaButir membaca CSV atau XLSX menjadi daftar baris. Galat per baris ada di BarisBank, bukan error.
func BacaButir(r io.Reader, f FormatBerkas) ([]BarisBank, error) {
	if f != FormatCSV && f != FormatXLSX {
		return nil, fmt.Errorf("%w: format tidak dikenal", ErrBerkasBank)
	}
	data, err := io.ReadAll(io.LimitReader(r, MaksUkuranImporBank+1))
	if err != nil {
		return nil, fmt.Errorf("%w: gagal membaca berkas: %v", ErrBerkasBank, err)
	}
	if len(data) > MaksUkuranImporBank {
		return nil, fmt.Errorf("%w: ukuran berkas melebihi %d MB", ErrBerkasBank, MaksUkuranImporBank>>20)
	}
	var tabel [][]string
	if f == FormatCSV {
		tabel, err = barisCSV(data)
	} else {
		tabel, err = barisXLSX(data)
	}
	if err != nil {
		return nil, err
	}
	return uraikanTabel(tabel)
}

func barisCSV(data []byte) ([][]string, error) {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	pembaca := func(koma rune) *csv.Reader {
		cr := csv.NewReader(bytes.NewReader(data))
		cr.Comma = koma
		cr.FieldsPerRecord = -1
		return cr
	}
	delimiter := ','
	if header, err := pembaca(',').Read(); err != nil || len(header) < 2 {
		if header, err := pembaca(';').Read(); err == nil && len(header) > 1 {
			delimiter = ';'
		}
	}
	semua, err := pembaca(delimiter).ReadAll()
	if err != nil {
		var pe *csv.ParseError
		if errors.As(err, &pe) {
			return nil, fmt.Errorf("%w: baris %d CSV tidak sah: %v", ErrBerkasBank, pe.StartLine, err)
		}
		return nil, fmt.Errorf("%w: CSV tidak sah: %v", ErrBerkasBank, err)
	}
	return semua, nil
}

func barisXLSX(data []byte) ([][]string, error) {
	xf, err := excelize.OpenReader(bytes.NewReader(data), excelize.Options{UnzipSizeLimit: maksUnzipImporBank, UnzipXMLSizeLimit: maksUnzipImporBank})
	if err != nil {
		return nil, fmt.Errorf("%w: XLSX tidak dapat dibuka: %v", ErrBerkasBank, err)
	}
	defer func() { _ = xf.Close() }()
	sheets := xf.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("%w: XLSX tidak memiliki lembar", ErrBerkasBank)
	}
	rows, err := xf.Rows(sheets[0])
	if err != nil {
		return nil, fmt.Errorf("%w: gagal membaca lembar XLSX: %v", ErrBerkasBank, err)
	}
	defer func() { _ = rows.Close() }()
	var tabel [][]string
	for rows.Next() {
		cols, err := rows.Columns()
		if err != nil {
			return nil, fmt.Errorf("%w: baris %d XLSX tidak sah: %v", ErrBerkasBank, len(tabel)+1, err)
		}
		tabel = append(tabel, cols)
		if len(tabel) > MaksBarisImporBank+1+1000 { // ruang untuk baris kosong; batas baris data dicek di uraikanTabel
			return nil, fmt.Errorf("%w: lembar terlalu panjang", ErrBerkasBank)
		}
	}
	if err := rows.Error(); err != nil {
		return nil, fmt.Errorf("%w: gagal membaca baris XLSX: %v", ErrBerkasBank, err)
	}
	return tabel, nil
}

func uraikanTabel(tabel [][]string) ([]BarisBank, error) {
	if len(tabel) == 0 {
		return nil, fmt.Errorf("%w: berkas kosong", ErrBerkasBank)
	}
	diizinkan := make(map[string]bool, len(KolomBank))
	for _, k := range KolomBank {
		diizinkan[k] = true
	}
	peta := map[string]int{}
	for i, h := range tabel[0] {
		nama := strings.ToLower(strings.TrimSpace(h))
		if nama == "" {
			return nil, fmt.Errorf("%w: kolom header ke-%d kosong", ErrBerkasBank, i+1)
		}
		if !diizinkan[nama] {
			return nil, fmt.Errorf("%w: kolom tidak dikenal %q", ErrBerkasBank, nama)
		}
		if _, ada := peta[nama]; ada {
			return nil, fmt.Errorf("%w: kolom duplikat %q", ErrBerkasBank, nama)
		}
		peta[nama] = i
	}
	for _, wajib := range []string{"tipe", "pertanyaan"} {
		if _, ada := peta[wajib]; !ada {
			return nil, fmt.Errorf("%w: kolom wajib %q tidak ada", ErrBerkasBank, wajib)
		}
	}

	var hasil []BarisBank
	for i, cols := range tabel[1:] {
		kosong := true
		for _, c := range cols {
			if strings.TrimSpace(c) != "" {
				kosong = false
				break
			}
		}
		if kosong {
			continue
		}
		if len(hasil) >= MaksBarisImporBank {
			return nil, fmt.Errorf("%w: jumlah baris melebihi batas %d", ErrBerkasBank, MaksBarisImporBank)
		}
		ambil := func(k string) string {
			idx, ok := peta[k]
			if !ok || idx >= len(cols) {
				return ""
			}
			return bukaSel(strings.TrimSpace(cols[idx]))
		}
		b := BarisBank{Nomor: i + 2}
		m, kolom, err := uraikanBaris(ambil)
		if err != nil {
			b.Kolom, b.Galat = kolom, err.Error()
		} else {
			b.Masukan = m
		}
		hasil = append(hasil, b)
	}
	return hasil, nil
}

// bukaSel membuang apostrof pelindung yang ditambahkan ekspor di depan sel berawalan = + - @.
func bukaSel(s string) string {
	if len(s) > 1 && s[0] == '\'' && strings.ContainsRune("=+-@", rune(s[1])) {
		return s[1:]
	}
	return s
}

// amanSel menambah apostrof di depan sel berawalan = + - @ agar tidak dibaca sebagai rumus oleh spreadsheet.
func amanSel(s string) string {
	if s != "" && strings.ContainsRune("=+-@", rune(s[0])) {
		return "'" + s
	}
	return s
}

func uraikanBobot(s string) (int, error) {
	if s == "" {
		return 0, nil
	}
	s = strings.Replace(s, ",", ".", 1)
	bagian := strings.SplitN(s, ".", 2)
	utuh, err := strconv.ParseUint(bagian[0], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("bobot %q bukan bilangan", s)
	}
	if utuh > MaksBobotSeratus/100 {
		return 0, fmt.Errorf("bobot harus 1..%d", MaksBobotSeratus)
	}
	var pecahan uint64
	if len(bagian) == 2 {
		f := bagian[1]
		if len(f) > 2 || f == "" {
			return 0, fmt.Errorf("bobot %q maksimal dua angka desimal", s)
		}
		if len(f) == 1 {
			f += "0"
		}
		pecahan, err = strconv.ParseUint(f, 10, 8)
		if err != nil {
			return 0, fmt.Errorf("bobot %q bukan bilangan", s)
		}
	}
	return int(utuh*100 + pecahan), nil
}

func pisahBaris(s string) []string {
	var out []string
	for _, b := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if b = strings.TrimSpace(b); b != "" {
			out = append(out, b)
		}
	}
	return out
}

// uraikanBaris mengubah sel menjadi MasukanButir. Mengembalikan nama kolom bermasalah bila gagal.
func uraikanBaris(ambil func(string) string) (MasukanButir, string, error) {
	var m MasukanButir
	tipe := Tipe(strings.ToLower(ambil("tipe")))
	// Hanya tipe yang bisa disunting di editor bank (BS-08/BS-09 dibekukan, G-011): butir hasil impor
	// harus dapat diubah lewat halaman bank.
	if tipe != TipePG && tipe != TipeMenjodohkan && tipe != TipeEssayKertas {
		return m, "tipe", fmt.Errorf("tipe %q tidak didukung (pg, menjodohkan, essay_kertas)", ambil("tipe"))
	}
	m.Tipe = tipe
	m.Pertanyaan = ambil("pertanyaan")
	m.ArahTeks = strings.ToLower(ambil("arah"))
	bobot, err := uraikanBobot(ambil("bobot"))
	if err != nil {
		return m, "bobot", err
	}
	m.BobotSeratus = bobot

	huruf := []string{"a", "b", "c", "d", "e"}
	kunci, pasang, pengecoh := ambil("kunci"), ambil("pasangan"), ambil("pengecoh")
	switch tipe {
	case TipePG:
		var opsi []OpsiPG
		for i, h := range huruf {
			teks := ambil(h)
			if teks == "" {
				if h == "e" {
					break
				}
				return m, h, fmt.Errorf("opsi %s wajib diisi (A sampai D)", strings.ToUpper(h))
			}
			opsi = append(opsi, OpsiPG{ID: IDOpsiPGMaks[i], Teks: teks})
		}
		k := strings.ToUpper(kunci)
		ada := false
		for _, o := range opsi {
			ada = ada || o.ID == k
		}
		if !ada {
			return m, "kunci", fmt.Errorf("kunci %q harus salah satu huruf opsi (A sampai %s)", kunci, opsi[len(opsi)-1].ID)
		}
		m.Opsi, _ = json.Marshal(opsi)
		m.Kunci, _ = json.Marshal(k)
		if pasang != "" || pengecoh != "" {
			return m, "pasangan", fmt.Errorf("kolom pasangan dan pengecoh harus kosong untuk pg")
		}
	case TipeMenjodohkan:
		for _, h := range huruf {
			if ambil(h) != "" {
				return m, h, fmt.Errorf("kolom opsi A sampai E harus kosong untuk menjodohkan")
			}
		}
		if kunci != "" {
			return m, "kunci", fmt.Errorf("kolom kunci harus kosong untuk menjodohkan (kunci dari kolom pasangan)")
		}
		var o OpsiJodoh
		kunciJ := KunciJodoh{}
		baris := pisahBaris(pasang)
		if len(baris) == 0 {
			return m, "pasangan", fmt.Errorf("pasangan wajib diisi, satu per baris sel, format: kiri => kanan")
		}
		for i, b := range baris {
			kiriKanan := strings.SplitN(b, "=>", 2)
			if len(kiriKanan) != 2 || strings.TrimSpace(kiriKanan[0]) == "" || strings.TrimSpace(kiriKanan[1]) == "" {
				return m, "pasangan", fmt.Errorf("pasangan %q harus berformat kiri => kanan", b)
			}
			kid, nid := "k"+strconv.Itoa(i+1), "n"+strconv.Itoa(i+1)
			o.Kiri = append(o.Kiri, ItemJodoh{ID: kid, Teks: strings.TrimSpace(kiriKanan[0])})
			o.Kanan = append(o.Kanan, ItemJodoh{ID: nid, Teks: strings.TrimSpace(kiriKanan[1])})
			kunciJ[kid] = nid
		}
		for i, teks := range pisahBaris(pengecoh) {
			o.Kanan = append(o.Kanan, ItemJodoh{ID: "x" + strconv.Itoa(i+1), Teks: teks})
		}
		m.Opsi, _ = json.Marshal(o)
		m.Kunci, _ = json.Marshal(kunciJ)
	case TipeBenarSalah:
		k := strings.ToLower(kunci)
		if k != KunciBenar && k != KunciSalah {
			return m, "kunci", fmt.Errorf("kunci harus %q atau %q", KunciBenar, KunciSalah)
		}
		m.Kunci, _ = json.Marshal(k)
		fallthrough
	default: // essay_kertas, essay_ketik, dan sisa benar_salah: tanpa opsi
		for _, h := range huruf {
			if ambil(h) != "" {
				return m, h, fmt.Errorf("kolom opsi A sampai E harus kosong untuk tipe %s", tipe)
			}
		}
		if pasang != "" || pengecoh != "" {
			return m, "pasangan", fmt.Errorf("kolom pasangan dan pengecoh harus kosong untuk tipe %s", tipe)
		}
		if tipe != TipeBenarSalah && kunci != "" {
			return m, "kunci", fmt.Errorf("kolom kunci harus kosong untuk tipe %s", tipe)
		}
		if tipe == TipeBenarSalah {
			m.Opsi = json.RawMessage("null")
		}
	}

	if t := ambil("tingkat"); t != "" {
		n, err := strconv.Atoi(t)
		if err != nil || n < 0 || n > MaksTingkat {
			return m, "tingkat", fmt.Errorf("tingkat %q harus 1 sampai %d (kosong = semua tingkat)", t, MaksTingkat)
		}
		m.Tingkat = n
	}
	m.Level = strings.ToUpper(ambil("level"))
	m.Tag = strings.FieldsFunc(ambil("tag"), func(r rune) bool { return r == ',' || r == ';' })
	m.Sumber = ambil("sumber")
	m.Pembahasan = ambil("pembahasan")

	// Validasi bentuk memakai jalur yang sama dengan Buat; mapel sementara 1.
	cek := m
	cek.MapelID = 1
	if _, err := validasiMasukanButir(cek); err != nil {
		kolom := "pertanyaan"
		switch {
		case errors.Is(err, ErrOpsiTidakSah):
			kolom = "a"
		case errors.Is(err, ErrKunciTidakSah):
			kolom = "kunci"
		case strings.Contains(err.Error(), "level"):
			kolom = "level"
		case strings.Contains(err.Error(), "tag"):
			kolom = "tag"
		case strings.Contains(err.Error(), "bobot"):
			kolom = "bobot"
		case strings.Contains(err.Error(), "arah"):
			kolom = "arah"
		case strings.Contains(err.Error(), "pembahasan"):
			kolom = "pembahasan"
		case strings.Contains(err.Error(), "sumber"):
			kolom = "sumber"
		}
		return m, kolom, errors.New(strings.TrimPrefix(err.Error(), ErrInputSoal.Error()+": "))
	}
	return m, "", nil
}
