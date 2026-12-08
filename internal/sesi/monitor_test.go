package sesi_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"cbt-go/internal/akses"
	"cbt-go/internal/auth"
	"cbt-go/internal/sesi"
	"cbt-go/internal/testdb"
)

func TestMonitor_Peserta(t *testing.T) {
	f := mulaiBaru(t)
	ctx := context.Background()

	k2 := mulaiExec(t, f.c, `INSERT INTO kelas(nama, tingkat) VALUES (?, ?)`, "Kelas 9B", 9)
	k3 := mulaiExec(t, f.c, `INSERT INTO kelas(nama, tingkat) VALUES (?, ?)`, "Kelas 9C", 9)
	mulaiExec(t, f.c, `INSERT INTO ujian_kelas(ujian_id, kelas_id) VALUES (?, ?)`, f.u, k2)

	// Siswa aktif di kelas 9B (tanpa sesi)
	sB := mulaiExec(t, f.c, `INSERT INTO siswa(nis, nama, kelas_id, pin_hash, aktif) VALUES (?, ?, ?, ?, TRUE)`, "9001", "Budi", k2, "h")
	// Siswa nonaktif di kelas 9B tanpa sesi -> tidak muncul
	mulaiExec(t, f.c, `INSERT INTO siswa(nis, nama, kelas_id, pin_hash, aktif) VALUES (?, ?, ?, ?, FALSE)`, "9002", "Nonaktif Tanpa Sesi", k2, "h")
	// Siswa di kelas 9C (tidak ditugaskan) tanpa sesi -> tidak muncul
	mulaiExec(t, f.c, `INSERT INTO siswa(nis, nama, kelas_id, pin_hash, aktif) VALUES (?, ?, ?, ?, TRUE)`, "9003", "Kelas Lain", k3, "h")

	// Siswa utama (f.p.SiswaID) mulai ujian, lalu pindah ke k3 dan dinonaktifkan -> tetap muncul satu kali
	info := f.mulai(t)
	mulaiExec(t, f.c, `UPDATE siswa SET kelas_id = ?, aktif = FALSE WHERE id = ?`, k3, f.p.SiswaID)

	l := sesi.BaruLayananDB(f.c, akses.Baru(f.c))
	admin := auth.Pelaku{ID: 1, Peran: auth.PeranAdmin}
	mon, err := l.Monitor(ctx, admin, f.u)
	if err != nil {
		t.Fatalf("Monitor: %v", err)
	}

	if len(mon.Baris) != 2 {
		t.Fatalf("len(Baris) = %d, harap 2; got=%+v", len(mon.Baris), mon.Baris)
	}

	// Urutan: kelas.nama, siswa.nama, siswa.id -> Kelas 9B (Budi) dulu, lalu Kelas 9C (f.p.SiswaID)
	b0, b1 := mon.Baris[0], mon.Baris[1]
	if b0.SiswaID != uint64(sB) || b0.SesiID != 0 || b0.Status != sesi.StatusBelumMulai || b0.DetikTakAktif != -1 {
		t.Fatalf("baris 0 tidak sesuai: %+v", b0)
	}
	if b1.SiswaID != f.p.SiswaID || b1.SesiID != info.SesiID {
		t.Fatalf("baris 1 tidak sesuai: %+v", b1)
	}
}

