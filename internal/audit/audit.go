// Package audit mencatat jejak aktivitas pengguna ke tabel log_aktivitas.
package audit

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Eksekutor dipenuhi *sql.DB dan *sql.Tx, agar log ditulis di transaksi yang sama dengan perubahan datanya.
type Eksekutor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// Aksi adalah nama kejadian terstandar pada log aktivitas.
type Aksi string

const (
	AksiSoalBuat           Aksi = "soal.buat"
	AksiSoalUbah           Aksi = "soal.ubah"
	AksiSoalHapus          Aksi = "soal.hapus"
	AksiSoalAturUrutan     Aksi = "soal.atur_urutan"
	AksiSoalSalin          Aksi = "soal.salin"       // BS-06a: satu baris per salin, objek ujian tujuan, detail {asal_id, jumlah}
	AksiBankSoalBuat       Aksi = "bank_soal.buat"   // BS-11: objek bank_soal, detail {mapel_id, tipe}; tanpa isi soal
	AksiBankSoalUbah       Aksi = "bank_soal.ubah"   // BS-11: detail {mapel_id, tipe}
	AksiBankSoalHapus      Aksi = "bank_soal.hapus"  // BS-11: detail {mapel_id, tipe}
	AksiBankSoalAmbil      Aksi = "bank_soal.ambil"  // BS-12: objek ujian tujuan, detail {jumlah}; tanpa isi soal
	AksiBankSoalSimpan     Aksi = "bank_soal.simpan" // BS-12: objek ujian asal, detail {jumlah}
	AksiBankSoalMassal     Aksi = "bank_soal.massal" // BS-13: detail {aksi: ubah|hapus, jumlah}
	AksiBankSoalImpor      Aksi = "bank_soal.impor"  // BS-14: detail {jumlah, format}
	AksiSesiBukaKunci      Aksi = "sesi.buka_kunci"
	AksiNilaiEssay         Aksi = "nilai.essay"          // NL-04: satu baris per simpan, objek ujian, detail {jumlah, dikosongkan, sesi}; tanpa NIS/nama
	AksiSesiTambahWaktu    Aksi = "sesi.tambah_waktu"    // SE-10: satu baris per panggilan, objek ujian, detail {sesi_id (0 = semua), menit, jumlah}
	AksiSesiSusulan        Aksi = "sesi.susulan"         // UJ-05: objek ujian, detail {jumlah, mulai, selesai}; tanpa NIS/nama
	AksiSesiSusulanBatal   Aksi = "sesi.susulan_batal"   // UJ-05: objek ujian, detail {siswa_id}
	AksiSesiReset          Aksi = "sesi.reset"           // UJ-09: objek ujian, detail {siswa_id (0 = semua), jumlah}
	AksiPengumumanTarik    Aksi = "pengumuman.tarik"     // G-137: objek ujian (kosong = semua), detail {pengumuman_id}; isi pesan tidak dicatat
	AksiPengumumanKirim    Aksi = "pengumuman.kirim"     // objek ujian (kosong = semua), detail {pengumuman_id, panjang}; isi pesan tidak dicatat
	AksiSesiPaksaSelesai   Aksi = "sesi.paksa_selesai"   // SE-10: objek sesi, detail {ujian_id, status_asal}
	AksiSesiKeluarAplikasi Aksi = "sesi.keluar_aplikasi" // EB-02: siswa keluar APK dengan PIN pengawas; objek sesi, detail {ujian_id}; sesi jadi keluar_paksa; tanpa PIN
	AksiSiswaResetPIN      Aksi = "siswa.reset_pin"
	AksiGuruBuat           Aksi = "guru.buat"        // MS-06: objek pengguna, detail {username, nama}; tanpa sandi/hash
	AksiGuruUbah           Aksi = "guru.ubah"        // MS-06: detail {username, nama, aktif}
	AksiGuruResetSandi     Aksi = "guru.reset_sandi" // MS-06: detail {username}
	AksiAdminUbah          Aksi = "admin.ubah"
	AksiAdminBuat          Aksi = "admin.buat"        // AU-15: objek pengguna, detail {username, nama}; tanpa sandi/hash
	AksiAdminAturAktif     Aksi = "admin.atur_aktif"  // AU-15: detail {username, aktif}
	AksiAdminResetSandi    Aksi = "admin.reset_sandi" // AU-15: detail {username}
	AksiGuruImpor          Aksi = "guru.impor"        // G-137: detail {jumlah, format}; tanpa sandi
	AksiGuruHapus          Aksi = "guru.hapus"        // MS-06: detail {username}
	AksiPengaturanUbah     Aksi = "pengaturan.ubah"   // MS-09: objek pengaturan, detail {nama_sekolah, panjang_kop}
	AksiPenggunaMasuk      Aksi = "pengguna.masuk"
	AksiAdminDibuat        Aksi = "admin.dibuat"
	AksiMapelBuat          Aksi = "mapel.buat"
	AksiMapelUbah          Aksi = "mapel.ubah"
	AksiMapelHapus         Aksi = "mapel.hapus"
	AksiMapelAturGuru      Aksi = "mapel.atur_guru"
	AksiMapelAturKKM       Aksi = "mapel.atur_kkm"
	AksiMapelAturBobot     Aksi = "mapel.atur_bobot" // G-143: detail {lama, baru (seratusan), soal_diselaraskan}
	AksiUjianBuat          Aksi = "ujian.buat"
	AksiUjianUbah          Aksi = "ujian.ubah"
	AksiUjianHapus         Aksi = "ujian.hapus"
	AksiUjianDuplikat      Aksi = "ujian.duplikat" // G-137: objek ujian baru, detail {asal_id, judul, soal, kelas}
	AksiUjianAturToken     Aksi = "ujian.atur_token"
	AksiUjianAturKelas     Aksi = "ujian.atur_kelas"
	AksiUjianAjukanSoal    Aksi = "ujian.ajukan_soal"   // G-144: guru mengajukan soal ke panitia
	AksiUjianTarikSoal     Aksi = "ujian.tarik_soal"    // G-144: guru menarik pengajuan
	AksiUjianLoloskanSoal  Aksi = "ujian.loloskan_soal" // G-144: panitia meloloskan dan mengunci soal
	AksiUjianRevisiSoal    Aksi = "ujian.revisi_soal"   // G-144: panitia meminta revisi, detail {catatan}
	AksiUjianAturSoal      Aksi = "ujian.atur_soal"     // G-144: tenggat dan target soal, detail {tenggat, target}
	AksiKelasBuat          Aksi = "kelas.buat"
	AksiKelasUbah          Aksi = "kelas.ubah"
	AksiKelasHapus         Aksi = "kelas.hapus"
	AksiSiswaBuat          Aksi = "siswa.buat"
	AksiSiswaUbah          Aksi = "siswa.ubah"
	AksiSiswaHapus         Aksi = "siswa.hapus"
	AksiSiswaMassal        Aksi = "siswa.massal"       // MS-04: detail {aksi, jumlah, ids}; tanpa PIN
	AksiSiswaKartuUlang    Aksi = "siswa.kartu_ulang"  // MS-05: objek kelas, detail {jumlah}; tanpa PIN/NIS
	AksiSiswaImpor         Aksi = "siswa.impor"        // MS-03a: satu baris per impor, detail {jumlah, format}; tanpa NIS/PIN per siswa
	AksiSiswaIsiNomor      Aksi = "siswa.isi_nomor"    // MS-10: satu baris per siswa yang nomornya diisi massal, detail {nomor_peserta}
	AksiTahunAjaranBuat    Aksi = "tahun_ajaran.buat"  // TA-01: objek tahun_ajaran, detail {nama, semester}
	AksiTahunAjaranUbah    Aksi = "tahun_ajaran.ubah"  // G-137: detail {nama_lama, semester_lama, nama, semester}
	AksiTahunAjaranAktif   Aksi = "tahun_ajaran.aktif" // TA-01: detail {nama, semester, sebelumnya_id (0 = tidak ada)}
	AksiTahunAjaranHapus   Aksi = "tahun_ajaran.hapus" // TA-01: detail {nama, semester}
	AksiPINMapelGanti      Aksi = "pin_mapel.ganti"    // objek mapel, detail {tingkat, sesi_dicabut}; tanpa PIN
	AksiSiswaPetaRombel    Aksi = "siswa.peta_rombel"  // TA-02: objek tahun_ajaran, detail {jumlah, pasangan}; tanpa NIS/nama
	AksiRuangBuat          Aksi = "ruang.buat"         // RU-01: objek ruang, detail {nama, jumlah_bangku}
	AksiRuangUbah          Aksi = "ruang.ubah"         // RU-01: detail {nama_lama, bangku_lama, nama, jumlah_bangku}
	AksiRuangHapus         Aksi = "ruang.hapus"        // RU-01: detail {nama, siswa_dilepas}
	AksiRuangTempatkan     Aksi = "ruang.tempatkan"    // RU-01: penempatan otomatis, detail {siswa, ruang, sejenjang, sendiri}
	AksiRuangLepas         Aksi = "ruang.lepas"        // G-137: objek siswa, detail {ruang_id, kursi}
	AksiRuangKosongkan     Aksi = "ruang.kosongkan"    // G-137: seluruh penempatan, detail {siswa}
	AksiRuangPindah        Aksi = "ruang.pindah"       // RU-01: objek siswa, detail {ruang_id, kursi, tukar_dengan}
	AksiRuangAturSisi      Aksi = "ruang.atur_sisi"    // G-151: aturan sisi semua ruang otomatis, detail {ruang}
	AksiRuangIsiKelas      Aksi = "ruang.isi_kelas"    // G-151: objek ruang, detail {kelas_id, ditempatkan, sisa}
	AksiPengawasAtur       Aksi = "pengawas.atur"      // Beranda admin: penugasan pengawas per ruang dan slot jam
)

