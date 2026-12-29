package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// Identitas raksasa ditolak sebelum menyentuh DB (conn nil) dan tidak tersimpan sebagai kunci.
func TestMasuk_IdentitasTerlaluPanjang(t *testing.T) {
	b := BaruPembatasMasuk(time.Now)
	raksasa := strings.Repeat("a", maksIdentitasMasuk+1)
	kunci := kunciStaf(raksasa, "10.0.0.1")
	for range MaksGagalAkun + 1 {
		if _, _, err := MasukStafTerbatas(context.Background(), nil, nil, b, MasukStafInput{Username: raksasa, Sandi: "x", IP: "10.0.0.1"}); !errors.Is(err, ErrKredensialSalah) {
			t.Fatalf("staf: %v", err)
		}
		if _, err := MasukSiswaTerbatas(context.Background(), nil, nil, b, MasukSiswaInput{NIS: raksasa, PIN: "123456", IP: "10.0.0.1"}); !errors.Is(err, ErrKredensialSalah) {
			t.Fatalf("siswa: %v", err)
		}
	}
	if b.akun.Sisa(kunci) != 0 || b.tebakNIS.Sisa("10.0.0.1") != 0 {
		t.Fatal("identitas raksasa tersimpan di penghitung")
	}
}
