package master

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"sort"
	"strings"

	"cbt-go/internal/audit"
	"cbt-go/internal/db"
	"cbt-go/internal/galat"
)

// Isi nomor peserta massal (MS-10): panitia mengunduh daftar siswa aktif tanpa nomor,
// mengisi kolom nomor_peserta, lalu mengunggahnya kembali. Jalur ini hanya mengisi nomor
// yang masih kosong; mengganti nomor tetap lewat Ubah siswa, dan tidak ada siswa baru.

// ErrIsiNomorBerubah: data berubah sejak pratinjau (siswa sudah bernomor, tidak aktif atau
// hilang, atau nomor sudah dipakai siswa lain). Tidak ada yang disimpan. 409.
var ErrIsiNomorBerubah = fmt.Errorf("master: data siswa berubah sejak pratinjau: %w", galat.ErrKonflik)

// BarisIsiNomor adalah satu baris file isi nomor.
type BarisIsiNomor struct {
	Baris int
	NIS   string
	Nomor string
}

// PerubahanNomor adalah satu siswa yang nomornya akan diisi.
type PerubahanNomor struct {
	Baris   int
	SiswaID uint64
	NIS     string
	Nama    string
	Kelas   string
	Nomor   string
}

// HasilIsiNomor adalah pratinjau isi nomor. Bila Galat terisi, tidak ada yang boleh disimpan.
type HasilIsiNomor struct {
	Galat     []GalatBaris
	Perubahan []PerubahanNomor
	Kosong    int // baris dengan nomor_peserta kosong, dilewati
	Sama      int // baris yang nomornya sudah tersimpan sama persis
}

var spesIsiNomor = spesImpor{wajib: []string{"nis", "nomor_peserta"}, boleh: []string{"nama", "kelas"}, maks: MaksBarisImpor}

var templateIsiNomor = templateImpor{
	lembar: "Nomor peserta", kolom: []string{"nis", "nama", "kelas", "nomor_peserta"}, teks: []string{"A", "D"},
	lebar: map[string]float64{"A": 18, "B": 32, "C": 12, "D": 18},
	petunjuk: [][]string{
		{"Kolom", "Wajib", "Keterangan", "Contoh"},
		{"nis", "Ya", "Kunci siswa dari sistem. Jangan diubah.", "FIX-S-001"},
		{"nama", "Tidak", "Hanya untuk membantu membaca; diabaikan saat unggah.", "Ahmad Fauzi"},
		{"kelas", "Tidak", "Hanya untuk membantu membaca; diabaikan saat unggah.", "7A"},
		{"nomor_peserta", "Ya", "Nomor peserta ujian, unik. Baris yang dibiarkan kosong dilewati.", "07-001-0001"},
		{},
		{"Isi kolom nomor_peserta di lembar \"Nomor peserta\", lalu unggah di menu Siswa > Isi nomor peserta."},
		{"Lembar itu dikunci tanpa sandi agar kolom nis tidak tertimpa; kolom nomor_peserta tetap bisa diisi."},
	},
	buka: []string{"D"},
}

// TulisDaftarTanpaNomor menulis daftar siswa aktif tanpa nomor peserta, urut kelas lalu nama.
func (l *Layanan) TulisDaftarTanpaNomor(ctx context.Context, w io.Writer, f FormatImpor) error {
	rows, err := l.conn.QueryContext(ctx, `SELECT s.nis, s.nama, k.nama FROM siswa s JOIN kelas k ON k.id = s.kelas_id
WHERE s.aktif AND `+sqlTanpaNomor("s")+` ORDER BY k.tingkat, k.nama, s.nama, s.id`)
	if err != nil {
		return fmt.Errorf("master: daftar tanpa nomor: %w", err)
	}
	defer rows.Close()
	t := templateIsiNomor
	for rows.Next() {
		var nis, nama, kelas string
		if err := rows.Scan(&nis, &nama, &kelas); err != nil {
			return fmt.Errorf("master: baca daftar tanpa nomor: %w", err)
		}
		if f == FormatCSV {
			nama, kelas = amanSelCSV(nama), amanSelCSV(kelas)
		}
		t.isi = append(t.isi, []string{nis, nama, kelas, ""})
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("master: daftar tanpa nomor: %w", err)
	}
	return tulisTemplate(w, f, t)
}

