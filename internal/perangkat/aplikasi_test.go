package perangkat

import "testing"

func TestAplikasi(t *testing.T) {
	const webview = "Mozilla/5.0 (Linux; Android 10; SM-N960F Build/QP1A.190711.020; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/159.0.8154.58 Mobile Safari/537.36"
	kasus := []struct {
		nama string
		ua   string
		want string
	}{
		{"APK sekolah", webview + " CBTGoUjian/1.0.0", "1.0.0"},
		{"APK sekolah versi dua digit", webview + " CBTGoUjian/12.3.10", "12.3.10"},
		{"penanda di tengah", "Mozilla/5.0 CBTGoUjian/2.1 (Linux; Android 13)", "2.1"},
		{"Exambro tanpa penanda", webview, ""},
		{"Chrome Android", "Mozilla/5.0 (Linux; Android 13; Pixel 6) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Mobile Safari/537.36", ""},
		{"penanda tanpa versi", webview + " CBTGoUjian/", ""},
		{"penanda versi bukan angka", webview + " CBTGoUjian/abc", ""},
		{"huruf kecil tidak diterima", webview + " cbtgoujian/1.0.0", ""},
		{"versi terpotong pada karakter asing", webview + " CBTGoUjian/1.0.0-beta", "1.0.0"},
		{"versi terlalu panjang dipotong", webview + " CBTGoUjian/1.2.3.4.5.6.7.8.9.10.11", "1.2.3.4.5.6.7.8.9.10"},
		{"kosong", "", ""},
	}
	for _, tc := range kasus {
		t.Run(tc.nama, func(t *testing.T) {
			if got := Aplikasi(tc.ua); got != tc.want {
				t.Fatalf("Aplikasi(%q) = %q, ingin %q", tc.ua, got, tc.want)
			}
		})
	}
}

func TestVersiDiBawah(t *testing.T) {
	kasus := []struct {
		versi, minimal string
		want           bool
	}{
		{"1.0.0", "1.0.0", false},
		{"1.0.0", "1.0.1", true},
		{"1.10.0", "1.9.9", false},
		{"2", "1.9", false},
		{"1.0", "1.0.1", true},
		{"", "1.0.0", true},
		{"1.0.0", "", false},
	}
	for _, tc := range kasus {
		if got := VersiDiBawah(tc.versi, tc.minimal); got != tc.want {
			t.Errorf("VersiDiBawah(%q, %q) = %v, ingin %v", tc.versi, tc.minimal, got, tc.want)
		}
	}
}
