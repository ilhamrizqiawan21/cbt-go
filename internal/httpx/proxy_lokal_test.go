package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIPProxyLokal_HTTPS(t *testing.T) {
	kasus := []struct {
		nama, env, remote, proto string
		https                    bool
	}{
		{"proxy lokal https", "1", "127.0.0.1:5000", "https", true},
		{"proxy lokal ipv6", "1", "[::1]:5000", "HTTPS", true},
		{"entri terakhir dipakai", "1", "127.0.0.1:5000", "https, http", false},
		{"proxy lokal http", "1", "127.0.0.1:5000", "http", false},
		{"klien luar memalsukan", "1", "203.0.113.9:5000", "https", false},
		{"proxy lokal mati", "", "127.0.0.1:5000", "https", false},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			t.Setenv("CBT_PROXY_LOKAL", k.env)
			var dapat bool
			h := ipProxyLokal(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { dapat = HTTPS(r) }))
			r := httptest.NewRequest(http.MethodGet, "http://cbt.example/", nil)
			r.RemoteAddr = k.remote
			r.Header.Set("X-Forwarded-Proto", k.proto)
			h.ServeHTTP(httptest.NewRecorder(), r)
			if dapat != k.https {
				t.Fatalf("HTTPS=%v, mau %v", dapat, k.https)
			}
		})
	}
}
