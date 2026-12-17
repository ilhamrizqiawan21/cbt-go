package perangkat

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"testing"
	"time"
)

// Vektor bersama dengan BuktiAplikasiTest.kt: rumus tantangan wajib sama di APK dan server.
func TestTantanganBuktiVektorBersama(t *testing.T) {
	got := hex.EncodeToString(TantanganBukti("192.168.1.10:8080", "abc_-123"))
	const ingin = "c9316bf58bdb18f2efb2cabb164a460dc8709fcf16e62f9f1f678d0e0647675d"
	if got != ingin {
		t.Fatalf("TantanganBukti = %s", got)
	}
}

func TestAsalServer(t *testing.T) {
	kasus := []struct {
		host  string
		https bool
		want  string
	}{
		{"192.168.1.10:8080", false, "192.168.1.10:8080"},
		{"192.168.1.10", false, "192.168.1.10:80"},
		{"CBT.Sekolah", true, "cbt.sekolah:443"},
		{"[::1]:8080", false, "::1:8080"},
		{"127.0.0.1:8080", false, "127.0.0.1:8080"},
	}
	for _, tc := range kasus {
		if got := AsalServer(tc.host, tc.https); got != tc.want {
			t.Errorf("AsalServer(%q,%v) = %q, ingin %q", tc.host, tc.https, got, tc.want)
		}
	}
}

// opsiBukti menggambarkan isi leaf attestation buatan tes; nilai nol = HP sah.
type opsiBukti struct {
	tantangan         []byte
	tingkat           asn1.Enumerated
	tidakTerkunci     bool
	statusBoot        asn1.Enumerated
	rootDiLunak       bool // rootOfTrust hanya di softwareEnforced (dipalsukan perangkat lunak)
	paket             []string
	sidik             [][]byte
	tanpaEkstensi     bool
	intermediateUsang bool
}

type rantaiUji struct {
	der   [][]byte
	akar  [][]byte
	seri  []string
	waktu time.Time
}

var sidikUji = sha256.Sum256([]byte("sertifikat penanda tangan APK uji"))

func buatRantai(t *testing.T, o opsiBukti) rantaiUji {
	t.Helper()
	kini := time.Date(2026, 12, 17, 8, 0, 0, 0, time.UTC)
	kunci := func() *ecdsa.PrivateKey {
		k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	kAkar, kAntara, kLeaf := kunci(), kunci(), kunci()
	templat := func(seri int64, cn string, ca bool, awal, akhir time.Time) *x509.Certificate {
		return &x509.Certificate{
			SerialNumber:          big.NewInt(seri),
			Subject:               pkix.Name{CommonName: cn},
			NotBefore:             awal,
			NotAfter:              akhir,
			BasicConstraintsValid: true,
			IsCA:                  ca,
			KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
		}
	}
	tAkar := templat(0x1a, "Akar Uji", true, kini.AddDate(-5, 0, 0), kini.AddDate(10, 0, 0))
	akhirAntara := kini.AddDate(5, 0, 0)
	if o.intermediateUsang {
		akhirAntara = kini.AddDate(0, 0, -1)
	}
	tAntara := templat(0x2b, "Batch Uji", true, kini.AddDate(-2, 0, 0), akhirAntara)
	tLeaf := templat(0x01, "Android Keystore Key", false, time.Unix(0, 0), time.Date(2048, 1, 1, 0, 0, 0, 0, time.UTC))
	if !o.tanpaEkstensi {
		tLeaf.ExtraExtensions = []pkix.Extension{{Id: oidKeyDescription, Value: keyDescriptionUji(t, o)}}
	}
	derAkar, err := x509.CreateCertificate(rand.Reader, tAkar, tAkar, &kAkar.PublicKey, kAkar)
	if err != nil {
		t.Fatal(err)
	}
	cAkar, _ := x509.ParseCertificate(derAkar)
	derAntara, err := x509.CreateCertificate(rand.Reader, tAntara, cAkar, &kAntara.PublicKey, kAkar)
	if err != nil {
		t.Fatal(err)
	}
	cAntara, _ := x509.ParseCertificate(derAntara)
	derLeaf, err := x509.CreateCertificate(rand.Reader, tLeaf, cAntara, &kLeaf.PublicKey, kAntara)
	if err != nil {
		t.Fatal(err)
	}
	return rantaiUji{
		der:   [][]byte{derLeaf, derAntara, derAkar},
		akar:  [][]byte{cAkar.RawSubjectPublicKeyInfo},
		seri:  []string{"1", "2b", "1a"},
		waktu: kini,
	}
}

func eksplisit(t *testing.T, tag int, nilai any) asn1.RawValue {
	t.Helper()
	isi, err := asn1.Marshal(nilai)
	if err != nil {
		t.Fatal(err)
	}
	return asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: tag, IsCompound: true, Bytes: isi}
}

func urutan(t *testing.T, isi ...asn1.RawValue) asn1.RawValue {
	t.Helper()
	var b []byte
	for _, v := range isi {
		der, err := asn1.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		b = append(b, der...)
	}
	return asn1.RawValue{Class: asn1.ClassUniversal, Tag: asn1.TagSequence, IsCompound: true, Bytes: b}
}