// Kejadian masuk dan keluar (AU-14). Login gagal tidak menyimpan username/NIS/PIN yang diketik.
const (
	AksiLoginBerhasil Aksi = "login.berhasil" // objek pengguna|siswa + id, detail {peran}
	AksiLoginGagal    Aksi = "login.gagal"    // tanpa id akun; detail {peran: staf|siswa, alasan: kredensial|nonaktif}
	AksiLoginTerkunci Aksi = "login.terkunci" // dicatat sekali, pada kegagalan yang memicu penguncian AU-13
	AksiLogout        Aksi = "logout"         // objek pengguna|siswa + id
)

const (
	AksiPenggunaGantiSandi Aksi = "pengguna.ganti_sandi"
	AksiPenggunaResetSandi Aksi = "pengguna.reset_sandi"
)

// Entri berisi data satu baris log_aktivitas yang akan dicatat.
type Entri struct {
	PenggunaID int64          // 0 -> NULL
	Aksi       Aksi           // wajib, bukan string kosong
	Objek      string         // "" -> NULL
	ObjekID    int64          // 0 -> NULL
	Detail     map[string]any // nil -> NULL; kunci rahasia disaring
	IP         string
}

// ErrAksiKosong dikembalikan bila Entri.Aksi kosong.
var ErrAksiKosong = errors.New("audit: aksi kosong")

