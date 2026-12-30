// Package gambar menyimpan gambar soal yang sudah divalidasi dan dienkode ulang.
package gambar

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
)

const MaksByte = 2 << 20

var (
	ErrInput = errors.New("gambar tidak sah")
	polaNama = regexp.MustCompile(`^[0-9a-f]{32}\.(jpg|png)$`)
)

// antreOlah membatasi decode dan enkode ulang (gambar soal dan foto latar) menjadi satu per satu. Satu PNG 16 megapiksel
// 16-bit memakan sekitar 140 MB saat diolah, sedangkan layanan dibatasi 256 MB, jadi beberapa
// unggahan sekaligus dapat menghentikan aplikasi di tengah ujian.
var antreOlah = make(chan struct{}, 1)

func ambilGiliranOlah(ctx context.Context) (func(), error) {
	select {
	case antreOlah <- struct{}{}:
		return func() { <-antreOlah }, nil
	case <-ctx.Done():
		return nil, fmt.Errorf("menunggu giliran olah gambar: %w", ctx.Err())
	}
}

type Penyimpan struct {
	dir string
}

func Baru(dir string) *Penyimpan { return &Penyimpan{dir: dir} }

func NamaSah(nama string) bool { return polaNama.MatchString(nama) }

func (p *Penyimpan) Simpan(ctx context.Context, r io.Reader) (string, error) {
	isi, err := io.ReadAll(io.LimitReader(r, MaksByte+1))
	if err != nil {
		return "", fmt.Errorf("baca gambar: %w", err)
	}
	if len(isi) > MaksByte {
		return "", fmt.Errorf("%w: ukuran melebihi 2 MiB", ErrInput)
	}
	ekstensi := ""
	switch http.DetectContentType(isi) {
	case "image/jpeg":
		ekstensi = ".jpg"
	case "image/png":
		ekstensi = ".png"
	default:
		return "", fmt.Errorf("%w: format harus JPEG atau PNG", ErrInput)
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(isi))
	if err != nil {
		return "", fmt.Errorf("%w: baca dimensi: %w", ErrInput, err)
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 8000 || cfg.Height > 8000 || cfg.Width*cfg.Height > 16_000_000 {
		return "", fmt.Errorf("%w: dimensi terlalu besar", ErrInput)
	}
	selesai, err := ambilGiliranOlah(ctx)
	if err != nil {
		return "", err
	}
	defer selesai()
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("sebelum decode gambar: %w", err)
	}
	img, _, err := image.Decode(bytes.NewReader(isi))
	if err != nil {
		return "", fmt.Errorf("%w: decode: %w", ErrInput, err)
	}
	img = perkecil(img)

	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("sebelum simpan gambar: %w", err)
	}
	if err := os.MkdirAll(p.dir, 0750); err != nil {
		return "", fmt.Errorf("buat direktori gambar: %w", err)
	}
	var acak [16]byte
	rand.Read(acak[:])
	nama := hex.EncodeToString(acak[:]) + ekstensi
	f, err := os.OpenFile(filepath.Join(p.dir, nama), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0640)
	if err != nil {
		return "", fmt.Errorf("buat berkas gambar: %w", err)
	}
	if ekstensi == ".jpg" {
		err = jpeg.Encode(f, img, &jpeg.Options{Quality: 88})
	} else {
		err = png.Encode(f, img)
	}
	if err := errors.Join(err, f.Close()); err != nil {
		return "", fmt.Errorf("tulis gambar: %w", errors.Join(err, p.Hapus(nama)))
	}
	return nama, nil
}

func perkecil(img image.Image) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	sisi := max(w, h)
	const maksSisi = 1200
	if sisi <= maksSisi {
		return img
	}
	tujuan := image.NewNRGBA(image.Rect(0, 0, max(1, w*maksSisi/sisi), max(1, h*maksSisi/sisi)))
	for y := range tujuan.Bounds().Dy() {
		for x := range tujuan.Bounds().Dx() {
			tujuan.Set(x, y, img.At(b.Min.X+x*w/tujuan.Bounds().Dx(), b.Min.Y+y*h/tujuan.Bounds().Dy()))
		}
	}
	return tujuan
}

func (p *Penyimpan) Buka(nama string) (*os.File, error) {
	if !NamaSah(nama) {
		return nil, ErrInput
	}
	root, err := os.OpenRoot(p.dir)
	if err != nil {
		return nil, fmt.Errorf("buka direktori gambar: %w", err)
	}
	defer root.Close()
	f, err := root.Open(nama)
	if err != nil {
		return nil, fmt.Errorf("buka gambar: %w", err)
	}
	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat gambar: %w", errors.Join(err, f.Close()))
	}
	if !info.Mode().IsRegular() {
		return nil, errors.Join(ErrInput, f.Close())
	}
	return f, nil
}

func (p *Penyimpan) Hapus(nama string) error {
	if !NamaSah(nama) {
		return ErrInput
	}
	if err := os.Remove(filepath.Join(p.dir, nama)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("hapus gambar: %w", err)
	}
	return nil
}
