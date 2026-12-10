// Command fixture-sesi membuat data siswa sintetis yang terisolasi untuk uji browser.
// Jalankan dari root repo setelah TEST_DATABASE_DSN diekspor sesuai AGENTS.md.
package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/go-sql-driver/mysql"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/bank"
	"cbt-go/internal/db"
	"cbt-go/internal/master"
	"cbt-go/internal/penilaian"
	"cbt-go/internal/sesi"
	"cbt-go/internal/ujian"
)

const namaDatabasePrefix = "cbt_test_"

var polaNamaDatabaseFixture = regexp.MustCompile(`^cbt_test_[a-z0-9]+$`)

// validasiNamaDatabaseFixture hanya menerima nama database fixture yang aman.
// Nama database aktual tidak pernah berasal dari flag atau input pengguna; ia
// dibuat acak oleh namaDatabaseBaru dan disimpan di fixtureDatabase.
func validasiNamaDatabaseFixture(nama, databaseKonfigurasi string) error {
	if !polaNamaDatabaseFixture.MatchString(nama) || nama == namaDatabasePrefix {
		return fmt.Errorf("nama database fixture tidak aman: %q", nama)
	}
	if nama == "cbt_go" || (databaseKonfigurasi != "" && nama == databaseKonfigurasi) {
		return fmt.Errorf("nama database fixture menimpa database terkonfigurasi: %q", nama)
	}
	return nil
}

func namaDatabaseBaru(dbsTerkonfigurasi map[string]struct{}) (string, error) {
	var acak [6]byte
	if _, err := rand.Read(acak[:]); err != nil {
		return "", fmt.Errorf("acak nama database fixture: %w", err)
	}
	nama := namaDatabasePrefix + "fixture" + hex.EncodeToString(acak[:])
	if err := validasiNamaDatabaseFixture(nama, "cbt_go"); err != nil {
		return "", err
	}
	for databaseKonfigurasi := range dbsTerkonfigurasi {
		if err := validasiNamaDatabaseFixture(nama, databaseKonfigurasi); err != nil {
			return "", err
		}
	}
	return nama, nil
}

type fixtureDatabase struct {
	nama              string
	adminDSN          string
	dbsTerkonfigurasi map[string]struct{}
	dibuat            bool
}

func (f *fixtureDatabase) hapus(ctx context.Context) error {
	if !f.dibuat {
		return nil
	}
	if err := validasiNamaDatabaseFixture(f.nama, "cbt_go"); err != nil {
		return fmt.Errorf("tolak cleanup database fixture: %w", err)
	}
	for nama := range f.dbsTerkonfigurasi {
		if err := validasiNamaDatabaseFixture(f.nama, nama); err != nil {
			return fmt.Errorf("tolak cleanup database fixture: %w", err)
		}
	}
	conn, err := db.Open(ctx, f.adminDSN)
	if err != nil {
		return fmt.Errorf("buka koneksi cleanup fixture: %w", err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "DROP DATABASE IF EXISTS `"+f.nama+"`"); err != nil {
		return fmt.Errorf("drop database fixture %s: %w", f.nama, err)
	}
	f.dibuat = false
	return nil
}

func databaseTerkonfigurasi() (map[string]struct{}, error) {
	hasil := map[string]struct{}{"cbt_go": {}}
	for _, kunci := range []string{"DATABASE_DSN", "TEST_DATABASE_DSN"} {
		nilai := os.Getenv(kunci)
		if nilai == "" {
			continue
		}
		cfg, err := mysql.ParseDSN(nilai)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", kunci, err)
		}
		if cfg.DBName != "" {
			hasil[cfg.DBName] = struct{}{}
		}
	}
	return hasil, nil
}

