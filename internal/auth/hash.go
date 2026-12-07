package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Parameter G-028 hanya diubah melalui keputusan baru.
const (
	argonWaktu   = 2
	argonMemori  = 19 * 1024 // KiB
	argonParalel = 1
	argonPanjang = 32
	argonGaram   = 16
)

// ErrHashRusak menandai format atau biaya hash yang tidak sah.
var ErrHashRusak = errors.New("auth: format hash tidak dikenal")

// Hash dan Cocok berbagi batas agar alokasi Argon2 tidak mengikuti jumlah login.
var slotHash = make(chan struct{}, runtime.NumCPU())

// Hash menghasilkan PHC argon2id dengan salt acak; plain kosong ditolak.
func Hash(plain string) (string, error) {
	if plain == "" {
		return "", errors.New("auth: password/PIN kosong")
	}
	slotHash <- struct{}{}
	defer func() { <-slotHash }()
	salt := make([]byte, argonGaram)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("auth: buat garam hash: %w", err)
	}
	key := argon2.IDKey([]byte(plain), salt, argonWaktu, argonMemori, argonParalel, argonPanjang)
	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s", argonMemori, argonWaktu, argonParalel, base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key)), nil
}

// Cocok membaca parameter PHC dan membandingkan hasil dengan waktu konstan.
// Format rusak menghasilkan ErrHashRusak; sandi salah menghasilkan false tanpa error.
func Cocok(hash, plain string) (bool, error) {
	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" || parts[2] != "v=19" {
		return false, ErrHashRusak
	}
	params := strings.Split(parts[3], ",")
	if len(params) != 3 {
		return false, ErrHashRusak
	}
	var values [3]uint64
	for i, prefix := range []string{"m=", "t=", "p="} {
		if !strings.HasPrefix(params[i], prefix) {
			return false, ErrHashRusak
		}
		raw := strings.TrimPrefix(params[i], prefix)
		if raw == "" || strings.IndexFunc(raw, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
			return false, ErrHashRusak
		}
		bits := 32
		if i == 2 {
			bits = 8
		}
		n, err := strconv.ParseUint(raw, 10, bits)
		if err != nil || n == 0 {
			return false, ErrHashRusak
		}
		values[i] = n
	}
	if values[0] < 8*values[2] || values[0] > 256*1024 || values[1] > 10 || values[2] > 16 {
		return false, ErrHashRusak
	}
	salt, err := base64.RawStdEncoding.Strict().DecodeString(parts[4])
	if err != nil || len(salt) < 8 || len(salt) > 64 || strings.ContainsAny(parts[4], "\r\n") {
		return false, ErrHashRusak
	}
	key, err := base64.RawStdEncoding.Strict().DecodeString(parts[5])
	if err != nil || len(key) < 16 || len(key) > 64 || strings.ContainsAny(parts[5], "\r\n") {
		return false, ErrHashRusak
	}
	slotHash <- struct{}{}
	defer func() { <-slotHash }()
	actual := argon2.IDKey([]byte(plain), salt, uint32(values[1]), uint32(values[0]), uint8(values[2]), uint32(len(key)))
	return subtle.ConstantTimeCompare(actual, key) == 1, nil
}
