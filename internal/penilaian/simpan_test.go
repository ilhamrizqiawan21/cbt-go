package penilaian_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/db"
	"cbt-go/internal/penilaian"
	"cbt-go/internal/testdb"
)

type nilaiFixture struct {
	c                  *sql.DB
	guru, kelas, ujian uint64
	next               int
}

func nilaiExec(t *testing.T, c interface {
	Exec(string, ...any) (sql.Result, error)
}, q string, args ...any) uint64 {
	t.Helper()
	r, err := c.Exec(q, args...)
	if err != nil {
		t.Fatal(err)
	}
	id, err := r.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	return uint64(id)
}
func nilaiBaru(t *testing.T) *nilaiFixture {
	t.Helper()
	c := testdb.Baru(t)
	g := nilaiExec(t, c, "INSERT INTO pengguna(username,password_hash,nama,peran) VALUES (?,?,?,?)", "guru-nilai", "hash-tidak-dipakai", "Guru Uji", "guru")
	k := nilaiExec(t, c, "INSERT INTO kelas(nama,tingkat) VALUES (?,?)", "Kelas Nilai", 1)
	m := nilaiExec(t, c, "INSERT INTO mapel(kode,nama) VALUES (?,?)", "NIL", "Mapel Uji")
	u := nilaiExec(t, c, "INSERT INTO ujian(judul,mapel_id,guru_id,durasi_menit,mulai,selesai) VALUES (?,?,?,60,NOW(),NOW()+INTERVAL 1 HOUR)", "Ujian Nilai", m, g)
	return &nilaiFixture{c: c, guru: g, kelas: k, ujian: u}
}
func (f *nilaiFixture) sesi(t *testing.T, status string) uint64 {
	t.Helper()
	f.next++
	s := nilaiExec(t, f.c, "INSERT INTO siswa(nis,nama,kelas_id,pin_hash) VALUES (?,?,?,?)", fmt.Sprintf("nilai-%d", f.next), "Siswa Uji", f.kelas, "hash-tidak-dipakai")
	return nilaiExec(t, f.c, "INSERT INTO sesi_ujian(ujian_id,siswa_id,status,seed_acak) VALUES (?,?,?,?)", f.ujian, s, status, 42)
}
func (f *nilaiFixture) soal(t *testing.T, tipe, bobot string, kunci any) uint64 {
	t.Helper()
	return nilaiExec(t, f.c, "INSERT INTO soal(ujian_id,urutan,tipe,pertanyaan,kunci,bobot) VALUES (?,1,?,?,?,?)", f.ujian, tipe, "Soal Uji", kunci, bobot)
}
func (f *nilaiFixture) jawab(t *testing.T, s, q uint64, isi string) {
	t.Helper()
	nilaiExec(t, f.c, "INSERT INTO jawaban(sesi_id,soal_id,isi,versi) VALUES (?,?,?,1)", s, q, isi)
}
func (f *nilaiFixture) essay(t *testing.T, s, q uint64, skor string) {
	t.Helper()
	nilaiExec(t, f.c, "INSERT INTO nilai_essay(sesi_id,soal_id,skor,dinilai_oleh) VALUES (?,?,?,?)", s, q, skor, f.guru)
}
func nilaiHitung(t *testing.T, c *sql.DB, id uint64) error {
	t.Helper()
	return db.DalamTx(context.Background(), c, func(tx *sql.Tx) error {
		var locked uint64
		if err := tx.QueryRow("SELECT id FROM sesi_ujian WHERE id=? FOR UPDATE", id).Scan(&locked); err != nil {
			return err
		}
		return penilaian.HitungSesi(context.Background(), tx, id)
	})
}

type nilaiTersimpan struct {
	otomatis, essay sql.NullString
	akhir           sql.NullInt64
	koreksi, status string
}

