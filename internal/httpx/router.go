// Package httpx merangkai rute HTTP dan middleware.
package httpx

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
	"time"

	"cbt-go/internal/config"
	"cbt-go/internal/tampilan"
	"cbt-go/web"
)

type Deps struct {
	DB       *sql.DB
	Log      *slog.Logger
	Cfg      config.Config
	Renderer *tampilan.Renderer
	Rute     func(mux *http.ServeMux)
	Sesi     func(http.Handler) http.Handler
}

func NewRouter(d Deps) http.Handler {
	muxLuar := http.NewServeMux()
	muxLuar.HandleFunc("GET /healthz", healthz(d.DB))
	versiAset := ""
	if d.Renderer != nil {
		versiAset = d.Renderer.VersiAset()
	}
	muxLuar.Handle("GET /static/", asetStatis(web.Static(), versiAset))
	muxLuar.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		url := "/static/favicon.svg"
		if versiAset != "" {
			url += "?v=" + versiAset
		}
		http.Redirect(w, r, url, http.StatusMovedPermanently)
	})

	muxDalam := http.NewServeMux()
	if d.Rute != nil {
		d.Rute(muxDalam)
	}
	if d.Renderer != nil {
		muxDalam.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
			d.Renderer.Galat(w, http.StatusNotFound)
		})
	}

	var dalam http.Handler = muxDalam
	if d.Sesi != nil {
		dalam = d.Sesi(dalam)
	}
	muxLuar.Handle("/", dalam)

	// Semua rute yang mengubah state (POST/PUT/DELETE) terlindungi CSRF
	// berbasis header Sec-Fetch-Site / Origin (Go 1.25+).
	cop := http.NewCrossOriginProtection()
	return ipProxyLokal(RequestLog(d.Log, Recover(d.Log, securityHeaders(d.Cfg.CookieSecure, batasiBody(cop.Handler(muxLuar))))))
}

type kunciHTTPSProxy struct{}

// HTTPS melaporkan apakah klien terhubung lewat HTTPS: TLS langsung ke aplikasi, atau TLS yang
// diakhiri reverse proxy lokal tepercaya (lihat ipProxyLokal).
func HTTPS(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	v, _ := r.Context().Value(kunciHTTPSProxy{}).(bool)
	return v
}

// ipProxyLokal (G-152), untuk pemasangan di belakang reverse proxy: bila CBT_PROXY_LOKAL=1 dan koneksi
// datang dari reverse proxy di 127.0.0.1, IP klien diambil dari entri TERAKHIR
// X-Forwarded-For (yang ditambahkan Apache sendiri, tidak bisa dipalsukan klien).
// X-Forwarded-Proto dari proxy yang sama menandai HTTPS (HTTPS), dipakai bukti aplikasi
// agar asal server sama dengan URL https yang dipakai APK.
func ipProxyLokal(h http.Handler) http.Handler {
	if os.Getenv("CBT_PROXY_LOKAL") != "1" {
		return h
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err == nil && (host == "127.0.0.1" || host == "::1") {
			if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
				bagian := strings.Split(xff, ",")
				if ip := net.ParseIP(strings.TrimSpace(bagian[len(bagian)-1])); ip != nil {
					r.RemoteAddr = net.JoinHostPort(ip.String(), "0")
				}
			}
			if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
				bagian := strings.Split(proto, ",")
				if strings.EqualFold(strings.TrimSpace(bagian[len(bagian)-1]), "https") {
					r = r.WithContext(context.WithValue(r.Context(), kunciHTTPSProxy{}, true))
				}
			}
		}
		h.ServeHTTP(w, r)
	})
}

type asetCache struct {
	isi       []byte
	gzip      []byte
	etag      string
	contentTy string
}