func bukaFixture(ctx context.Context) (*sql.DB, *fixtureDatabase, error) {
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		return nil, nil, errors.New("TEST_DATABASE_DSN wajib diekspor sebelum fixture dijalankan")
	}
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("parse TEST_DATABASE_DSN: %w", err)
	}
	if cfg.DBName == "" {
		return nil, nil, errors.New("TEST_DATABASE_DSN harus memiliki database sumber untuk hak CREATE DATABASE")
	}
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	cfg.ParseTime = true
	cfg.Loc = loc
	if cfg.Params == nil {
		cfg.Params = map[string]string{}
	}
	cfg.Params["time_zone"] = "'+07:00'"

	dbsTerkonfigurasi, err := databaseTerkonfigurasi()
	if err != nil {
		return nil, nil, err
	}
	nama, err := namaDatabaseBaru(dbsTerkonfigurasi)
	if err != nil {
		return nil, nil, err
	}

	adminCfg := cfg.Clone()
	adminCfg.DBName = ""
	adminDSN := adminCfg.FormatDSN()
	admin, err := db.Open(ctx, adminDSN)
	if err != nil {
		return nil, nil, fmt.Errorf("buka koneksi admin MySQL fixture: %w", err)
	}
	defer admin.Close()
	if _, err := admin.ExecContext(ctx, "CREATE DATABASE `"+nama+"` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"); err != nil {
		return nil, nil, fmt.Errorf("buat database fixture: %w", err)
	}
	f := &fixtureDatabase{nama: nama, adminDSN: adminDSN, dbsTerkonfigurasi: dbsTerkonfigurasi, dibuat: true}

	cfg.DBName = nama
	conn, err := db.Open(ctx, cfg.FormatDSN())
	if err != nil {
		_ = f.hapus(ctx)
		return nil, nil, fmt.Errorf("buka database fixture: %w", err)
	}
	if err := db.Migrate(ctx, conn); err != nil {
		conn.Close()
		_ = f.hapus(ctx)
		return nil, nil, fmt.Errorf("migrasi database fixture: %w", err)
	}
	return conn, f, nil
}

type fixtureData struct {
	database  string
	nis       string
	pin       string
	ujianID   uint64
	sesiID    uint64
	guruUser  string
	guruSandi string
}

