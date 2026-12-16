package sesi_test

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"cbt-go/internal/db"
	"cbt-go/internal/sesi"
	"cbt-go/internal/testdb"
	"github.com/go-sql-driver/mysql"
)

func autoSeed(t *testing.T, f *mulaiFixture, n int) []tambahanSesi {
	t.Helper()
	q := seedSoalMuat(t, f, 1, "pg", "Soal auto", opsiPGMuat, `"A"`, "2")
	out := make([]tambahanSesi, n)
	for i := range out {
		out[i] = tambahanSeed(t, f, "sedang_ujian")
		mulaiExec(t, f.c, "UPDATE sesi_ujian SET batas_waktu=NOW()-INTERVAL 60 SECOND WHERE id=?", out[i].id)
		mulaiExec(t, f.c, "INSERT INTO jawaban(sesi_id,soal_id,isi,versi) VALUES (?,?,?,1)", out[i].id, q, `"A"`)
	}
	return out
}

type autoSimpan struct {
	status, cara, token, koreksi string
	selesai                      sql.NullTime
	skor                         sql.NullString
	nilai                        sql.NullInt64
}

func autoBaca(t *testing.T, f *mulaiFixture, id uint64) autoSimpan {
	t.Helper()
	var v autoSimpan
	if err := f.c.QueryRow("SELECT status,COALESCE(cara_selesai,''),COALESCE(device_token,''),status_koreksi,selesai_pada,skor_otomatis,nilai_akhir FROM sesi_ujian WHERE id=?", id).Scan(&v.status, &v.cara, &v.token, &v.koreksi, &v.selesai, &v.skor, &v.nilai); err != nil {
		t.Fatal(err)
	}
	return v
}
func autoSah(t *testing.T, f *mulaiFixture, id uint64, cara sesi.CaraSelesai) {
	t.Helper()
	v := autoBaca(t, f, id)
	if v.status != "selesai" || v.cara != string(cara) || !v.selesai.Valid || !v.skor.Valid || v.skor.String != "2.00" || !v.nilai.Valid || v.nilai.Int64 != 100 || v.koreksi != "final" {
		t.Fatalf("sesi %d: %+v", id, v)
	}
}
func TestAutofinalize_WaktuHabis(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	a := autoSeed(t, f, 1)[0]
	token := autoBaca(t, f, a.id).token
	out, err := f.l.Autofinalize(context.Background(), 100)
	if err != nil || len(out) != 1 || out[0].SesiID != a.id || out[0].Status != sesi.StatusSelesai || out[0].CaraSelesai != sesi.CaraWaktuHabis || out[0].SisaDetik != 0 {
		t.Fatalf("%+v %v", out, err)
	}
	autoSah(t, f, a.id, sesi.CaraWaktuHabis)
	if autoBaca(t, f, a.id).token != token {
		t.Fatal("device berubah")
	}
	tambahanTanpaLog(t, f)
}
func TestAutofinalize_Terkunci(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	a := autoSeed(t, f, 2)
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET status='keluar_paksa' WHERE id=?", a[0].id)
	out, err := f.l.Autofinalize(context.Background(), 100)
	if err != nil || len(out) != 2 {
		t.Fatalf("%+v %v", out, err)
	}
	for i, cara := range []sesi.CaraSelesai{sesi.CaraAutofinalizeKunci, sesi.CaraWaktuHabis} {
		asal := sesi.StatusSedangUjian
		if i == 0 {
			asal = sesi.StatusKeluarPaksa
		}
		if !sesi.CaraSah(asal, cara) || out[i].CaraSelesai != cara {
			t.Fatal(out)
		}
		autoSah(t, f, a[i].id, cara)
	}
}
func TestAutofinalize_TidakTersentuh(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	a := autoSeed(t, f, 4)
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET batas_waktu=NOW()-INTERVAL 10 SECOND WHERE id=?", a[0].id)
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET batas_waktu=NOW()+INTERVAL 1 HOUR WHERE id=?", a[1].id)
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET status='belum_mulai' WHERE id=?", a[2].id)
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET status='selesai',cara_selesai='siswa',selesai_pada=NOW(),skor_otomatis=1,nilai_akhir=50 WHERE id=?", a[3].id)
	before := make([]autoSimpan, 4)
	for i, s := range a {
		before[i] = autoBaca(t, f, s.id)
	}
	out, err := f.l.Autofinalize(context.Background(), 100)
	if err != nil || out == nil || len(out) != 0 {
		t.Fatalf("%+v %v", out, err)
	}
	for i, s := range a {
		if after := autoBaca(t, f, s.id); after != before[i] {
			t.Fatalf("berubah %+v -> %+v", before[i], after)
		}
	}
}
func TestAutofinalize_BarisTerkunciDilewati(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	a := autoSeed(t, f, 2)
	tx, err := f.c.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	var id uint64
	if err := tx.QueryRow("SELECT id FROM sesi_ujian WHERE id=? FOR UPDATE", a[0].id).Scan(&id); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	start := time.Now()
	out, err := f.l.Autofinalize(ctx, 100)
	if err != nil || len(out) != 1 || out[0].SesiID != a[1].id || time.Since(start) >= time.Second {
		t.Fatalf("%+v %v dur=%v", out, err, time.Since(start))
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	out, err = f.l.Autofinalize(context.Background(), 100)
	if err != nil || len(out) != 1 || out[0].SesiID != a[0].id {
		t.Fatalf("%+v %v", out, err)
	}
}
func TestAutofinalize_DuaWorkerTidakDobel(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	a := autoSeed(t, f, 150)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	start := make(chan struct{})
	results := make(chan []sesi.Info, 2)
	errs := make(chan error, 2)
	for range 2 {
		go func() {
			<-start
			all := []sesi.Info{}
			for {
				out, err := f.l.Autofinalize(ctx, 100)
				if err != nil {
					errs <- err
					results <- all
					return
				}
				all = append(all, out...)
				if len(out) == 0 {
					errs <- nil
					results <- all
					return
				}
			}
		}()
	}
	close(start)
	seen := map[uint64]bool{}
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
		for _, v := range <-results {
			if seen[v.SesiID] {
				t.Fatalf("dobel %d", v.SesiID)
			}
			seen[v.SesiID] = true
		}
	}
	if len(seen) != 150 {
		t.Fatalf("jumlah=%d", len(seen))
	}
	for _, s := range a {
		autoSah(t, f, s.id, sesi.CaraWaktuHabis)
	}
}
func TestAutofinalize_ParalelDenganSelesai(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	a := autoSeed(t, f, 1)[0]
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for range 20 {
		mulaiExec(t, f.c, "UPDATE sesi_ujian SET status='sedang_ujian',cara_selesai=NULL,selesai_pada=NULL,skor_otomatis=NULL,nilai_akhir=NULL WHERE id=?", a.id)
		start := make(chan struct{})
		ready := make(chan struct{}, 2)
		ca := make(chan error, 1)
		cb := make(chan struct {
			n   int
			err error
		}, 1)
		go func() { ready <- struct{}{}; <-start; _, err := f.l.Selesai(ctx, a.p, a.id); ca <- err }()
		go func() {
			ready <- struct{}{}
			<-start
			out, err := f.l.Autofinalize(ctx, 100)
			cb <- struct {
				n   int
				err error
			}{len(out), err}
		}()
		<-ready
		<-ready
		close(start)
		ea, b := <-ca, <-cb
		if b.err != nil || (ea != nil && !errors.Is(ea, sesi.ErrSudahSelesai)) || (ea == nil && b.n != 0) || (ea != nil && b.n != 1) {
			t.Fatalf("selesai=%v auto=%+v", ea, b)
		}
		autoSah(t, f, a.id, sesi.CaraWaktuHabis)
	}
}
func TestAutofinalize_Batch(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	autoSeed(t, f, 250)
	out, err := f.l.Autofinalize(context.Background(), 100)
	if err != nil || len(out) != 100 {
		t.Fatalf("%d %v", len(out), err)
	}
	mulaiExec(t, f.c, "UPDATE sesi_ujian SET status='sedang_ujian',cara_selesai=NULL,selesai_pada=NULL,skor_otomatis=NULL,nilai_akhir=NULL")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	done := make(chan struct{})
	sizes := []int{}
	logger := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	go func() {
		sesi.JalankanAutofinalize(ctx, f.l, 50*time.Millisecond, 100, logger, func(info []sesi.Info) {
			sizes = append(sizes, len(info))
			for _, v := range info {
				autoSah(t, f, v.SesiID, sesi.CaraWaktuHabis)
			}
			if len(sizes) == 3 {
				cancel()
			}
		})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(11 * time.Second):
		t.Fatal("pekerja macet")
	}
	if !reflect.DeepEqual(sizes, []int{100, 100, 50}) {
		t.Fatalf("batch=%v", sizes)
	}
}
func TestJalankanAutofinalize_BerhentiRapi(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	autoSeed(t, f, 1)
	var attempts atomic.Int32
	c := autoPoolHook(t, f, func() error {
		if attempts.Add(1) == 1 {
			return errors.New("galat DB sementara untuk tes")
		}
		return nil
	}, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	var log autoLog
	go func() {
		sesi.JalankanAutofinalize(ctx, sesi.BaruLayananDB(c, nil), 10*time.Millisecond, 100, slog.New(slog.NewTextHandler(&log, nil)), func([]sesi.Info) { cancel() })
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("tidak pulih dari galat DB")
	}
	if attempts.Load() < 2 || !strings.Contains(log.String(), "WARN") || !strings.Contains(log.String(), "galat DB sementara") {
		t.Fatalf("attempt=%d log=%s", attempts.Load(), log.String())
	}
	stopped, cancelStop := context.WithCancel(context.Background())
	returned := make(chan struct{})
	go func() { sesi.JalankanAutofinalize(stopped, f.l, time.Hour, 100, slog.Default(), nil); close(returned) }()
	cancelStop()
	select {
	case <-returned:
	case <-time.After(time.Second):
		t.Fatal("shutdown tidak rapi")
	}
}
func TestAutofinalize_MaksTidakSah(t *testing.T) {
	t.Parallel()
	c, h := testdb.BaruHitung(t)
	var err error
	var out []sesi.Info
	n := h.Ukur(func() { out, err = sesi.BaruLayananDB(c, nil).Autofinalize(context.Background(), 0) })
	if n != 0 || !errors.Is(err, sesi.ErrInputTidakSah) || out != nil {
		t.Fatalf("%d %+v %v", n, out, err)
	}
	if _, err := sesi.BaruLayananDB(nil, nil).Autofinalize(context.Background(), 0); !errors.Is(err, sesi.ErrInputTidakSah) {
		t.Fatal(err)
	}
}
func TestAutofinalize_Kueri(t *testing.T) {
	t.Parallel()
	for _, n := range []int{1, 50} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			c, h := testdb.BaruHitung(t)
			f := mulaiBaruDari(t, c)
			autoSeed(t, f, n)
			var out []sesi.Info
			var err error
			got := h.Ukur(func() { out, err = f.l.Autofinalize(context.Background(), 100) })
			if err != nil || len(out) != n || got != int64(8+n) {
				t.Fatalf("n=%d hasil=%d statement=%d err=%v", n, len(out), got, err)
			}
			t.Logf("%d sesi = %d statement", n, got)
		})
	}
}