func keyDescriptionUji(t *testing.T, o opsiBukti) []byte {
	t.Helper()
	tingkat := o.tingkat
	paket := o.paket
	if paket == nil {
		paket = []string{PaketAPK}
	}
	sidik := o.sidik
	if sidik == nil {
		sidik = [][]byte{sidikUji[:]}
	}
	id := idAplikasiAttestation{Sidik: sidik}
	for _, p := range paket {
		id.Paket = append(id.Paket, paketAttestation{Nama: []byte(p), Versi: 3})
	}
	idDER, err := asn1.Marshal(id)
	if err != nil {
		t.Fatal(err)
	}
	akarPercaya := eksplisit(t, tagRootOfTrust, rootOfTrust{
		KunciBoot:  make([]byte, 32),
		Terkunci:   !o.tidakTerkunci,
		StatusBoot: o.statusBoot,
	})
	// Tag 1 (purpose) dan 702 (origin) memastikan tag lain dilewati tanpa galat.
	lunak := []asn1.RawValue{eksplisit(t, tagAttestationAppID, idDER), eksplisit(t, 702, 0)}
	perangkat := []asn1.RawValue{eksplisit(t, 1, []int{2})}
	if o.rootDiLunak {
		lunak = append(lunak, akarPercaya)
	} else {
		perangkat = append(perangkat, akarPercaya)
	}
	kd := keyDescriptionASN{
		VersiAttestation:   200,
		TingkatAttestation: tingkat,
		VersiKeymaster:     200,
		TingkatKeymaster:   tingkat,
		Tantangan:          o.tantangan,
		UniqueID:           []byte{},
		Lunak:              urutan(t, lunak...),
		Perangkat:          urutan(t, perangkat...),
	}
	der, err := asn1.Marshal(kd)
	if err != nil {
		t.Fatal(err)
	}
	return der
}

func TestVerifikasiBukti(t *testing.T) {
	tantangan := TantanganBukti("192.168.1.10:8080", "nonce-uji")
	aturan := AturanBukti{Sidik: []string{hex.EncodeToString(sidikUji[:])}}
	sidikLain := sha256.Sum256([]byte("APK ditandatangani ulang"))
	kasus := []struct {
		nama   string
		opsi   opsiBukti
		ubah   func(*rantaiUji)
		alasan AlasanBukti // "" = lolos
	}{
		{nama: "HP sah TEE", opsi: opsiBukti{}},
		{nama: "HP sah StrongBox", opsi: opsiBukti{tingkat: 2}},
		{nama: "tantangan lain (asal server berbeda)", opsi: opsiBukti{tantangan: TantanganBukti("10.0.0.5:8080", "nonce-uji")}, alasan: BuktiTantangan},
		{nama: "attestation perangkat lunak", opsi: opsiBukti{tingkat: 0}, alasan: BuktiTingkat},
		{nama: "bootloader terbuka", opsi: opsiBukti{tidakTerkunci: true}, alasan: BuktiBoot},
		{nama: "status boot unverified", opsi: opsiBukti{statusBoot: 2}, alasan: BuktiBoot},
		{nama: "ROM kustom self-signed", opsi: opsiBukti{statusBoot: 1}, alasan: BuktiBoot},
		{nama: "rootOfTrust hanya di daftar perangkat lunak", opsi: opsiBukti{rootDiLunak: true}, alasan: BuktiBoot},
		{nama: "paket lain", opsi: opsiBukti{paket: []string{"id.cbtgo.ujian.tiruan"}}, alasan: BuktiAplikasi},
		{nama: "UID bersama dua paket", opsi: opsiBukti{paket: []string{PaketAPK, "com.contek"}}, alasan: BuktiAplikasi},
		{nama: "APK ditandatangani ulang", opsi: opsiBukti{sidik: [][]byte{sidikLain[:]}}, alasan: BuktiAplikasi},
		{nama: "sidik tambahan tidak dikenal", opsi: opsiBukti{sidik: [][]byte{sidikUji[:], sidikLain[:]}}, alasan: BuktiAplikasi},
		{nama: "tanpa ekstensi attestation", opsi: opsiBukti{tanpaEkstensi: true}, alasan: BuktiFormat},
		{nama: "intermediate kedaluwarsa", opsi: opsiBukti{intermediateUsang: true}, alasan: BuktiRantai},
		{nama: "akar bukan Google", ubah: func(r *rantaiUji) { r.akar = [][]byte{[]byte("kunci lain")} }, alasan: BuktiAkar},
		{nama: "rantai dibalik", ubah: func(r *rantaiUji) { r.der[0], r.der[1] = r.der[1], r.der[0] }, alasan: BuktiRantai},
		{nama: "leaf saja", ubah: func(r *rantaiUji) { r.der = r.der[:1] }, alasan: BuktiFormat},
		{nama: "sertifikat rusak", ubah: func(r *rantaiUji) { r.der[1] = []byte{0x30, 0x01} }, alasan: BuktiFormat},
	}
	for _, tc := range kasus {
		t.Run(tc.nama, func(t *testing.T) {
			o := tc.opsi
			if o.tantangan == nil {
				o.tantangan = tantangan
			}
			if tc.opsi.tingkat == 0 && tc.alasan != BuktiTingkat {
				o.tingkat = 1
			}
			r := buatRantai(t, o)
			if tc.ubah != nil {
				tc.ubah(&r)
			}
			err := verifikasi(r.der, tantangan, aturan, r.waktu, r.akar, map[string]struct{}{})
			periksaAlasan(t, err, tc.alasan)
		})
	}
}

