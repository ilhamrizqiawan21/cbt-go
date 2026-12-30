package gambar

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// Batas foto latar halaman depan. Berbeda dari gambar soal: foto kamera lebih besar,
// jadi unggahan boleh sampai MaksByteLatar lalu diperkecil ke MaksSisiLatar dan selalu
// disimpan sebagai JPEG (ukuran akhir biasanya di bawah 400 KiB).
const (
	MaksByteLatar = 8 << 20
	MaksSisiLatar = 1920
	mutuLatar     = 80
)

// SimpanLatar memvalidasi foto latar (JPEG atau PNG), memperkecilnya dengan rata-rata area
// supaya tidak bergerigi, meratakan transparansi ke putih, lalu menulis JPEG baru.
// Mengembalikan nama berkas (cocok NamaSah).
func (p *Penyimpan) SimpanLatar(ctx context.Context, r io.Reader) (string, error) {
	isi, err := io.ReadAll(io.LimitReader(r, MaksByteLatar+1))
	if err != nil {
		return "", fmt.Errorf("baca foto latar: %w", err)
	}
	if len(isi) > MaksByteLatar {
		return "", fmt.Errorf("%w: ukuran melebihi 8 MiB", ErrInput)
	}
	if t := http.DetectContentType(isi); t != "image/jpeg" && t != "image/png" {
		return "", fmt.Errorf("%w: format harus JPEG atau PNG", ErrInput)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(isi))
	if err != nil {
		return "", fmt.Errorf("%w: baca dimensi: %w", ErrInput, err)
	}
	if cfg.Width < 640 || cfg.Height < 360 {
		return "", fmt.Errorf("%w: foto minimal 640 × 360 piksel", ErrInput)
	}
	if cfg.Width > 8000 || cfg.Height > 8000 || cfg.Width*cfg.Height > 16_000_000 {
		return "", fmt.Errorf("%w: dimensi terlalu besar", ErrInput)
	}
	selesai, err := ambilGiliranOlah(ctx)
	if err != nil {
		return "", err
	}
	defer selesai()
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("sebelum decode foto latar: %w", err)
	}
	img, _, err := image.Decode(bytes.NewReader(isi))
	if err != nil {
		return "", fmt.Errorf("%w: decode: %w", ErrInput, err)
	}
	img = ratakanKePutih(perkecilHalus(img, MaksSisiLatar))

	if err := os.MkdirAll(p.dir, 0750); err != nil {
		return "", fmt.Errorf("buat direktori gambar: %w", err)
	}
	var acak [16]byte
	if _, err := rand.Read(acak[:]); err != nil {
		return "", fmt.Errorf("nama acak foto latar: %w", err)
	}
	nama := hex.EncodeToString(acak[:]) + ".jpg"
	f, err := os.OpenFile(filepath.Join(p.dir, nama), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0640)
	if err != nil {
		return "", fmt.Errorf("buat berkas foto latar: %w", err)
	}
	err = jpeg.Encode(f, img, &jpeg.Options{Quality: mutuLatar})
	if err := errors.Join(err, f.Close()); err != nil {
		return "", fmt.Errorf("tulis foto latar: %w", errors.Join(err, p.Hapus(nama)))
	}
	return nama, nil
}

// perkecilHalus memperkecil sisi terpanjang ke maksSisi dengan rata-rata area (box filter).
func perkecilHalus(img image.Image, maksSisi int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if max(w, h) <= maksSisi {
		return img
	}
	tw, th := max(1, w*maksSisi/max(w, h)), max(1, h*maksSisi/max(w, h))
	out := image.NewNRGBA(image.Rect(0, 0, tw, th))
	for y := range th {
		y0, y1 := y*h/th, max(y*h/th+1, (y+1)*h/th)
		for x := range tw {
			x0, x1 := x*w/tw, max(x*w/tw+1, (x+1)*w/tw)
			var r, g, bl, a, n uint64
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					c := color.NRGBA64Model.Convert(img.At(b.Min.X+sx, b.Min.Y+sy)).(color.NRGBA64)
					r, g, bl, a, n = r+uint64(c.R), g+uint64(c.G), bl+uint64(c.B), a+uint64(c.A), n+1
				}
			}
			out.SetNRGBA(x, y, color.NRGBA{R: uint8(r / n >> 8), G: uint8(g / n >> 8), B: uint8(bl / n >> 8), A: uint8(a / n >> 8)})
		}
	}
	return out
}

// ratakanKePutih menggambar img di atas latar putih agar piksel transparan tidak menjadi hitam di JPEG.
func ratakanKePutih(img image.Image) image.Image {
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(out, out.Bounds(), img, b.Min, draw.Over)
	return out
}
