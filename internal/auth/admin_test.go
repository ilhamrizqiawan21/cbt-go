package auth_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"cbt-go/internal/audit"
	"cbt-go/internal/auth"
	"cbt-go/internal/testdb"
)

func TestBuatAdmin_Sukses(t *testing.T) {
	conn := testdb.Baru(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	sandi := "sandi-admin-minimal-12"
	id, err := auth.BuatAdmin(ctx, conn, auth.AdminBaru{
		Username: " admin_1 ",
		Nama:     "",
		Password: sandi,
	})
	if err != nil {
		t.Fatalf("BuatAdmin gagal: %v", err)
	}
	if id == 0 {
		t.Fatal("id admin baru = 0, harap > 0")
	}

	var (
		username string
		hash     string
		nama     string
		peran    string
		aktif    bool
	)
	err = conn.QueryRowContext(ctx,
		`SELECT username, password_hash, nama, peran, aktif FROM pengguna WHERE id = ?`,
		id,
	).Scan(&username, &hash, &nama, &peran, &aktif)
	if err != nil {
		t.Fatalf("baca pengguna: %v", err)
	}

	if username != "admin_1" {
		t.Fatalf("username = %q, harap %q", username, "admin_1")
	}
	if nama != "admin_1" {
		t.Fatalf("nama kosong seharusnya mengikuti username %q, didapat %q", "admin_1", nama)
	}
	if peran != "admin" {
		t.Fatalf("peran = %q, harap %q", peran, "admin")
	}
	if !aktif {
		t.Fatal("aktif = false, harap true")
	}
	cocok, err := auth.Cocok(hash, sandi)
	if err != nil {
		t.Fatalf("auth.Cocok error: %v", err)
	}
	if !cocok {
		t.Fatal("auth.Cocok(hash, sandi) = false, harap true")
	}

	var (
		jumlahLog int
		aksi      string
		objek     string
		objekID   uint64
		detail    string
	)
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM log_aktivitas`).Scan(&jumlahLog); err != nil {
		t.Fatalf("hitung log_aktivitas: %v", err)
	}
	if jumlahLog != 1 {
		t.Fatalf("jumlah log_aktivitas = %d, harap 1", jumlahLog)
	}
	err = conn.QueryRowContext(ctx,
		`SELECT aksi, objek, objek_id, detail FROM log_aktivitas LIMIT 1`,
	).Scan(&aksi, &objek, &objekID, &detail)
	if err != nil {
		t.Fatalf("baca log_aktivitas: %v", err)
	}
	if aksi != string(audit.AksiAdminDibuat) {
		t.Fatalf("aksi log = %q, harap %q", aksi, audit.AksiAdminDibuat)
	}
	if objek != "pengguna" || objekID != id {
		t.Fatalf("objek=(%q, %d), harap (%q, %d)", objek, objekID, "pengguna", id)
	}
	if strings.Contains(detail, sandi) {
		t.Fatal("detail log_aktivitas tidak boleh memuat password")
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(detail), &parsed); err != nil {
		t.Fatalf("parse detail JSON %q: %v", detail, err)
	}
	if parsed["username"] != "admin_1" {
		t.Fatalf("detail[username] = %v, harap %q", parsed["username"], "admin_1")
	}
}

func TestBuatAdmin_UsernameDipakai(t *testing.T) {
	conn := testdb.Baru(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pertama := auth.AdminBaru{
		Username: "admin_sama",
		Nama:     "Admin Pertama",
		Password: "sandi-admin-pertama-12",
	}
	if _, err := auth.BuatAdmin(ctx, conn, pertama); err != nil {
		t.Fatalf("BuatAdmin pertama gagal: %v", err)
	}

	kedua := auth.AdminBaru{
		Username: "admin_sama",
		Nama:     "Admin Kedua",
		Password: "sandi-admin-kedua-12",
	}
	_, err := auth.BuatAdmin(ctx, conn, kedua)
	if !errors.Is(err, auth.ErrUsernameDipakai) {
		t.Fatalf("BuatAdmin duplikat = %v, harap errors.Is(..., auth.ErrUsernameDipakai)", err)
	}

	var jumlahPengguna, jumlahLog int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM pengguna`).Scan(&jumlahPengguna); err != nil {
		t.Fatalf("hitung pengguna: %v", err)
	}
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM log_aktivitas`).Scan(&jumlahLog); err != nil {
		t.Fatalf("hitung log_aktivitas: %v", err)
	}
	if jumlahPengguna != 1 {
		t.Fatalf("jumlah pengguna = %d, harap tetap 1", jumlahPengguna)
	}
	if jumlahLog != 1 {
		t.Fatalf("jumlah log_aktivitas = %d, harap tetap 1", jumlahLog)
	}
}

func TestBuatAdmin_InputTidakSah(t *testing.T) {
	kasus := []struct {
		nama  string
		input auth.AdminBaru
	}{
		{
			nama:  "username pendek",
			input: auth.AdminBaru{Username: "ab", Nama: "Admin", Password: "sandi-cukup-panjang"},
		},
		{
			nama:  "username huruf besar",
			input: auth.AdminBaru{Username: "Admin1", Nama: "Admin", Password: "sandi-cukup-panjang"},
		},
		{
			nama:  "username karakter ilegal",
			input: auth.AdminBaru{Username: "admin@1", Nama: "Admin", Password: "sandi-cukup-panjang"},
		},
		{
			nama:  "username terlalu panjang",
			input: auth.AdminBaru{Username: strings.Repeat("a", 65), Nama: "Admin", Password: "sandi-cukup-panjang"},
		},
		{
			nama:  "nama terlalu panjang",
			input: auth.AdminBaru{Username: "admin1", Nama: strings.Repeat("a", 151), Password: "sandi-cukup-panjang"},
		},
		{
			nama:  "password kurang dari 12",
			input: auth.AdminBaru{Username: "admin1", Nama: "Admin", Password: "12345678901"},
		},
		{
			nama:  "password lebih dari 128",
			input: auth.AdminBaru{Username: "admin1", Nama: "Admin", Password: strings.Repeat("x", 129)},
		},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			_, err := auth.BuatAdmin(context.Background(), nil, k.input)
			if !errors.Is(err, auth.ErrInputAdmin) {
				t.Fatalf("BuatAdmin(%+v) = %v, harap errors.Is(..., auth.ErrInputAdmin)", k.input, err)
			}
		})
	}
}
