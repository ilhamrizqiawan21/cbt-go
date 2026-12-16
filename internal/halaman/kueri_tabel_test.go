package halaman

import (
	"net/url"
	"strings"
	"testing"
)

func spesUji() spesKueri {
	return spesKueri{
		Urut:   []string{"nama", "kode"},
		Saring: map[string][]string{"status": {"aktif", "nonaktif"}, "bebas": nil},
	}
}

func TestBacaKueri_BawaanDanNilaiSah(t *testing.T) {
	k, galat := bacaKueri(url.Values{}, spesUji())
	if galat != "" || k.Urut != "nama" || k.Turun || k.Halaman != 1 || k.Cari != "" {
		t.Fatalf("bawaan salah: %+v %q", k, galat)
	}
	q := url.Values{"cari": {"  Budi  "}, "urut": {"kode"}, "arah": {"turun"}, "hal": {"3"}, "status": {"aktif"}, "bebas": {"apa saja"}}
	k, galat = bacaKueri(q, spesUji())
	if galat != "" || k.Cari != "Budi" || k.Urut != "kode" || !k.Turun || k.Halaman != 3 || k.Saring.Get("status") != "aktif" || k.Saring.Get("bebas") != "apa saja" {
		t.Fatalf("nilai sah salah dibaca: %+v %q", k, galat)
	}
	if k, _ = bacaKueri(url.Values{"hal": {"-4"}}, spesUji()); k.Halaman != 1 {
		t.Errorf("halaman < 1 harus menjadi 1, dapat %d", k.Halaman)
	}
	if k, _ = bacaKueri(url.Values{"hal": {"abc"}}, spesUji()); k.Halaman != 1 {
		t.Errorf("halaman bukan angka harus menjadi 1, dapat %d", k.Halaman)
	}
}

func TestBacaKueri_TidakSahDitolak(t *testing.T) {
	for nama, q := range map[string]url.Values{
		"urut tak dikenal":      {"urut": {"nama; DROP TABLE siswa"}},
		"urut kolom lain":       {"urut": {"password_hash"}},
		"arah tak dikenal":      {"arah": {"menyamping"}},
		"filter di luar daftar": {"status": {"hantu"}},
		"cari terlalu panjang":  {"cari": {strings.Repeat("a", 101)}},
	} {
		k, galat := bacaKueri(q, spesUji())
		if galat == "" {
			t.Errorf("%s: harus ditolak", nama)
		}
		if k.Urut != "nama" || k.Cari != "" || k.Saring.Get("status") != "" {
			t.Errorf("%s: kueri tidak sah harus jatuh ke bawaan, dapat %+v", nama, k)
		}
	}
	// 100 rune persis masih sah (hitung rune, bukan byte).
	if _, galat := bacaKueri(url.Values{"cari": {strings.Repeat("é", 100)}}, spesUji()); galat != "" {
		t.Errorf("100 rune harus sah: %q", galat)
	}
}

func TestKueriTabel_URLMempertahankanSemua(t *testing.T) {
	k, _ := bacaKueri(url.Values{"cari": {"a&b"}, "urut": {"kode"}, "arah": {"turun"}, "hal": {"2"}, "status": {"aktif"}}, spesUji())
	got := k.URL("/admin/x", nil)
	u, _ := url.Parse(got)
	v := u.Query()
	if u.Path != "/admin/x" || v.Get("cari") != "a&b" || v.Get("urut") != "kode" || v.Get("arah") != "turun" || v.Get("hal") != "2" || v.Get("status") != "aktif" {
		t.Fatalf("URL = %q", got)
	}
	// Nilai bawaan tidak ditulis agar URL bersih.
	k, _ = bacaKueri(url.Values{}, spesUji())
	if got := k.URL("/admin/x", nil); got != "/admin/x" {
		t.Errorf("URL bawaan = %q", got)
	}
	// Mengubah filter/pencarian mengembalikan ke halaman 1.
	k, _ = bacaKueri(url.Values{"hal": {"4"}, "cari": {"x"}}, spesUji())
	if got := k.URL("/admin/x", map[string]string{"cari": "baru", "hal": ""}); strings.Contains(got, "hal=") || !strings.Contains(got, "cari=baru") {
		t.Errorf("ubah cari harus membuang hal: %q", got)
	}
}

