package halaman

import (
	"strings"
	"sync/atomic"

	"cbt-go/internal/auth"
)

// menuBackup true bila unduh backup terpasang (CBT_BACKUP_UNDUH_DIR terisi); tanpa itu
// rute /admin/backup tidak ada dan menunya disembunyikan (R-24).
var menuBackup atomic.Bool

var menuPerPeran = map[auth.Peran][]ItemMenu{
	auth.PeranAdmin: {
		{Label: "Beranda", Href: "/admin", Ikon: "i-house"},
		{Grup: "Pemantauan", Label: "Monitor ujian", Href: "/admin/pemantauan", Ikon: "i-monitor-check"},
		{Grup: "Pemantauan", Label: "Pelanggaran", Href: "/admin/pelanggaran", Ikon: "i-shield-alert"},
		{Grup: "Pemantauan", Label: "Log aktivitas", Href: "/admin/log", Ikon: "i-history"},
		{Grup: "Data master", Label: "Kelas", Href: "/admin/kelas", Ikon: "i-school"},
		{Grup: "Data master", Label: "Siswa", Href: "/admin/siswa", Ikon: "i-users"},
		{Grup: "Data master", Label: "Guru", Href: "/admin/guru", Ikon: "i-graduation-cap"},
		{Grup: "Data master", Label: "Mapel", Href: "/admin/mapel", Ikon: "i-book-open"},
		{Grup: "Data master", Label: "Pemetaan rombel", Href: "/admin/pemetaan-rombel", Ikon: "i-layers"},
		{Grup: "Data master", Label: "PIN ujian", Href: "/admin/pin-ujian", Ikon: "i-id-card"},
		{Grup: "Data master", Label: "Ruang ujian", Href: "/admin/ruang", Ikon: "i-door-open"},
		{Grup: "Ujian", Label: "Daftar ujian", Href: "/admin/ujian", Ikon: "i-clipboard-list"},
		{Grup: "Ujian", Label: "Verifikasi soal", Href: "/admin/verifikasi-soal", Ikon: "i-clipboard-check"},
		{Grup: "Ujian", Label: "Cek kesiapan", Href: "/admin/kesiapan", Ikon: "i-circle-check"},
		{Grup: "Ujian", Label: "Bank soal", Href: "/admin/bank-soal", Ikon: "i-library"},
		{Grup: "Ujian", Label: "Pratinjau soal", Href: "/admin/pratinjau-soal", Ikon: "i-eye"},
		{Grup: "Ujian", Label: "Laporan", Href: "/admin/laporan", Ikon: "i-file-text"},
		{Grup: "Ujian", Label: "Analisis butir soal", Href: "/admin/analisis", Ikon: "i-activity"},
		{Grup: "Sistem", Label: "Backup", Href: "/admin/backup", Ikon: "i-file-down"},
		{Grup: "Sistem", Label: "Akun admin", Href: "/admin/akun", Ikon: "i-lock"},
		{Grup: "Sistem", Label: "Pengaturan", Href: "/admin/pengaturan", Ikon: "i-settings"},
	},
	auth.PeranGuru: {
		{Label: "Beranda", Href: "/guru", Ikon: "i-house"},
		{Grup: "Ujian", Label: "Ujian saya", Href: "/guru/ujian", Ikon: "i-clipboard-list"},
		{Grup: "Ujian", Label: "Pratinjau soal", Href: "/guru/pratinjau-soal", Ikon: "i-eye"},
		{Grup: "Ujian", Label: "Monitor ujian", Href: "/guru/pemantauan", Ikon: "i-monitor-check"},
		{Grup: "Ujian", Label: "Perlu dinilai", Href: "/guru/perlu-dinilai", Ikon: "i-pen-line"},
		{Grup: "Ujian", Label: "Laporan", Href: "/guru/laporan", Ikon: "i-file-text"},
		{Grup: "Ujian", Label: "Bank soal", Href: "/guru/bank-soal", Ikon: "i-library"},
	},
}

// MenuUntuk mengembalikan menu sidebar untuk peran dengan satu item aktif (Href cocok terpanjang).
func MenuUntuk(peran auth.Peran, path string) []ItemMenu {
	sumber, ok := menuPerPeran[peran]
	if !ok {
		return nil
	}
	if peran == auth.PeranGuru {
		// Pelanggaran dan Analisis butir soal dipindah dari sidebar utama agar alur guru ringkas;
		// halaman itu tetap menyorot menu induknya di sidebar.
		switch {
		case path == "/guru/pelanggaran" || strings.HasPrefix(path, "/guru/pelanggaran/"):
			path = "/guru/pemantauan"
		case path == "/guru/analisis" || strings.HasPrefix(path, "/guru/analisis/"):
			path = "/guru/laporan"
		case path == "/guru/profil" || strings.HasPrefix(path, "/guru/profil/"):
			return PilihMenuUntuk(sumber, "")
		}
	}
	if !menuBackup.Load() {
		saring := make([]ItemMenu, 0, len(sumber))
		for _, item := range sumber {
			if item.Href != "/admin/backup" {
				saring = append(saring, item)
			}
		}
		sumber = saring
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
		if item.Segera {
			continue
		}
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
