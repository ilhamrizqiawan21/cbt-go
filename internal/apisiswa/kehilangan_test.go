package apisiswa_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"

	"cbt-go/internal/akses"
	"cbt-go/internal/apisiswa"
	"cbt-go/internal/auth"
	"cbt-go/internal/db"
	"cbt-go/internal/httpx"
	"cbt-go/internal/sesi"
	"cbt-go/internal/testdb"
)

type catatanHilang struct {
	id        uint64
	cookie    string
	client    *http.Client
	ack, coba uint32
}
type fixtureHilang struct {
	ctx   context.Context
	soal  []uint64
	siswa []catatanHilang
}

func rakit(t *testing.T, conn *sql.DB) *httptest.Server {
	t.Helper()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := httptest.NewServer(httpx.NewRouter(httpx.Deps{
		Log: log, Sesi: auth.Sesi(auth.BaruPenyimpanDB(conn), false, log),
		Rute: func(m *http.ServeMux) {
			apisiswa.Pasang(m, apisiswa.Deps{Log: log, Sesi: sesi.BaruLayananDB(conn, akses.Baru(conn))})
		},
	}))
	t.Cleanup(srv.Close)
	return srv
}
func fixtureKehilangan(t *testing.T, ctx context.Context, conn *sql.DB) *fixtureHilang {
	t.Helper()
	exec := func(q string, args ...any) uint64 {
		r, err := conn.ExecContext(ctx, q, args...)
		if err != nil {
			t.Fatal(err)
		}
		id, err := r.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
		return uint64(id)
	}
	g := exec("INSERT INTO pengguna(username,password_hash,nama,peran) VALUES (?,?,?,?)", "guru-hilang", "tidak-dipakai", "Guru Uji", "guru")
	k := exec("INSERT INTO kelas(nama,tingkat) VALUES (?,?)", "Kelas Uji", 1)
	m := exec("INSERT INTO mapel(kode,nama) VALUES (?,?)", "HIL", "Mapel Uji")
	u := exec("INSERT INTO ujian(judul,mapel_id,guru_id,durasi_menit,mulai,selesai,batas_pelanggaran) VALUES (?,?,?,60,NOW()-INTERVAL 10 MINUTE,NOW()+INTERVAL 2 HOUR,5)", "Ujian Uji", m, g)
	exec("INSERT INTO ujian_kelas(ujian_id,kelas_id) VALUES (?,?)", u, k)
	f := &fixtureHilang{ctx: ctx}
	opsi := `[{"id":"A","teks":"Alpha"},{"id":"B","teks":"Beta"},{"id":"C","teks":"Gamma"},{"id":"D","teks":"Delta"}]`
	for i := 1; i <= 100; i++ {
		f.soal = append(f.soal, exec("INSERT INTO soal(ujian_id,urutan,tipe,pertanyaan,arah_teks,opsi,kunci,bobot) VALUES (?,?,'pg',?,'ltr',?,?,?)", u, i, "Soal Uji", opsi, `"A"`, "2"))
	}
	for i := range 10 {
		id := exec("INSERT INTO siswa(nis,nama,kelas_id) VALUES (?,?,?)", fmt.Sprintf("hilang-%03d", i), "Siswa Uji", k)
		login, err := auth.BaruPenyimpanDB(conn).Buat(ctx, auth.SesiBaru{SiswaID: id})
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256([]byte(login.DeviceToken))
		info, err := sesi.BaruLayananDB(conn, akses.Baru(conn)).Mulai(ctx, sesi.Perangkat{SiswaID: id, DeviceHash: hex.EncodeToString(hash[:]), Jenis: "laptop"}, u, "")
		if err != nil {
			t.Fatal(err)
		}
		tr := http.DefaultTransport.(*http.Transport).Clone()
		t.Cleanup(tr.CloseIdleConnections)
		f.siswa = append(f.siswa, catatanHilang{id: info.SesiID, cookie: login.Token, client: &http.Client{Transport: tr, Timeout: 10 * time.Second}})
	}
	return f
}
func isiHilang(i, j int, r uint32) string { return fmt.Sprintf("%q", string(rune('A'+(i+j+int(r))%4))) }
func (f *fixtureHilang) kirim(url string, i int, r uint32, status sesi.StatusAck) (int, []byte, error) {
	item := make([]sesi.ItemJawaban, len(f.soal))
	for j, id := range f.soal {
		item[j] = sesi.ItemJawaban{SoalID: id, Versi: r, Isi: json.RawMessage(isiHilang(i, j, r))}
	}
	body, err := json.Marshal(struct {
		Item []sesi.ItemJawaban `json:"item"`
	}{item})
	if err != nil {
		return 0, nil, err
	}
	req, err := http.NewRequestWithContext(f.ctx, "POST", fmt.Sprintf("%s/api/sesi/%d/jawaban", url, f.siswa[i].id), bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: f.siswa[i].cookie})
	resp, err := f.siswa[i].client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	raw, readErr := io.ReadAll(resp.Body)
	closeErr := resp.Body.Close()
	if readErr != nil {
		return resp.StatusCode, raw, readErr
	}
	if closeErr != nil {
		return resp.StatusCode, raw, closeErr
	}
	if resp.StatusCode != 200 {
		return resp.StatusCode, raw, fmt.Errorf("HTTP %d: %s", resp.StatusCode, raw)
	}
	var out sesi.HasilSinkron
	if err := json.Unmarshal(raw, &out); err != nil {
		return 200, raw, err
	}
	if len(out.Ack) != 100 {
		return 200, raw, fmt.Errorf("ACK jumlah %d", len(out.Ack))
	}
	for j, a := range out.Ack {
		if a.SoalID != item[j].SoalID || a.Versi != r || a.Status != status {
			return 200, raw, fmt.Errorf("ACK[%d]=%+v ingin %s", j, a, status)
		}
	}
	return 200, raw, nil
}
func periksa(t *testing.T, conn *sql.DB, f *fixtureHilang) {
	t.Helper()
	args := make([]any, len(f.siswa))
	indeks := map[uint64]int{}
	soal := map[uint64]int{}
	for i, s := range f.siswa {
		args[i] = s.id
		indeks[s.id] = i
	}
	for j, id := range f.soal {
		soal[id] = j
	}
	rows, err := conn.QueryContext(f.ctx, "SELECT sesi_id,soal_id,versi,isi FROM jawaban WHERE sesi_id IN ("+strings.TrimSuffix(strings.Repeat("?,", len(args)), ",")+")", args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	jumlah := make([]int, len(args))
	versi := make([]uint32, len(args))
	seen := map[[2]uint64]bool{}
	for rows.Next() {
		var sid, qid uint64
		var v uint32
		var raw string
		if err := rows.Scan(&sid, &qid, &v, &raw); err != nil {
			t.Fatal(err)
		}
		i, ok := indeks[sid]
		j, ok2 := soal[qid]
		key := [2]uint64{sid, qid}
		if !ok || !ok2 || seen[key] {
			t.Fatalf("pasangan tidak sah %v", key)
		}
		seen[key] = true
		if jumlah[i] > 0 && versi[i] != v {
			t.Fatalf("batch tidak atomik siswa=%d versi=%d/%d", i, versi[i], v)
		}
		jumlah[i]++
		versi[i] = v
		if v < f.siswa[i].ack || v > f.siswa[i].coba || raw != isiHilang(i, j, v) {
			t.Fatalf("jawaban siswa=%d soal=%d v=%d isi=%s ACK=%d coba=%d", i, j, v, raw, f.siswa[i].ack, f.siswa[i].coba)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	for i, n := range jumlah {
		if n != 100 {
			t.Fatalf("siswa=%d jumlah=%d ingin 100", i, n)
		}
	}
}
func bukaHilang(t *testing.T, ctx context.Context, dsn string) *sql.DB {
	t.Helper()
	conn, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	})
	return conn
}
func paralelHilang(t *testing.T, f *fixtureHilang, fn func(int) error) {
	t.Helper()
	var wg sync.WaitGroup
	for i := range f.siswa {
		wg.Go(func() {
			if err := fn(i); err != nil {
				t.Errorf("siswa=%d: %v", i, err)
			}
		})
	}
	wg.Wait()
}
func TestKehilangan_RestartBersih(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	conn, dsn := testdb.BaruDSN(t)
	f := fixtureKehilangan(t, ctx, conn)
	srv := rakit(t, conn)
	paralelHilang(t, f, func(i int) error {
		for r := uint32(1); r <= 5; r++ {
			if _, _, err := f.kirim(srv.URL, i, r, sesi.AckOK); err != nil {
				return err
			}
		}
		f.siswa[i].ack = 5
		f.siswa[i].coba = 5
		return nil
	})
	if t.Failed() {
		return
	}
	srv.Close()
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	conn2 := bukaHilang(t, ctx, dsn)
	srv2 := rakit(t, conn2)
	periksa(t, conn2, f)
	var n int
	if err := conn2.QueryRowContext(ctx, "SELECT COUNT(*) FROM jawaban").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1000 {
		t.Fatalf("jumlah=%d", n)
	}
	for i, s := range f.siswa {
		req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/api/sesi/%d/soal", srv2.URL, s.id), nil)
		if err != nil {
			t.Fatal(err)
		}
		req.AddCookie(&http.Cookie{Name: auth.NamaCookie, Value: s.cookie})
		resp, err := s.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var out sesi.Muatan
		err = json.NewDecoder(resp.Body).Decode(&out)
		ce := resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if ce != nil {
			t.Fatal(ce)
		}
		if resp.StatusCode != 200 || len(out.Soal) != 100 {
			t.Fatalf("muat status=%d soal=%d", resp.StatusCode, len(out.Soal))
		}
		got := map[uint64]sesi.SoalSesi{}
		for _, q := range out.Soal {
			got[q.ID] = q
		}
		for j, id := range f.soal {
			q, ok := got[id]
			if !ok || q.Versi != 5 || string(q.Jawaban) != isiHilang(i, j, 5) {
				t.Fatalf("muat siswa=%d soal=%d versi=%d isi=%s", i, id, q.Versi, q.Jawaban)
			}
		}
	}
	for _, tc := range []struct {
		r uint32
		s sesi.StatusAck
	}{{3, sesi.AckBasi}, {5, sesi.AckOK}} {
		if _, _, err := f.kirim(srv2.URL, 0, tc.r, tc.s); err != nil {
			t.Fatal(err)
		}
		periksa(t, conn2, f)
	}
}

func putusSaatHenti(sedangPutus bool, code int, err error) bool {
	return sedangPutus && err != nil &&
		(code == 0 || (code == http.StatusOK && errors.Is(err, io.ErrUnexpectedEOF)))
}

func TestPutusSaatHenti(t *testing.T) {
	for _, tc := range []struct {
		nama  string
		putus bool
		code  int
		err   error
		want  bool
	}{
		{"badan terpotong ketika diputus", true, http.StatusOK, io.ErrUnexpectedEOF, true},
		{"tanpa header ketika diputus", true, 0, io.EOF, true},
		{"badan terpotong sebelum putus", false, http.StatusOK, io.ErrUnexpectedEOF, false},
		{"gagal koneksi sebelum putus", false, 0, io.EOF, false},
		{"HTTP 500 tidak diabaikan", true, http.StatusInternalServerError, io.ErrUnexpectedEOF, false},
		{"ACK tidak sah tidak diabaikan", true, http.StatusOK, errors.New("ACK invalid"), false},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			if got := putusSaatHenti(tc.putus, tc.code, tc.err); got != tc.want {
				t.Fatalf("putusSaatHenti() = %t, ingin %t", got, tc.want)
			}
		})
	}
}

