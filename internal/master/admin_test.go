package master_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"cbt-go/internal/auth"
	"cbt-go/internal/master"
	"cbt-go/internal/testdb"
)

func TestAdmin_BuatDaftarDanSandi(t *testing.T) {
	t.Parallel()
	conn := testdb.Baru(t)
	pelaku := seedPengguna(t, conn, "admin_au15", "admin", true)
	l := master.BaruLayanan(conn)
	ctx := context.Background()

	a, sandi, err := l.BuatAdmin(ctx, pelaku, master.MasukanAdmin{Username: " Admin.Dua ", Nama: " Admin Dua "})
	if err != nil || a.Username != "admin.dua" || a.Nama != "Admin Dua" || !a.Aktif || len(sandi) < master.MinPanjangSandiAdmin {
		t.Fatalf("a=%+v sandi=%q err=%v", a, sandi, err)
	}
	var peran, hash string
	if err := conn.QueryRow("SELECT peran,password_hash FROM pengguna WHERE id=?", a.ID).Scan(&peran, &hash); err != nil || peran != "admin" || strings.Contains(hash, sandi) {
		t.Fatalf("peran=%s hash=%q err=%v", peran, hash, err)
	}
	if ok, err := auth.Cocok(hash, sandi); err != nil || !ok {
		t.Fatalf("sandi tidak cocok hash: %v %v", ok, err)
	}
	if _, _, err := l.BuatAdmin(ctx, pelaku, master.MasukanAdmin{Username: "admin.dua", Nama: "X"}); !errors.Is(err, master.ErrUsernameDipakai) {
		t.Fatalf("duplikat: %v", err)
	}
	for _, m := range []master.MasukanAdmin{{Username: "ab", Nama: "X"}, {Username: "valid.nama", Nama: " "}, {Username: "valid.nama", Nama: "X", Sandi: "pendek"}} {
		if _, _, err := l.BuatAdmin(ctx, pelaku, m); !errors.Is(err, master.ErrInputAdmin) {
			t.Fatalf("%+v: %v", m, err)
		}
	}
	guru := seedPengguna(t, conn, "guru_au15", "guru", true)
	daftar, err := l.DaftarAdmin(ctx)
	if err != nil || len(daftar) != 2 {
		t.Fatalf("daftar %+v err %v", daftar, err)
	}
	for _, d := range daftar {
		if d.ID == guru {
			t.Fatal("guru tidak boleh muncul")
		}
	}
	var n int
	if err := conn.QueryRow("SELECT COUNT(*) FROM log_aktivitas WHERE aksi='admin.buat' AND detail LIKE ?", "%"+sandi+"%").Scan(&n); err != nil || n != 0 {
		t.Fatalf("sandi bocor ke audit: %d %v", n, err)
	}
}