func TestMonitor_Isi(t *testing.T) {
	f := mulaiBaru(t)
	ctx := context.Background()

	// Tambah 3 soal (total 3)
	s1 := mulaiExec(t, f.c, `INSERT INTO soal(ujian_id, urutan, tipe, pertanyaan, opsi, kunci, bobot) VALUES (?, 1, 'pg', 'Q1', '[{"id":"A","teks":"A"},{"id":"B","teks":"B"},{"id":"C","teks":"C"},{"id":"D","teks":"D"}]', '"A"', 2)`, f.u)
	s2 := mulaiExec(t, f.c, `INSERT INTO soal(ujian_id, urutan, tipe, pertanyaan, opsi, kunci, bobot) VALUES (?, 2, 'pg', 'Q2', '[{"id":"A","teks":"A"},{"id":"B","teks":"B"},{"id":"C","teks":"C"},{"id":"D","teks":"D"}]', '"A"', 2)`, f.u)
	s3 := mulaiExec(t, f.c, `INSERT INTO soal(ujian_id, urutan, tipe, pertanyaan, opsi, kunci, bobot) VALUES (?, 3, 'pg', 'Q3', '[{"id":"A","teks":"A"},{"id":"B","teks":"B"},{"id":"C","teks":"C"},{"id":"D","teks":"D"}]', '"A"', 2)`, f.u)

	// Siswa kedua untuk menguji sesi selesai & token NULL
	sLain := mulaiExec(t, f.c, `INSERT INTO siswa(nis, nama, kelas_id, pin_hash, aktif) VALUES (?, ?, ?, ?, TRUE)`, "9010", "Selesai Siswa", f.k, "h")
	mulaiExec(t, f.c, `INSERT INTO sesi_login(token_hash, siswa_id, device_token_hash, user_agent, kedaluwarsa) VALUES ('th2', ?, 'dev2', 'Mozilla/5.0', NOW()+INTERVAL 1 HOUR)`, sLain)
	pLain := sesi.Perangkat{SiswaID: uint64(sLain), DeviceHash: "dev2", Jenis: "laptop"}

	info1 := f.mulai(t)
	info2, err := f.l.Mulai(ctx, pLain, f.u, "")
	if err != nil {
		t.Fatalf("Mulai pLain: %v", err)
	}

	// Jawab soal 1 ("A"), soal 2 (null), soal 3 ("B") -> Dijawab harus 2
	if _, err := f.l.Sinkron(ctx, f.p, info1.SesiID, []sesi.ItemJawaban{
		{SoalID: s1, Versi: 1, Isi: []byte(`"A"`)},
		{SoalID: s2, Versi: 1, Isi: []byte(`null`)},
		{SoalID: s3, Versi: 1, Isi: []byte(`"B"`)},
	}); err != nil {
		t.Fatalf("Sinkron: %v", err)
	}

	// Catat 2 pelanggaran, buka kunci, lalu catat 1 pelanggaran (jenis berbeda agar tidak terkena JedaDedup)
	if _, err := f.l.Catat(ctx, f.p, info1.SesiID, sesi.JenisPindahTab); err != nil {
		t.Fatalf("Catat 1: %v", err)
	}
	if _, err := f.l.Catat(ctx, f.p, info1.SesiID, sesi.JenisBlur); err != nil {
		t.Fatalf("Catat 2: %v", err)
	}
	// Buka kunci butuh status keluar_paksa
	mulaiExec(t, f.c, `UPDATE sesi_ujian SET status='keluar_paksa' WHERE id=?`, info1.SesiID)
	admin := auth.Pelaku{ID: 1, Peran: auth.PeranAdmin}
	l := sesi.BaruLayananDB(f.c, akses.Baru(f.c))
	if _, err := l.BukaKunci(ctx, admin, info1.SesiID, "Uji buka"); err != nil {
		t.Fatalf("BukaKunci: %v", err)
	}
	resCatat, err := f.l.Catat(ctx, f.p, info1.SesiID, sesi.JenisKeluarFullscreen)
	if err != nil {
		t.Fatalf("Catat 3: %v", err)
	}

	// Set terakhir_aktif: sesi 1 NOW()-10s (online), sesi 2 selesai
	mulaiExec(t, f.c, `UPDATE sesi_ujian SET terakhir_aktif = NOW() - INTERVAL 10 SECOND, device_type = 'hp' WHERE id = ?`, info1.SesiID)
	if _, err := f.l.Selesai(ctx, pLain, info2.SesiID); err != nil {
		t.Fatalf("Selesai pLain: %v", err)
	}
	mulaiExec(t, f.c, `UPDATE sesi_ujian SET terakhir_aktif = NOW() - INTERVAL 5 SECOND WHERE id = ?`, info2.SesiID)

	mon, err := l.Monitor(ctx, admin, f.u)
	if err != nil {
		t.Fatalf("Monitor: %v", err)
	}
	if mon.TokenUjian != "" {
		t.Fatalf("TokenUjian = %q, harap kosong", mon.TokenUjian)
	}
	if mon.JumlahSoal != 3 {
		t.Fatalf("JumlahSoal = %d, harap 3", mon.JumlahSoal)
	}
	var selesaiUjian time.Time
	if err := f.c.QueryRow(`SELECT selesai FROM ujian WHERE id = ?`, f.u).Scan(&selesaiUjian); err != nil {
		t.Fatalf("baca selesai ujian: %v", err)
	}
	if !mon.Selesai.Equal(selesaiUjian) {
		t.Fatalf("mon.Selesai = %v, harap %v", mon.Selesai, selesaiUjian)
	}

	var b1, b2 sesi.BarisMonitor
	for _, b := range mon.Baris {
		if b.SesiID == info1.SesiID {
			b1 = b
		} else if b.SesiID == info2.SesiID {
			b2 = b
		}
	}
	if b1.Dijawab != 2 {
		t.Fatalf("b1.Dijawab = %d, harap 2", b1.Dijawab)
	}
	if b1.Pelanggaran != resCatat.Info.Pelanggaran || b1.Pelanggaran != 1 {
		t.Fatalf("b1.Pelanggaran = %d, Info = %d, harap 1", b1.Pelanggaran, resCatat.Info.Pelanggaran)
	}
	if !b1.Online || b1.Perangkat != "hp" {
		t.Fatalf("b1 Online=%v Perangkat=%q, harap true hp", b1.Online, b1.Perangkat)
	}
	if b2.Online || b2.SisaDetik != 0 || b2.Perangkat != "laptop" {
		t.Fatalf("b2 selesai tidak sesuai: %+v", b2)
	}

	// terakhir_aktif NOW()-40s -> Online true (ambang 3*JedaDetak = 45 detik)
	mulaiExec(t, f.c, `UPDATE sesi_ujian SET terakhir_aktif = NOW() - INTERVAL 40 SECOND WHERE id = ?`, info1.SesiID)
	mon2, err := l.Monitor(ctx, admin, f.u)
	if err != nil {
		t.Fatalf("Monitor 2: %v", err)
	}
	for _, b := range mon2.Baris {
		if b.SesiID == info1.SesiID && !b.Online {
			t.Fatalf("Online seharusnya true untuk NOW()-40s (ambang 45s)")
		}
	}

	// terakhir_aktif NOW()-50s -> Online false
	mulaiExec(t, f.c, `UPDATE sesi_ujian SET terakhir_aktif = NOW() - INTERVAL 50 SECOND WHERE id = ?`, info1.SesiID)
	mon3, err := l.Monitor(ctx, admin, f.u)
	if err != nil {
		t.Fatalf("Monitor 3: %v", err)
	}
	for _, b := range mon3.Baris {
		if b.SesiID == info1.SesiID && b.Online {
			t.Fatalf("Online seharusnya false untuk NOW()-50s")
		}
	}
}

