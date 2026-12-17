// Command demo-lengkap menjalankan CBT dengan database dan berkas sintetis terpisah.
package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"cbt-go/internal/auth"
	"cbt-go/internal/db"
	"cbt-go/internal/penilaian"

	"github.com/go-sql-driver/mysql"
)

const alamat = "127.0.0.1:18090"

type soal struct {
	tipe, teks  string
	opsi, kunci any
	bobot       int
}

type ujianDemo struct {
	judul, jenis, token string
	mapel               int
	mulai, selesai      int
	historis, koreksi   bool
}

func main() {
	ctx := context.Background()
	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	if len(os.Args) != 2 {
		return fmt.Errorf("pemakaian: demo-lengkap DIREKTORI_KOSONG")
	}
	dir, err := filepath.Abs(os.Args[1])
	if err != nil {
		return err
	}
	bukti := filepath.Join(dir, "akses-demo.json")
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		return fmt.Errorf("direktori demo harus tersedia dan kosong")
	}
	dsn := os.Getenv("TEST_DATABASE_DSN")
	cfg, err := mysql.ParseDSN(dsn)
	if dsn == "" || err != nil {
		return fmt.Errorf("TEST_DATABASE_DSN wajib berasal dari pengaturan tes lokal")
	}
	h, _, err := net.SplitHostPort(cfg.Addr)
	if err != nil || cfg.Net != "tcp" || (h != "127.0.0.1" && h != "localhost" && h != "::1") {
		return fmt.Errorf("demo hanya memakai MySQL lokal")
	}
	var acak [8]byte
	if _, err := rand.Read(acak[:]); err != nil {
		return err
	}
	nama := "cbt_test_demo_" + hex.EncodeToString(acak[:])
	cfg.DBName = ""
	cfg.ParseTime = true
	if cfg.Params == nil {
		cfg.Params = map[string]string{}
	}
	cfg.Params["time_zone"] = "'+07:00'"
	cfg.Loc, err = time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return err
	}
	admin, err := db.Open(ctx, cfg.FormatDSN())
	if err != nil {
		return err
	}
	_, err = admin.ExecContext(ctx, "CREATE DATABASE `"+nama+"` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci")
	admin.Close()
	if err != nil {
		return err
	}
	cfg.DBName = nama
	conn, err := db.Open(ctx, cfg.FormatDSN())
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := db.Migrate(ctx, conn); err != nil {
		return err
	}
	var sandiAcak [10]byte
	if _, err := rand.Read(sandiAcak[:]); err != nil {
		return err
	}
	sandi := "Lab-" + hex.EncodeToString(sandiAcak[:])
	hash, err := auth.Hash(sandi)
	if err != nil {
		return err
	}
	unggahan, arsip := filepath.Join(dir, "unggahan"), filepath.Join(dir, "arsip")
	for _, folder := range []string{unggahan, arsip} {
		if err := os.Mkdir(folder, 0700); err != nil {
			return err
		}
	}
	latar, gambar, logo, err := buatMediaDemo(ctx, unggahan)
	if err != nil {
		return err
	}
	if err := db.DalamTx(ctx, conn, func(tx *sql.Tx) error {
		return isiDemo(ctx, tx, hash, latar, gambar, logo)
	}); err != nil {
		return err
	}
	if err := buatArsipDemo(cfg, arsip, unggahan); err != nil {
		return err
	}
	if err := tulisContoh(dir); err != nil {
		return err
	}
	akses, err := json.MarshalIndent(map[string]string{
		"url": "http://" + alamat, "db_sintetis": nama, "sandi_staf_demo": sandi,
		"admin": "lab-admin", "guru": "lab-guru", "guru_terbatas": "lab-guru-ipa",
		"nis_siswa": "LAB-08-001", "pin_siswa": "741082", "token_ujian": "LABVIII",
		"nis_terkunci": "LAB-08-002", "nis_susulan": "LAB-08-004",
		"nis_hasil": "LAB-07-004", "pin_hasil": "742073",
	}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(bukti, append(akses, '\n'), 0600); err != nil {
		return err
	}
	fmt.Println("Data demo siap:", bukti)
	server := exec.Command("./bin/cbt-go")
	for _, env := range os.Environ() {
		key, _, _ := strings.Cut(env, "=")
		switch key {
		case "TEST_DATABASE_DSN", "DATABASE_DSN", "ADDR", "UPLOAD_DIR", "APP_ENV", "CBT_BACKUP_MANUAL", "CBT_BACKUP_UNDUH_DIR", "COOKIE_SECURE", "AUTO_MIGRATE", "BUKTI_APLIKASI":
		default:
			server.Env = append(server.Env, env)
		}
	}
	server.Env = append(server.Env, "DATABASE_DSN="+cfg.FormatDSN(), "ADDR="+alamat, "UPLOAD_DIR="+unggahan,
		"APP_ENV=produksi", "CBT_BACKUP_UNDUH_DIR="+arsip, "COOKIE_SECURE=false", "AUTO_MIGRATE=false", "BUKTI_APLIKASI=ua")
	server.Stdout, server.Stderr = os.Stdout, os.Stderr
	return server.Run()
}