// Hook ini hanya membungkus driver tes; seluruh SELECT/UPDATE tetap dieksekusi MySQL.
type autoConnMySQL interface {
	driver.Conn
	driver.QueryerContext
	driver.ExecerContext
	driver.ConnPrepareContext
	driver.ConnBeginTx
	driver.Pinger
	driver.NamedValueChecker
	driver.SessionResetter
	driver.Validator
}
type autoStmtMySQL interface {
	driver.Stmt
	driver.StmtQueryContext
	driver.StmtExecContext
	driver.NamedValueChecker
}
type autoConnector struct {
	driver.Connector
	before func() error
	after  func() error
}
type autoConn struct {
	autoConnMySQL
	hook *autoConnector
}
type autoStmt struct {
	autoStmtMySQL
	hook      *autoConnector
	candidate bool
}
type autoRows struct {
	driver.Rows
	after func() error
	once  sync.Once
	err   error
}

func autoCandidate(q string) bool {
	return strings.Contains(q, "LIMIT ?") && strings.Contains(q, "sesi_ujian")
}
func (c *autoConnector) Connect(ctx context.Context) (driver.Conn, error) {
	v, err := c.Connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &autoConn{v.(autoConnMySQL), c}, nil
}
func (c *autoConn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	if autoCandidate(q) && c.hook.before != nil {
		if err := c.hook.before(); err != nil {
			return nil, err
		}
	}
	rows, err := c.autoConnMySQL.QueryContext(ctx, q, args)
	if err == nil && autoCandidate(q) && c.hook.after != nil {
		rows = &autoRows{Rows: rows, after: c.hook.after}
	}
	return rows, err
}
func (c *autoConn) PrepareContext(ctx context.Context, q string) (driver.Stmt, error) {
	v, err := c.autoConnMySQL.PrepareContext(ctx, q)
	if err != nil {
		return nil, err
	}
	return &autoStmt{v.(autoStmtMySQL), c.hook, autoCandidate(q)}, nil
}
func (s *autoStmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	if s.candidate && s.hook.before != nil {
		if err := s.hook.before(); err != nil {
			return nil, err
		}
	}
	rows, err := s.autoStmtMySQL.QueryContext(ctx, args)
	if err == nil && s.candidate && s.hook.after != nil {
		rows = &autoRows{Rows: rows, after: s.hook.after}
	}
	return rows, err
}
func (r *autoRows) Close() error {
	r.once.Do(func() {
		r.err = r.Rows.Close()
		if r.err == nil {
			r.err = r.after()
		}
	})
	return r.err
}
func autoPoolHook(t *testing.T, f *mulaiFixture, before, after func() error) *sql.DB {
	t.Helper()
	cfg, err := mysql.ParseDSN(os.Getenv("TEST_DATABASE_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.c.QueryRow("SELECT DATABASE()").Scan(&cfg.DBName); err != nil {
		t.Fatal(err)
	}
	cfg.ParseTime = true
	cfg.Loc = time.FixedZone("WIB", 7*3600)
	if cfg.Params == nil {
		cfg.Params = map[string]string{}
	}
	cfg.Params["time_zone"] = "'+07:00'"
	connector, err := mysql.NewConnector(cfg)
	if err != nil {
		t.Fatal(err)
	}
	c, err := db.OpenConnector(context.Background(), &autoConnector{connector, before, after})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

type autoLog struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (l *autoLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.Write(p)
}
func (l *autoLog) String() string { l.mu.Lock(); defer l.mu.Unlock(); return l.buf.String() }
func TestAutofinalize_UlangSyarat(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	a := autoSeed(t, f, 1)[0]
	var calls atomic.Int32
	c := autoPoolHook(t, f, nil, func() error {
		if calls.Add(1) == 1 {
			_, err := f.c.Exec("UPDATE sesi_ujian SET batas_waktu=NOW()+INTERVAL 1 HOUR WHERE id=?", a.id)
			return err
		}
		return nil
	})
	out, err := sesi.BaruLayananDB(c, nil).Autofinalize(context.Background(), 100)
	if err != nil || len(out) != 0 || calls.Load() != 1 {
		t.Fatalf("hasil=%+v err=%v hooks=%d", out, err, calls.Load())
	}
	v := autoBaca(t, f, a.id)
	if v.status != "sedang_ujian" || v.nilai.Valid || v.selesai.Valid {
		t.Fatalf("sesi diperpanjang difinalisasi: %+v", v)
	}
}

func TestAutofinalize_KunciRusakTidakMenahanUjianLain(t *testing.T) {
	t.Parallel()
	f := mulaiBaru(t)
	rusak := autoSeed(t, f, 1)[0]
	mulaiExec(t, f.c, "UPDATE soal SET kunci='{}' WHERE ujian_id=?", f.u)
	f.u = mulaiExec(t, f.c, "INSERT INTO ujian(judul,mapel_id,guru_id,durasi_menit,mulai,selesai,batas_pelanggaran) SELECT 'Ujian sehat',mapel_id,guru_id,durasi_menit,mulai,selesai,batas_pelanggaran FROM ujian WHERE id=?", f.u)
	sehat := autoSeed(t, f, 2)
	got, err := f.l.Autofinalize(context.Background(), 2)
	if err == nil || len(got) != 2 {
		t.Fatalf("dua sesi sehat harus selesai dan galat kunci dilaporkan: sesi=%+v galat=%v", got, err)
	}
	for _, s := range sehat {
		if got := autoBaca(t, f, s.id).status; got != "selesai" {
			t.Fatalf("sesi sehat %d: %s", s.id, got)
		}
	}
	if got := autoBaca(t, f, rusak.id).status; got != "sedang_ujian" {
		t.Fatalf("sesi dengan kunci rusak: %s", got)
	}
}
