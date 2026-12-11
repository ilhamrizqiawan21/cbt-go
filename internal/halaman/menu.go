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
		{Grup: "Data master", Label: "Tahun ajaran", Href: "/admin/tahun-ajaran", Ikon: "i-calendar"},
		{Grup: "Data master", Label: "Pemetaan rombel", Href: "/admin/pemetaan-rombel", Ikon: "i-layers"},
		{Grup: "Data master", Label: "Kartu login", Href: "/admin/siswa/kartu", Ikon: "i-id-card"},
		{Grup: "Ujian", Label: "Daftar ujian", Href: "/admin/ujian", Ikon: "i-clipboard-list"},
		{Grup: "Ujian", Label: "Laporan", Href: "/admin/laporan", Ikon: "i-file-text"},
		{Grup: "Ujian", Label: "Hasil & rekap", Href: "/admin/hasil", Ikon: "i-chart-column"},
		{Grup: "Ujian", Label: "Analisis butir soal", Ikon: "i-activity", Segera: true},
		{Grup: "Sistem", Label: "Backup", Href: "/admin/backup", Ikon: "i-file-down"},
		{Grup: "Sistem", Label: "Akun admin", Href: "/admin/akun", Ikon: "i-lock"},
		{Grup: "Sistem", Label: "Pengaturan", Href: "/admin/pengaturan", Ikon: "i-settings"},
	},
	auth.PeranGuru: {
		{Label: "Beranda", Href: "/guru", Ikon: "i-house"},
		{Grup: "Ujian", Label: "Daftar ujian", Href: "/guru/ujian", Ikon: "i-clipboard-list"},
		{Grup: "Ujian", Label: "Laporan", Href: "/guru/laporan", Ikon: "i-file-text"},
		{Grup: "Ujian", Label: "Hasil & rekap", Href: "/guru/hasil", Ikon: "i-chart-column"},
		{Grup: "Pemantauan", Label: "Pelanggaran", Href: "/guru/pelanggaran", Ikon: "i-shield-alert"},
		{Grup: "Akun", Label: "Profil", Href: "/guru/profil", Ikon: "i-id-card"},
	},
}

// MenuUntuk mengembalikan menu sidebar untuk peran dengan satu item aktif (Href cocok terpanjang).
func MenuUntuk(peran auth.Peran, path string) []ItemMenu {
	sumber, ok := menuPerPeran[peran]
	if !ok {
		return nil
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
