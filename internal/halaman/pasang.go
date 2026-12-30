package halaman

import (
	"net/http"
	"sync"

	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/laporan"
	"cbt-go/internal/master"
	"cbt-go/internal/penilaian"
)

// Pasang mendaftarkan semua rute halaman publik dan staf ke mux.
func Pasang(mux *http.ServeMux, d Deps) {
	menuBackup.Store(d.DirektoriBackup != "")
	mux.HandleFunc("GET /{$}", tanganiRoot(d))
	mux.HandleFunc("GET /login", tanganiLoginGet(d))
	mux.HandleFunc("POST /login", tanganiLoginPost(d))
	mux.HandleFunc("POST /logout", tanganiLogoutPost(d))
	if d.GambarSoal != nil {
		mux.HandleFunc("GET /media/soal/{nama}", tanganiGambarSoal(d))
	}

	terlarang := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d.Renderer.Galat(w, http.StatusForbidden)
	})
	mux.Handle("GET /admin", auth.WajibPeranHalaman(terlarang, auth.PeranAdmin)(tanganiBeranda(d, "beranda-admin", "/admin")))
	mux.Handle("GET /guru", auth.WajibPeranHalaman(terlarang, auth.PeranGuru)(tanganiBeranda(d, "beranda-guru", "/guru")))
	for _, awal := range []string{"/admin", "/guru"} {
		tujuan := awal
		mux.HandleFunc("GET "+awal+"/{$}", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, tujuan, http.StatusMovedPermanently)
		})
	}
	hanyaAdmin := auth.WajibPeranHalaman(terlarang, auth.PeranAdmin)
	hanyaGuru := auth.WajibPeranHalaman(terlarang, auth.PeranGuru)
	hanyaStaf := auth.WajibPeranHalaman(terlarang, auth.PeranAdmin, auth.PeranGuru)
	mux.Handle("GET /admin/beranda/data", hanyaAdmin(tanganiBerandaAdminData(d)))
	mux.Handle("POST /admin/beranda/pengawas", hanyaAdmin(tanganiBerandaPengawasSimpan(d)))
	mux.Handle("GET /guru/profil", hanyaGuru(tanganiProfilGuru(d)))
	mux.Handle("POST /guru/profil", hanyaGuru(tanganiProfilGuru(d)))
	mux.Handle("GET /akun/sandi", hanyaStaf(tanganiSandi(d, false)))
	mux.Handle("POST /akun/sandi", hanyaStaf(tanganiSandi(d, false)))
	mux.Handle("GET /admin/reset-sandi", hanyaAdmin(tanganiSandi(d, true)))
	mux.Handle("POST /admin/reset-sandi", hanyaAdmin(tanganiSandi(d, true)))
	mux.Handle("GET /admin/log", hanyaAdmin(tanganiLog(d)))
	mux.Handle("GET /admin/log/ekspor.xlsx", hanyaAdmin(tanganiEksporLog(d, false)))
	mux.Handle("GET /admin/log/ekspor.pdf", hanyaAdmin(tanganiEksporLog(d, true)))
	mux.Handle("GET /admin/pemantauan", hanyaAdmin(tanganiPantau(d)))
	mux.Handle("GET /admin/pelanggaran", hanyaAdmin(tanganiPelanggaran(d)))
	mux.Handle("GET /admin/pelanggaran/ekspor.xlsx", hanyaAdmin(tanganiEksporPelanggaran(d)))
	mux.Handle("GET /admin/pelanggaran/cetak", hanyaAdmin(tanganiCetakPelanggaran(d, "/admin")))
	mux.Handle("GET /admin/hasil", http.RedirectHandler("/admin/laporan", http.StatusMovedPermanently))
	if _, ok := d.Pantau.(pembacaLaporanGuru); ok {
		mux.Handle("GET /guru/hasil", http.RedirectHandler("/guru/laporan", http.StatusMovedPermanently))
		mux.Handle("GET /guru/pemantauan", hanyaGuru(tanganiPantau(d, "/guru")))
		mux.Handle("GET /guru/pelanggaran", hanyaGuru(tanganiPelanggaran(d, "/guru")))
		mux.Handle("GET /guru/pelanggaran/ekspor.xlsx", hanyaGuru(tanganiEksporPelanggaran(d)))
		mux.Handle("GET /guru/pelanggaran/cetak", hanyaGuru(tanganiCetakPelanggaran(d, "/guru")))
	}

	mux.Handle("GET /admin/ujian/{id}/monitor", hanyaAdmin(tanganiMonitor(d, "/admin")))
	mux.Handle("GET /guru/ujian/{id}/monitor", hanyaGuru(tanganiMonitor(d, "/guru")))
	if baca, ok := d.Pantau.(pembacaAntreanEssay); ok {
		mux.Handle("GET /guru/perlu-dinilai", hanyaGuru(tanganiAntreanEssay(d, "/guru", baca)))
	}
	for awal, hanya := range map[string]func(http.Handler) http.Handler{"/admin": hanyaAdmin, "/guru": hanyaGuru} {
		if cetak, ok := d.Rekap.(pembacaLaporanCetak); ok && d.Kelas != nil {
			mux.Handle("GET "+awal+"/laporan", hanya(tanganiLaporanCetak(d, awal, cetak)))
			mux.Handle("GET "+awal+"/ujian/{id}/cetak/{jenis}", hanya(tanganiLaporanCetak(d, awal, cetak)))
		}
		if susulan, ok := d.Monitor.(pengelolaSusulan); ok {
			mux.Handle("GET "+awal+"/ujian/{id}/susulan", hanya(tanganiSusulan(d, awal, susulan)))
			mux.Handle("POST "+awal+"/ujian/{id}/susulan", hanya(tanganiSusulan(d, awal, susulan)))
		}
		if riwayat, ok := d.Monitor.(pengelolaRiwayatPengumuman); ok {
			mux.Handle("POST "+awal+"/ujian/{id}/pengumuman/{pid}/tarik", hanya(tanganiTarikPengumuman(d, awal, riwayat)))
		}
		if pengirim, ok := d.Monitor.(pengirimPengumuman); ok {
			mux.Handle("POST "+awal+"/ujian/{id}/pengumuman", hanya(tanganiKirimPengumuman(d, awal, pengirim)))
		}
		mux.Handle("GET "+awal+"/ujian", hanya(tanganiUjianDaftar(d, awal)))
		mux.Handle("GET "+awal+"/ujian/ekspor.xlsx", hanya(tanganiEksporUjian(d, awal, false)))
		mux.Handle("GET "+awal+"/ujian/ekspor.pdf", hanya(tanganiEksporUjian(d, awal, true)))
		mux.Handle("POST "+awal+"/ujian", hanya(tanganiUjianBuat(d, awal)))
		mux.Handle("GET "+awal+"/ujian/{id}", hanya(tanganiUjianHub(d, awal)))
		mux.Handle("POST "+awal+"/ujian/{id}", hanya(tanganiUjianUbah(d, awal)))
		mux.Handle("POST "+awal+"/ujian/{id}/kelas", hanya(tanganiUjianKelas(d, awal)))
		mux.Handle("POST "+awal+"/ujian/{id}/token", hanya(tanganiUjianToken(d, awal)))
		mux.Handle("POST "+awal+"/ujian/{id}/hapus", hanya(tanganiUjianHapus(d, awal)))
		mux.Handle("GET "+awal+"/pratinjau-soal", hanya(tanganiPratinjauPilih(d, awal)))
		mux.Handle("GET "+awal+"/ujian/{id}/pratinjau", hanya(tanganiPratinjauUjian(d, awal)))
		mux.Handle("GET "+awal+"/ujian/{id}/pratinjau/soal", hanya(tanganiPratinjauSoal(d)))
		if pm, ok := d.BankSoal.(pengelolaBankMassal); ok {
			simpanImpor := baruPenyimpanPratinjauBank()
			mux.Handle("POST "+awal+"/bank-soal/massal", hanya(tanganiBankSoalMassal(d, awal, pm)))
			mux.Handle("GET "+awal+"/bank-soal/ekspor.pdf", hanya(tanganiBankSoalEksporPDF(d, pm)))
			mux.Handle("GET "+awal+"/bank-soal/ekspor.xlsx", hanya(tanganiBankSoalEkspor(d, pm, bank.FormatXLSX)))
			mux.Handle("GET "+awal+"/bank-soal/ekspor.csv", hanya(tanganiBankSoalEkspor(d, pm, bank.FormatCSV)))
			mux.Handle("GET "+awal+"/bank-soal/cetak", hanya(tanganiBankSoalCetak(d, awal, pm)))
			mux.Handle("GET "+awal+"/bank-soal/impor", hanya(tanganiBankImporUnggah(d, awal)))
			mux.Handle("POST "+awal+"/bank-soal/impor", hanya(tanganiBankImporPratinjau(d, awal, simpanImpor)))
			mux.Handle("POST "+awal+"/bank-soal/impor/simpan", hanya(tanganiBankImporSimpan(d, awal, pm, simpanImpor)))
			mux.Handle("GET "+awal+"/bank-soal/impor/template.xlsx", hanya(tanganiBankImporTemplate(d, bank.FormatXLSX)))
			mux.Handle("GET "+awal+"/bank-soal/impor/template.csv", hanya(tanganiBankImporTemplate(d, bank.FormatCSV)))
			mux.Handle("POST "+awal+"/ujian/{id}/soal/ke-bank", hanya(tanganiSoalKeBank(d, awal, pm)))
		}
		if d.BankSoal != nil {
			mux.Handle("GET "+awal+"/bank-soal", hanya(tanganiBankSoalDaftar(d, awal)))
			mux.Handle("POST "+awal+"/bank-soal", hanya(tanganiBankSoalSimpan(d, awal, true)))
			mux.Handle("POST "+awal+"/bank-soal/{id}", hanya(tanganiBankSoalSimpan(d, awal, false)))
			mux.Handle("POST "+awal+"/bank-soal/{id}/hapus", hanya(tanganiBankSoalHapus(d, awal)))
		}
		if v, ok := d.KelolaUjian.(verifikatorSoal); ok {
			mux.Handle("POST "+awal+"/ujian/{id}/soal/ajukan", hanya(tanganiAksiStatusSoal(d, awal, v, "ajukan")))
			mux.Handle("POST "+awal+"/ujian/{id}/soal/tarik", hanya(tanganiAksiStatusSoal(d, awal, v, "tarik")))
		}
		mux.Handle("GET "+awal+"/ujian/{id}/soal", hanya(tanganiSoalDaftar(d, awal)))
		mux.Handle("POST "+awal+"/ujian/{id}/soal", hanya(tanganiSoalBuat(d, awal)))
		mux.Handle("POST "+awal+"/ujian/{id}/soal/urutan", hanya(tanganiSoalUrutan(d, awal)))
		mux.Handle("POST "+awal+"/ujian/{id}/soal/{soalID}", hanya(tanganiSoalUbah(d, awal)))
		mux.Handle("POST "+awal+"/ujian/{id}/soal/{soalID}/hapus", hanya(tanganiSoalHapus(d, awal)))
		mux.Handle("GET "+awal+"/ujian/{id}/nilai-essay", hanya(tanganiNilaiEssay(d, awal)))
		mux.Handle("GET "+awal+"/ujian/{id}/nilai-essay/ekspor.xlsx", hanya(tanganiEksporNilaiEssay(d, false)))
		mux.Handle("GET "+awal+"/ujian/{id}/nilai-essay/ekspor.pdf", hanya(tanganiEksporNilaiEssay(d, true)))
		mux.Handle("POST "+awal+"/ujian/{id}/nilai-essay", hanya(tanganiNilaiEssay(d, awal)))
		mux.Handle("GET "+awal+"/ujian/{id}/nilai-essay/impor", hanya(tanganiNilaiEssayImporUnggah(d, awal)))
		mux.Handle("POST "+awal+"/ujian/{id}/nilai-essay/impor", hanya(tanganiNilaiEssayImporPratinjau(d, awal)))
		mux.Handle("GET "+awal+"/ujian/{id}/nilai-essay/impor/template.csv", hanya(tanganiNilaiEssayTemplate(d, penilaian.FormatImporCSV)))
		mux.Handle("GET "+awal+"/ujian/{id}/nilai-essay/impor/template.xlsx", hanya(tanganiNilaiEssayTemplate(d, penilaian.FormatImporXLSX)))
		if an, ok := d.Rekap.(pembacaAnalisis); ok {
			mux.Handle("GET "+awal+"/analisis", hanya(tanganiAnalisisPilih(d, awal)))
			mux.Handle("GET "+awal+"/ujian/{id}/analisis", hanya(tanganiAnalisis(d, awal, an)))
		}
		mux.Handle("GET "+awal+"/ujian/{id}/rekap", hanya(tanganiRekap(d, awal)))
		mux.Handle("GET "+awal+"/ujian/{id}/rekap/ekspor.xlsx", hanya(tanganiRekapEkspor(d, laporan.FormatXLSX)))
		mux.Handle("GET "+awal+"/ujian/{id}/rekap/ekspor.csv", hanya(tanganiRekapEkspor(d, laporan.FormatCSV)))
	}
	mux.Handle("GET /admin/kelas", hanyaAdmin(tanganiKelasDaftar(d)))
	mux.Handle("GET /admin/kelas/ekspor.xlsx", hanyaAdmin(tanganiEksporKelas(d, false)))
	mux.Handle("GET /admin/kelas/ekspor.pdf", hanyaAdmin(tanganiEksporKelas(d, true)))
	mux.Handle("POST /admin/kelas", hanyaAdmin(tanganiKelasBuat(d)))
	mux.Handle("POST /admin/kelas/{id}", hanyaAdmin(tanganiKelasUbah(d)))
	mux.Handle("POST /admin/kelas/{id}/hapus", hanyaAdmin(tanganiKelasHapus(d)))

	mux.Handle("GET /admin/siswa", hanyaAdmin(tanganiSiswaDaftar(d)))
	mux.Handle("GET /admin/siswa/ekspor.xlsx", hanyaAdmin(tanganiEksporSiswa(d, false)))
	mux.Handle("GET /admin/siswa/ekspor.pdf", hanyaAdmin(tanganiEksporSiswa(d, true)))
	mux.Handle("POST /admin/siswa", hanyaAdmin(tanganiSiswaBuat(d)))
	mux.Handle("POST /admin/siswa/massal", hanyaAdmin(tanganiSiswaMassal(d)))
	if pd, ok := d.KelolaUjian.(pendugaUjian); ok {
		mux.Handle("POST /admin/ujian/{id}/duplikat", hanyaAdmin(tanganiUjianDuplikat(d, pd)))
	}
	if ig, ok := d.Guru.(pengimporGuru); ok {
		simpan := baruPratinjau[master.BarisImporGuru](UmurPratinjauImpor, MaksPratinjauImpor, d.Jam)
		mux.Handle("GET /admin/guru/impor", hanyaAdmin(tanganiGuruImporUnggah(d)))
		mux.Handle("GET /admin/guru/impor/template.csv", hanyaAdmin(tanganiGuruImporTemplate(d, master.FormatCSV)))
		mux.Handle("GET /admin/guru/impor/template.xlsx", hanyaAdmin(tanganiGuruImporTemplate(d, master.FormatXLSX)))
		mux.Handle("POST /admin/guru/impor", hanyaAdmin(tanganiGuruImporPratinjau(d, ig, simpan)))
		mux.Handle("POST /admin/guru/impor/simpan", hanyaAdmin(tanganiGuruImporSimpan(d, ig, simpan)))
	}
	mux.Handle("GET /admin/siswa/impor", hanyaAdmin(tanganiImporUnggah(d)))
	mux.Handle("GET /admin/siswa/impor/template.csv", hanyaAdmin(tanganiImporTemplate(d, master.FormatCSV)))
	mux.Handle("GET /admin/siswa/impor/template.xlsx", hanyaAdmin(tanganiImporTemplate(d, master.FormatXLSX)))
	mux.Handle("POST /admin/siswa/impor", hanyaAdmin(tanganiImporPratinjau(d)))
	mux.Handle("POST /admin/siswa/impor/simpan", hanyaAdmin(tanganiImporSimpan(d)))
	if pn, ok := d.Siswa.(pengisiNomor); ok { // MS-10
		mux.Handle("GET /admin/siswa/nomor", hanyaAdmin(tanganiSiswaNomorUnggah(d)))
		mux.Handle("GET /admin/siswa/nomor/daftar.xlsx", hanyaAdmin(tanganiSiswaNomorDaftar(d, pn, master.FormatXLSX)))
		mux.Handle("GET /admin/siswa/nomor/daftar.csv", hanyaAdmin(tanganiSiswaNomorDaftar(d, pn, master.FormatCSV)))
		mux.Handle("POST /admin/siswa/nomor", hanyaAdmin(tanganiSiswaNomorPratinjau(d, pn)))
		mux.Handle("POST /admin/siswa/nomor/simpan", hanyaAdmin(tanganiSiswaNomorSimpan(d, pn)))
	}
	if pj, ok := d.KelolaUjian.(penyusunJadwal); ok {
		mux.Handle("GET /admin/ujian/jadwal", hanyaAdmin(tanganiJadwalForm(d)))
		mux.Handle("POST /admin/ujian/jadwal", hanyaAdmin(tanganiJadwalKirim(d, pj)))
	}
	if v, ok := d.KelolaUjian.(verifikatorSoal); ok {
		mux.Handle("GET /admin/verifikasi-soal", hanyaAdmin(tanganiVerifikasiDaftar(d, v)))
		mux.Handle("POST /admin/verifikasi-soal/atur", hanyaAdmin(tanganiVerifikasiAtur(d, v)))
		mux.Handle("POST /admin/ujian/{id}/soal/loloskan", hanyaAdmin(tanganiAksiStatusSoal(d, "/admin", v, "loloskan")))
		mux.Handle("POST /admin/ujian/{id}/soal/revisi", hanyaAdmin(tanganiVerifikasiRevisi(d, v)))
	}
	if k, ok := d.KelolaUjian.(pemeriksaKesiapan); ok {
		mux.Handle("GET /admin/kesiapan", hanyaAdmin(tanganiKesiapan(d, k)))
	}
	if d.Ruang != nil {
		mux.Handle("GET /admin/ruang", hanyaAdmin(tanganiRuangDaftar(d)))
		mux.Handle("GET /admin/ruang/ekspor.xlsx", hanyaAdmin(tanganiEksporRuangDaftar(d, false)))
		mux.Handle("GET /admin/ruang/ekspor.pdf", hanyaAdmin(tanganiEksporRuangDaftar(d, true)))
		mux.Handle("POST /admin/ruang", hanyaAdmin(tanganiRuangSimpan(d, true)))
		mux.Handle("POST /admin/ruang/tempatkan", hanyaAdmin(tanganiRuangTempatkan(d)))
		mux.Handle("POST /admin/ruang/pindah", hanyaAdmin(tanganiRuangPindah(d)))
		mux.Handle("POST /admin/ruang/atur-sisi", hanyaAdmin(tanganiRuangAturSisi(d)))
		mux.Handle("POST /admin/ruang/isi-kelas", hanyaAdmin(tanganiRuangIsiKelas(d)))
		if pk, ok := d.Ruang.(pengosongKursi); ok {
			mux.Handle("POST /admin/ruang/lepas", hanyaAdmin(tanganiRuangLepas(d, pk)))
			mux.Handle("POST /admin/ruang/kosongkan", hanyaAdmin(tanganiRuangKosongkan(d, pk)))
		}
		mux.Handle("GET /admin/ruang/{id}", hanyaAdmin(tanganiRuangDenah(d)))
		mux.Handle("GET /admin/ruang/{id}/ekspor.xlsx", hanyaAdmin(tanganiEksporRuangDenah(d, false)))
		mux.Handle("GET /admin/ruang/{id}/ekspor.pdf", hanyaAdmin(tanganiEksporRuangDenah(d, true)))
		mux.Handle("POST /admin/ruang/{id}", hanyaAdmin(tanganiRuangSimpan(d, false)))
		mux.Handle("POST /admin/ruang/{id}/hapus", hanyaAdmin(tanganiRuangHapus(d)))
	}
	if d.PINMapel != nil {
		mux.Handle("GET /admin/pin-ujian", hanyaAdmin(tanganiPINUjian(d)))
		mux.Handle("GET /admin/pin-ujian/ekspor.xlsx", hanyaAdmin(tanganiEksporPINUjian(d, false)))
		mux.Handle("GET /admin/pin-ujian/ekspor.pdf", hanyaAdmin(tanganiEksporPINUjian(d, true)))
		mux.Handle("POST /admin/pin-ujian", hanyaAdmin(tanganiPINUjian(d)))
	}
	mux.Handle("POST /admin/siswa/{id}", hanyaAdmin(tanganiSiswaUbah(d)))
	mux.Handle("POST /admin/siswa/{id}/hapus", hanyaAdmin(tanganiSiswaHapus(d)))

	mux.Handle("GET /admin/guru", hanyaAdmin(tanganiGuruDaftar(d)))
	mux.Handle("GET /admin/guru/ekspor.xlsx", hanyaAdmin(tanganiEksporGuru(d, false)))
	mux.Handle("GET /admin/guru/ekspor.pdf", hanyaAdmin(tanganiEksporGuru(d, true)))
	mux.Handle("POST /admin/guru", hanyaAdmin(tanganiGuruBuat(d)))
	mux.Handle("POST /admin/guru/{id}", hanyaAdmin(tanganiGuruUbah(d)))
	mux.Handle("POST /admin/guru/{id}/reset-sandi", hanyaAdmin(tanganiGuruResetSandi(d)))
	mux.Handle("POST /admin/guru/{id}/hapus", hanyaAdmin(tanganiGuruHapus(d)))

	mux.Handle("GET /admin/mapel", hanyaAdmin(tanganiMapelDaftar(d)))
	mux.Handle("GET /admin/mapel/ekspor.xlsx", hanyaAdmin(tanganiEksporMapel(d, false)))
	mux.Handle("GET /admin/mapel/ekspor.pdf", hanyaAdmin(tanganiEksporMapel(d, true)))
	mux.Handle("POST /admin/mapel", hanyaAdmin(tanganiMapelBuat(d)))
	mux.Handle("POST /admin/mapel/{id}", hanyaAdmin(tanganiMapelUbah(d)))
	mux.Handle("POST /admin/mapel/{id}/guru", hanyaAdmin(tanganiMapelGuru(d)))
	if pengatur, ok := d.Mapel.(pengaturKKM); ok {
		mux.Handle("POST /admin/mapel/{id}/kkm", hanyaAdmin(tanganiKKM(d, pengatur)))
	}
	if pengatur, ok := d.Mapel.(pengaturBobot); ok && d.BobotDariMapel {
		mux.Handle("POST /admin/mapel/{id}/bobot", hanyaAdmin(tanganiBobotMapel(d, pengatur)))
	}

	mux.Handle("POST /admin/mapel/{id}/hapus", hanyaAdmin(tanganiMapelHapus(d)))

	mux.Handle("GET /admin/pengaturan", hanyaAdmin(tanganiPengaturanGet(d)))
	mux.Handle("POST /admin/pengaturan", hanyaAdmin(tanganiPengaturanSimpan(d)))
	if d.DirektoriBackup != "" {
		mux.Handle("GET /admin/backup", hanyaAdmin(tanganiBackup(d, d.DirektoriBackup)))
		mux.Handle("GET /admin/backup/{nama}", hanyaAdmin(tanganiBackup(d, d.DirektoriBackup)))
		if d.PermintaanBackup != "" {
			mux.Handle("POST /admin/backup", hanyaAdmin(tanganiPermintaanBackup(d)))
		}
	}

	if akun, ok := d.Pengaturan.(pengelolaAdmin); ok {
		mux.Handle("GET /admin/akun", hanyaAdmin(tanganiAkunAdmin(d, akun)))
		mux.Handle("POST /admin/akun", hanyaAdmin(tanganiAkunAdmin(d, akun)))
	}

	if tahun, ok := d.Pengaturan.(pengelolaTahunAjaran); ok && d.Kelas != nil {
		mux.Handle("GET /admin/tahun-ajaran", hanyaAdmin(tanganiTahunAjaran(d, tahun)))
		mux.Handle("POST /admin/tahun-ajaran", hanyaAdmin(tanganiTahunAjaran(d, tahun)))
		mux.Handle("POST /admin/tahun-ajaran/{id}", hanyaAdmin(tanganiTahunAjaranUbah(d, tahun)))
		mux.Handle("POST /admin/tahun-ajaran/{id}/hapus", hanyaAdmin(tanganiTahunAjaranHapus(d, tahun)))
		mux.Handle("GET /admin/pemetaan-rombel", hanyaAdmin(tanganiPemetaanRombel(d, tahun)))
		mux.Handle("POST /admin/pemetaan-rombel", hanyaAdmin(tanganiPemetaanRombel(d, tahun)))
	}

	if latar, ok := d.Pengaturan.(pengelolaLatar); ok && d.GambarSoal != nil {
		var muLatar sync.Mutex
		mux.HandleFunc("GET /media/latar/{nama}", tanganiLatar(d, latar))
		mux.Handle("POST /admin/pengaturan/latar", hanyaAdmin(tanganiLatarSimpan(d, latar, &muLatar)))
		mux.Handle("POST /admin/pengaturan/latar/reset", hanyaAdmin(tanganiLatarReset(d, latar, &muLatar)))
	}

	if logo, ok := d.Pengaturan.(pengelolaLogo); ok {
		mux.HandleFunc("GET /logo-sekolah", tanganiLogo(d, logo))
		var muLogo sync.Mutex
		mux.Handle("POST /admin/pengaturan/logo", hanyaAdmin(tanganiLogoSimpan(d, logo, &muLogo)))
		mux.Handle("POST /admin/pengaturan/logo/reset", hanyaAdmin(tanganiLogoReset(d, logo, &muLogo)))
	}

	// EB-04: unduh APK ujian, publik (dipasang sebelum siswa bisa masuk).
	mux.HandleFunc("GET /unduh/aplikasi", tanganiUnduhAplikasi(d))
	mux.HandleFunc("GET /unduh/cbt-ujian.apk", tanganiUnduhAPK(d))
	mux.HandleFunc("GET /siswa/login", tanganiSiswaLoginGet(d))
	mux.HandleFunc("POST /siswa/login", tanganiSiswaLoginPost(d))
	hanyaSiswa := auth.WajibPeranHalaman(terlarang, auth.PeranSiswa)
	mux.Handle("GET /siswa", hanyaSiswa(tanganiSiswaBeranda(d)))
	mux.Handle("GET /siswa/ujian/{id}", hanyaSiswa(tanganiSiswaKonfirmasi(d)))
	mux.Handle("POST /siswa/ujian/{id}/mulai", hanyaSiswa(tanganiSiswaMulai(d)))
	mux.Handle("GET /siswa/sesi/{id}", hanyaSiswa(tanganiSiswaSesi(d)))
}
