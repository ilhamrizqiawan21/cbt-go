package bank

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"
)

func nullJSON(b json.RawMessage) bool {
	b = bytes.TrimSpace(b)
	return len(b) == 0 || bytes.Equal(b, []byte("null"))
}

// namaUnik menutup perilaku decoder yang menimpa properti JSON berulang.
func namaUnik(d *json.Decoder) error {
	token, err := d.Token()
	if err != nil {
		return err
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	names := map[string]bool{}
	for d.More() {
		if delim == '{' {
			k, err := d.Token()
			if err != nil {
				return err
			}
			name, ok := k.(string)
			lower := strings.ToLower(name)
			if !ok || name != lower || names[lower] {
				return fmt.Errorf("nama properti harus huruf kecil dan tidak berulang")
			}
			names[lower] = true
		}
		if err := namaUnik(d); err != nil {
			return err
		}
	}
	_, err = d.Token()
	return err
}
func decode(b json.RawMessage, v any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	if err := namaUnik(d); err != nil {
		return fmt.Errorf("JSON tidak sah: %w", err)
	}
	if _, err := d.Token(); err != io.EOF {
		if err != nil {
			return fmt.Errorf("sisa JSON: %w", err)
		}
		return fmt.Errorf("nilai JSON berlebih")
	}
	d = json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return fmt.Errorf("bentuk JSON tidak sah: %w", err)
	}
	return nil
}
func teksSah(s string, maks int) bool {
	n := utf8.RuneCountInString(strings.TrimSpace(s))
	return n >= 1 && n <= maks
}
func idPG(s string) bool { return s == "A" || s == "B" || s == "C" || s == "D" || s == "E" }

// namaGambar: nama berkas acak 128 bit hex + ekstensi yang dihasilkan internal/gambar.
var namaGambar = regexp.MustCompile(`^[0-9a-f]{32}\.(jpg|png)$`)

func idJodoh(s string) bool {
	if len(s) < 1 || len(s) > MaksPanjangIDItem {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}
func opsiJodoh(b json.RawMessage) (OpsiJodoh, error) {
	var o OpsiJodoh
	if err := decode(b, &o); err != nil {
		return o, err
	}
	ids := map[string]bool{}
	for _, items := range [][]ItemJodoh{o.Kiri, o.Kanan} {
		if len(items) < 1 || len(items) > MaksPasangan {
			return o, fmt.Errorf("jumlah item menjodohkan harus 1 sampai %d", MaksPasangan)
		}
		for _, item := range items {
			if !idJodoh(item.ID) || ids[item.ID] {
				return o, fmt.Errorf("id item tidak sah atau berulang")
			}
			ids[item.ID] = true
			if !teksSah(item.Teks, MaksTeksJodoh) {
				return o, fmt.Errorf("panjang teks item tidak sah")
			}
		}
	}
	return o, nil
}
func pasangan(b json.RawMessage, o OpsiJodoh, lengkap bool) error {
	var m map[string]string
	if err := decode(b, &m); err != nil {
		return err
	}
	if m == nil {
		return fmt.Errorf("pemetaan harus objek")
	}
	if lengkap && len(m) != len(o.Kiri) {
		return fmt.Errorf("kunci harus memuat setiap id kiri")
	}
	kiri, kanan := map[string]bool{}, map[string]bool{}
	for _, v := range o.Kiri {
		kiri[v.ID] = true
	}
	for _, v := range o.Kanan {
		kanan[v.ID] = true
	}
	for k, v := range m {
		if !kiri[k] || !kanan[v] {
			return fmt.Errorf("pemetaan memuat id yang tidak ada")
		}
	}
	return nil
}

// Validasi memeriksa opsi dan kunci; error membungkus sentinel sesuai field.
func Validasi(tipe Tipe, opsi, kunci json.RawMessage) error {
	switch tipe {
	case TipePG:
		var o []OpsiPG
		if err := decode(opsi, &o); err != nil {
			return fmt.Errorf("%w: %w", ErrOpsiTidakSah, err)
		}
		if len(o) != 4 && len(o) != 5 {
			return fmt.Errorf("%w: PG harus memiliki empat atau lima opsi", ErrOpsiTidakSah)
		}
		for i, v := range o {
			if v.ID != IDOpsiPGMaks[i] {
				return fmt.Errorf("%w: id harus berurutan dari A tanpa celah", ErrOpsiTidakSah)
			}
			if v.Gambar != "" && !namaGambar.MatchString(v.Gambar) {
				return fmt.Errorf("%w: nama gambar opsi tidak sah", ErrOpsiTidakSah)
			}
			if !teksSah(v.Teks, MaksTeksOpsiPG) && !(v.Gambar != "" && strings.TrimSpace(v.Teks) == "") {
				return fmt.Errorf("%w: teks opsi wajib 1..%d karakter (boleh kosong bila ada gambar)", ErrOpsiTidakSah, MaksTeksOpsiPG)
			}
		}
		var key string
		if err := decode(kunci, &key); err != nil {
			return fmt.Errorf("%w: %w", ErrKunciTidakSah, err)
		}
		if !idPG(key) || key > IDOpsiPGMaks[len(o)-1] {
			return fmt.Errorf("%w: kunci PG harus salah satu id opsi", ErrKunciTidakSah)
		}
	case TipeMenjodohkan:
		o, err := opsiJodoh(opsi)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrOpsiTidakSah, err)
		}
		if err := pasangan(kunci, o, true); err != nil {
			return fmt.Errorf("%w: %w", ErrKunciTidakSah, err)
		}
	case TipeEssayKertas:
		if !nullJSON(opsi) {
			return fmt.Errorf("%w: opsi essay kertas harus null", ErrOpsiTidakSah)
		}
		if !nullJSON(kunci) {
			return fmt.Errorf("%w: kunci essay kertas harus null", ErrKunciTidakSah)
		}
	case TipeBenarSalah:
		if !nullJSON(opsi) {
			return fmt.Errorf("%w: opsi benar/salah harus null", ErrOpsiTidakSah)
		}
		var key string
		if err := decode(kunci, &key); err != nil {
			return fmt.Errorf("%w: %w", ErrKunciTidakSah, err)
		}
		if key != KunciBenar && key != KunciSalah {
			return fmt.Errorf("%w: kunci benar/salah harus %q atau %q", ErrKunciTidakSah, KunciBenar, KunciSalah)
		}
	case TipeEssayKetik:
		if !nullJSON(opsi) {
			return fmt.Errorf("%w: opsi essay ketik harus null", ErrOpsiTidakSah)
		}
		if !nullJSON(kunci) {
			return fmt.Errorf("%w: kunci essay ketik harus null", ErrKunciTidakSah)
		}
	default:
		return fmt.Errorf("%w: tipe soal tidak didukung", ErrTipeTidakDikenal)
	}
	return nil
}

