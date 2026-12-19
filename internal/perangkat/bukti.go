package perangkat

import (
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/x509"
	_ "embed"
	"encoding/asn1"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

// Bukti APK asli lewat key attestation Android (EB-07, G-127). APK membuat kunci di Android
// Keystore dengan tantangan dari server; chip keamanan HP menerbitkan rantai sertifikat yang
// berujung di akar Google dan memuat paket + sidik tanda tangan APK serta status boot. Server
// memeriksa rantai itu tanpa internet: akar dan daftar cabut Google disalin ke binary
// (`make perbarui-bukti-aplikasi`).

// PaketAPK adalah applicationId APK ujian sekolah.
const PaketAPK = "id.cbtgo.ujian"

// SidikAPKRilis: SHA-256 sertifikat penanda tangan APK rilis (keystore di luar repo, EB-00).
const SidikAPKRilis = "e7a4619f5476239cf350e08b63bcd70f2cd589dbeefd620a9fa759ece7d4a4aa"

//go:embed data/akar-google.json
var akarGoogleJSON []byte

//go:embed data/cabut-google.json
var cabutGoogleJSON []byte

var oidKeyDescription = asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 11129, 2, 1, 17}

// Tag AuthorizationList (KeyMint/Keymaster) yang diperiksa.
const (
	tagRootOfTrust      = 704
	tagAttestationAppID = 709
)

// Tingkat keamanan dan status boot dari skema KeyDescription.
const (
	tingkatPerangkatLunak   = 0
	statusBootTerverifikasi = 0
)

// AlasanBukti mengelompokkan kegagalan untuk pesan ke siswa dan log.
type AlasanBukti string

const (
	BuktiFormat    AlasanBukti = "format"    // rantai/ekstensi tidak terbaca
	BuktiRantai    AlasanBukti = "rantai"    // tanda tangan atau masa berlaku rantai gagal
	BuktiAkar      AlasanBukti = "akar"      // tidak berujung di akar Google
	BuktiDicabut   AlasanBukti = "dicabut"   // sertifikat ada di daftar cabut Google
	BuktiTantangan AlasanBukti = "tantangan" // tantangan tidak cocok (kedaluwarsa/diputar ulang/asal lain)
	BuktiTingkat   AlasanBukti = "tingkat"   // kunci tidak dibuat chip keamanan (perangkat lunak)
	BuktiBoot      AlasanBukti = "boot"      // bootloader terbuka atau sistem bukan bawaan pabrik
	BuktiAplikasi  AlasanBukti = "aplikasi"  // paket atau tanda tangan APK bukan milik sekolah
)

// GalatBukti adalah kegagalan verifikasi; Detail hanya untuk log.
type GalatBukti struct {
	Alasan AlasanBukti
	Detail string
}

func (g *GalatBukti) Error() string {
	return fmt.Sprintf("perangkat: bukti aplikasi ditolak (%s): %s", g.Alasan, g.Detail)
}

func tolak(a AlasanBukti, format string, arg ...any) error {
	return &GalatBukti{Alasan: a, Detail: fmt.Sprintf(format, arg...)}
}

// AturanBukti: sidik sertifikat APK yang diterima (hex SHA-256, huruf kecil).
type AturanBukti struct {
	Sidik []string
}

// MaksRantaiBukti membatasi panjang rantai yang diterima server.
const MaksRantaiBukti = 8

// TantanganBukti menurunkan tantangan attestation dari asal server ("host:port", lihat
// AsalServer) dan nonce sekali pakai. Mengikat bukti ke server yang dibuka APK: APK yang
// diarahkan ke server lain menghasilkan tantangan yang berbeda. Rumus yang sama ada di
// BuktiAplikasi.kt; vektor uji bersama di bukti_test.go dan BuktiAplikasiTest.kt.
func TantanganBukti(asal, nonce string) []byte {
	h := sha256.Sum256([]byte("CBTGoUjian-bukti-1|" + asal + "|" + nonce))
	return h[:]
}