type penulis struct {
	ctx context.Context
	tx  *sql.Tx
	err error
}

func (p *penulis) exec(q string, args ...any) int64 {
	if p.err != nil {
		return 0
	}
	r, err := p.tx.ExecContext(p.ctx, q, args...)
	if err != nil {
		p.err = fmt.Errorf("isi fixture: %w", err)
		return 0
	}
	id, err := r.LastInsertId()
	if err != nil {
		p.err = fmt.Errorf("baca ID fixture: %w", err)
	}
	return id
}

func isiDemo(ctx context.Context, tx *sql.Tx, hash, latar, gambar, logo string) error {
	p := &penulis{ctx: ctx, tx: tx}
	admin := p.exec("INSERT INTO pengguna(username,password_hash,nama,peran) VALUES (?,?,'Administrator Lab','admin')", "lab-admin", hash)
	guru := p.exec("INSERT INTO pengguna(username,password_hash,nama,peran,nip) VALUES (?,?,'Nara Demo','guru','198504152019010001')", "lab-guru", hash)
	guruIPA := p.exec("INSERT INTO pengguna(username,password_hash,nama,peran,nip) VALUES (?,?,'Dian Demo','guru','198902082021020002')", "lab-guru-ipa", hash)
	kelas := [4]int64{}
	for i, data := range []struct {
		nama    string
		tingkat int
	}{{"VII-A Lab", 7}, {"VIII-A Lab", 8}, {"VIII-B Lab", 8}, {"IX-A Lab", 9}} {
		kelas[i] = p.exec("INSERT INTO kelas(nama,tingkat) VALUES (?,?)", data.nama, data.tingkat)
	}
	var siswa [4][16]int64
	for k, rombel := range kelas {
		for i := range siswa[k] {
			kode := []string{"07", "08", "8B", "09"}[k]
			aktif, lulus := i != 15, k == 3 && i == 15
			siswa[k][i] = p.exec("INSERT INTO siswa(nis,nama,kelas_id,aktif,lulus_pada) VALUES (?,?,?,?,IF(?,NOW(),NULL))",
				fmt.Sprintf("LAB-%s-%03d", kode, i+1), fmt.Sprintf("%s %s Demo", namaSiswa[i], kode), rombel, aktif, lulus)
		}
	}
	var mapel [3]int64
	for i, nama := range []string{"Matematika", "Ilmu Pengetahuan Alam", "Bahasa Arab"} {
		mapel[i] = p.exec("INSERT INTO mapel(kode,nama,kkm) VALUES (?,?,?)", []string{"MAT", "IPA", "ARB"}[i], nama, 75+i*3)
		p.exec("INSERT INTO guru_mapel(pengguna_id,mapel_id) VALUES (?,?)", guru, mapel[i])
		for tingkat := 7; tingkat <= 9; tingkat++ {
			p.exec("INSERT INTO pin_mapel(mapel_id,tingkat,pin) VALUES (?,?,?)", mapel[i], tingkat, fmt.Sprintf("74%d%02d%d", i+1, tingkat, i+2))
		}
	}
	p.exec("INSERT INTO guru_mapel(pengguna_id,mapel_id) VALUES (?,?)", guruIPA, mapel[1])
	p.exec("INSERT INTO guru_mapel_kelas(pengguna_id,mapel_id,kelas_id) VALUES (?,?,?)", guruIPA, mapel[1], kelas[0])
	tahun := p.exec("INSERT INTO tahun_ajaran(nama,semester,aktif) VALUES ('2026/2027','ganjil',TRUE)")
	p.exec("INSERT INTO tahun_ajaran(nama,semester) VALUES ('2025/2026','genap'),('2026/2027','genap'),('2027/2028','ganjil')")
	for _, data := range [][2]string{{"nama_sekolah", "MTs Cakrawala Lab Demo"}, {"kop_laporan", "MTs Cakrawala Lab Demo\nLaboratorium pembelajaran sintetis"}, {"latar_sekolah", latar}, {"logo_sekolah", logo}} {
		p.exec("INSERT INTO pengaturan(kunci,nilai) VALUES (?,?) ON DUPLICATE KEY UPDATE nilai=VALUES(nilai)", data[0], data[1])
	}
	ujian := []ujianDemo{
		{"Matematika VIII · Ujian aktif", "UH", "LABVIII", 0, -120, 4 * 24 * 60, false, false},
		{"IPA VII · Hasil dan analisis butir", "PTS", "", 1, -3 * 24 * 60, -3*24*60 + 90, true, true},
		{"Matematika VIII · Antrean koreksi esai", "PAS", "", 0, -2 * 24 * 60, -2*24*60 + 90, true, false},
		{"Bahasa Arab VIII · Jadwal mendatang", "KUIS", "", 2, 24 * 60, 24*60 + 90, false, false},
		{"Matematika VIII · Ujian susulan", "PAT", "", 0, -24 * 60, -24*60 + 90, false, false},
		{"IPA IX · Rekap akhir tahun", "PAT", "", 1, -8 * 24 * 60, -8*24*60 + 90, true, true},
		{"IPA VIII-B · Ujian kelas lain", "UH", "", 1, -90, 3 * 24 * 60, false, false},
		{"Bahasa Arab VIII · Riwayat hasil", "PTS", "", 2, -4 * 24 * 60, -4*24*60 + 90, true, true},
		{"Bahasa Arab VIII · Soal RTL aktif", "UH", "", 2, -60, 3 * 24 * 60, false, false},
	}
	for i, u := range ujian {
		k := []int{1, 0, 1, 1, 1, 3, 2, 1, 1}[i]
		uid := p.exec(`INSERT INTO ujian(judul,jenis,mapel_id,guru_id,tahun_ajaran_id,durasi_menit,mulai,selesai,token_ujian)
			VALUES (?,?,?,?,?,90,NOW()+INTERVAL ? MINUTE,NOW()+INTERVAL ? MINUTE,NULLIF(?,''))`, u.judul, u.jenis, mapel[u.mapel], guru, tahun, u.mulai, u.selesai, u.token)
		p.exec("INSERT INTO ujian_kelas(ujian_id,kelas_id) VALUES (?,?)", uid, kelas[k])
		butir := buatSoal(u.mapel)
		var ids []int64
		for j, s := range butir {
			arah, media := "ltr", ""
			if u.mapel == 2 && j < 12 {
				arah = "rtl"
			}
			if j == 1 {
				media = gambar
			}
			ids = append(ids, p.exec(`INSERT INTO soal(ujian_id,urutan,tipe,pertanyaan,arah_teks,gambar,opsi,kunci,bobot)
				VALUES (?,?,?,?,?,NULLIF(?,''),?,?,?)`, uid, j+1, s.tipe, s.teks, arah, media, keJSON(s.opsi), keJSON(s.kunci), s.bobot))
		}
		if i == 0 {
			p.exec("INSERT INTO pengumuman(ujian_id,pesan,dibuat_oleh) VALUES (?,?,?)", uid, "Selamat mengerjakan. Baca setiap soal sebelum memilih jawaban.", guru)
			isiMonitor(p, uid, siswa[k], guru, admin)
		}
		if i == 4 {
			p.exec(`INSERT INTO sesi_ujian(ujian_id,siswa_id,status,seed_acak,susulan_mulai,susulan_selesai,susulan_catatan,susulan_oleh)
				VALUES (?,?,'belum_mulai',49,NOW()-INTERVAL 30 MINUTE,NOW()+INTERVAL 3 DAY,'Sesi pengganti untuk peserta demo',?)`, uid, siswa[k][3], guru)
		}
		if u.historis {
			for j := 0; j < 12; j++ {
				sid := p.exec(`INSERT INTO sesi_ujian(ujian_id,siswa_id,status,seed_acak,mulai_pada,selesai_pada,batas_waktu,cara_selesai,device_type)
					SELECT id,?,'selesai',?,mulai,selesai-INTERVAL 5 MINUTE,selesai,'siswa',IF(MOD(?,2)=0,'laptop','hp') FROM ujian WHERE id=?`, siswa[k][j], 80+j, j, uid)
				for n, s := range butir {
					jawab := jawabanDemo(s, j, n)
					if jawab != nil {
						p.exec("INSERT INTO jawaban(sesi_id,soal_id,isi,versi) VALUES (?,?,?,1)", sid, ids[n], keJSON(jawab))
					}
					if u.koreksi && (s.tipe == "essay_kertas" || s.tipe == "essay_ketik") {
						p.exec("INSERT INTO nilai_essay(sesi_id,soal_id,skor,dinilai_oleh) VALUES (?,?,?,?)", sid, ids[n], 1+(j%4), guru)
					}
				}
				if j%4 == 0 {
					p.exec("INSERT INTO pelanggaran(sesi_id,jenis,device_type) VALUES (?,'blur','laptop')", sid)
				}
				if p.err != nil {
					return p.err
				}
				if err := penilaian.HitungSesi(ctx, tx, uint64(sid)); err != nil {
					return err
				}
			}
		}
	}
	for i, m := range mapel {
		for j, s := range buatSoal(i) {
			owner, arah, media := guru, "ltr", ""
			if i == 1 && j%2 == 0 {
				owner = guruIPA
			}
			if i == 2 && j < 12 {
				arah = "rtl"
			}
			if j == 1 {
				media = gambar
			}
			id := p.exec(`INSERT INTO bank_soal(pemilik_id,mapel_id,tingkat,tipe,pertanyaan,arah_teks,gambar,opsi,kunci,bobot,level_kognitif,pembahasan,sumber)
				VALUES (?,?,?,?,?,?,NULLIF(?,''),?,?,?,?,?,?)`, owner, m, 7+j%3, s.tipe, s.teks, arah, media, keJSON(s.opsi), keJSON(s.kunci), s.bobot,
				fmt.Sprintf("C%d", 1+j%6), "Tinjau langkah penyelesaian dan diskusikan alasan jawabannya.", "Modul Lab Demo")
			p.exec("INSERT INTO bank_soal_tag(bank_soal_id,tag) VALUES (?,?),(?,?)", id, "latihan", id, []string{"numerasi", "sains", "bahasa"}[i])
		}
	}
	p.exec("INSERT INTO pengumuman(ujian_id,pesan,dibuat_oleh) VALUES (NULL,?,?)", "Laboratorium demo siap digunakan.", admin)
	p.exec("INSERT INTO log_aktivitas(pengguna_id,aksi,objek,detail) VALUES (?,'siswa.impor','siswa',JSON_OBJECT('jumlah',64,'format','csv'))", admin)
	p.exec("INSERT INTO log_aktivitas(pengguna_id,aksi,objek,detail) VALUES (?,'ujian.buat','ujian',JSON_OBJECT('judul','Latihan sintetis'))", guru)
	return p.err
}

