package perangkat

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLaptopSekolah(t *testing.T) {
	kasus := []struct {
		nama, jenis, aplikasi string
		ditandai, mau         bool
	}{
		{"laptop di alamat laptop", Laptop, "", true, true},
		{"laptop di alamat biasa", Laptop, "", false, false},
		{"HP browser di alamat laptop", HP, "", true, false},
		{"APK di alamat laptop tetap lewat bukti", HP, "1.2.1", true, false},
		{"penanda APK di laptop tetap lewat bukti", Laptop, "1.2.1", true, false},
		{"jenis kosong", "", "", true, false},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			var dapat bool
			var h http.Handler = http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				dapat = LaptopSekolah(r.Context(), k.jenis, k.aplikasi)
			})
			if k.ditandai {
				h = TandaiAlamatLaptop(h)
			}
			h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
			if dapat != k.mau {
				t.Fatalf("dapat %v, mau %v", dapat, k.mau)
			}
		})
	}
}