func asetStatis(fsys fs.FS, versi string) http.Handler {
	cache := make(map[string]asetCache)
	_ = fs.WalkDir(fsys, ".", func(nama string, ent fs.DirEntry, err error) error {
		if err != nil || ent.IsDir() {
			return err
		}
		isi, err := fs.ReadFile(fsys, nama)
		if err != nil {
			return err
		}
		hash := sha256.Sum256(isi)
		ac := asetCache{isi: isi, etag: fmt.Sprintf("\"%x\"", hash)}
		ac.contentTy = mime.TypeByExtension(path.Ext(nama))
		if ac.contentTy == "" {
			ac.contentTy = http.DetectContentType(isi)
		}
		if asetBisaGzip(nama, ac.contentTy) {
			var buf bytes.Buffer
			zw := gzip.NewWriter(&buf)
			if _, err := zw.Write(isi); err == nil && zw.Close() == nil {
				ac.gzip = buf.Bytes()
			}
		}
		cache[nama] = ac
		return nil
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nama := strings.TrimPrefix(path.Clean(strings.TrimPrefix(r.URL.Path, "/static/")), "/")
		if nama == "." || strings.HasPrefix(nama, "../") {
			http.NotFound(w, r)
			return
		}
		ac, ok := cache[nama]
		if !ok {
			http.NotFound(w, r)
			return
		}
		versiCocok := versi != "" && r.URL.Query().Get("v") == versi
		if versiCocok {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else if strings.HasPrefix(nama, "fonts/") {
			w.Header().Set("Cache-Control", "public, max-age=2592000")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("ETag", ac.etag)
			if r.Header.Get("If-None-Match") == ac.etag {
				w.WriteHeader(http.StatusNotModified)
				return
			}
		}
		w.Header().Set("Content-Type", ac.contentTy)
		isi := ac.isi
		if len(ac.gzip) > 0 && menerimaGzip(r.Header.Get("Accept-Encoding")) {
			w.Header().Set("Content-Encoding", "gzip")
			w.Header().Set("Vary", "Accept-Encoding")
			isi = ac.gzip
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(isi)))
		_, _ = w.Write(isi)
	})
}

func asetBisaGzip(nama, contentType string) bool {
	if contentType == "" {
		return extGzip(path.Ext(nama))
	}
	contentType = strings.TrimSpace(strings.SplitN(contentType, ";", 2)[0])
	return contentType == "text/css" || contentType == "application/javascript" || contentType == "text/javascript" || contentType == "image/svg+xml"
}

func menerimaGzip(header string) bool {
	for _, bagian := range strings.Split(header, ",") {
		bagian = strings.TrimSpace(strings.ToLower(bagian))
		if bagian == "gzip" || strings.HasPrefix(bagian, "gzip;") {
			return !strings.Contains(bagian, "q=0")
		}
	}
	return false
}

func extGzip(ext string) bool {
	return ext == ".css" || ext == ".js" || ext == ".svg"
}

func healthz(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		status, code := "ok", http.StatusOK
		if db == nil || db.PingContext(ctx) != nil {
			status, code = "db_down", http.StatusServiceUnavailable
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": status})
	}
}

const cspBawaan = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'"

// Batas body bawaan. Tanpa ini ParseForm menerima 10 MB per permintaan, termasuk di halaman
// login yang terbuka. Handler boleh memasang batas yang lebih kecil. Multipart (unggah berkas)
// lebih longgar; berkas terbesar yang diterima adalah foto latar 8 MiB.
const (
	MaksBodyForm      = 1 << 20
	MaksBodyMultipart = 10 << 20
	MaksBodyLogin     = 16 << 10
)

func batasiBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body != nil && r.Body != http.NoBody {
			batas := int64(MaksBodyForm)
			jenis, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if jenis == "multipart/form-data" {
				batas = MaksBodyMultipart
			}
			if r.URL.Path == "/login" || r.URL.Path == "/siswa/login" {
				batas = MaksBodyLogin
			}
			r.Body = http.MaxBytesReader(w, r.Body, batas)
		}
		next.ServeHTTP(w, r)
	})
}

// halamanStaf: halaman berisi data siswa dan nilai, tidak boleh tersimpan di cache browser.
func halamanStaf(p string) bool {
	return p == "/admin" || p == "/guru" || strings.HasPrefix(p, "/admin/") || strings.HasPrefix(p, "/guru/")
}

// securityHeaders memasang header bawaan. HSTS hanya bila aplikasi dilayani lewat HTTPS (https true),
// karena ujian lewat LAN memakai HTTP.
func securityHeaders(https bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Content-Security-Policy", cspBawaan)
		if https {
			h.Set("Strict-Transport-Security", "max-age=2592000")
		}
		if halamanStaf(r.URL.Path) {
			h.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}
