package master_test

import (
	"context"
	"errors"
	"testing"

	"cbt-go/internal/master"
	"cbt-go/internal/testdb"
)

func TestLatar_UbahAmbilReset(t *testing.T) {
	conn := testdb.Baru(t)
	l := master.BaruLayanan(conn)
	ctx := context.Background()
	const a, b = "0123456789abcdef0123456789abcdef.jpg", "fedcba9876543210fedcba9876543210.jpg"

	if got, err := l.AmbilLatar(ctx); err != nil || got != "" {
		t.Fatalf("awal: %q %v", got, err)
	}
	if lama, err := l.UbahLatar(ctx, 0, a); err != nil || lama != "" {
		t.Fatalf("simpan pertama: lama=%q err=%v", lama, err)
	}
	if lama, err := l.UbahLatar(ctx, 0, b); err != nil || lama != a {
		t.Fatalf("ganti: lama=%q err=%v", lama, err)
	}
	if got, _ := l.AmbilLatar(ctx); got != b {
		t.Fatalf("ambil = %q", got)
	}
	if lama, err := l.ResetLatar(ctx, 0); err != nil || lama != b {
		t.Fatalf("reset: lama=%q err=%v", lama, err)
	}
	if lama, err := l.ResetLatar(ctx, 0); err != nil || lama != "" {
		t.Fatalf("reset kedua harus no-op: %q %v", lama, err)
	}
	if got, _ := l.AmbilLatar(ctx); got != "" {
		t.Fatalf("setelah reset = %q", got)
	}
}

func TestLatar_NamaTidakSahDitolak(t *testing.T) {
	l := master.BaruLayanan(testdb.Baru(t))
	for _, nama := range []string{"", "../etc/passwd", "x.jpg", "0123456789abcdef0123456789abcdef.gif"} {
		if _, err := l.UbahLatar(context.Background(), 0, nama); !errors.Is(err, master.ErrInputPengaturan) {
			t.Errorf("%q: err = %v", nama, err)
		}
	}
}
