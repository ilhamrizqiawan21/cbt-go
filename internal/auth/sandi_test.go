package auth_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/go-sql-driver/mysql"

	"cbt-go/internal/auth"
	"cbt-go/internal/galat"
	"cbt-go/internal/testdb"
)

func akunSandi(t *testing.T, conn *sql.DB, username, peran string) auth.Pelaku {
	t.Helper()
	hash, err := auth.Hash("lama-rahasia")
	if err != nil {
		t.Fatal(err)
	}
	res, err := conn.Exec(`INSERT INTO pengguna(username,nama,peran,password_hash,aktif) VALUES (?,?,?,?,?)`, username, username, peran, hash, true)
	if err != nil {
		t.Fatal(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	s, err := auth.BaruPenyimpanDB(conn).Buat(context.Background(), auth.SesiBaru{PenggunaID: uint64(id)})
	if err != nil {
		t.Fatal(err)
	}
	return auth.Pelaku{ID: uint64(id), Peran: auth.Peran(peran), SesiID: s.SesiID}
}
func jumlahSandi(t *testing.T, conn *sql.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := conn.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
func cekHashSandi(t *testing.T, conn *sql.DB, id uint64, plain string) bool {
	t.Helper()
	var h string
	if err := conn.QueryRow(`SELECT password_hash FROM pengguna WHERE id=?`, id).Scan(&h); err != nil {
		t.Fatal(err)
	}
	ok, err := auth.Cocok(h, plain)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}
func TestSandi_InputTanpaDB(t *testing.T) {
	l := auth.BaruLayananSandi(nil)
	for _, n := range []int{0, 7, 257} {
		if err := l.GantiSandi(context.Background(), auth.Pelaku{ID: 1, Peran: auth.PeranAdmin, SesiID: 1}, "lama", strings.Repeat("x", n)); !errors.Is(err, auth.ErrInputSandi) {
			t.Fatalf("%d: %v", n, err)
		}
	}
	if err := l.GantiSandi(context.Background(), auth.Pelaku{Peran: auth.PeranSiswa}, "lama", "baru-rahasia"); !errors.Is(err, galat.ErrTerlarang) {
		t.Fatal(err)
	}
}
func TestSandi_GantiDanBatas(t *testing.T) {
	conn := testdb.Baru(t)
	ctx := context.Background()
	p := akunSandi(t, conn, "guru", "guru")
	l := auth.BaruLayananSandi(conn)
	other, err := auth.BaruPenyimpanDB(conn).Buat(ctx, auth.SesiBaru{PenggunaID: p.ID})
	if err != nil {
		t.Fatal(err)
	}
	if err = l.GantiSandi(ctx, p, "salah", "baru-rahasia"); !errors.Is(err, auth.ErrKredensialSalah) {
		t.Fatal(err)
	}
	if n := jumlahSandi(t, conn, `SELECT COUNT(*) FROM sesi_login WHERE pengguna_id=?`, p.ID); n != 2 {
		t.Fatal(n)
	}
	if n := jumlahSandi(t, conn, `SELECT COUNT(*) FROM log_aktivitas`); n != 0 {
		t.Fatal(n)
	}
	for _, n := range []int{8, 256} {
		lama := "lama-rahasia"
		if n == 256 {
			lama = strings.Repeat("x", 8)
		}
		baru := strings.Repeat("x", n)
		if err = l.GantiSandi(ctx, p, lama, baru); err != nil {
			t.Fatal(err)
		}
		if !cekHashSandi(t, conn, p.ID, baru) || cekHashSandi(t, conn, p.ID, lama) {
			t.Fatal("hash tidak berganti")
		}
	}
	if n := jumlahSandi(t, conn, `SELECT COUNT(*) FROM sesi_login WHERE pengguna_id=? AND id=?`, p.ID, p.SesiID); n != 1 {
		t.Fatal("sesi aktif hilang")
	}
	if n := jumlahSandi(t, conn, `SELECT COUNT(*) FROM sesi_login WHERE id=?`, other.SesiID); n != 0 {
		t.Fatal("sesi lain masih ada")
	}
	if _, _, err := auth.MasukStaf(ctx, conn, auth.BaruPenyimpanDB(conn), auth.MasukStafInput{Username: "guru", Sandi: strings.Repeat("x", 256)}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := auth.MasukStaf(ctx, conn, auth.BaruPenyimpanDB(conn), auth.MasukStafInput{Username: "guru", Sandi: "lama-rahasia"}); !errors.Is(err, auth.ErrKredensialSalah) {
		t.Fatal(err)
	}
	var detail string
	if err := conn.QueryRow(`SELECT COALESCE(detail,'') FROM log_aktivitas LIMIT 1`).Scan(&detail); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(detail, "rahasia") || strings.Contains(detail, "argon") || strings.Contains(detail, "xxxx") {
		t.Fatal("rahasia dalam audit")
	}
}
func TestSandi_OtorisasiDanSesi(t *testing.T) {
	conn := testdb.Baru(t)
	ctx := context.Background()
	admin := akunSandi(t, conn, "admin", "admin")
	guru := akunSandi(t, conn, "guru", "guru")
	l := auth.BaruLayananSandi(conn)
	for _, p := range []auth.Pelaku{{ID: guru.ID, Peran: auth.PeranAdmin, SesiID: guru.SesiID}, {ID: 999, Peran: auth.PeranAdmin, SesiID: admin.SesiID}, guru, {ID: admin.ID, Peran: auth.PeranSiswa, SesiID: admin.SesiID}} {
		if _, err := l.ResetSandiAdmin(ctx, p, "admin"); err == nil {
			t.Fatalf("reset diizinkan: %+v", p)
		}
	}
	for _, u := range []string{"admin", "guru", "hilang"} {
		if _, err := l.ResetSandiAdmin(ctx, admin, u); !errors.Is(err, auth.ErrAdminTidakAda) {
			t.Fatalf("%s: %v", u, err)
		}
	}
	forged := admin
	forged.SesiID = guru.SesiID
	if err := l.GantiSandi(ctx, forged, "lama-rahasia", "baru-rahasia"); !errors.Is(err, auth.ErrSesiKedaluwarsa) {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`UPDATE sesi_login SET kedaluwarsa=NOW()-INTERVAL 1 SECOND WHERE id=?`, admin.SesiID); err != nil {
		t.Fatal(err)
	}
	if err := l.GantiSandi(ctx, admin, "lama-rahasia", "baru-rahasia"); !errors.Is(err, auth.ErrSesiKedaluwarsa) {
		t.Fatal(err)
	}
	if _, err := l.ResetSandiAdmin(ctx, admin, "hilang"); !errors.Is(err, auth.ErrSesiKedaluwarsa) {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`UPDATE pengguna SET aktif=? WHERE id=?`, false, guru.ID); err != nil {
		t.Fatal(err)
	}
	if err := l.GantiSandi(ctx, guru, "lama-rahasia", "baru-rahasia"); !errors.Is(err, galat.ErrTerlarang) {
		t.Fatal(err)
	}
	if n := jumlahSandi(t, conn, `SELECT COUNT(*) FROM log_aktivitas`); n != 0 {
		t.Fatal(n)
	}
}
func TestSandi_ResetAdmin(t *testing.T) {
	conn := testdb.Baru(t)
	ctx := context.Background()
	p := akunSandi(t, conn, "admin", "admin")
	target := akunSandi(t, conn, "target", "admin")
	l := auth.BaruLayananSandi(conn)
	out, err := l.ResetSandiAdmin(ctx, p, " TARGET ")
	if err != nil {
		t.Fatal(err)
	}
	if out.Username != "target" || len(out.Sandi) != 16 || !cekHashSandi(t, conn, target.ID, out.Sandi) || cekHashSandi(t, conn, target.ID, "lama-rahasia") {
		t.Fatalf("reset tidak sesuai: username=%s", out.Username)
	}
	if n := jumlahSandi(t, conn, `SELECT COUNT(*) FROM sesi_login WHERE pengguna_id=?`, target.ID); n != 0 {
		t.Fatal(n)
	}
	if n := jumlahSandi(t, conn, `SELECT COUNT(*) FROM sesi_login WHERE pengguna_id=?`, p.ID); n != 1 {
		t.Fatal(n)
	}
	if n := jumlahSandi(t, conn, `SELECT COUNT(*) FROM log_aktivitas WHERE pengguna_id=? AND objek_id=? AND aksi=?`, p.ID, target.ID, "pengguna.reset_sandi"); n != 1 {
		t.Fatal(n)
	}
}
func TestSandi_AuditGagalRollback(t *testing.T) {
	conn := testdb.Baru(t)
	ctx := context.Background()
	p := akunSandi(t, conn, "admin", "admin")
	target := akunSandi(t, conn, "target", "admin")
	l := auth.BaruLayananSandi(conn)
	// Constraint hanya di database sementara: paksa INSERT audit gagal tanpa SUPER.
	if _, err := conn.Exec(`ALTER TABLE log_aktivitas ADD CONSTRAINT tolak_audit CHECK (aksi = '')`); err != nil {
		t.Fatal(err)
	}
	pastikanAuditDitolak := func(err error) {
		t.Helper()
		var dbErr *mysql.MySQLError
		if !errors.As(err, &dbErr) || dbErr.Number != 3819 || !strings.Contains(dbErr.Message, "tolak_audit") {
			t.Fatalf("harus gagal karena constraint audit: %v", err)
		}
	}
	pastikanAuditDitolak(l.GantiSandi(ctx, p, "lama-rahasia", "baru-rahasia"))
	out, err := l.ResetSandiAdmin(ctx, p, "target")
	pastikanAuditDitolak(err)
	if out.Sandi != "" {
		t.Fatal("hasil rahasia tidak boleh keluar saat gagal")
	}
	for _, a := range []auth.Pelaku{p, target} {
		if !cekHashSandi(t, conn, a.ID, "lama-rahasia") {
			t.Fatal("hash tidak rollback")
		}
		if n := jumlahSandi(t, conn, `SELECT COUNT(*) FROM sesi_login WHERE pengguna_id=?`, a.ID); n != 1 {
			t.Fatal("sesi tidak rollback")
		}
	}
	if n := jumlahSandi(t, conn, `SELECT COUNT(*) FROM log_aktivitas`); n != 0 {
		t.Fatalf("audit gagal tetapi %d baris tersimpan", n)
	}
}
func TestSandi_Serentak(t *testing.T) {
	conn := testdb.Baru(t)
	p := akunSandi(t, conn, "guru", "guru")
	l := auth.BaruLayananSandi(conn)
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, s := range []string{"baru-pertama", "baru-kedua"} {
		wg.Add(1)
		go func() { defer wg.Done(); errs <- l.GantiSandi(context.Background(), p, "lama-rahasia", s) }()
	}
	wg.Wait()
	close(errs)
	sukses := 0
	for err := range errs {
		if err == nil {
			sukses++
		} else if !errors.Is(err, auth.ErrSandiBerubah) && !errors.Is(err, auth.ErrKredensialSalah) {
			t.Fatal(err)
		}
	}
	if sukses != 1 {
		t.Fatalf("sukses=%d", sukses)
	}
	if n := jumlahSandi(t, conn, `SELECT COUNT(*) FROM log_aktivitas`); n != 1 {
		t.Fatal(n)
	}
}
