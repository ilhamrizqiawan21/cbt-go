package httpx

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
)

// Recover menangkap panic di handler, mencatat stack trace ke log, dan membalas 500 tanpa membocorkan detail.
func Recover(log *slog.Logger, next http.Handler) http.Handler {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pw := &pencatatStatus{ResponseWriter: w, status: http.StatusOK}
		defer func() {
			v := recover()
			if v == nil {
				return
			}
			if v == http.ErrAbortHandler {
				panic(v)
			}
			log.Error("panic",
				"id", RequestID(r.Context()),
				"nilai", fmt.Sprint(v),
				"stack", string(debug.Stack()),
			)
			if pw.sudahTulis {
				return
			}
			if strings.HasPrefix(r.URL.Path, "/api/") {
				TulisGalat(w, http.StatusInternalServerError, KodeInternal, "Terjadi kesalahan pada server")
				return
			}
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("Terjadi kesalahan pada server"))
		}()

		next.ServeHTTP(pw, r)
	})
}