func TestAdmin_AturAktifDanBatas(t *testing.T) {
	t.Parallel()
	conn := testdb.Baru(t)
	pelaku := seedPengguna(t, conn, "admin_a", "admin", true)
	l := master.BaruLayanan(conn)
	ctx := context.Background()
	lain, _, err := l.BuatAdmin(ctx, pelaku, master.MasukanAdmin{Username: "admin.lain", Nama: "Lain"})
	if err != nil {
		t.Fatal(err)
	}
	seedSesiLogin(t, conn, "tok-admin-lain", lain.ID)
	if err := l.AturAktifAdmin(ctx, pelaku, pelaku, false); !errors.Is(err, master.ErrAdminDiriSendiri) {
		t.Fatalf("diri sendiri: %v", err)
	}
	if err := l.AturAktifAdmin(ctx, pelaku, lain.ID, false); err != nil {
		t.Fatal(err)
	}
	if hitungSesiLogin(t, conn, lain.ID) != 0 {
		t.Fatal("sesi login harus dihapus")
	}
	// Tinggal satu admin aktif (pelaku). Admin lain (nonaktif) dibuat pelaku utama; kini lain mencoba mematikan pelaku.
	if err := l.AturAktifAdmin(ctx, lain.ID, pelaku, false); !errors.Is(err, master.ErrAdminTerakhir) {
		t.Fatalf("terakhir: %v", err)
	}
	if err := l.AturAktifAdmin(ctx, pelaku, lain.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := l.AturAktifAdmin(ctx, lain.ID, pelaku, false); err != nil {
		t.Fatalf("kini ada admin aktif lain: %v", err)
	}
	guru := seedPengguna(t, conn, "guru_x", "guru", true)
	if err := l.AturAktifAdmin(ctx, pelaku, guru, false); !errors.Is(err, master.ErrAdminTidakAda) {
		t.Fatalf("guru: %v", err)
	}
}

func TestAdmin_ResetSandi(t *testing.T) {
	t.Parallel()
	conn := testdb.Baru(t)
	pelaku := seedPengguna(t, conn, "admin_r", "admin", true)
	l := master.BaruLayanan(conn)
	ctx := context.Background()
	lain, lama, err := l.BuatAdmin(ctx, pelaku, master.MasukanAdmin{Username: "admin.reset", Nama: "Reset"})
	if err != nil {
		t.Fatal(err)
	}
	seedSesiLogin(t, conn, "tok-admin-reset", lain.ID)
	baru, err := l.ResetSandiAdmin(ctx, pelaku, lain.ID)
	if err != nil || baru == lama || len(baru) < master.MinPanjangSandiAdmin {
		t.Fatalf("baru=%q err=%v", baru, err)
	}
	var hash string
	if err := conn.QueryRow("SELECT password_hash FROM pengguna WHERE id=?", lain.ID).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if ok, err := auth.Cocok(hash, baru); !ok {
		t.Fatalf("hash harus cocok sandi baru (err=%v, panjang hash=%d, panjang sandi=%d)", err, len(hash), len(baru))
	}
	if hitungSesiLogin(t, conn, lain.ID) != 0 {
		t.Fatal("sesi login harus dihapus")
	}
	if _, err := l.ResetSandiAdmin(ctx, pelaku, pelaku); !errors.Is(err, master.ErrAdminDiriSendiri) {
		t.Fatalf("diri: %v", err)
	}
	if _, err := l.ResetSandiAdmin(ctx, pelaku, 999999); !errors.Is(err, master.ErrAdminTidakAda) {
		t.Fatalf("tak ada: %v", err)
	}
}

func TestAdmin_UbahIdentitas(t *testing.T) {
	conn := testdb.Baru(t)
	ctx := context.Background()
	pelaku := seedPengguna(t, conn, "admin_pengelola", "admin", true)
	admin := seedPengguna(t, conn, "admin_awal", "admin", true)
	guru := seedPengguna(t, conn, "guru_awal", "guru", true)
	l := master.BaruLayanan(conn)
	m := master.MasukanAdmin{Username: " Admin.Baru ", Nama: " Nama Baru "}
	if err := l.UbahAdmin(ctx, pelaku, guru, m); !errors.Is(err, master.ErrAdminTidakAda) {
		t.Fatalf("ubah guru melalui akun admin: %v", err)
	}
	if err := l.UbahAdmin(ctx, pelaku, admin, master.MasukanAdmin{Username: "admin_pengelola", Nama: m.Nama}); !errors.Is(err, master.ErrUsernameDipakai) {
		t.Fatalf("username duplikat: %v", err)
	}
	if err := l.UbahAdmin(ctx, pelaku, admin, m); err != nil {
		t.Fatal(err)
	}
	var username, nama string
	if err := conn.QueryRow("SELECT username, nama FROM pengguna WHERE id = ?", admin).Scan(&username, &nama); err != nil || username != "admin.baru" || nama != "Nama Baru" {
		t.Fatalf("identitas tersimpan: %q %q, err=%v", username, nama, err)
	}
}
