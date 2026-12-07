package auth

import (
	"encoding/base64"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"testing"

	"golang.org/x/crypto/argon2"
)

func TestHash_Cocok(t *testing.T) {
	for _, plain := range []string{"731902", "kata sandi staf"} {
		h, err := Hash(plain)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(h, "$argon2id$v=19$m=19456,t=2,p=1$") {
			t.Fatalf("format: %s", h)
		}
		ok, err := Cocok(h, plain)
		if err != nil || !ok {
			t.Fatalf("Cocok = %v, %v", ok, err)
		}
	}
}
func TestHash_Salah(t *testing.T) {
	h, err := Hash("731902")
	if err != nil {
		t.Fatal(err)
	}
	for _, plain := range []string{"731903", ""} {
		ok, err := Cocok(h, plain)
		if ok || err != nil {
			t.Fatalf("Cocok = %v, %v", ok, err)
		}
	}
}
func TestHash_Kosong(t *testing.T) {
	if h, err := Hash(""); err == nil || h != "" {
		t.Fatalf("Hash kosong = %q, %v", h, err)
	}
}
func TestHash_HashBerbedaTiapPanggil(t *testing.T) {
	a, err := Hash("731902")
	if err != nil {
		t.Fatal(err)
	}
	b, err := Hash("731902")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Split(a, "$")[4] == strings.Split(b, "$")[4] {
		t.Fatal("salt sama")
	}
}
func TestHash_FormatRusak(t *testing.T) {
	valid := "$argon2id$v=19$m=19456,t=2,p=1$MDEyMzQ1Njc4OWFiY2RlZg$MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY"
	cases := []string{"", "bukan hash", strings.Replace(valid, "argon2id", "argon2i", 1), strings.Replace(valid, "v=19", "v=18", 1), strings.Replace(valid, "19456", "abc", 1), strings.Replace(valid, "t=2", "t=0", 1), strings.Replace(valid, "p=1", "p=0", 1), strings.Replace(valid, "p=1", "p=256", 1), strings.Replace(valid, "m=19456", "m=0", 1), strings.Replace(valid, "m=19456", "m=4294967296", 1), strings.Replace(valid, "$MDEy", "$!DEy", 1), valid + "$extra", strings.Replace(valid, "t=2", "t=2x", 1), strings.Replace(valid, "p=1", "p=-1", 1), "$argon2id$v=19$m=19456,t=2,p=1$$"}
	// Biaya kecil menjaga tes merah aman sebelum batas diterapkan.
	cases = append(cases, strings.Replace(valid, "m=19456,t=2,p=1", "m=136,t=1,p=17", 1))
	for _, n := range []int{7, 65} {
		parts := strings.Split(valid, "$")
		parts[3] = "m=8,t=1,p=1"
		parts[4] = base64.RawStdEncoding.EncodeToString(make([]byte, n))
		cases = append(cases, strings.Join(parts, "$"))
	}
	for _, n := range []int{15, 65} {
		parts := strings.Split(valid, "$")
		parts[3] = "m=8,t=1,p=1"
		parts[5] = base64.RawStdEncoding.EncodeToString(make([]byte, n))
		cases = append(cases, strings.Join(parts, "$"))
	}
	cases = append(cases, strings.Replace(valid, "m=19456,t=2,p=1", "m=8,t=11,p=1", 1))
	cases = append(cases, strings.Replace(valid, "m=19456", "m=262145", 1), strings.Replace(valid, "m=19456", "m=4294967295", 1))
	for _, h := range cases {
		t.Run(h, func(t *testing.T) {
			ok, err := Cocok(h, "731902")
			if ok || !errors.Is(err, ErrHashRusak) {
				t.Fatalf("Cocok = %v, %v", ok, err)
			}
		})
	}
}
func TestHash_ParameterDariString(t *testing.T) {
	salt := []byte("0123456789abcdef")
	for _, p := range []struct {
		m, waktu uint32
		paralel  uint8
		panjang  uint32
	}{{19456, 1, 1, 32}, {64, 1, 2, 24}} {
		key := argon2.IDKey([]byte("731902"), salt, p.waktu, p.m, p.paralel, p.panjang)
		h := fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s", p.m, p.waktu, p.paralel, base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key))
		ok, err := Cocok(h, "731902")
		if !ok || err != nil {
			t.Fatalf("Cocok = %v, %v", ok, err)
		}
	}
}
func TestHash_Serentak(t *testing.T) {
	if cap(slotHash) != runtime.NumCPU() {
		t.Fatal("kapasitas semafor")
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			h, err := Hash("731902")
			if err != nil {
				t.Error(err)
				return
			}
			ok, err := Cocok(h, "731902")
			if !ok || err != nil {
				t.Errorf("Cocok = %v, %v", ok, err)
			}
		})
	}
	wg.Wait()
	if len(slotHash) != 0 {
		t.Fatal("slot tidak dilepas")
	}
}
func BenchmarkHash(b *testing.B) {
	b.ReportAllocs()
	b.Logf("runtime.NumCPU=%d", runtime.NumCPU())
	for b.Loop() {
		if _, err := Hash("731902"); err != nil {
			b.Fatal(err)
		}
	}
}