// amanSelCSV mencegah sel teks dibaca sebagai rumus saat CSV dibuka di spreadsheet.
// Tidak dipakai untuk nis karena nis harus kembali persis saat diunggah.
func amanSelCSV(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}

// BacaIsiNomor membaca file isi nomor (kolom nis dan nomor_peserta) tanpa menyentuh DB.
func BacaIsiNomor(r io.Reader, f FormatImpor) ([]BarisIsiNomor, error) {
	mentah, err := bacaTabelImpor(r, f, spesIsiNomor)
	if err != nil {
		return nil, err
	}
	hasil := make([]BarisIsiNomor, 0, len(mentah))
	for _, b := range mentah {
		hasil = append(hasil, BarisIsiNomor{Baris: b.nomor, NIS: b.nilai["nis"], Nomor: b.nilai["nomor_peserta"]})
	}
	return hasil, nil
}

type siswaNomor struct {
	id               uint64
	nis, nomor, nama string
	kelas            string
	aktif            bool
}

// PratinjauIsiNomor memeriksa file terhadap DB tanpa menulis (maksimal 2 query).
func (l *Layanan) PratinjauIsiNomor(ctx context.Context, baris []BarisIsiNomor) (HasilIsiNomor, error) {
	if len(baris) > MaksBarisImpor {
		return HasilIsiNomor{}, fmt.Errorf("%w: jumlah baris melebihi batas %d", ErrFileImpor, MaksBarisImpor)
	}
	var hasil HasilIsiNomor
	galatBaris := func(b int, kolom, pesan string) {
		hasil.Galat = append(hasil.Galat, GalatBaris{Baris: b, Kolom: kolom, Pesan: pesan})
	}
	var terisi []BarisIsiNomor
	nisPertama := map[string]int{}
	nomorPertama := map[string]int{}
	var daftarNIS, daftarNomor []string
	for _, b := range baris {
		b.NIS, b.Nomor = strings.TrimSpace(b.NIS), strings.TrimSpace(b.Nomor)
		kunciNIS := strings.ToUpper(b.NIS)
		if awal, ada := nisPertama[kunciNIS]; ada {
			galatBaris(b.Baris, "nis", fmt.Sprintf("NIS duplikat dengan baris %d", awal))
			continue
		}
		nisPertama[kunciNIS] = b.Baris
		if b.Nomor == "" {
			hasil.Kosong++
			continue
		}
		if !NISSah(b.Nomor) {
			galatBaris(b.Baris, "nomor_peserta", "Nomor peserta harus 1..32 karakter A-Z, 0-9, ., /, atau -")
			continue
		}
		kunciNomor := strings.ToUpper(b.Nomor)
		if awal, ada := nomorPertama[kunciNomor]; ada {
			galatBaris(b.Baris, "nomor_peserta", fmt.Sprintf("Nomor peserta duplikat dengan baris %d", awal))
			continue
		}
		nomorPertama[kunciNomor] = b.Baris
		terisi = append(terisi, b)
		daftarNIS = append(daftarNIS, b.NIS)
		daftarNomor = append(daftarNomor, b.Nomor)
	}

	perNIS, err := l.muatSiswaNomor(ctx, "s.nis", daftarNIS)
	if err != nil {
		return HasilIsiNomor{}, err
	}
	perNomor, err := l.muatSiswaNomor(ctx, "s.nomor_peserta", daftarNomor)
	if err != nil {
		return HasilIsiNomor{}, err
	}
	for _, b := range terisi {
		s, ada := perNIS[strings.ToUpper(b.NIS)]
		switch {
		case !ada:
			galatBaris(b.Baris, "nis", "NIS tidak ditemukan")
		case s.nomor != "" && strings.EqualFold(s.nomor, b.Nomor):
			hasil.Sama++
		case s.nomor != "":
			galatBaris(b.Baris, "nomor_peserta", "Siswa ini sudah punya nomor "+s.nomor+". Ganti lewat Ubah siswa.")
		case !s.aktif:
			galatBaris(b.Baris, "nis", "Siswa tidak aktif")
		default:
			if lain, dipakai := perNomor[strings.ToUpper(b.Nomor)]; dipakai {
				galatBaris(b.Baris, "nomor_peserta", "Nomor peserta sudah dipakai "+lain.nama+" ("+lain.kelas+")")
				continue
			}
			hasil.Perubahan = append(hasil.Perubahan, PerubahanNomor{
				Baris: b.Baris, SiswaID: s.id, NIS: s.nis, Nama: s.nama, Kelas: s.kelas, Nomor: b.Nomor,
			})
		}
	}
	sort.SliceStable(hasil.Galat, func(i, j int) bool { return hasil.Galat[i].Baris < hasil.Galat[j].Baris })
	return hasil, nil
}

