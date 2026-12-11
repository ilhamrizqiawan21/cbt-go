package master

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"testing"
)

func TestNormalisasiLogo(t *testing.T) {
	var sumber bytes.Buffer
	if err := png.Encode(&sumber, image.NewRGBA(image.Rect(0, 0, 32, 32))); err != nil {
		t.Fatal(err)
	}
	data := append(bytes.Clone(sumber.Bytes()), []byte("<script>")...)
	bersih, err := normalisasiLogo(data)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bersih, sumber.Bytes()) {
		t.Fatal("data tambahan masih ada setelah enkode ulang")
	}
	for _, rusak := range [][]byte{[]byte("<svg/>"), data[:32], make([]byte, MaksBerkasLogo+1)} {
		if _, err := normalisasiLogo(rusak); !errors.Is(err, ErrInputPengaturan) {
			t.Fatalf("masukan tidak sah: %v", err)
		}
	}
}