func TestMonitor_Akses(t *testing.T) {
	f := mulaiBaru(t)
	ctx := context.Background()

	l := sesi.BaruLayananDB(f.c, akses.Baru(f.c))
	mulaiExec(t, f.c, `INSERT IGNORE INTO guru_mapel(pengguna_id, mapel_id) SELECT guru_id, mapel_id FROM ujian WHERE id = ?`, f.u)
	// f.g adalah guru pengampu mapel ujian f.u
	guruPengampu := auth.Pelaku{ID: f.g, Peran: auth.PeranGuru}
	if _, err := l.Monitor(ctx, guruPengampu, f.u); err != nil {
		t.Fatalf("guru pengampu gagal: %v", err)
	}

	guruLainID := mulaiExec(t, f.c, `INSERT INTO pengguna(username, nama, peran, password_hash, aktif) VALUES ('gurulain_mon', 'Guru Lain', 'guru', 'x', TRUE)`)
	guruLain := auth.Pelaku{ID: uint64(guruLainID), Peran: auth.PeranGuru}
	if _, err := l.Monitor(ctx, guruLain, f.u); !errors.Is(err, akses.ErrTidakBerwenang) {
		t.Fatalf("guru lain got %v, harap ErrTidakBerwenang", err)
	}

	admin := auth.Pelaku{ID: 1, Peran: auth.PeranAdmin}
	if _, err := l.Monitor(ctx, admin, f.u); err != nil {
		t.Fatalf("admin gagal: %v", err)
	}
	if _, err := l.Monitor(ctx, admin, 999999); !errors.Is(err, sesi.ErrUjianTidakAda) {
		t.Fatalf("ujian tidak ada got %v, harap ErrUjianTidakAda", err)
	}
	if _, err := l.Monitor(ctx, admin, 0); !errors.Is(err, sesi.ErrInputTidakSah) {
		t.Fatalf("ujianID 0 got %v, harap ErrInputTidakSah", err)
	}
}

