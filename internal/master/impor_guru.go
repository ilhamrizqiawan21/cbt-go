package master

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"regexp"
	"strings"

	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/db"
)

// MaksBarisImporGuru membatasi impor guru (G-137): tiap akun butuh satu hash sandi yang sengaja lambat.
const MaksBarisImporGuru = 200

// BarisImporGuru adalah satu baris file impor guru yang belum divalidasi. Baris = nomor baris di file.
type BarisImporGuru struct {
	Baris    int
	Nama     string
	Username string
	NIP      string
}

// HasilImporGuru adalah keluaran pratinjau: baris sah yang sudah dinormalkan, dan galat per baris.
type HasilImporGuru struct {
	Valid []BarisImporGuru
	Galat []GalatBaris
}

// GuruTerimpor memuat sandi awal yang hanya ditampilkan sekali; tidak disimpan atau dicatat.
type GuruTerimpor struct {
	Nama     string
	Username string
	NIP      string
	Sandi    string
}

// polaNIPAngkaExcel mengenali NIP yang rusak karena Excel hanya menyimpan 15 digit angka: bentuk
// ilmiah, atau 18 digit berakhiran 000 (nomor urut NIP mulai dari 001).
var polaNIPAngkaExcel = regexp.MustCompile(`^([0-9]([.,][0-9]+)?[Ee]\+[0-9]+|[0-9]{15}000)$`)

var spesImporGuru = spesImpor{wajib: []string{"nama", "username"}, boleh: []string{"nip"}, maks: MaksBarisImporGuru}

var templateImporGuru = templateImpor{
	lembar: "Guru", kolom: []string{"nama", "username", "nip"}, teks: []string{"A", "B", "C"},
	lebar: map[string]float64{"A": 32, "B": 20, "C": 24},
	petunjuk: [][]string{
		{"Kolom", "Wajib", "Keterangan", "Contoh"},
		{"nama", "Ya", "Nama lengkap guru.", "Siti Aminah"},
		{"username", "Ya", "Nama untuk masuk, unik. 3 sampai 64 huruf kecil, angka, titik, garis bawah, atau strip.", "siti.aminah"},
		{"nip", "Tidak", "NIP, NUPTK, atau NPK. Isi sebagai teks agar angka panjang tidak berubah.", "198701012010012001"},
		{},
		{"Isi data guru di lembar \"Guru\", satu guru per baris, mulai baris 2. Jangan ubah baris judul. Kata sandi dibuat otomatis."},
	},
}

// BacaImporGuru membaca berkas CSV atau XLSX tanpa menyentuh DB.
func BacaImporGuru(r io.Reader, f FormatImpor) ([]BarisImporGuru, error) {
	mentah, err := bacaTabelImpor(r, f, spesImporGuru)
	if err != nil {
		return nil, err
	}
	hasil := make([]BarisImporGuru, len(mentah))
	for i, b := range mentah {
		hasil[i] = BarisImporGuru{Baris: b.nomor, Nama: b.nilai["nama"], Username: b.nilai["username"], NIP: b.nilai["nip"]}
	}
	return hasil, nil
}

// TulisTemplateImporGuru menulis template impor guru tanpa baris contoh.
func TulisTemplateImporGuru(w io.Writer, f FormatImpor) error {
	return tulisTemplate(w, f, templateImporGuru)
}

// PratinjauImporGuru memvalidasi baris tanpa menulis ke database.
func (l *Layanan) PratinjauImporGuru(ctx context.Context, baris []BarisImporGuru) (HasilImporGuru, error) {
	if len(baris) > MaksBarisImporGuru {
		return HasilImporGuru{}, fmt.Errorf("%w: jumlah baris melebihi batas %d", ErrFileImpor, MaksBarisImporGuru)
	}
	terpakai, err := l.usernameTerpakai(ctx, baris)
	if err != nil {
		return HasilImporGuru{}, err
	}
	var hasil HasilImporGuru
	pertama := make(map[string]int, len(baris))
	for _, b := range baris {
		awal := len(hasil.Galat)
		tolak := func(kolom, pesan string) {
			hasil.Galat = append(hasil.Galat, GalatBaris{Baris: b.Baris, Kolom: kolom, Pesan: pesan})
		}
		_, nama, err := normalisasiMasukanGuru(MasukanGuru{Username: "abc", Nama: b.Nama}, false)
		if err != nil {
			tolak("nama", fmt.Sprintf("nama guru harus 1..%d karakter", MaksRuneNamaGuru))
		}
		username := strings.ToLower(strings.TrimSpace(b.Username))
		switch duluan, ganda := pertama[username]; {
		case !UsernameSah(username):
			tolak("username", "username harus 3..64 karakter: huruf kecil, angka, titik, garis bawah, atau strip")
		case ganda:
			tolak("username", fmt.Sprintf("username duplikat dengan baris %d", duluan))
		case terpakai[username]:
			tolak("username", "username sudah dipakai")
		default:
			pertama[username] = b.Baris
		}
		nip, err := NormalisasiNIP(b.NIP)
		switch {
		case polaNIPAngkaExcel.MatchString(strings.TrimSpace(b.NIP)):
			tolak("nip", "digit terakhir NIP hilang karena sel dibaca sebagai angka. Beri sel format Teks, ketik ulang NIP-nya, lalu unggah lagi")
		case err != nil:
			tolak("nip", "NIP harus 5..32 karakter: huruf, angka, titik, strip, atau spasi")
		}
		if len(hasil.Galat) == awal {
			hasil.Valid = append(hasil.Valid, BarisImporGuru{Baris: b.Baris, Nama: nama, Username: username, NIP: nip})
		}
	}
	return hasil, nil
}