func buatDataFixture(ctx context.Context, conn *sql.DB, namaDatabase string) (fixtureData, error) {
	var kini time.Time
	if err := conn.QueryRowContext(ctx, "SELECT NOW()").Scan(&kini); err != nil {
		return fixtureData{}, fmt.Errorf("baca jam database fixture: %w", err)
	}

	masterLayanan := master.BaruLayanan(conn)
	guru, _, err := masterLayanan.BuatGuru(ctx, 0, master.MasukanGuru{
		Username: "fixture-sesi-guru",
		Nama:     "Guru Fixture Sesi",
		Sandi:    "FixtureSandi123!",
	})
	if err != nil {
		return fixtureData{}, fmt.Errorf("buat guru fixture: %w", err)
	}
	kelas, err := masterLayanan.BuatKelas(ctx, 0, "Fixture Sesi", 9)
	if err != nil {
		return fixtureData{}, fmt.Errorf("buat kelas fixture: %w", err)
	}
	mapel, err := masterLayanan.Buat(ctx, 0, "F-SESI", "Mata Pelajaran Fixture")
	if err != nil {
		return fixtureData{}, fmt.Errorf("buat mapel fixture: %w", err)
	}
	if err := masterLayanan.AturGuru(ctx, 0, mapel.ID, []uint64{guru.ID}); err != nil {
		return fixtureData{}, fmt.Errorf("atur guru mapel fixture: %w", err)
	}
	siswa, pin, err := masterLayanan.BuatSiswa(ctx, 0, master.MasukanSiswa{
		NIS:     "FIX-S-001",
		Nama:    "Siswa Fixture Sesi",
		KelasID: kelas.ID,
		PIN:     "246810",
	})
	if err != nil {
		return fixtureData{}, fmt.Errorf("buat siswa fixture: %w", err)
	}

	pelakuGuru := auth.Pelaku{ID: guru.ID, Peran: auth.PeranGuru, Nama: guru.Nama}
	ujianLayanan := ujian.BaruLayanan(conn, akses.Baru(conn))
	u, err := ujianLayanan.Buat(ctx, pelakuGuru, ujian.Masukan{
		Judul:            "Ujian Fixture Sesi",
		MapelID:          mapel.ID,
		DurasiMenit:      120,
		Mulai:            kini.Add(-time.Hour),
		Selesai:          kini.Add(3 * time.Hour),
		BatasPelanggaran: 3,
	})
	if err != nil {
		return fixtureData{}, fmt.Errorf("buat ujian fixture: %w", err)
	}
	if err := ujianLayanan.AturKelas(ctx, pelakuGuru, u.ID, []uint64{kelas.ID}); err != nil {
		return fixtureData{}, fmt.Errorf("atur kelas ujian fixture: %w", err)
	}

	opsiPG, err := json.Marshal([]bank.OpsiPG{
		{ID: "A", Teks: "Pilihan A"},
		{ID: "B", Teks: "Pilihan B"},
		{ID: "C", Teks: "Pilihan C"},
		{ID: "D", Teks: "Pilihan D"},
	})
	if err != nil {
		return fixtureData{}, fmt.Errorf("encode opsi PG fixture: %w", err)
	}
	opsiArab, err := json.Marshal([]bank.OpsiPG{
		{ID: "A", Teks: "ألف"},
		{ID: "B", Teks: "باء"},
		{ID: "C", Teks: "جيم"},
		{ID: "D", Teks: "دال"},
	})
	if err != nil {
		return fixtureData{}, fmt.Errorf("encode opsi Arab fixture: %w", err)
	}
	opsiJodoh, err := json.Marshal(bank.OpsiJodoh{
		Kiri:  []bank.ItemJodoh{{ID: "k1", Teks: "Ibu kota Indonesia"}},
		Kanan: []bank.ItemJodoh{{ID: "n1", Teks: "Jakarta"}, {ID: "n2", Teks: "Bandung"}},
	})
	if err != nil {
		return fixtureData{}, fmt.Errorf("encode opsi menjodohkan fixture: %w", err)
	}
	soalLayanan := bank.BaruLayananSoal(conn, akses.Baru(conn))
	if _, err := soalLayanan.Buat(ctx, pelakuGuru, u.ID, bank.MasukanSoal{
		Tipe:         bank.TipePG,
		Pertanyaan:   "Pilih jawaban yang benar.",
		Opsi:         opsiPG,
		Kunci:        json.RawMessage(`"A"`),
		BobotSeratus: 200,
	}); err != nil {
		return fixtureData{}, fmt.Errorf("buat soal PG fixture: %w", err)
	}
	if _, err := soalLayanan.Buat(ctx, pelakuGuru, u.ID, bank.MasukanSoal{
		Tipe:         bank.TipePG,
		Pertanyaan:   "ما عاصمة إندونيسيا؟",
		ArahTeks:     "rtl",
		Opsi:         opsiArab,
		Kunci:        json.RawMessage(`"A"`),
		BobotSeratus: 200,
	}); err != nil {
		return fixtureData{}, fmt.Errorf("buat soal Arab fixture: %w", err)
	}
	if _, err := soalLayanan.Buat(ctx, pelakuGuru, u.ID, bank.MasukanSoal{
		Tipe:         bank.TipeMenjodohkan,
		Pertanyaan:   "Pasangkan ibu kota dengan negara.",
		Opsi:         opsiJodoh,
		Kunci:        json.RawMessage(`{"k1":"n1"}`),
		BobotSeratus: 200,
	}); err != nil {
		return fixtureData{}, fmt.Errorf("buat soal menjodohkan fixture: %w", err)
	}
	if _, err := soalLayanan.Buat(ctx, pelakuGuru, u.ID, bank.MasukanSoal{
		Tipe:         bank.TipeEssayKertas,
		Pertanyaan:   "Jelaskan jawabanmu di lembar jawaban.",
		BobotSeratus: 400,
	}); err != nil {
		return fixtureData{}, fmt.Errorf("buat soal essay fixture: %w", err)
	}

	terbit, err := auth.MasukSiswa(ctx, conn, auth.BaruPenyimpanDB(conn), auth.MasukSiswaInput{
		NIS:       siswa.NIS,
		PIN:       pin,
		UserAgent: "fixture-sesi laptop",
		IP:        "127.0.0.1",
	})
	if err != nil {
		return fixtureData{}, fmt.Errorf("buat sesi login fixture: %w", err)
	}
	hashPerangkat := sha256.Sum256([]byte(terbit.DeviceToken))
	info, err := sesi.BaruLayananDB(conn, nil).Mulai(ctx, sesi.Perangkat{
		SiswaID:    siswa.ID,
		DeviceHash: hex.EncodeToString(hashPerangkat[:]),
		Jenis:      "laptop",
	}, u.ID, "")
	if err != nil {
		return fixtureData{}, fmt.Errorf("mulai sesi fixture: %w", err)
	}
	if err := buatSesiSelesaiFixture(ctx, conn, masterLayanan, pelakuGuru, kelas.ID, u.ID); err != nil {
		return fixtureData{}, err
	}
	return fixtureData{database: namaDatabase, nis: siswa.NIS, pin: pin, ujianID: u.ID, sesiID: info.SesiID, guruUser: "fixture-sesi-guru", guruSandi: "FixtureSandi123!"}, nil
}