var namaSiswa = []string{"Alya", "Bayu", "Citra", "Damar", "Elsa", "Faris", "Gita", "Hana", "Irfan", "Jihan", "Kirana", "Laras", "Miko", "Nabila", "Oki", "Putri"}

func isiMonitor(p *penulis, ujian int64, siswa [16]int64, guru, admin int64) {
	for i, status := range []string{"keluar_paksa", "sedang_ujian", "sedang_ujian"} {
		sid := p.exec(`INSERT INTO sesi_ujian(ujian_id,siswa_id,status,device_token,device_type,seed_acak,mulai_pada,batas_waktu,terakhir_aktif,pindah_perangkat,putus_jumlah,putus_terlama_detik)
			VALUES (?,?,?,REPEAT('a',64),IF(MOD(?,2)=0,'laptop','hp'),?,NOW()-INTERVAL 8 MINUTE,NOW()+INTERVAL 3 DAY,
			NOW()-INTERVAL 3 MINUTE,1,2,93)`, ujian, siswa[[]int{1, 2, 4}[i]], status, i, 41+i)
		for _, jenis := range []string{"pindah_tab", "blur", "keluar_fullscreen"}[:3-i] {
			p.exec("INSERT INTO pelanggaran(sesi_id,jenis,device_type) VALUES (?,?,'laptop')", sid, jenis)
		}
		if i == 1 {
			p.exec("INSERT INTO buka_kunci(sesi_id,oleh,alasan) VALUES (?,?,?)", sid, admin, "Verifikasi perangkat peserta demo")
		}
	}
}

