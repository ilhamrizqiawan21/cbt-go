package deploy_test

import (
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"cbt-go/internal/testdb"
)

func TestBackupUploadBerubahSaatSnapshotSQL(t *testing.T) {
	_, sourceDSN := testdb.BaruDSN(t)
	source := mustDBName(t, sourceDSN)
	admin, adminDSN := openAdmin(t)
	backupDir, uploadDir, restoreDir, bin := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
	cnf := writeCnf(t, mustDBUser(t, adminDSN), mustDBPassword(t, adminDSN), adminDSN)
	mysql, err := exec.LookPath("mysql")
	if err != nil {
		t.Fatal(err)
	}
	mysqldump, err := exec.LookPath("mysqldump")
	if err != nil {
		t.Fatal(err)
	}
	nama := strings.Repeat("a", 32) + ".png"
	sql := fmt.Sprintf("INSERT INTO pengaturan (kunci, nilai) VALUES ('latar_sekolah', '%s')", nama)
	shim := fmt.Sprintf("#!/usr/bin/env bash\nset -euo pipefail\nprintf 'gambar sintetis' > %q\n%q --defaults-extra-file=%q --database=%q -e %q\nexec %q \"$@\"\n", filepath.Join(uploadDir, nama), mysql, cnf, source, sql, mysqldump)
	if err := os.WriteFile(filepath.Join(bin, "mysqldump"), []byte(shim), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	runScript(t, "cbt-backup.sh", map[string]string{"CBT_BACKUP_DB": source, "CBT_BACKUP_CNF": cnf, "CBT_BACKUP_DIR": backupDir, "CBT_BACKUP_UPLOAD_DIR": uploadDir, "CBT_BACKUP_SALINAN": ""})
	target := randomName(t, "cbt_test_pulih_")
	t.Cleanup(func() { mustExec(t, admin, "DROP DATABASE IF EXISTS `"+target+"`") })
	runScript(t, "cbt-restore.sh", map[string]string{"CBT_RESTORE_CNF": cnf, "CBT_RESTORE_UPLOAD_DIR": restoreDir}, onlyBackup(t, backupDir, source), target)
	var got string
	if err := admin.QueryRow("SELECT nilai FROM `" + target + "`.pengaturan WHERE kunci='latar_sekolah'").Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != nama {
		t.Fatalf("referensi salah: %q", got)
	}
	_, err = os.Stat(filepath.Join(restoreDir, got))
	if err != nil {
		t.Fatalf("berkas dirujuk SQL tetapi hilang setelah pemulihan: %v", err)
	}
}

func TestBackupLaporSebagianJikaGambarOpsiHilang(t *testing.T) {
	conn, sourceDSN := testdb.BaruDSN(t)
	source := mustDBName(t, sourceDSN)
	_, adminDSN := openAdmin(t)
	cnf := writeCnf(t, mustDBUser(t, adminDSN), mustDBPassword(t, adminDSN), adminDSN)
	mustExec(t, conn, `INSERT INTO pengguna (username,password_hash,nama,peran) VALUES ('backup','x','Uji','guru')`)
	mustExec(t, conn, `INSERT INTO mapel (kode,nama) VALUES ('MP','Mapel sintetis')`)
	nama := strings.Repeat("b", 32) + ".jpg"
	opsi := fmt.Sprintf(`[{"id":"A","teks":"Arab, Indonesia \\ ' \"","gambar":%q}]`, nama)
	if _, err := conn.Exec(`INSERT INTO bank_soal (pemilik_id,mapel_id,tipe,pertanyaan,opsi) VALUES (1,1,'pg',?,?)`, "Soal 'kutipan', baris baru\nlanjut", opsi); err != nil {
		t.Fatal(err)
	}
	dir, unggahan := t.TempDir(), t.TempDir()
	observation, err := runScriptResult(t, "cbt-backup.sh", map[string]string{
		"CBT_BACKUP_DB": source, "CBT_BACKUP_CNF": cnf, "CBT_BACKUP_DIR": dir, "CBT_BACKUP_UPLOAD_DIR": unggahan, "CBT_BACKUP_SALINAN": "",
	})
	var keluar *exec.ExitError
	if !errors.As(err, &keluar) || keluar.ExitCode() != 2 || !strings.Contains(observation, "1 unggahan yang dirujuk snapshot tidak tersedia") {
		t.Fatalf("harap backup sebagian karena gambar opsi hilang, dapat %v: %s", err, observation)
	}
	f, err := os.Open(onlyBackup(t, dir, source))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	dump, err := io.ReadAll(r)
	if err != nil || !strings.Contains(string(dump), nama) || !strings.Contains(string(dump), "-- Dump completed ") {
		t.Fatalf("snapshot SQL sebagian tidak lengkap: %v", err)
	}
	assertNoPart(t, dir)
}
