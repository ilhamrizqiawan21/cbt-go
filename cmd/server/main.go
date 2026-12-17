// Command server menjalankan aplikasi CBT di jaringan LAN sekolah.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/apisiswa"
	"cbt-go/internal/apistaf"
	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/batas"
	"cbt-go/internal/config"
	"cbt-go/internal/db"
	"cbt-go/internal/gambar"
	"cbt-go/internal/halaman"
	"cbt-go/internal/httpx"
	"cbt-go/internal/laporan"
	"cbt-go/internal/master"
	"cbt-go/internal/penilaian"
	"cbt-go/internal/perangkat"
	"cbt-go/internal/sesi"
	"cbt-go/internal/tampilan"
	"cbt-go/internal/ujian"
	"cbt-go/web"
)

var versi = "dev"

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "versi":
			if err := tulisVersi(os.Stdout); err != nil {
				log.Error("perintah versi gagal", "err", err)
				os.Exit(1)
			}
			return
		case "admin":
			if err := runAdmin(os.Args[2:]); err != nil {
				log.Error("perintah admin gagal", "err", err)
				os.Exit(1)
			}
			return
		}
	}
	if err := run(log); err != nil {
		log.Error("server berhenti", "err", err)
		os.Exit(1)
	}
}

func tulisVersi(w io.Writer) error {
	_, err := fmt.Fprintln(w, versi)
	return err
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	conn, err := siapkanDB(ctx, cfg)
	if err != nil {
		return err
	}
	defer conn.Close()

	tunggu := mulaiPekerja(ctx, conn, log)
	defer tunggu()
	defer stop()

	tmplFS := web.Templates()
	devMode := cfg.AppEnv == "dev"
	if devMode {
		tmplFS = os.DirFS("web/templates")
	}
	rend, err := tampilan.Baru(tmplFS, devMode, tampilan.VersiAset())
	if err != nil {
		return err
	}

	penyimpan := auth.BaruPenyimpanDB(conn)
	pembatas := auth.BaruPembatasMasuk(time.Now)
	ujianLayanan := ujian.BaruLayanan(conn, akses.Baru(conn))
	gambarSoal := gambar.Baru(cfg.UploadDir)
	layananSoal := bank.BaruLayananSoal(conn, akses.Baru(conn)).DenganGambar(gambarSoal).DenganPenghitungUlang(func(ctx context.Context, tx *sql.Tx, ujianID uint64) error {
		_, err := penilaian.HitungUlangUjianTx(ctx, tx, ujianID)
		return err
	})
	masterLayanan := master.BaruLayanan(conn)
	layananSesi := sesi.BaruLayananDB(conn, akses.Baru(conn))
	pemulai := sesi.BaruMulaiTerbatas(layananSesi, batas.Baru(sesi.MaksSalahToken, sesi.JedaSalahToken, time.Now))
	pengaturanAwal, err := masterLayanan.AmbilPengaturan(ctx)
	if err != nil {
		return fmt.Errorf("muat pengaturan sekolah: %w", err)
	}
	sekolah := halaman.BaruSumberSekolah(pengaturanAwal)
	rend.AturSumberNamaSekolah(sekolah.Nama)
	rend.AturSumberWarnaDasar(func() string { return sekolah.Ambil().WarnaDasar })
	logo, err := masterLayanan.AmbilLogo(ctx)
	if err != nil {
		return fmt.Errorf("muat logo sekolah: %w", err)
	}
	if len(logo) != 0 {
		rend.AturLogoAda(true)
	}
	latar, err := masterLayanan.AmbilLatar(ctx)
	if err != nil {
		return fmt.Errorf("muat foto latar sekolah: %w", err)
	}
	if latar != "" {
		rend.AturLatar(halaman.URLLatar(latar))
	}
	layananLaporan := laporan.Baru(conn, akses.Baru(conn))
	halamanDeps := halaman.Deps{
		DirektoriBackup: os.Getenv("CBT_BACKUP_UNDUH_DIR"),

		Sandi:      auth.BaruLayananSandi(conn),
		Log:        log,
		Renderer:   rend,
		Penyimpan:  penyimpan,
		Pembatas:   pembatas,
		Aktivitas:  conn,
		CookieAman: cfg.CookieSecure,
		Ujian:      ujianLayanan,
		Jam:        time.Now,
		Masuk: func(ctx context.Context, in auth.MasukStafInput) (auth.SesiTerbit, auth.Peran, error) {
			return auth.MasukStafTerbatas(ctx, conn, penyimpan, pembatas, in)
		},
		Kelas:     masterLayanan,
		Siswa:     masterLayanan,
		Impor:     masterLayanan,
		Pratinjau: halaman.BaruPratinjauMemori(halaman.UmurPratinjauImpor, halaman.MaksPratinjauImpor, time.Now),
		Guru:      masterLayanan,
		Profil:    masterLayanan,
		Mapel:     masterLayanan,

		PINMapel:     masterLayanan,
		Ruang:        masterLayanan,
		KelolaUjian:  ujianLayanan,
		Soal:         layananSoal,
		BankSoal:     layananSoal.Bank(),
		GambarSoal:   gambarSoal,
		Essay:        penilaian.BaruLayananEssay(conn, akses.Baru(conn)),
		Rekap:        layananLaporan,
		Dasbor:       layananLaporan,
		LogAktivitas: layananLaporan,
		Pantau:       layananLaporan,
		Pengaturan:   masterLayanan,
		Sekolah:      sekolah,
		MasukSiswa: func(ctx context.Context, in auth.MasukSiswaInput) (auth.SesiTerbit, error) {
			return auth.MasukSiswaTerbatas(ctx, conn, penyimpan, pembatas, in)
		},
		UjianSiswa: layananSesi,
		SesiSiswa:  layananSesi,
		Monitor:    layananSesi,
		Pemulai:    pemulai,
	}
	// EB-07 (G-127): bukti APK asli. APK_SIDIK kosong = hanya kunci rilis.
	sidikAPK := cfg.SidikAPK
	if len(sidikAPK) == 0 {
		sidikAPK = []string{perangkat.SidikAPKRilis}
	}
	bukti := &apisiswa.Bukti{
		Wajib:  cfg.BuktiAplikasi == config.BuktiWajib,
		Aturan: perangkat.AturanBukti{Sidik: sidikAPK},
		Tandai: func(ctx context.Context, sesiLoginID uint64) error {
			return auth.TandaiAplikasiTerverifikasi(ctx, conn, sesiLoginID)
		},
	}
	halamanDeps.WajibBuktiAplikasi = bukti.Wajib
	halamanDeps.DirektoriAPK = cfg.DirektoriAPK
	log.Info("bukti aplikasi", "mode", cfg.BuktiAplikasi, "jumlah_sidik", len(sidikAPK))
	if os.Getenv("CBT_BACKUP_MANUAL") == "1" {
		halamanDeps.PermintaanBackup = "/var/lib/cbt-backup-permintaan/jalankan"
	}

	srv := &http.Server{
		Addr: cfg.Addr,
		Handler: httpx.NewRouter(httpx.Deps{
			DB:       conn,
			Log:      log,
			Cfg:      cfg,
			Renderer: rend,
			Rute: func(mux *http.ServeMux) {
				pasangRute(mux, halamanDeps, apisiswa.Deps{Log: log, Sesi: layananSesi, Bukti: bukti}, apistaf.Deps{Log: log, Monitor: layananSesi, Sesi: layananSesi})
			},
			Sesi: auth.Sesi(penyimpan, cfg.CookieSecure, log),
		}),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errc := make(chan error, 1)
	go func() {
		log.Info("server mulai", "addr", cfg.Addr, "versi", versi)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
	return nil
}

func pasangRute(mux *http.ServeMux, h halaman.Deps, a apisiswa.Deps, s apistaf.Deps) {
	halaman.Pasang(mux, h)
	apisiswa.Pasang(mux, a)
	apistaf.Pasang(mux, s)
}

// siapkanDB membuka koneksi, memeriksa zona waktu +07:00, dan menjalankan migrasi bila aktif.
// Gagal setelah Open menutup koneksi sebelum kembali.
func siapkanDB(ctx context.Context, cfg config.Config) (*sql.DB, error) {
	conn, err := db.Open(ctx, cfg.DatabaseDSN)
	if err != nil {
		return nil, err
	}
	if err := db.CekZonaWaktu(ctx, conn); err != nil {
		conn.Close()
		return nil, err
	}
	if cfg.AutoMigrate {
		if err := db.Migrate(ctx, conn); err != nil {
			conn.Close()
			return nil, err
		}
	}
	return conn, nil
}