func (l *Layanan) usernameTerpakai(ctx context.Context, baris []BarisImporGuru) (map[string]bool, error) {
	ada := map[string]bool{}
	if len(baris) == 0 {
		return ada, nil
	}
	args := make([]any, len(baris))
	for i, b := range baris {
		args[i] = strings.ToLower(strings.TrimSpace(b.Username))
	}
	rows, err := l.conn.QueryContext(ctx, `SELECT LOWER(username) FROM pengguna WHERE username IN (?`+strings.Repeat(",?", len(args)-1)+`)`, args...)
	if err != nil {
		return nil, fmt.Errorf("master: cek username impor: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var u string
		if err := rows.Scan(&u); err != nil {
			return nil, fmt.Errorf("master: scan username impor: %w", err)
		}
		ada[u] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("master: iterasi username impor: %w", err)
	}
	return ada, nil
}

// SimpanImporGuru memvalidasi ulang lalu membuat semua akun guru dengan sandi acak dalam satu
// transaksi. Bila ada galat per baris, tidak ada yang disimpan (ErrImporBerGalat).
func (l *Layanan) SimpanImporGuru(ctx context.Context, pelakuID uint64, baris []BarisImporGuru, f FormatImpor) ([]GuruTerimpor, HasilImporGuru, error) {
	hasil, err := l.PratinjauImporGuru(ctx, baris)
	if err != nil {
		return nil, hasil, err
	}
	if len(hasil.Galat) > 0 {
		return nil, hasil, ErrImporBerGalat
	}
	if len(hasil.Valid) == 0 {
		return nil, hasil, nil
	}
	// Hash dihitung berurutan di luar transaksi: slot hash dipakai bersama oleh login.
	terimpor := make([]GuruTerimpor, len(hasil.Valid))
	args := make([]any, 0, 4*len(hasil.Valid))
	for i, g := range hasil.Valid {
		if err := ctx.Err(); err != nil {
			return nil, hasil, fmt.Errorf("master: impor guru dihentikan: %w", err)
		}
		sandi, err := bangkitkanSandi()
		if err != nil {
			return nil, hasil, err
		}
		hash, err := auth.Hash(sandi)
		if err != nil {
			return nil, hasil, fmt.Errorf("master: hash sandi impor guru: %w", err)
		}
		terimpor[i] = GuruTerimpor{Nama: g.Nama, Username: g.Username, NIP: g.NIP, Sandi: sandi}
		args = append(args, g.Username, hash, g.Nama, g.NIP)
	}
	err = db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		nilai := strings.TrimSuffix(strings.Repeat(`(?, ?, ?, NULLIF(?, ''), 'guru', 1),`, len(terimpor)), ",")
		if _, err := tx.ExecContext(ctx, `INSERT INTO pengguna (username, password_hash, nama, nip, peran, aktif) VALUES `+nilai, args...); err != nil {
			if nomorMySQL(err) == kodeDuplikat {
				return ErrUsernameDipakai
			}
			return fmt.Errorf("master: simpan impor guru: %w", err)
		}
		if err := audit.Catat(ctx, tx, audit.Entri{PenggunaID: int64(pelakuID), Aksi: audit.AksiGuruImpor, Objek: objekPengguna,
			Detail: map[string]any{"jumlah": len(terimpor), "format": string(f)}}); err != nil {
			return fmt.Errorf("master: catat audit impor guru: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, hasil, err
	}
	return terimpor, hasil, nil
}
