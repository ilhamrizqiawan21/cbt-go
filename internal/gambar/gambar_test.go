package gambar

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/png"
	"io"
	"testing"
)

func TestSimpan(t *testing.T) {
	var asli bytes.Buffer
	if err := png.Encode(&asli, image.NewRGBA(image.Rect(0, 0, 3000, 100))); err != nil {
		t.Fatal(err)
	}
	berkas := asli.Bytes()
	metadata := []byte("tEXtNote\x00metadata privat")
	denganMetadata := bytes.NewBuffer(bytes.Clone(berkas[:len(berkas)-12]))
	binary.Write(denganMetadata, binary.BigEndian, uint32(len(metadata)-4))
	denganMetadata.Write(metadata)
	binary.Write(denganMetadata, binary.BigEndian, crc32.ChecksumIEEE(metadata))
	denganMetadata.Write(berkas[len(berkas)-12:])

	store := Baru(t.TempDir())
	nama, err := store.Simpan(context.Background(), denganMetadata)
	if err != nil {
		t.Fatal(err)
	}
	f, err := store.Buka(nama)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	isi, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(isi))
	if err != nil || cfg.Width != 1200 || cfg.Height != 40 || bytes.Contains(isi, []byte("metadata privat")) {
		t.Fatalf("gambar hasil: %v, %v", cfg, err)
	}
}

func TestTolakGambar(t *testing.T) {
	var pngKecil bytes.Buffer
	if err := png.Encode(&pngKecil, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	raksasa := bytes.Clone(pngKecil.Bytes())
	binary.BigEndian.PutUint32(raksasa[16:20], 8001)
	binary.BigEndian.PutUint32(raksasa[29:33], crc32.ChecksumIEEE(raksasa[12:29]))
	store := Baru(t.TempDir())
	for nama, isi := range map[string][]byte{
		"php bernama PNG": []byte("<?php echo 1; ?>"),
		"GIF":             []byte("GIF89a"),
		"SVG":             []byte("<svg xmlns='http://www.w3.org/2000/svg'></svg>"),
		"3 MiB":           make([]byte, 3<<20),
		"dimensi raksasa": raksasa,
	} {
		t.Run(nama, func(t *testing.T) {
			if _, err := store.Simpan(context.Background(), bytes.NewReader(isi)); !errors.Is(err, ErrInput) {
				t.Fatalf("galat = %v", err)
			}
		})
	}
	for _, nama := range []string{"../123.png", "/tmp/123.png", "a/b.png"} {
		if _, err := store.Buka(nama); !errors.Is(err, ErrInput) {
			t.Fatalf("Buka(%q) = %v", nama, err)
		}
	}
}
