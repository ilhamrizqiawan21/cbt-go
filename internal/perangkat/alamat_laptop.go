package perangkat

import (
	"context"
	"net/http"
)

type kunciAlamatLaptop struct{}

// TandaiAlamatLaptop menandai semua permintaan yang diterima di alamat khusus laptop sekolah
// (ADDR_LAPTOP, G-135). Tanda berasal dari listener server, bukan dari header klien.
func TandaiAlamatLaptop(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), kunciAlamatLaptop{}, true)))
	})
}

// LaptopSekolah: permintaan ini boleh mengerjakan ujian tanpa APK karena masuk lewat alamat
// khusus laptop dan sesi login-nya terbaca sebagai browser laptop. HP tetap wajib APK. Jenis
// berasal dari User-Agent, jadi "situs desktop" di HP lolos di sini; alamat khusus harus
// ditutup dari Wi-Fi siswa di router atau firewall.
func LaptopSekolah(ctx context.Context, jenis, aplikasi string) bool {
	ditandai, _ := ctx.Value(kunciAlamatLaptop{}).(bool)
	return ditandai && jenis == Laptop && aplikasi == ""
}
