package halaman

import (
	"net/http"

	"cbt-go/internal/auth"
)

// Pasang mendaftarkan semua rute halaman publik dan staf ke mux.
func Pasang(mux *http.ServeMux, d Deps) {
	mux.HandleFunc("GET /{$}", tanganiRoot)
	mux.HandleFunc("GET /login", tanganiLoginGet(d))
	mux.HandleFunc("POST /login", tanganiLoginPost(d))
	mux.HandleFunc("POST /logout", tanganiLogoutPost(d))

	mux.Handle("GET /admin", auth.WajibPeran(auth.PeranAdmin)(tanganiBeranda(d, "beranda-admin", "/admin")))
	mux.Handle("GET /guru", auth.WajibPeran(auth.PeranGuru)(tanganiBeranda(d, "beranda-guru", "/guru")))
}