// buatSesiSelesaiFixture membuat dua siswa dengan sesi selesai untuk halaman nilai essay (NL-04b)
// dan rekap nilai (LP-01), ditambah satu siswa tanpa sesi.
// Sesi selesai tidak bisa dibuat lewat Mulai karena jendela waktu; barisnya ditulis langsung lalu
// dinilai oleh penilaian.HitungSesi. Skor essay siswa pertama diisi lewat LayananEssay.
func buatSesiSelesaiFixture(ctx context.Context, conn *sql.DB, m *master.Layanan, guru auth.Pelaku, kelasID, ujianID uint64) error {
	var essayID uint64
	if err := conn.QueryRowContext(ctx, `SELECT id FROM soal WHERE ujian_id=? AND tipe='essay_kertas' LIMIT 1`, ujianID).Scan(&essayID); err != nil {
		return fmt.Errorf("cari soal essay fixture: %w", err)
	}
	var sesiPertama uint64
	for i, nama := range []string{"Siswa Fixture Selesai Satu", "Siswa Fixture Selesai Dua"} {
		sw, _, err := m.BuatSiswa(ctx, 0, master.MasukanSiswa{NIS: fmt.Sprintf("FIX-S-%03d", i+2), Nama: nama, KelasID: kelasID, PIN: "135790"})
		if err != nil {
			return fmt.Errorf("buat siswa selesai fixture: %w", err)
		}
		res, err := conn.ExecContext(ctx, `INSERT INTO sesi_ujian (ujian_id,siswa_id,status,seed_acak,mulai_pada,selesai_pada,cara_selesai) VALUES (?,?,'selesai',?,NOW()-INTERVAL 2 HOUR,NOW()-INTERVAL 1 HOUR,'siswa')`, ujianID, sw.ID, 7+i)
		if err != nil {
			return fmt.Errorf("buat sesi selesai fixture: %w", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("id sesi selesai fixture: %w", err)
		}
		if i == 0 {
			sesiPertama = uint64(id)
		}
		if err := db.DalamTx(ctx, conn, func(tx *sql.Tx) error { return penilaian.HitungSesi(ctx, tx, uint64(id)) }); err != nil {
			return fmt.Errorf("hitung sesi selesai fixture: %w", err)
		}
	}
	// LP-01: satu pelanggaran pada sesi selesai kedua, dan satu siswa tanpa sesi (belum ikut).
	if _, err := conn.ExecContext(ctx, `INSERT INTO pelanggaran (sesi_id,jenis,device_type) SELECT id,'blur','laptop' FROM sesi_ujian WHERE ujian_id=? AND status='selesai' AND id<>? LIMIT 1`, ujianID, sesiPertama); err != nil {
		return fmt.Errorf("buat pelanggaran fixture: %w", err)
	}
	if _, _, err := m.BuatSiswa(ctx, 0, master.MasukanSiswa{NIS: "FIX-S-004", Nama: "Siswa Fixture Belum Ikut", KelasID: kelasID, PIN: "135790"}); err != nil {
		return fmt.Errorf("buat siswa belum ikut fixture: %w", err)
	}
	skor := 250
	if err := penilaian.BaruLayananEssay(conn, akses.Baru(conn)).Simpan(ctx, guru, ujianID, []penilaian.MasukanSkor{{SesiID: sesiPertama, SoalID: essayID, SkorSeratus: &skor}}); err != nil {
		return fmt.Errorf("isi skor essay fixture: %w", err)
	}
	return nil
}

type serverProcess struct {
	cmd      *exec.Cmd
	done     chan error
	stopOnce sync.Once
	stopErr  error
}

func bangunServer(ctx context.Context, root string) (string, func(), error) {
	dir, err := os.MkdirTemp("", "cbt-fixture-server-")
	if err != nil {
		return "", nil, fmt.Errorf("buat direktori biner server sementara: %w", err)
	}
	binary := filepath.Join(dir, "cbt-server")
	cmd := exec.CommandContext(ctx, "go", "build", "-o", binary, "./cmd/server")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOCACHE="+filepath.Join(os.TempDir(), "cbt-fixture-go-cache"))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		os.RemoveAll(dir)
		return "", nil, fmt.Errorf("build biner server sementara: %w", err)
	}
	return binary, func() { _ = os.RemoveAll(dir) }, nil
}

