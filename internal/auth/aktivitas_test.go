package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"testing"
)

type barisLog struct {
	PenggunaID sql.NullInt64
	Aksi       string
	Objek      sql.NullString
	ObjekID    sql.NullInt64
	Detail     sql.NullString
	IP         string
}

func bacaLog(t *testing.T, conn *sql.DB, awalan string) []barisLog {
	t.Helper()
	rows, err := conn.Query(`SELECT pengguna_id, aksi, objek, objek_id, detail, ip FROM log_aktivitas WHERE aksi LIKE ? ORDER BY id`, awalan+"%")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var hasil []barisLog
	for rows.Next() {
		var b barisLog
		if err := rows.Scan(&b.PenggunaID, &b.Aksi, &b.Objek, &b.ObjekID, &b.Detail, &b.IP); err != nil {
			t.Fatal(err)
		}
		hasil = append(hasil, b)
	}
	return hasil
}

func TestAktivitas_LoginStafBerhasil(t *testing.T) {
	c, p, uid, _ := sesiFixture(t)
	b := BaruPembatasMasuk(baruJamPalsuAuth().Now)
	out, _, err := MasukStafTerbatas(context.Background(), c, p, b, MasukStafInput{Username: "uji-staf", Sandi: "731902", IP: "10.0.0.7"})
	if err != nil {
		t.Fatal(err)
	}
	if out.AkunID != uid {
		t.Fatalf("AkunID = %d, harap %d", out.AkunID, uid)
	}
	got := bacaLog(t, c, "login.")
	if len(got) != 1 || got[0].Aksi != "login.berhasil" {
		t.Fatalf("log = %+v", got)
	}
	g := got[0]
	if !g.PenggunaID.Valid || uint64(g.PenggunaID.Int64) != uid || g.Objek.String != "pengguna" || uint64(g.ObjekID.Int64) != uid || g.IP != "10.0.0.7" {
		t.Fatalf("baris = %+v", g)
	}
}

func TestAktivitas_LoginGagalTanpaRahasia(t *testing.T) {
	c, p, _, _ := sesiFixture(t)
	b := BaruPembatasMasuk(baruJamPalsuAuth().Now)
	_, _, err := MasukStafTerbatas(context.Background(), c, p, b, MasukStafInput{Username: "uji-staf", Sandi: "rahasia-salah-987", IP: "10.0.0.8"})
	if err == nil {
		t.Fatal("harap galat")
	}
	_, err = MasukSiswaTerbatas(context.Background(), c, p, b, MasukSiswaInput{NIS: "uji-001", PIN: "424242", IP: "10.0.0.9"})
	if err == nil {
		t.Fatal("harap galat")
	}
	got := bacaLog(t, c, "login.")
	if len(got) != 2 || got[0].Aksi != "login.gagal" || got[1].Aksi != "login.gagal" {
		t.Fatalf("log = %+v", got)
	}
	for _, g := range got {
		if g.PenggunaID.Valid || g.ObjekID.Valid {
			t.Fatalf("login gagal tidak boleh memuat id akun: %+v", g)
		}
		semua := g.Aksi + g.Objek.String + g.Detail.String + g.IP
		for _, terlarang := range []string{"rahasia-salah-987", "424242", "uji-staf", "uji-001"} {
			if strings.Contains(semua, terlarang) {
				t.Fatalf("log memuat %q: %+v", terlarang, g)
			}
		}
		var d map[string]any
		if err := json.Unmarshal([]byte(g.Detail.String), &d); err != nil || d["alasan"] != "kredensial" {
			t.Fatalf("detail = %q (%v)", g.Detail.String, err)
		}
	}
	if got[0].Detail.String == got[1].Detail.String {
		t.Fatalf("detail harus membedakan peran: %q", got[0].Detail.String)
	}
}

func TestAktivitas_LoginTerkunciSekaliSaja(t *testing.T) {
	c, p, _, _ := sesiFixture(t)
	b := BaruPembatasMasuk(baruJamPalsuAuth().Now)
	for i := 0; i < MaksGagalAkun+3; i++ {
		_, _ = MasukSiswaTerbatas(context.Background(), c, p, b, MasukSiswaInput{NIS: "uji-001", PIN: "000000", IP: "10.0.0.1"})
	}
	var gagal, kunci int
	for _, g := range bacaLog(t, c, "login.") {
		switch g.Aksi {
		case "login.gagal":
			gagal++
		case "login.terkunci":
			kunci++
		}
	}
	if gagal != MaksGagalAkun || kunci != 1 {
		t.Fatalf("gagal=%d terkunci=%d, harap %d dan 1 (percobaan saat terkunci tidak dicatat)", gagal, kunci, MaksGagalAkun)
	}
}

func TestAktivitas_LoginSiswaBerhasil(t *testing.T) {
	c, p, _, sid := sesiFixture(t)
	b := BaruPembatasMasuk(baruJamPalsuAuth().Now)
	if _, err := MasukSiswaTerbatas(context.Background(), c, p, b, MasukSiswaInput{NIS: "uji-001", PIN: "731902", IP: "10.0.0.2"}); err != nil {
		t.Fatal(err)
	}
	got := bacaLog(t, c, "login.")
	if len(got) != 1 || got[0].Aksi != "login.berhasil" || got[0].Objek.String != "siswa" || uint64(got[0].ObjekID.Int64) != sid || got[0].PenggunaID.Valid {
		t.Fatalf("log = %+v", got)
	}
	if strings.Contains(got[0].Detail.String, "uji-001") {
		t.Fatalf("detail memuat NIS: %q", got[0].Detail.String)
	}
}
