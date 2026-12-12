package gambar_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"

	"cbt-go/internal/gambar"
)

func fotoUji(w, h int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.NRGBA{R: uint8(x * 255 / w), G: uint8(y * 255 / h), B: 120, A: 255})
		}
	}
	return img
}

func TestSimpanLatar_PerkecilDanJadiJPEG(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, fotoUji(3000, 1800)); err != nil {
		t.Fatal(err)
	}
	p := gambar.Baru(t.TempDir())
	nama, err := p.SimpanLatar(context.Background(), &buf)
	if err != nil {
		t.Fatal(err)
	}
	if !gambar.NamaSah(nama) || !strings.HasSuffix(nama, ".jpg") {
		t.Fatalf("nama %q", nama)
	}
	f, err := p.Buka(nama)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := jpeg.Decode(f)
	if err != nil {
		t.Fatalf("hasil bukan JPEG: %v", err)
	}
	if b := img.Bounds(); b.Dx() != 1920 || b.Dy() != 1152 {
		t.Errorf("dimensi %dx%d, harap 1920x1152", b.Dx(), b.Dy())
	}
	if err := p.Hapus(nama); err != nil {
		t.Fatal(err)
	}
}

func TestSimpanLatar_Menolak(t *testing.T) {
	p := gambar.Baru(t.TempDir())
	var kecil bytes.Buffer
	_ = png.Encode(&kecil, fotoUji(300, 200))
	kasus := map[string][]byte{
		"bukan gambar":   []byte("bukan gambar sama sekali"),
		"terlalu kecil":  kecil.Bytes(),
		"melebihi 8 MiB": bytes.Repeat([]byte{0xff}, gambar.MaksByteLatar+1),
	}
	for nama, isi := range kasus {
		if _, err := p.SimpanLatar(context.Background(), bytes.NewReader(isi)); !errors.Is(err, gambar.ErrInput) {
			t.Errorf("%s: err = %v, want ErrInput", nama, err)
		}
	}
}