func mulaiServer(binary, root, dsn, alamat string) (*serverProcess, error) {
	env := make([]string, 0, len(os.Environ())+4)
	for _, item := range os.Environ() {
		kunci, _, ok := strings.Cut(item, "=")
		if ok && (kunci == "DATABASE_DSN" || kunci == "TEST_DATABASE_DSN" || kunci == "ADDR" || kunci == "AUTO_MIGRATE" || kunci == "APP_ENV" || kunci == "COOKIE_SECURE") {
			continue
		}
		env = append(env, item)
	}
	env = append(env,
		"DATABASE_DSN="+dsn,
		"ADDR="+alamat,
		"AUTO_MIGRATE=true",
		"APP_ENV=produksi",
		"COOKIE_SECURE=false",
	)
	cmd := exec.Command(binary)
	cmd.Dir = root
	cmd.Env = env
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGTERM}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("jalankan biner server fixture: %w", err)
	}
	p := &serverProcess{cmd: cmd, done: make(chan error, 1)}
	go func() { p.done <- cmd.Wait() }()
	return p, nil
}

func (p *serverProcess) hentikan() error {
	p.stopOnce.Do(func() {
		p.stopErr = p.hentikanSekali()
	})
	return p.stopErr
}

func (p *serverProcess) hentikanSekali() error {
	if p == nil || p.cmd == nil || p.cmd.Process == nil {
		return nil
	}
	pid := p.cmd.Process.Pid
	if err := syscall.Kill(-pid, syscall.SIGTERM); err != nil && !errors.Is(err, syscall.ESRCH) {
		return fmt.Errorf("kirim SIGTERM ke grup server: %w", err)
	}
	select {
	case <-p.done:
		return nil
	case <-time.After(5 * time.Second):
		if err := syscall.Kill(-pid, syscall.SIGKILL); err != nil && !errors.Is(err, syscall.ESRCH) {
			return fmt.Errorf("kirim SIGKILL ke grup server: %w", err)
		}
		<-p.done
		return nil
	}
}

func alamatHealth(alamat string) (string, error) {
	host, port, err := net.SplitHostPort(alamat)
	if err != nil {
		return "", fmt.Errorf("alamat server tidak sah: %w", err)
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port) + "/healthz", nil
}

