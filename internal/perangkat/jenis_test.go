package perangkat

import "testing"

func TestJenis(t *testing.T) {
	kasus := []struct {
		nama string
		ua   string
		want string
	}{
		{
			nama: "Exambro Android WebView",
			ua:   "Mozilla/5.0 (Linux; Android 11; SM-A125F Build/RP1A.200720.012; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/114.0.5735.196 Mobile Safari/537.36",
			want: HP,
		},
		{
			nama: "Chrome Android",
			ua:   "Mozilla/5.0 (Linux; Android 13; Pixel 6) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.6099.144 Mobile Safari/537.36",
			want: HP,
		},
		{
			nama: "Samsung Internet",
			ua:   "Mozilla/5.0 (Linux; Android 12; SAMSUNG SM-A528B) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/23.0 Chrome/115.0.0.0 Mobile Safari/537.36",
			want: HP,
		},
		{
			nama: "Tablet Android tanpa Mobile",
			ua:   "Mozilla/5.0 (Linux; Android 12; SM-T505) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/118.0.0.0 Safari/537.36",
			want: HP,
		},
		{
			nama: "Safari iPhone",
			ua:   "Mozilla/5.0 (iPhone; CPU iPhone OS 17_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.1 Mobile/15E148 Safari/604.1",
			want: HP,
		},
		{
			nama: "Safari iPad UA lama",
			ua:   "Mozilla/5.0 (iPad; CPU OS 12_5_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/12.1.2 Mobile/15E148 Safari/604.1",
			want: HP,
		},
		{
			nama: "Safari iPod",
			ua:   "Mozilla/5.0 (iPod touch; CPU iPhone OS 15_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/15.0 Mobile/15E148 Safari/604.1",
			want: HP,
		},
		{
			nama: "Huruf besar kecil campur ANDROID",
			ua:   "Mozilla/5.0 (Linux; ANDROID 10; Redmi Note 8) AppleWebKit/537.36 Chrome/110.0.0.0 Mobile Safari/537.36",
			want: HP,
		},
		{
			nama: "SEB Windows",
			ua:   "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36 SEB/3.6.0",
			want: Laptop,
		},
		{
			nama: "SEB macOS",
			ua:   "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) SEB/3.3.2",
			want: Laptop,
		},
		{
			nama: "Chrome Windows",
			ua:   "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36",
			want: Laptop,
		},
		{
			nama: "Firefox Linux",
			ua:   "Mozilla/5.0 (X11; Ubuntu; Linux x86_64; rv:125.0) Gecko/20100101 Firefox/125.0",
			want: Laptop,
		},
		{
			nama: "Edge Windows",
			ua:   "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36 Edg/124.0.0.0",
			want: Laptop,
		},
		{
			// Keterbatasan yang diterima (G-046): iPadOS mode desktop mengirim UA Macintosh.
			nama: "iPadOS mode desktop Macintosh",
			ua:   "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.4 Safari/605.1.15",
			want: Laptop,
		},
		{
			nama: "String kosong",
			ua:   "",
			want: Laptop,
		},
	}

	for _, tc := range kasus {
		t.Run(tc.nama, func(t *testing.T) {
			got := Jenis(tc.ua)
			if got != HP && got != Laptop {
				t.Fatalf("Jenis(%q) = %q, di luar {HP, Laptop}", tc.ua, got)
			}
			if got != tc.want {
				t.Fatalf("Jenis(%q) = %q, ingin %q", tc.ua, got, tc.want)
			}
		})
	}
}
