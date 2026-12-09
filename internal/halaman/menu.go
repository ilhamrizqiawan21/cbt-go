package halaman

import (
	"strings"

	"cbt-go/internal/auth"
)

var menuPerPeran = map[auth.Peran][]ItemMenu{
	auth.PeranAdmin: {
		{Label: "Beranda", Href: "/admin", Ikon: "i-house"},
		{Label: "Kelas", Href: "/admin/kelas", Ikon: "i-school"},
		{Label: "Siswa", Href: "/admin/siswa", Ikon: "i-users"},
		{Label: "Guru", Href: "/admin/guru", Ikon: "i-users"},
		{Label: "Mapel", Href: "/admin/mapel", Ikon: "i-file-text"},
		{Label: "Ujian", Href: "/admin/ujian", Ikon: "i-file-text"},
		{Label: "Pengaturan", Href: "/admin/pengaturan", Ikon: "i-settings"},
	},
	auth.PeranGuru: {
		{Label: "Beranda", Href: "/guru", Ikon: "i-house"},
		{Label: "Ujian", Href: "/guru/ujian", Ikon: "i-file-text"},
	},
}

// MenuUntuk mengembalikan menu sidebar untuk peran dengan satu item aktif (Href cocok terpanjang).
func MenuUntuk(peran auth.Peran, path string) []ItemMenu {
	sumber, ok := menuPerPeran[peran]
	if !ok {
		return nil
	}
	return PilihMenuUntuk(sumber, path)
}

// PilihMenuUntuk memilih satu item aktif berdasar Href terpanjang yang cocok segmen penuh.
func PilihMenuUntuk(sumber []ItemMenu, path string) []ItemMenu {
	hasil := make([]ItemMenu, len(sumber))
	idxTerpanjang := -1
	lenTerpanjang := -1
	for i, item := range sumber {
		hasil[i] = item
		hasil[i].Aktif = false
		if path == item.Href || strings.HasPrefix(path, item.Href+"/") {
			if len(item.Href) > lenTerpanjang {
				lenTerpanjang = len(item.Href)
				idxTerpanjang = i
			}
		}
	}
	if idxTerpanjang >= 0 {
		hasil[idxTerpanjang].Aktif = true
	}
	return hasil
}