// Catat menulis satu baris log_aktivitas memakai placeholder ?.
// Waktu berasal dari DEFAULT CURRENT_TIMESTAMP DB, bukan time.Now().
func Catat(ctx context.Context, ex Eksekutor, e Entri) error {
	if strings.TrimSpace(string(e.Aksi)) == "" {
		return ErrAksiKosong
	}

	var detailJSON sql.NullString
	if e.Detail != nil {
		b, err := marshalDetailAman(e.Detail)
		if err != nil {
			return fmt.Errorf("audit: catat %s: %w", e.Aksi, err)
		}
		detailJSON = sql.NullString{String: string(b), Valid: true}
	}

	penggunaID := sql.NullInt64{Int64: e.PenggunaID, Valid: e.PenggunaID != 0}
	objek := sql.NullString{String: e.Objek, Valid: e.Objek != ""}
	objekID := sql.NullInt64{Int64: e.ObjekID, Valid: e.ObjekID != 0}

	_, err := ex.ExecContext(ctx,
		`INSERT INTO log_aktivitas (pengguna_id, aksi, objek, objek_id, detail, ip) VALUES (?, ?, ?, ?, ?, ?)`,
		penggunaID, string(e.Aksi), objek, objekID, detailJSON, e.IP,
	)
	if err != nil {
		return fmt.Errorf("audit: catat %s: %w", e.Aksi, err)
	}
	return nil
}

func marshalDetailAman(detail map[string]any) ([]byte, error) {
	raw, err := json.Marshal(detail)
	if err != nil {
		return nil, err
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()

	var decoded any
	if err := dec.Decode(&decoded); err != nil {
		return nil, err
	}

	return json.Marshal(saringNilai(decoded))
}

func saringMap(m map[string]any) map[string]any {
	salinan := make(map[string]any, len(m))
	for k, v := range m {
		if adalahKunciRahasia(k) {
			salinan[k] = "[disaring]"
			continue
		}
		salinan[k] = saringNilai(v)
	}
	return salinan
}

func saringNilai(v any) any {
	switch val := v.(type) {
	case map[string]any:
		return saringMap(val)
	case []any:
		salinan := make([]any, len(val))
		for i, item := range val {
			salinan[i] = saringNilai(item)
		}
		return salinan
	default:
		return v
	}
}

func adalahKunciRahasia(kunci string) bool {
	k := strings.ToLower(kunci)
	return strings.Contains(k, "password") ||
		strings.Contains(k, "pin") ||
		strings.Contains(k, "token")
}

// KunciRahasia melaporkan apakah nama kunci detail tergolong rahasia (password, pin, token).
// Dipakai layar log agar baris lama yang kebetulan memuat rahasia tidak ikut tampil.
func KunciRahasia(kunci string) bool { return adalahKunciRahasia(kunci) }