func tungguServer(ctx context.Context, healthURL string) error {
	client := &http.Client{Timeout: 500 * time.Millisecond}
	deadline := time.NewTimer(20 * time.Second)
	defer deadline.Stop()
	for {
		resp, err := client.Get(healthURL)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			return fmt.Errorf("server fixture tidak siap pada %s", healthURL)
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func pastikanPortBebas(alamat string) error {
	listener, err := net.Listen("tcp", alamat)
	if err != nil {
		return fmt.Errorf("port fixture masih terpakai pada %s: %w", alamat, err)
	}
	return listener.Close()
}

func jalankan(args []string) (runErr error) {
	flags := flag.NewFlagSet("fixture-sesi", flag.ContinueOnError)
	serve := flags.Bool("serve", false, "jalankan server sementara sampai dihentikan")
	alamat := flags.String("addr", ":18088", "alamat server sementara")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if !*serve {
		return errors.New("fixture harus dijalankan dengan --serve agar dapat dipakai browser")
	}
	root, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("baca direktori kerja: %w", err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		return fmt.Errorf("fixture harus dijalankan dari root repo: %w", err)
	}
	// Periksa port SEBELUM membuat database dan server: bila port sudah dipegang
	// proses lain, health check akan dijawab proses itu dan fixture salah mengira siap.
	if err := pastikanPortBebas(*alamat); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	batas, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	conn, fixture, err := bukaFixture(batas)
	if err != nil {
		return err
	}
	defer conn.Close()
	defer func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cleanupCancel()
		if err := fixture.hapus(cleanupCtx); err != nil {
			if runErr == nil {
				runErr = err
			} else {
				runErr = fmt.Errorf("%v; cleanup fixture: %w", runErr, err)
			}
		}
	}()

	data, err := buatDataFixture(batas, conn, fixture.nama)
	if err != nil {
		return err
	}
	cfg, err := mysql.ParseDSN(os.Getenv("TEST_DATABASE_DSN"))
	if err != nil {
		return fmt.Errorf("parse DSN internal fixture: %w", err)
	}
	cfg.DBName = fixture.nama
	binary, hapusBinary, err := bangunServer(batas, root)
	if err != nil {
		return err
	}
	defer hapusBinary()
	proc, err := mulaiServer(binary, root, cfg.FormatDSN(), *alamat)
	if err != nil {
		return err
	}
	defer proc.hentikan()
	healthURL, err := alamatHealth(*alamat)
	if err != nil {
		return err
	}
	if err := tungguServer(batas, healthURL); err != nil {
		return err
	}
	baseURL := strings.TrimSuffix(healthURL, "/healthz")
	fmt.Printf("Fixture siswa sintetis siap\n")
	fmt.Printf("URL login: %s/siswa/login\n", baseURL)
	fmt.Printf("URL sesi: %s/siswa/sesi/%d\n", baseURL, data.sesiID)
	fmt.Printf("Database: %s\n", data.database)
	fmt.Printf("Ujian ID: %d\n", data.ujianID)
	fmt.Printf("Sesi ID: %d\n", data.sesiID)
	fmt.Printf("NIS: %s\n", data.nis)
	fmt.Printf("PIN: %s\n", data.pin)
	fmt.Printf("URL login guru: %s/login\n", baseURL)
	fmt.Printf("Guru: %s / %s\n", data.guruUser, data.guruSandi)
	fmt.Printf("URL nilai essay: %s/guru/ujian/%d/nilai-essay\n", baseURL, data.ujianID)
	fmt.Printf("URL rekap nilai: %s/guru/ujian/%d/rekap\n", baseURL, data.ujianID)
	fmt.Println("Hentikan dengan Ctrl-C untuk menghentikan server dan menghapus database fixture.")

	<-ctx.Done()
	if err := proc.hentikan(); err != nil {
		return err
	}
	if err := pastikanPortBebas(*alamat); err != nil {
		return err
	}
	return nil
}

func main() {
	if err := jalankan(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "fixture-sesi:", err)
		os.Exit(1)
	}
}