// ValidasiJawaban menerima null untuk mengosongkan jawaban dan pemetaan sebagian.
func ValidasiJawaban(tipe Tipe, opsi, isi json.RawMessage) error {
	if tipe != TipePG && tipe != TipeMenjodohkan && tipe != TipeEssayKertas && tipe != TipeBenarSalah && tipe != TipeEssayKetik {
		return fmt.Errorf("%w: tipe soal tidak didukung", ErrJawabanTidakSah)
	}
	if nullJSON(isi) {
		return nil
	}
	switch tipe {
	case TipePG:
		var id string
		if err := decode(isi, &id); err != nil {
			return fmt.Errorf("%w: %w", ErrJawabanTidakSah, err)
		}
		if !idPG(id) {
			return fmt.Errorf("%w: jawaban PG harus A sampai E", ErrJawabanTidakSah)
		}
		jumlah := 4 // tanpa opsi di tangan (null), terima A-D seperti sebelum opsi E
		if !nullJSON(opsi) {
			var o []OpsiPG
			if err := decode(opsi, &o); err != nil || len(o) < 4 || len(o) > 5 {
				return fmt.Errorf("%w: opsi soal tidak terbaca", ErrJawabanTidakSah)
			}
			jumlah = len(o)
		}
		if id > IDOpsiPGMaks[jumlah-1] {
			return fmt.Errorf("%w: jawaban PG bukan id opsi soal ini", ErrJawabanTidakSah)
		}
	case TipeBenarSalah:
		var v string
		if err := decode(isi, &v); err != nil {
			return fmt.Errorf("%w: %w", ErrJawabanTidakSah, err)
		}
		if v != KunciBenar && v != KunciSalah {
			return fmt.Errorf("%w: jawaban benar/salah harus %q atau %q", ErrJawabanTidakSah, KunciBenar, KunciSalah)
		}
	case TipeEssayKetik:
		var v string
		if err := decode(isi, &v); err != nil {
			return fmt.Errorf("%w: %w", ErrJawabanTidakSah, err)
		}
		if n := utf8.RuneCountInString(v); n > MaksJawabanEssay {
			return fmt.Errorf("%w: jawaban essay maksimal %d karakter", ErrJawabanTidakSah, MaksJawabanEssay)
		}
	case TipeMenjodohkan:
		o, err := opsiJodoh(opsi)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrJawabanTidakSah, err)
		}
		if err := pasangan(isi, o, false); err != nil {
			return fmt.Errorf("%w: %w", ErrJawabanTidakSah, err)
		}
	case TipeEssayKertas:
		return fmt.Errorf("%w: essay kertas hanya menerima null", ErrJawabanTidakSah)
	}
	return nil
}

// TanpaKunci menyalin field siswa dan buffer opsi tanpa kunci atau bobot.
func TanpaKunci(s Soal) SoalSiswa {
	opsi := append(json.RawMessage(nil), s.Opsi...)
	if len(bytes.TrimSpace(opsi)) == 0 {
		opsi = nil
	}
	return SoalSiswa{ID: s.ID, Urutan: s.Urutan, Tipe: s.Tipe, Pertanyaan: s.Pertanyaan, ArahTeks: s.ArahTeks, Gambar: s.Gambar, Opsi: opsi}
}
