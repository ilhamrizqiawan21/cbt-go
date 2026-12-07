package perangkat

import "strings"

// Jenis menentukan skema ujian (HP atau Laptop) dari User-Agent.
func Jenis(userAgent string) string {
	// User-Agent bisa dipalsukan oleh klien; ini hanya penghalang ringan.
	ua := strings.ToLower(userAgent)
	for _, penanda := range []string{"android", "iphone", "ipad", "ipod"} {
		if strings.Contains(ua, penanda) {
			return HP
		}
	}
	return Laptop
}