func TestMonitor_JumlahStatement(t *testing.T) {
	ctx := context.Background()
	admin := auth.Pelaku{ID: 1, Peran: auth.PeranAdmin}

	jalankan := func(n int) int64 {
		t.Helper()
		c, h := testdb.BaruHitung(t)
		f := mulaiBaruDari(t, c)
		if n > 1 {
			var args []any
			placeholders := ""
			for i := 2; i <= n; i++ {
				if i > 2 {
					placeholders += ","
				}
				placeholders += "(?, ?, ?, 'h', TRUE)"
				args = append(args, fmt.Sprintf("st-%04d", i), fmt.Sprintf("Siswa %04d", i), f.k)
			}
			if _, err := f.c.Exec(`INSERT INTO siswa(nis, nama, kelas_id, pin_hash, aktif) VALUES `+placeholders, args...); err != nil {
				t.Fatalf("insert %d siswa: %v", n, err)
			}
		}

		l := sesi.BaruLayananDB(f.c, akses.Baru(f.c))
		var out sesi.Monitor
		var err error
		jml := h.Ukur(func() {
			out, err = l.Monitor(ctx, admin, f.u)
		})
		if err != nil {
			t.Fatalf("Monitor(%d): %v", n, err)
		}
		if len(out.Baris) != n {
			t.Fatalf("len(Baris) = %d, harap %d", len(out.Baris), n)
		}
		return jml
	}

	k1 := jalankan(1)
	k300 := jalankan(300)

	t.Logf("Monitor statement: 1=%d, 300=%d", k1, k300)
	if k1 != k300 || k1 != sesi.KueriMonitor {
		t.Fatalf("statement 1=%d, 300=%d, harap %d", k1, k300, sesi.KueriMonitor)
	}
}

func TestMonitor_Batas(t *testing.T) {
	f := mulaiBaru(t)
	ctx := context.Background()
	admin := auth.Pelaku{ID: 1, Peran: auth.PeranAdmin}

	// Tambah MaksBarisMonitor siswa (total MaksBarisMonitor+1 termasuk fixture) lewat satu multi-INSERT
	var args []any
	placeholders := ""
	for i := 1; i <= sesi.MaksBarisMonitor; i++ {
		if i > 1 {
			placeholders += ","
		}
		placeholders += "(?, ?, ?, 'h', TRUE)"
		args = append(args, fmt.Sprintf("bt-%04d", i), fmt.Sprintf("Batas %04d", i), f.k)
	}
	if _, err := f.c.Exec(`INSERT INTO siswa(nis, nama, kelas_id, pin_hash, aktif) VALUES `+placeholders, args...); err != nil {
		t.Fatalf("insert 1000 siswa: %v", err)
	}
	l := sesi.BaruLayananDB(f.c, akses.Baru(f.c))
	if _, err := l.Monitor(ctx, admin, f.u); !errors.Is(err, sesi.ErrInputTidakSah) {
		t.Fatalf("melebihi batas got %v, harap ErrInputTidakSah", err)
	}
}