// muatSiswaNomor memetakan nilai kolom (nis atau nomor_peserta, huruf besar) ke siswa.
func (l *Layanan) muatSiswaNomor(ctx context.Context, kolom string, nilai []string) (map[string]siswaNomor, error) {
	out := make(map[string]siswaNomor, len(nilai))
	if len(nilai) == 0 {
		return out, nil
	}
	args := make([]any, len(nilai))
	for i, v := range nilai {
		args[i] = v
	}
	rows, err := l.conn.QueryContext(ctx, `SELECT s.id, s.nis, s.nomor_peserta, s.nama, k.nama, s.aktif
FROM siswa s JOIN kelas k ON k.id = s.kelas_id WHERE `+kolom+` IN (?`+strings.Repeat(",?", len(nilai)-1)+`)`, args...)
	if err != nil {
		return nil, fmt.Errorf("master: muat siswa isi nomor: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var s siswaNomor
		if err := rows.Scan(&s.id, &s.nis, &s.nomor, &s.nama, &s.kelas, &s.aktif); err != nil {
			return nil, fmt.Errorf("master: baca siswa isi nomor: %w", err)
		}
		kunci := s.nis
		if kolom != "s.nis" {
			kunci = s.nomor
		}
		out[strings.ToUpper(kunci)] = s
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("master: muat siswa isi nomor: %w", err)
	}
	return out, nil
}

// SimpanIsiNomor mengisi nomor peserta siswa aktif yang nomornya masih kosong, dalam satu
// transaksi dengan satu entri audit per siswa. Semua atau tidak sama sekali.
func (l *Layanan) SimpanIsiNomor(ctx context.Context, pelakuID uint64, isi map[uint64]string) (int, error) {
	if len(isi) == 0 {
		return 0, nil
	}
	if len(isi) > MaksBarisImpor {
		return 0, fmt.Errorf("%w: maksimal %d siswa sekali simpan", ErrInputSiswa, MaksBarisImpor)
	}
	ids := make([]uint64, 0, len(isi))
	bersih := make(map[uint64]string, len(isi))
	dipakai := map[string]bool{}
	for id, nomor := range isi {
		nomor = strings.TrimSpace(nomor)
		if !NISSah(nomor) {
			return 0, fmt.Errorf("%w: nomor peserta tidak sah", ErrInputSiswa)
		}
		if dipakai[strings.ToUpper(nomor)] {
			return 0, fmt.Errorf("%w: nomor peserta duplikat", ErrInputSiswa)
		}
		dipakai[strings.ToUpper(nomor)] = true
		bersih[id] = nomor
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	err := db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		args := make([]any, len(ids))
		for i, id := range ids {
			args[i] = id
		}
		var siap int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM siswa s WHERE s.aktif AND `+sqlTanpaNomor("s")+
			` AND s.id IN (?`+strings.Repeat(",?", len(ids)-1)+`) FOR UPDATE`, args...).Scan(&siap); err != nil {
			return fmt.Errorf("master: kunci siswa isi nomor: %w", err)
		}
		if siap != len(ids) {
			return ErrIsiNomorBerubah
		}
		for _, id := range ids {
			_, err := tx.ExecContext(ctx, `UPDATE siswa SET nomor_peserta = ? WHERE id = ?`, bersih[id], id)
			if nomorMySQL(err) == kodeDuplikat {
				return ErrIsiNomorBerubah
			}
			if err != nil {
				return fmt.Errorf("master: isi nomor peserta: %w", err)
			}
			if err := catatSiswa(ctx, tx, pelakuID, audit.AksiSiswaIsiNomor, id, map[string]any{"nomor_peserta": bersih[id]}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return len(ids), nil
}