func TestKehilangan_ServerDiputus(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	conn, dsn := testdb.BaruDSN(t)
	f := fixtureKehilangan(t, ctx, conn)
	srv := rakit(t, conn)
	var total atomic.Int32
	var sedangPutus atomic.Bool
	siap := make(chan struct{})
	var wg sync.WaitGroup
	for i := range f.siswa {
		wg.Go(func() {
			for r := uint32(1); ; r++ {
				f.siswa[i].coba = r
				code, _, err := f.kirim(srv.URL, i, r, sesi.AckOK)
				if err != nil {
					if !putusSaatHenti(sedangPutus.Load(), code, err) {
						t.Errorf("galat HTTP di luar pemutusan yang diharapkan (status=%d): %v", code, err)
					}
					return
				}
				f.siswa[i].ack = r
				if total.Add(1) == 20 {
					close(siap)
				}
			}
		})
	}
	select {
	case <-siap:
	case <-ctx.Done():
		t.Error(ctx.Err())
	}
	// Publikasikan fase pemutusan sebelum menutup koneksi yang masih membaca badan respons.
	sedangPutus.Store(true)
	srv.CloseClientConnections()
	srv.Close()
	wg.Wait()
	if t.Failed() {
		return
	}
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	conn2 := bukaHilang(t, ctx, dsn)
	periksa(t, conn2, f)
	srv2 := rakit(t, conn2)
	paralelHilang(t, f, func(i int) error {
		_, _, err := f.kirim(srv2.URL, i, f.siswa[i].coba, sesi.AckOK)
		if err == nil {
			f.siswa[i].ack = f.siswa[i].coba
		}
		return err
	})
	if !t.Failed() {
		periksa(t, conn2, f)
	}
}

