package httpx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net"
	"net/http"
	"regexp"
	"time"
)

type ctxKeyRequestID struct{}

var polaRequestID = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)

// RequestID mengembalikan request ID dari context atau string kosong bila tidak ada.
func RequestID(ctx context.Context) string {
	if id, ok := ctx.Value(ctxKeyRequestID{}).(string); ok {
		return id
	}
	return ""
}

// RequestLog mencatat satu baris log JSON per request tanpa membocorkan rahasia.
func RequestLog(log *slog.Logger, next http.Handler) http.Handler {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mulai := time.Now()
		id := ambilAtauBuatRequestID(r.Header.Get("X-Request-Id"))

		w.Header().Set("X-Request-Id", id)
		ctx := context.WithValue(r.Context(), ctxKeyRequestID{}, id)
		r = r.WithContext(ctx)

		pw := &pencatatStatus{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(pw, r)

		log.Info("request",
			"id", id,
			"metode", r.Method,
			"path", r.URL.Path,
			"status", pw.status,
			"durasi_ms", time.Since(mulai).Milliseconds(),
			"ip", ekstrakIP(r.RemoteAddr),
		)
	})
}

func ambilAtauBuatRequestID(kandidat string) string {
	if polaRequestID.MatchString(kandidat) {
		return kandidat
	}
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func ekstrakIP(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err == nil {
		return host
	}
	return remoteAddr
}

type pencatatStatus struct {
	http.ResponseWriter
	status     int
	sudahTulis bool
}

func (p *pencatatStatus) WriteHeader(code int) {
	if !p.sudahTulis {
		p.status = code
		p.sudahTulis = true
	}
	p.ResponseWriter.WriteHeader(code)
}

func (p *pencatatStatus) Write(b []byte) (int, error) {
	if !p.sudahTulis {
		p.status = http.StatusOK
		p.sudahTulis = true
	}
	return p.ResponseWriter.Write(b)
}

func (p *pencatatStatus) Flush() {
	if f, ok := p.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (p *pencatatStatus) Unwrap() http.ResponseWriter {
	return p.ResponseWriter
}