func nilaiBaca(t *testing.T, c *sql.DB, id uint64) nilaiTersimpan {
	t.Helper()
	var v nilaiTersimpan
	if err := c.QueryRow("SELECT skor_otomatis,skor_essay,nilai_akhir,status_koreksi,status FROM sesi_ujian WHERE id=?", id).Scan(&v.otomatis, &v.essay, &v.akhir, &v.koreksi, &v.status); err != nil {
		t.Fatal(err)
	}
	return v
}
func nilaiHarap(t *testing.T, f *nilaiFixture, id uint64, otomatis string, essay *string, akhir int, koreksi string) {
	t.Helper()
	v := nilaiBaca(t, f.c, id)
	if !v.otomatis.Valid || v.otomatis.String != otomatis || !v.akhir.Valid || int(v.akhir.Int64) != akhir || v.koreksi != koreksi || v.status != "selesai" {
		t.Fatalf("nilai salah: %+v", v)
	}
	if essay == nil {
		if v.essay.Valid {
			t.Fatalf("skor essay harus NULL: %+v", v)
		}
	} else if !v.essay.Valid || v.essay.String != *essay {
		t.Fatalf("skor essay salah: %+v", v)
	}
}
func TestHitungSesi_PGDanJodoh(t *testing.T) {
	t.Parallel()
	f := nilaiBaru(t)
	s := f.sesi(t, "selesai")
	a := f.soal(t, "pg", "2.50", `"A"`)
	b := f.soal(t, "menjodohkan", "1.25", `{"k1":"n1","k2":"n2"}`)
	f.soal(t, "pg", "1.25", `"B"`)
	f.jawab(t, s, a, `"A"`)
	f.jawab(t, s, b, `{"k2":"n2","k1":"n1"}`)
	if err := nilaiHitung(t, f.c, s); err != nil {
		t.Fatal(err)
	}
	nilaiHarap(t, f, s, "3.75", nil, 75, "final")
	if err := nilaiHitung(t, f.c, s); err != nil {
		t.Fatal(err)
	}
	nilaiHarap(t, f, s, "3.75", nil, 75, "final")
}
func TestHitungSesi_EssayMenunggu(t *testing.T) {
	t.Parallel()
	f := nilaiBaru(t)
	s := f.sesi(t, "selesai")
	pg := f.soal(t, "pg", "2.00", `"A"`)
	e1 := f.soal(t, "essay_kertas", "4.00", nil)
	e2 := f.soal(t, "essay_kertas", "4.00", `null`)
	f.jawab(t, s, pg, `"A"`)
	if err := nilaiHitung(t, f.c, s); err != nil {
		t.Fatal(err)
	}
	nilaiHarap(t, f, s, "2.00", nil, 20, "menunggu_essay")
	f.essay(t, s, e1, "0.00")
	if err := nilaiHitung(t, f.c, s); err != nil {
		t.Fatal(err)
	}
	zero := "0.00"
	nilaiHarap(t, f, s, "2.00", &zero, 20, "menunggu_essay")
	f.essay(t, s, e2, "3.25")
	n, err := penilaian.HitungUlangUjian(context.Background(), f.c, f.ujian)
	if err != nil || n != 1 {
		t.Fatalf("ulang %d: %v", n, err)
	}
	sum := "3.25"
	nilaiHarap(t, f, s, "2.00", &sum, 53, "final")
}
func TestHitungSesi_BelumSelesai(t *testing.T) {
	t.Parallel()
	f := nilaiBaru(t)
	for _, status := range []string{"sedang_ujian", "keluar_paksa", "belum_mulai"} {
		s := f.sesi(t, status)
		before := nilaiBaca(t, f.c, s)
		err := nilaiHitung(t, f.c, s)
		if !errors.Is(err, penilaian.ErrSesiBelumSelesai) {
			t.Fatalf("%s: %v", status, err)
		}
		if got := nilaiBaca(t, f.c, s); got != before {
			t.Fatal("nilai berubah")
		}
	}
}
func TestHitungSesi_KunciRusak(t *testing.T) {
	t.Parallel()
	f := nilaiBaru(t)
	s := f.sesi(t, "selesai")
	f.soal(t, "pg", "2.00", `5`)
	before := nilaiBaca(t, f.c, s)
	if err := nilaiHitung(t, f.c, s); !errors.Is(err, penilaian.ErrKunciRusak) {
		t.Fatal(err)
	}
	if got := nilaiBaca(t, f.c, s); got != before {
		t.Fatal("nilai berubah meski gagal")
	}
	if n, err := penilaian.HitungUlangUjian(context.Background(), f.c, f.ujian); !errors.Is(err, penilaian.ErrKunciRusak) || n != 0 {
		t.Fatalf("batch rusak: %d %v", n, err)
	}
}
func TestHitungSesi_TransaksiPemanggil(t *testing.T) {
	t.Parallel()
	f := nilaiBaru(t)
	s := f.sesi(t, "sedang_ujian")
	q := f.soal(t, "pg", "2.50", `"A"`)
	f.jawab(t, s, q, `"A"`)
	before := nilaiBaca(t, f.c, s)
	rollback := errors.New("uji rollback")
	err := db.DalamTx(context.Background(), f.c, func(tx *sql.Tx) error {
		var id uint64
		if err := tx.QueryRow("SELECT id FROM sesi_ujian WHERE id=? FOR UPDATE", s).Scan(&id); err != nil {
			return err
		}
		r, err := tx.Exec("UPDATE sesi_ujian SET status='selesai' WHERE id=? AND status='sedang_ujian'", s)
		if err != nil {
			return err
		}
		n, err := r.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return fmt.Errorf("transisi memperbarui %d baris", n)
		}
		if err := penilaian.HitungSesi(context.Background(), tx, s); err != nil {
			return err
		}
		var nilai int
		if err := tx.QueryRow("SELECT nilai_akhir FROM sesi_ujian WHERE id=?", s).Scan(&nilai); err != nil {
			return err
		}
		if nilai != 100 {
			return fmt.Errorf("nilai dalam tx %d", nilai)
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	if got := nilaiBaca(t, f.c, s); got != before {
		t.Fatal("HitungSesi melakukan commit sendiri")
	}
}
func TestHitungUlangUjian_HanyaSelesai(t *testing.T) {
	t.Parallel()
	f := nilaiBaru(t)
	q := f.soal(t, "pg", "2.00", `"A"`)
	var selesai []uint64
	before := map[uint64]nilaiTersimpan{}
	for i, status := range []string{"selesai", "selesai", "sedang_ujian", "keluar_paksa", "belum_mulai"} {
		s := f.sesi(t, status)
		if i != 1 {
			f.jawab(t, s, q, `"A"`)
		}
		if status == "selesai" {
			selesai = append(selesai, s)
		} else {
			before[s] = nilaiBaca(t, f.c, s)
		}
	}
	n, err := penilaian.HitungUlangUjian(context.Background(), f.c, f.ujian)
	if err != nil || n != 2 {
		t.Fatalf("jumlah %d err %v", n, err)
	}
	nilaiHarap(t, f, selesai[0], "2.00", nil, 100, "final")
	nilaiHarap(t, f, selesai[1], "0.00", nil, 0, "final")
	for s, v := range before {
		if got := nilaiBaca(t, f.c, s); got != v {
			t.Fatal("sesi aktif berubah")
		}
	}
	if n, err := penilaian.HitungUlangUjian(context.Background(), f.c, f.ujian+999); err != nil || n != 0 {
		t.Fatalf("tanpa sesi: %d %v", n, err)
	}
}

func TestHitungUlangUjianTx_SamaDenganPembungkus(t *testing.T) {
	t.Parallel()
	f := nilaiBaru(t)
	q := f.soal(t, "pg", "2.50", `"A"`)
	s := f.sesi(t, "selesai")
	f.jawab(t, s, q, `"A"`)

	tx, err := f.c.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	n, err := penilaian.HitungUlangUjianTx(context.Background(), tx, f.ujian)
	if err != nil || n != 1 {
		tx.Rollback()
		t.Fatalf("tx hitung ulang %d: %v", n, err)
	}
	var nilai int
	if err := tx.QueryRow("SELECT nilai_akhir FROM sesi_ujian WHERE id=?", s).Scan(&nilai); err != nil {
		tx.Rollback()
		t.Fatal(err)
	}
	if nilai != 100 {
		tx.Rollback()
		t.Fatalf("nilai dalam tx = %d", nilai)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	nilaiHarap(t, f, s, "2.50", nil, 100, "final")
}
func TestHitungUlangUjian_450Sesi(t *testing.T) {
	f := nilaiBaru(t)
	soal := make([]uint64, 40)
	for i := range soal {
		soal[i] = f.soal(t, "pg", "2.50", `"A"`)
	}
	err := db.DalamTx(context.Background(), f.c, func(tx *sql.Tx) error {
		for i := range 450 {
			r, err := tx.Exec("INSERT INTO siswa(nis,nama,kelas_id,pin_hash) VALUES (?,?,?,?)", fmt.Sprintf("massal-%d", i), "Siswa Uji", f.kelas, "hash-tidak-dipakai")
			if err != nil {
				return err
			}
			s, err := r.LastInsertId()
			if err != nil {
				return err
			}
			r, err = tx.Exec("INSERT INTO sesi_ujian(ujian_id,siswa_id,status,seed_acak) VALUES (?,?,'selesai',42)", f.ujian, s)
			if err != nil {
				return err
			}
			session, err := r.LastInsertId()
			if err != nil {
				return err
			}
			args := make([]any, 0, 120)
			for j, id := range soal {
				jawaban := `"A"`
				if j >= 30 {
					jawaban = `"B"`
				}
				args = append(args, session, id, jawaban)
			}
			if _, err := tx.Exec("INSERT INTO jawaban(sesi_id,soal_id,isi,versi) VALUES "+strings.TrimSuffix(strings.Repeat("(?,?,?,1),", 40), ","), args...); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	n, err := penilaian.HitungUlangUjian(context.Background(), f.c, f.ujian)
	dur := time.Since(start)
	t.Logf("450 sesi x 40 soal: %s; sesi ditulis=%d", dur, n)
	if err != nil || n != 450 {
		t.Fatalf("jumlah %d: %v", n, err)
	}
	if dur >= 5*time.Second {
		t.Fatalf("hitung ulang terlalu lama: %s", dur)
	}
	var valid int
	if err := f.c.QueryRow("SELECT COUNT(*) FROM sesi_ujian WHERE ujian_id=? AND skor_otomatis=75.00 AND skor_essay IS NULL AND nilai_akhir=75 AND status_koreksi='final'", f.ujian).Scan(&valid); err != nil || valid != 450 {
		t.Fatalf("hasil valid %d: %v", valid, err)
	}
}
func TestHitungUlangUjian_ParalelDenganHitungSesi(t *testing.T) {
	t.Parallel()
	f := nilaiBaru(t)
	q := f.soal(t, "pg", "2.50", `"A"`)
	ids := []uint64{f.sesi(t, "selesai"), f.sesi(t, "selesai")}
	for _, s := range ids {
		f.jawab(t, s, q, `"A"`)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	tx, err := f.c.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	var id uint64
	if err := tx.QueryRowContext(ctx, "SELECT id FROM sesi_ujian WHERE id=? FOR UPDATE", ids[0]).Scan(&id); err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		close(started)
		n, err := penilaian.HitungUlangUjian(ctx, f.c, f.ujian)
		if err == nil && n != 2 {
			err = fmt.Errorf("batch menulis %d", n)
		}
		done <- err
	}()
	<-started
	if err := penilaian.HitungSesi(ctx, tx, ids[0]); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	for _, s := range ids {
		nilaiHarap(t, f, s, "2.50", nil, 100, "final")
	}
}

func TestHitungBanyak_SamaDenganHitungSesi(t *testing.T) {
	t.Parallel()
	f := nilaiBaru(t)
	var mapel uint64
	if err := f.c.QueryRow("SELECT mapel_id FROM ujian WHERE id=?", f.ujian).Scan(&mapel); err != nil {
		t.Fatal(err)
	}
	kedua := nilaiExec(t, f.c, "INSERT INTO ujian(judul,mapel_id,guru_id,durasi_menit,mulai,selesai) VALUES (?,?,?,60,NOW(),NOW()+INTERVAL 1 HOUR)", "Ujian kedua", mapel, f.guru)
	var ids []uint64
	for _, u := range []uint64{f.ujian, kedua} {
		f.ujian = u
		pg := f.soal(t, "pg", "2.50", `"A"`)
		j := f.soal(t, "menjodohkan", "1.50", `{"k1":"n1","k2":"n2"}`)
		e := f.soal(t, "essay_kertas", "4.00", nil)
		for i := 0; i < 2; i++ {
			id := f.sesi(t, "selesai")
			ids = append(ids, id)
			f.jawab(t, id, pg, `"A"`)
			f.jawab(t, id, j, `{"k1":"n1","k2":"n2"}`)
			if i == 0 {
				f.essay(t, id, e, "3.00")
			}
		}
	}
	want := map[uint64]nilaiTersimpan{}
	for _, id := range ids {
		if err := nilaiHitung(t, f.c, id); err != nil {
			t.Fatal(err)
		}
		want[id] = nilaiBaca(t, f.c, id)
	}
	nilaiExec(t, f.c, "UPDATE sesi_ujian SET skor_otomatis=NULL,skor_essay=NULL,nilai_akhir=NULL,status_koreksi='menunggu_essay'")
	if err := db.DalamTx(context.Background(), f.c, func(tx *sql.Tx) error { return penilaian.HitungBanyak(context.Background(), tx, ids) }); err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		if got := nilaiBaca(t, f.c, id); got != want[id] {
			t.Fatalf("sesi %d: %+v ingin %+v", id, got, want[id])
		}
	}
}
func TestHitungBanyak_Penolakan(t *testing.T) {
	t.Parallel()
	c, h := testdb.BaruHitung(t)
	var err error
	if n := h.Ukur(func() { err = penilaian.HitungBanyak(context.Background(), nil, nil) }); n != 0 || err != nil {
		t.Fatalf("kosong: %d %v", n, err)
	}
	var id uint64
	if err := c.QueryRow("SELECT 999999").Scan(&id); err != nil {
		t.Fatal(err)
	}
	if err := db.DalamTx(context.Background(), c, func(tx *sql.Tx) error { return penilaian.HitungBanyak(context.Background(), tx, []uint64{id}) }); err == nil {
		t.Fatal("id hilang diterima")
	}
	f := nilaiBaru(t)
	ids := []uint64{f.sesi(t, "selesai"), f.sesi(t, "sedang_ujian")}
	if err := db.DalamTx(context.Background(), f.c, func(tx *sql.Tx) error { return penilaian.HitungBanyak(context.Background(), tx, ids) }); !errors.Is(err, penilaian.ErrSesiBelumSelesai) {
		t.Fatal(err)
	}
	for _, id := range ids {
		if nilaiBaca(t, f.c, id).akhir.Valid {
			t.Fatal("menulis sebelum validasi selesai")
		}
	}
}
func TestHitungBanyak_Kueri(t *testing.T) {
	t.Parallel()
	for _, n := range []int{1, 30} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			c, h := testdb.BaruHitung(t)
			g := nilaiExec(t, c, "INSERT INTO pengguna(username,password_hash,nama,peran) VALUES ('hitung','x','Guru Uji','guru')")
			k := nilaiExec(t, c, "INSERT INTO kelas(nama,tingkat) VALUES ('Kelas Hitung',1)")
			m := nilaiExec(t, c, "INSERT INTO mapel(kode,nama) VALUES ('HB','Mapel Uji')")
			u := nilaiExec(t, c, "INSERT INTO ujian(judul,mapel_id,guru_id,durasi_menit,mulai,selesai) VALUES ('Ujian Uji',?,?,60,NOW(),NOW()+INTERVAL 1 HOUR)", m, g)
			ff := &nilaiFixture{c: c, guru: g, kelas: k, ujian: u}
			q := ff.soal(t, "pg", "2.00", `"A"`)
			ids := make([]uint64, n)
			for i := range ids {
				ids[i] = ff.sesi(t, "selesai")
				ff.jawab(t, ids[i], q, `"A"`)
			}
			var err error
			got := h.Ukur(func() {
				err = db.DalamTx(context.Background(), c, func(tx *sql.Tx) error { return penilaian.HitungBanyak(context.Background(), tx, ids) })
			})
			if err != nil || got != int64(4+n) {
				t.Fatalf("n=%d statement=%d err=%v", n, got, err)
			}
			t.Logf("%d sesi = %d statement", n, got)
			for _, id := range ids {
				nilaiHarap(t, ff, id, "2.00", nil, 100, "final")
			}
		})
	}
}