func TestVerifikasiBuktiDicabut(t *testing.T) {
	tantangan := TantanganBukti("a:80", "n")
	aturan := AturanBukti{Sidik: []string{hex.EncodeToString(sidikUji[:])}}
	r := buatRantai(t, opsiBukti{tantangan: tantangan, tingkat: 1})
	for _, seri := range r.seri {
		err := verifikasi(r.der, tantangan, aturan, r.waktu, r.akar, map[string]struct{}{seri: {}})
		periksaAlasan(t, err, BuktiDicabut)
	}
}

func TestDataGoogleTerbaca(t *testing.T) {
	akar, err := kunciAkar()
	if err != nil || len(akar) < 2 {
		t.Fatalf("akar Google: %d kunci, err %v", len(akar), err)
	}
	cabut, err := daftarCabut()
	if err != nil || len(cabut) < 100 {
		t.Fatalf("daftar cabut: %d entri, err %v", len(cabut), err)
	}
	// Seri berawalan nol disimpan tanpa nol depan agar cocok dengan big.Int.Text(16).
	for seri := range cabut {
		if seri == "" || seri[0] == '0' {
			t.Fatalf("seri tidak dinormalkan: %q", seri)
		}
	}
	// Rantai sah buatan tes tetap ditolak oleh akar Google asli.
	tantangan := TantanganBukti("a:80", "n")
	r := buatRantai(t, opsiBukti{tantangan: tantangan, tingkat: 1})
	err = VerifikasiBukti(r.der, tantangan, AturanBukti{Sidik: []string{hex.EncodeToString(sidikUji[:])}}, r.waktu)
	periksaAlasan(t, err, BuktiAkar)
}

func periksaAlasan(t *testing.T, err error, ingin AlasanBukti) {
	t.Helper()
	if ingin == "" {
		if err != nil {
			t.Fatalf("ingin lolos, dapat %v", err)
		}
		return
	}
	var g *GalatBukti
	if !errors.As(err, &g) {
		t.Fatalf("ingin GalatBukti %q, dapat %v", ingin, err)
	}
	if g.Alasan != ingin {
		t.Fatalf("alasan %q, ingin %q (%v)", g.Alasan, ingin, err)
	}
}

// Rantai asli dari HP (Samsung SM-N960F, APK debug). Regresi: akar 2016 yang dikirim HP
// sudah kedaluwarsa (Mei 2026) tetapi kuncinya tetap akar Google; akar dikenali per kunci.
func TestVerifikasiBuktiHPNyata(t *testing.T) {
	isi, err := os.ReadFile("testdata/rantai-sm-n960f.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Asal, Nonce string
		Rantai      []string
	}
	if err := json.Unmarshal(isi, &f); err != nil {
		t.Fatal(err)
	}
	rantai := make([][]byte, len(f.Rantai))
	for i, s := range f.Rantai {
		if rantai[i], err = base64.StdEncoding.DecodeString(s); err != nil {
			t.Fatal(err)
		}
	}
	const sidikDebug = "51ba1ccf5ece70b6842e2c8d29708b3a710232aa3108f8763f8ccd6b999496c8"
	kini := time.Date(2026, 12, 17, 8, 0, 0, 0, time.UTC)
	tantangan := TantanganBukti(f.Asal, f.Nonce)

	periksaAlasan(t, VerifikasiBukti(rantai, tantangan, AturanBukti{Sidik: []string{sidikDebug}}, kini), "")
	// Kunci rilis saja: APK debug (tanda tangan lain) ditolak.
	periksaAlasan(t, VerifikasiBukti(rantai, tantangan, AturanBukti{Sidik: []string{SidikAPKRilis}}, kini), BuktiAplikasi)
	// Nonce lain atau server lain: tantangan tidak cocok.
	periksaAlasan(t, VerifikasiBukti(rantai, TantanganBukti("192.168.1.10:8080", f.Nonce), AturanBukti{Sidik: []string{sidikDebug}}, kini), BuktiTantangan)
	// Sertifikat batch HP berlaku sampai April 2028; sesudahnya HP ini ditolak (perilaku Google sama).
	periksaAlasan(t, VerifikasiBukti(rantai, tantangan, AturanBukti{Sidik: []string{sidikDebug}}, time.Date(2028, 5, 1, 0, 0, 0, 0, time.UTC)), BuktiRantai)
}