// AsalServer menormalkan Host request menjadi "host:port" huruf kecil tanpa kurung IPv6;
// port bawaan 80 (http) atau 443 (https) ditambahkan bila tidak ada.
func AsalServer(host string, https bool) string {
	h, port, err := net.SplitHostPort(host)
	if err != nil {
		h, port = host, "80"
		if https {
			port = "443"
		}
	}
	h = strings.ToLower(strings.TrimSuffix(strings.TrimPrefix(h, "["), "]"))
	return h + ":" + port
}

// VerifikasiBukti memeriksa rantai sertifikat attestation (DER, leaf lebih dulu) terhadap
// tantangan dan aturan. nil = APK asli di HP dengan bootloader terkunci dan sistem bawaan.
func VerifikasiBukti(rantaiDER [][]byte, tantangan []byte, aturan AturanBukti, kini time.Time) error {
	akar, err := kunciAkar()
	if err != nil {
		return tolak(BuktiFormat, "akar Google: %v", err)
	}
	cabut, err := daftarCabut()
	if err != nil {
		return tolak(BuktiFormat, "daftar cabut: %v", err)
	}
	return verifikasi(rantaiDER, tantangan, aturan, kini, akar, cabut)
}

// verifikasi memisahkan akar dan daftar cabut agar tes dapat memakai akar buatan sendiri.
func verifikasi(rantaiDER [][]byte, tantangan []byte, aturan AturanBukti, kini time.Time, akar [][]byte, cabut map[string]struct{}) error {
	if len(rantaiDER) < 2 || len(rantaiDER) > MaksRantaiBukti {
		return tolak(BuktiFormat, "panjang rantai %d", len(rantaiDER))
	}
	rantai := make([]*x509.Certificate, len(rantaiDER))
	for i, der := range rantaiDER {
		c, err := x509.ParseCertificate(der)
		if err != nil {
			return tolak(BuktiFormat, "sertifikat %d: %v", i, err)
		}
		rantai[i] = c
	}
	if err := periksaRantai(rantai, kini, akar, cabut); err != nil {
		return err
	}
	kd, err := bacaKeyDescription(rantai[0])
	if err != nil {
		return err
	}
	if len(kd.Tantangan) != len(tantangan) || subtle.ConstantTimeCompare(kd.Tantangan, tantangan) != 1 {
		return tolak(BuktiTantangan, "tantangan tidak cocok")
	}
	if kd.TingkatAttestation == tingkatPerangkatLunak || kd.TingkatKeymaster == tingkatPerangkatLunak {
		return tolak(BuktiTingkat, "tingkat attestation %d, keymaster %d", kd.TingkatAttestation, kd.TingkatKeymaster)
	}
	if err := periksaBoot(kd.Perangkat); err != nil {
		return err
	}
	return periksaAplikasi(kd, aturan)
}

// periksaRantai: tiap sertifikat ditandatangani sertifikat sesudahnya, ujungnya memakai
// kunci publik akar Google (dibandingkan per kunci karena akar RSA diterbitkan ulang dengan
// kunci yang sama), dan tidak ada nomor seri yang dicabut. Masa berlaku hanya dinilai untuk
// sertifikat antara: leaf dibuat Keystore dengan tanggal bawaan yang tidak dijamin wajar.
func periksaRantai(rantai []*x509.Certificate, kini time.Time, akar [][]byte, cabut map[string]struct{}) error {
	for i, c := range rantai {
		if _, ada := cabut[c.SerialNumber.Text(16)]; ada {
			return tolak(BuktiDicabut, "sertifikat %d seri %x", i, c.SerialNumber)
		}
		// Leaf dan ujung rantai tidak dinilai masa berlakunya: ujung dikenali per kunci akar,
		// dan HP lama masih mengirim salinan akar 2016 yang kedaluwarsa Mei 2026 (SM-N960F).
		if i > 0 && i < len(rantai)-1 && (kini.Before(c.NotBefore) || kini.After(c.NotAfter)) {
			return tolak(BuktiRantai, "sertifikat %d di luar masa berlaku", i)
		}
		induk := c
		if i+1 < len(rantai) {
			induk = rantai[i+1]
		}
		if err := c.CheckSignatureFrom(induk); err != nil {
			return tolak(BuktiRantai, "tanda tangan sertifikat %d: %v", i, err)
		}
	}
	ujung := rantai[len(rantai)-1].RawSubjectPublicKeyInfo
	for _, k := range akar {
		if bytes.Equal(k, ujung) {
			return nil
		}
	}
	return tolak(BuktiAkar, "ujung rantai bukan akar Google")
}

