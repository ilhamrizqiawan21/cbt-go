// Package httpx merangkai rute HTTP dan middleware.
package httpx

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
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
	muxLuar.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(web.Static())))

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
	return RequestLog(d.Log, Recover(d.Log, securityHeaders(cop.Handler(muxLuar))))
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

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Content-Security-Policy", cspBawaan)
		next.ServeHTTP(w, r)
	})
}
