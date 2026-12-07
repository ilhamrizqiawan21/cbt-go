package auth

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"cbt-go/internal/httpx"
)

// Sesi memasang pelaku bila cookie sah; otorisasi tetap tugas middleware peran.
func Sesi(p Penyimpan, aman bool, log *slog.Logger) func(http.Handler) http.Handler {
	if log == nil {
		log = slog.Default()
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(NamaCookie)
			if errors.Is(err, http.ErrNoCookie) {
				next.ServeHTTP(w, r)
				return
			}
			if err != nil {
				httpx.TulisGalatDomain(w, r, log, err)
				return
			}
			pelaku, err := p.Cari(r.Context(), cookie.Value)
			if errors.Is(err, ErrSesiKedaluwarsa) {
				HapusCookie(w, aman)
				next.ServeHTTP(w, r)
				return
			}
			if err != nil {
				httpx.TulisGalatDomain(w, r, log, err)
				return
			}
			next.ServeHTTP(w, r.WithContext(DenganPelaku(r.Context(), pelaku)))
		})
	}
}

// TulisCookie menerbitkan cookie sesi dengan kedaluwarsa dari database.
func TulisCookie(w http.ResponseWriter, t SesiTerbit, aman bool) {
	http.SetCookie(w, &http.Cookie{Name: NamaCookie, Value: t.Token, Path: "/", Expires: t.Kedaluwarsa, HttpOnly: true, Secure: aman, SameSite: http.SameSiteLaxMode})
}

// HapusCookie menghapus cookie dengan path dan atribut keamanan yang sama.
func HapusCookie(w http.ResponseWriter, aman bool) {
	http.SetCookie(w, &http.Cookie{Name: NamaCookie, Value: "", Path: "/", Expires: time.Unix(1, 0), MaxAge: -1, HttpOnly: true, Secure: aman, SameSite: http.SameSiteLaxMode})
}