func keJSON(v any) any {
	if v == nil {
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func pg(teks, benar string) soal {
	return soal{"pg", teks, []map[string]string{{"id": "A", "teks": benar}, {"id": "B", "teks": "Pilihan kedua"}, {"id": "C", "teks": "Pilihan ketiga"}, {"id": "D", "teks": "Pilihan keempat"}, {"id": "E", "teks": "Pilihan kelima"}}, "A", 2}
}

func buatSoal(mapel int) []soal {
	var hasil []soal
	contoh := [][][2]string{
		{{"Berapakah hasil 12 × 3?", "36"}, {"Berapa sisi yang dimiliki segitiga?", "3"}, {"Apa nama bangun dengan empat sisi sama panjang dan empat sudut siku-siku?", "Persegi"}, {"Berapa persen yang setara dengan 1/2?", "50%"}},
		{{"Bagian tumbuhan mana yang paling banyak berperan dalam fotosintesis?", "Daun"}, {"Perubahan wujud dari cair menjadi gas disebut apa?", "Penguapan"}, {"Planet apa yang paling dekat dengan Matahari?", "Merkurius"}, {"Organ apa yang memompa darah?", "Jantung"}},
		{{"مَا مَعْنَى كِتَابٌ؟", "Buku"}, {"مَا مَعْنَى مَدْرَسَةٌ؟", "Sekolah"}, {"مَا مَعْنَى قَلَمٌ؟", "Pena"}, {"مَا مَعْنَى بَيْتٌ؟", "Rumah"}},
	}
	for _, q := range contoh[mapel] {
		hasil = append(hasil, pg(q[0], q[1]))
	}
	for i := 0; i < 8; i++ {
		switch mapel {
		case 0:
			hasil = append(hasil, pg(fmt.Sprintf("Berapa hasil %d + %d?", i+6, i+2), fmt.Sprint(2*i+8)))
		case 1:
			hasil = append(hasil, pg([]string{"Alat apa yang mengukur suhu?", "Apa nama proses terbentuknya embun?", "Apa satuan baku waktu dalam SI?", "Gas apa yang dibutuhkan manusia untuk bernapas?", "Apa contoh sumber cahaya alami?", "Apa nama gaya yang menarik benda ke Bumi?", "Bagian tubuh mana yang dipakai untuk mendengar?", "Benda mana yang dapat menghantarkan listrik?"}[i], []string{"Termometer", "Pengembunan", "Sekon", "Oksigen", "Matahari", "Gravitasi", "Telinga", "Tembaga"}[i]))
		case 2:
			hasil = append(hasil, pg("مَا مَعْنَى "+[]string{"مَاءٌ", "شَمْسٌ", "قَمَرٌ", "بَابٌ", "كُرْسِيٌّ", "أُسْتَاذٌ", "طَالِبٌ", "صَدِيقٌ"}[i]+"؟", []string{"Air", "Matahari", "Bulan", "Pintu", "Kursi", "Guru", "Siswa", "Teman"}[i]))
		}
	}
	hasil = append(hasil, soal{"benar_salah", "Sepuluh lebih besar daripada lima.", nil, "benar", 2},
		soal{"benar_salah", "Bilangan tiga adalah bilangan genap.", nil, "salah", 2},
		soal{"menjodohkan", "Pasangkan satuan dengan besaran yang sesuai.", map[string]any{
			"kiri":  []map[string]string{{"id": "k1", "teks": "Panjang"}, {"id": "k2", "teks": "Waktu"}},
			"kanan": []map[string]string{{"id": "n1", "teks": "Meter"}, {"id": "n2", "teks": "Sekon"}, {"id": "n3", "teks": "Kilogram"}}}, map[string]string{"k1": "n1", "k2": "n2"}, 3},
		soal{"essay_kertas", "Tuliskan satu contoh penerapan materi ini dalam kehidupan sehari-hari.", nil, nil, 4},
		soal{"essay_ketik", "Jelaskan alasan jawaban Anda pada salah satu soal di atas.", nil, nil, 4})
	return hasil
}

func jawabanDemo(s soal, j, n int) any {
	switch s.tipe {
	case "pg":
		if (j+n)%7 > j%4 {
			return s.kunci
		}
		return "B"
	case "benar_salah":
		if (j+n)%3 != 0 {
			return s.kunci
		}
		return "benar"
	case "menjodohkan":
		if j%2 == 0 {
			return s.kunci
		}
		return map[string]string{"k1": "n3", "k2": "n2"}
	case "essay_ketik":
		return "Saya memilih jawaban tersebut karena sesuai dengan definisi dan hasil pengamatan pada soal."
	default:
		return nil
	}
}

var namaSchema = regexp.MustCompile(`^cbt_test_demo_[0-9a-f]{16}$`)
