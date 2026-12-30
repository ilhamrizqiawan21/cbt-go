package gambar

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"testing"
	"time"
)

func TestSimpan_MenungguGiliranOlah(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	p := Baru(t.TempDir())
	antreOlah <- struct{}{} // unggahan lain sedang diolah
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := p.Simpan(ctx, bytes.NewReader(buf.Bytes()))
	<-antreOlah
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Simpan tidak menunggu giliran: %v", err)
	}
	if _, err := p.Simpan(context.Background(), bytes.NewReader(buf.Bytes())); err != nil {
		t.Fatalf("Simpan setelah giliran kosong: %v", err)
	}
}