func TestMonitor_ParalelDenganTulis(t *testing.T) {
	f := mulaiBaru(t)
	ctx := context.Background()
	s1 := mulaiExec(t, f.c, `INSERT INTO soal(ujian_id, urutan, tipe, pertanyaan, opsi, kunci, bobot) VALUES (?, 1, 'pg', 'Q1', '[{"id":"A","teks":"A"},{"id":"B","teks":"B"},{"id":"C","teks":"C"},{"id":"D","teks":"D"}]', '"A"', 2)`, f.u)
	info := f.mulai(t)
	admin := auth.Pelaku{ID: 1, Peran: auth.PeranAdmin}

	l := sesi.BaruLayananDB(f.c, akses.Baru(f.c))
	var wg sync.WaitGroup
	errs := make(chan error, 64)

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 15; i++ {
			if _, err := l.Monitor(ctx, admin, f.u); err != nil {
				errs <- fmt.Errorf("monitor %d: %w", i, err)
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 1; i <= 10; i++ {
			if _, err := f.l.Sinkron(ctx, f.p, info.SesiID, []sesi.ItemJawaban{
				{SoalID: s1, Versi: uint32(i), Isi: []byte(`"A"`)},
			}); err != nil && !errors.Is(err, sesi.ErrSesiTidakAktif) {
				errs <- fmt.Errorf("sinkron %d: %w", i, err)
				return
			}
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 5; i++ {
			if _, err := f.l.Catat(ctx, f.p, info.SesiID, sesi.JenisPindahTab); err != nil && !errors.Is(err, sesi.ErrSesiTidakAktif) {
				errs <- fmt.Errorf("catat %d: %w", i, err)
				return
			}
			_, _ = l.BukaKunci(ctx, admin, info.SesiID, "paralel")
		}
	}()

	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
}

func TestMonitor_Kinerja450(t *testing.T) {
	f := mulaiBaru(t)
	ctx := context.Background()
	l := sesi.BaruLayananDB(f.c, akses.Baru(f.c))
	admin := auth.Pelaku{ID: 1, Peran: auth.PeranAdmin}

	// Tambah 449 siswa lagi (total 450) beserta sesi_ujian aktif
	var args []any
	placeholders := ""
	for i := 2; i <= 450; i++ {
		if i > 2 {
			placeholders += ","
		}
		placeholders += "(?, ?, ?, 'h', TRUE)"
		args = append(args, fmt.Sprintf("p450-%04d", i), fmt.Sprintf("Peserta %04d", i), f.k)
	}
	if _, err := f.c.Exec(`INSERT INTO siswa(nis, nama, kelas_id, pin_hash, aktif) VALUES `+placeholders, args...); err != nil {
		t.Fatalf("insert 449 siswa: %v", err)
	}
	if _, err := f.c.Exec(`INSERT INTO sesi_ujian(ujian_id, siswa_id, status, seed_acak, mulai_pada, batas_waktu, terakhir_aktif, device_type)
		SELECT ?, id, 'sedang_ujian', 1, NOW(), NOW()+INTERVAL 1 HOUR, NOW()-INTERVAL 5 SECOND, 'laptop' FROM siswa WHERE kelas_id = ?`, f.u, f.k); err != nil {
		t.Fatalf("insert 450 sesi: %v", err)
	}

	// EXPLAIN kueri baris monitor
	rows, err := f.c.QueryContext(ctx, `EXPLAIN SELECT p.id, p.nis, p.nama, k.nama, COALESCE(su.id,0) FROM (
		SELECT s.id, s.nis, s.nama, s.kelas_id FROM siswa s JOIN ujian_kelas uk ON uk.kelas_id = s.kelas_id AND uk.ujian_id = ? WHERE s.aktif = TRUE
		UNION
		SELECT s.id, s.nis, s.nama, s.kelas_id FROM siswa s JOIN sesi_ujian su0 ON su0.siswa_id = s.id AND su0.ujian_id = ?
	) p
	JOIN kelas k ON k.id = p.kelas_id
	LEFT JOIN sesi_ujian su ON su.ujian_id = ? AND su.siswa_id = p.id
	LEFT JOIN (SELECT j.sesi_id, COUNT(*) AS jml FROM jawaban j JOIN sesi_ujian su2 ON su2.id = j.sesi_id AND su2.ujian_id = ? WHERE j.isi IS NOT NULL AND JSON_TYPE(j.isi) <> 'NULL' GROUP BY j.sesi_id) jw ON jw.sesi_id = su.id
	LEFT JOIN (SELECT p2.sesi_id, COUNT(*) AS jml FROM pelanggaran p2 JOIN sesi_ujian su3 ON su3.id = p2.sesi_id AND su3.ujian_id = ? LEFT JOIN (SELECT b.sesi_id, MAX(b.dibuka_pada) AS maks_buka FROM buka_kunci b JOIN sesi_ujian su4 ON su4.id = b.sesi_id AND su4.ujian_id = ? GROUP BY b.sesi_id) bk ON bk.sesi_id = p2.sesi_id WHERE p2.dicatat_pada > COALESCE(bk.maks_buka, '1000-01-01') GROUP BY p2.sesi_id) pl ON pl.sesi_id = su.id
	ORDER BY k.nama ASC, p.nama ASC, p.id ASC LIMIT 1001`, f.u, f.u, f.u, f.u, f.u, f.u)
	if err != nil {
		t.Fatalf("EXPLAIN: %v", err)
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	vals := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			t.Fatalf("scan EXPLAIN: %v", err)
		}
		var parts []string
		for i, c := range cols {
			if vals[i] == nil {
				parts = append(parts, c+"=NULL")
			} else if b, ok := vals[i].([]byte); ok {
				parts = append(parts, c+"="+string(b))
			} else {
				parts = append(parts, fmt.Sprintf("%s=%v", c, vals[i]))
			}
		}
		t.Logf("EXPLAIN: %s", fmt.Sprintf("%v", parts))
	}

	// Rata-rata 20 panggilan Monitor
	var total time.Duration
	for i := 0; i < 20; i++ {
		mulai := time.Now()
		mon, err := l.Monitor(ctx, admin, f.u)
		total += time.Since(mulai)
		if err != nil {
			t.Fatalf("Monitor(%d): %v", i, err)
		}
		if len(mon.Baris) != 450 {
			t.Fatalf("len(Baris) = %d, harap 450", len(mon.Baris))
		}
	}
	t.Logf("Rata-rata 20 panggilan Monitor (450 peserta): %v (total %v)", total/20, total)
}