func TestKehilangan_KoneksiDBDibunuh(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	conn, dsn := testdb.BaruDSN(t)
	f := fixtureKehilangan(t, ctx, conn)
	srv := rakit(t, conn)
	admin := bukaHilang(t, ctx, dsn)
	var total atomic.Int32
	siap := make(chan struct{})
	lanjut := make(chan struct{})
	var wg sync.WaitGroup
	for i := range f.siswa {
		wg.Go(func() {
			for r := uint32(1); r <= 8; r++ {
				f.siswa[i].coba = r
				for attempt := 0; ; attempt++ {
					code, raw, err := f.kirim(srv.URL, i, r, sesi.AckOK)
					if err == nil {
						break
					}
					if code < 500 || code > 599 {
						t.Errorf("siswa=%d: %v", i, err)
						return
					}
					t.Logf("tidak pasti siswa=%d ronde=%d HTTP=%d", i, r, code)
					for _, rahasia := range []string{"Error 1", "invalid connection", "SELECT"} {
						if bytes.Contains(raw, []byte(rahasia)) {
							t.Errorf("galat membocorkan %q: %s", rahasia, raw)
							return
						}
					}
					if attempt >= 5 {
						t.Errorf("kirim ulang habis: %v", err)
						return
					}
					select {
					case <-time.After(10 * time.Millisecond):
					case <-ctx.Done():
						t.Error(ctx.Err())
						return
					}
				}
				f.siswa[i].ack = r
				if total.Add(1) == 20 {
					close(siap)
				}
				if r == 3 {
					select {
					case <-lanjut:
					case <-ctx.Done():
						t.Error(ctx.Err())
						return
					}
				}
			}
		})
	}
	select {
	case <-siap:
	case <-ctx.Done():
		t.Error(ctx.Err())
	}
	rows, err := admin.QueryContext(ctx, "SELECT ID FROM information_schema.PROCESSLIST WHERE DB = DATABASE() AND ID <> CONNECTION_ID()")
	var ids []uint64
	if err == nil {
		for rows.Next() {
			var id uint64
			if err = rows.Scan(&id); err != nil {
				break
			}
			ids = append(ids, id)
		}
		if err == nil {
			err = rows.Err()
		}
		ce := rows.Close()
		if err == nil {
			err = ce
		}
	}
	if err == nil {
		if len(ids) == 0 {
			t.Error("tidak ada koneksi untuk dibunuh")
		}
		for _, id := range ids {
			_, err = admin.ExecContext(ctx, fmt.Sprintf("KILL %d", id))
			if err != nil {
				break
			}
		}
	}
	close(lanjut)
	wg.Wait()
	if err != nil {
		var me *mysql.MySQLError
		if errors.As(err, &me) && (me.Number == 1095 || me.Number == 1227) {
			t.Skipf("KILL ditolak hak akses: %v", err)
		}
		t.Fatal(err)
	}
	t.Logf("KILL %d koneksi", len(ids))
	if t.Failed() {
		return
	}
	periksa(t, conn, f)
	srv.Close()
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	periksa(t, bukaHilang(t, ctx, dsn), f)
}