type keyDescription struct {
	TingkatAttestation int
	TingkatKeymaster   int
	Tantangan          []byte
	Perangkat          []asn1.RawValue // hardwareEnforced (teeEnforced)
	Lunak              []asn1.RawValue // softwareEnforced
}

// keyDescriptionASN mengikuti skema KeyDescription (attestation v1..v400): versi,
// tingkat, versi keymaster, tingkat, tantangan, uniqueId, softwareEnforced, hardwareEnforced.
type keyDescriptionASN struct {
	VersiAttestation   int
	TingkatAttestation asn1.Enumerated
	VersiKeymaster     int
	TingkatKeymaster   asn1.Enumerated
	Tantangan          []byte
	UniqueID           []byte
	Lunak              asn1.RawValue
	Perangkat          asn1.RawValue
}

func bacaKeyDescription(leaf *x509.Certificate) (keyDescription, error) {
	var nilai []byte
	for _, e := range leaf.Extensions {
		if e.Id.Equal(oidKeyDescription) {
			nilai = e.Value
			break
		}
	}
	if nilai == nil {
		return keyDescription{}, tolak(BuktiFormat, "leaf tanpa ekstensi attestation")
	}
	var a keyDescriptionASN
	// Skema versi baru dapat menambah field di akhir; sisa data tidak dianggap galat.
	if _, err := asn1.Unmarshal(nilai, &a); err != nil {
		return keyDescription{}, tolak(BuktiFormat, "KeyDescription: %v", err)
	}
	lunak, err := isiDaftar(a.Lunak)
	if err != nil {
		return keyDescription{}, err
	}
	perangkat, err := isiDaftar(a.Perangkat)
	if err != nil {
		return keyDescription{}, err
	}
	return keyDescription{
		TingkatAttestation: int(a.TingkatAttestation),
		TingkatKeymaster:   int(a.TingkatKeymaster),
		Tantangan:          a.Tantangan,
		Perangkat:          perangkat,
		Lunak:              lunak,
	}, nil
}

// isiDaftar membaca AuthorizationList (SEQUENCE berisi field [tag] EXPLICIT) apa adanya,
// sehingga tag yang tidak dikenal tidak membuat pembacaan gagal.
func isiDaftar(seq asn1.RawValue) ([]asn1.RawValue, error) {
	if seq.Class != asn1.ClassUniversal || seq.Tag != asn1.TagSequence {
		return nil, tolak(BuktiFormat, "AuthorizationList bukan SEQUENCE")
	}
	var out []asn1.RawValue
	sisa := seq.Bytes
	for len(sisa) > 0 {
		var v asn1.RawValue
		var err error
		sisa, err = asn1.Unmarshal(sisa, &v)
		if err != nil {
			return nil, tolak(BuktiFormat, "AuthorizationList: %v", err)
		}
		out = append(out, v)
	}
	return out, nil
}

func cariTag(daftar []asn1.RawValue, tag int) ([]byte, bool) {
	for _, v := range daftar {
		if v.Class == asn1.ClassContextSpecific && v.Tag == tag {
			return v.Bytes, true
		}
	}
	return nil, false
}

type rootOfTrust struct {
	KunciBoot  []byte
	Terkunci   bool
	StatusBoot asn1.Enumerated
}

// periksaBoot: rootOfTrust wajib dari daftar perangkat keras, bootloader terkunci, dan
// status boot Verified (sistem bawaan pabrik). Bootloader terbuka adalah jalan masuk root.
func periksaBoot(perangkat []asn1.RawValue) error {
	isi, ada := cariTag(perangkat, tagRootOfTrust)
	if !ada {
		return tolak(BuktiBoot, "rootOfTrust tidak ada di daftar perangkat keras")
	}
	var r rootOfTrust
	if _, err := asn1.Unmarshal(isi, &r); err != nil {
		return tolak(BuktiFormat, "rootOfTrust: %v", err)
	}
	if !r.Terkunci || r.StatusBoot != statusBootTerverifikasi {
		return tolak(BuktiBoot, "terkunci=%v status boot=%d", r.Terkunci, r.StatusBoot)
	}
	return nil
}

