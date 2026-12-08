package halaman

import (
	"strings"

	"cbt-go/internal/auth"
)

var menuPerPeran = map[auth.Peran][]ItemMenu{
	auth.PeranAdmin: {
		{Label: "Beranda", Href: "/admin", Ikon: "i-house"},
	},
	auth.PeranGuru: {
		{Label: "Beranda", Href: "/guru", Ikon: "i-house"},
	},
}

// MenuUntuk mengembalikan menu sidebar untuk peran, menandai item aktif per segmen path.
func MenuUntuk(peran auth.Peran, path string) []ItemMenu {
	sumber, ok := menuPerPeran[peran]
	if !ok {
		return nil
	}
	hasil := make([]ItemMenu, len(sumber))
	for i, item := range sumber {
		item.Aktif = path == item.Href || strings.HasPrefix(path, item.Href+"/")
		hasil[i] = item
	}
	return hasil
}