func TestKueriTabel_KepalaUrut(t *testing.T) {
	k, _ := bacaKueri(url.Values{"hal": {"3"}, "status": {"aktif"}}, spesUji())
	nama := k.Kepala("/admin/x", "nama", "Nama")
	if nama.Arah != "ascending" || !strings.Contains(nama.Href, "arah=turun") || strings.Contains(nama.Href, "hal=") || !strings.Contains(nama.Href, "status=aktif") {
		t.Errorf("kolom aktif naik: %+v", nama)
	}
	kode := k.Kepala("/admin/x", "kode", "Kode")
	if kode.Arah != "none" || !strings.Contains(kode.Href, "urut=kode") || strings.Contains(kode.Href, "arah=") {
		t.Errorf("kolom lain: %+v", kode)
	}
	k, _ = bacaKueri(url.Values{"urut": {"nama"}, "arah": {"turun"}}, spesUji())
	if h := k.Kepala("/admin/x", "nama", "Nama"); h.Arah != "descending" || strings.Contains(h.Href, "arah=turun") {
		t.Errorf("turun -> klik kembali ke naik (bawaan, tanpa param): %+v", h)
	}
}

func TestKueriTabel_Halaman(t *testing.T) {
	k, _ := bacaKueri(url.Values{"hal": {"2"}, "cari": {"x"}}, spesUji())
	h := k.Halamani("/admin/x", 120, 50)
	if h.Jumlah != 3 || h.Aktif != 2 || h.Mulai != 51 || h.Akhir != 100 || h.Awal != 50 || h.Batas != 100 {
		t.Fatalf("halaman 2/3: %+v", h)
	}
	if !strings.Contains(h.Sebelumnya, "cari=x") || strings.Contains(h.Sebelumnya, "hal=") || !strings.Contains(h.Berikutnya, "hal=3") {
		t.Errorf("tautan: seb=%q ber=%q", h.Sebelumnya, h.Berikutnya)
	}
	// Halaman melewati akhir dijepit ke halaman terakhir.
	k, _ = bacaKueri(url.Values{"hal": {"99"}}, spesUji())
	if h = k.Halamani("/admin/x", 120, 50); h.Aktif != 3 || h.Mulai != 101 || h.Akhir != 120 || h.Berikutnya != "" {
		t.Errorf("jepit: %+v", h)
	}
	if h = k.Halamani("/admin/x", 0, 50); h.Jumlah != 0 || h.Mulai != 0 || h.Akhir != 0 || h.Batas != 0 {
		t.Errorf("kosong: %+v", h)
	}
	if got := potongHalaman([]int{1, 2, 3, 4, 5}, infoHalaman{Awal: 2, Batas: 4}); len(got) != 2 || got[0] != 3 {
		t.Errorf("potongHalaman = %v", got)
	}
}

func TestCocokCari(t *testing.T) {
	if !cocokCari("budi", "Budi Santoso", "b-01") || !cocokCari("B-01", "Budi", "b-01") {
		t.Error("harus cocok tanpa membedakan huruf besar/kecil")
	}
	if cocokCari("zzz", "Budi", "b-01") {
		t.Error("tidak boleh cocok")
	}
	// % dan _ literal, bukan wildcard.
	if cocokCari("%", "Budi", "b-01") || cocokCari("_", "Budi", "b-01") || !cocokCari("%", "100% jujur") {
		t.Error("% dan _ harus diperlakukan literal")
	}
	if !cocokCari("", "apa saja") {
		t.Error("cari kosong cocok semua")
	}
}
