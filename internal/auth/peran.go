package auth

import (
	"net/http"
	"strings"

	"cbt-go/internal/galat"
	"cbt-go/internal/httpx"
)

// WajibPeran mengizinkan request bila pelaku sudah login dan perannya termasuk dalam daftar.
// Daftar peran kosong menyebabkan panic saat middleware dirakit.
func WajibPeran(peran ...Peran) func(http.Handler) http.Handler {
	if len(peran) == 0 {
		panic("auth: WajibPeran membutuhkan minimal satu peran")
	}

	izin := make(map[Peran]struct{}, len(peran))
	for _, p := range peran {
		izin[p] = struct{}{}
	}
	tujuanLogin := "/login"
	if len(peran) == 1 && peran[0] == PeranSiswa {
		tujuanLogin = "/siswa/login"
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p, ok := PelakuDari(r.Context())
			if !ok {
				if strings.HasPrefix(r.URL.Path, "/api/") {
					httpx.TulisGalat(w, http.StatusUnauthorized, httpx.KodeBelumMasuk, "Silakan masuk terlebih dahulu")
					return
				}
				http.Redirect(w, r, tujuanLogin, http.StatusSeeOther)
				return
			}

			if _, boleh := izin[p.Peran]; !boleh {
				httpx.TulisGalatDomain(w, r, nil, galat.ErrTerlarang)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