type paketAttestation struct {
	Nama  []byte
	Versi int64
}

type idAplikasiAttestation struct {
	Paket []paketAttestation `asn1:"set"`
	Sidik [][]byte           `asn1:"set"`
}

// periksaAplikasi: attestationApplicationId (OCTET STRING berisi DER) memuat tepat satu
// paket = PaketAPK dan setiap sidik penanda tangan termasuk aturan. Keystore menuliskannya
// dari PackageManager, jadi APK tiruan atau yang ditandatangani ulang tidak lolos.
func periksaAplikasi(kd keyDescription, aturan AturanBukti) error {
	isi, ada := cariTag(kd.Lunak, tagAttestationAppID)
	if !ada {
		isi, ada = cariTag(kd.Perangkat, tagAttestationAppID)
	}
	if !ada {
		return tolak(BuktiAplikasi, "attestationApplicationId tidak ada")
	}
	var oktet []byte
	if _, err := asn1.Unmarshal(isi, &oktet); err != nil {
		return tolak(BuktiFormat, "attestationApplicationId: %v", err)
	}
	var id idAplikasiAttestation
	if _, err := asn1.Unmarshal(oktet, &id); err != nil {
		return tolak(BuktiFormat, "attestationApplicationId isi: %v", err)
	}
	if len(id.Paket) != 1 || string(id.Paket[0].Nama) != PaketAPK {
		nama := make([]string, len(id.Paket))
		for i, p := range id.Paket {
			nama[i] = string(p.Nama)
		}
		return tolak(BuktiAplikasi, "paket %v", nama)
	}
	if len(id.Sidik) == 0 {
		return tolak(BuktiAplikasi, "tanpa sidik penanda tangan")
	}
	for _, s := range id.Sidik {
		h := hex.EncodeToString(s)
		diterima := false
		for _, a := range aturan.Sidik {
			if subtle.ConstantTimeCompare([]byte(h), []byte(strings.ToLower(a))) == 1 {
				diterima = true
				break
			}
		}
		if !diterima {
			return tolak(BuktiAplikasi, "sidik %s", h)
		}
	}
	return nil
}

var (
	akarSekali  sync.Once
	akarKunci   [][]byte
	akarGalat   error
	cabutSekali sync.Once
	cabutPeta   map[string]struct{}
	cabutGalat  error
)

func kunciAkar() ([][]byte, error) {
	akarSekali.Do(func() {
		var daftar []string
		if err := json.Unmarshal(akarGoogleJSON, &daftar); err != nil {
			akarGalat = fmt.Errorf("baca akar: %w", err)
			return
		}
		for _, p := range daftar {
			blok, _ := pem.Decode([]byte(p))
			if blok == nil {
				akarGalat = fmt.Errorf("akar bukan PEM")
				return
			}
			c, err := x509.ParseCertificate(blok.Bytes)
			if err != nil {
				// Akar dengan algoritme yang belum dikenal Go (mis. PQC) dilewati; rantai
				// yang berujung di sana tetap ditolak.
				continue
			}
			akarKunci = append(akarKunci, c.RawSubjectPublicKeyInfo)
		}
		if len(akarKunci) == 0 {
			akarGalat = fmt.Errorf("tidak ada akar yang terbaca")
		}
	})
	return akarKunci, akarGalat
}

func daftarCabut() (map[string]struct{}, error) {
	cabutSekali.Do(func() {
		var isi struct {
			Entries map[string]json.RawMessage `json:"entries"`
		}
		if err := json.Unmarshal(cabutGoogleJSON, &isi); err != nil {
			cabutGalat = fmt.Errorf("baca daftar cabut: %w", err)
			return
		}
		cabutPeta = make(map[string]struct{}, len(isi.Entries))
		for seri := range isi.Entries {
			cabutPeta[strings.TrimLeft(strings.ToLower(seri), "0")] = struct{}{}
		}
	})
	return cabutPeta, cabutGalat
}
