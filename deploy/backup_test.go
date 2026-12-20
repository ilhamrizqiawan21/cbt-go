package deploy_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"

	"cbt-go/internal/testdb"
)

func TestBackupRestoreCycle(t *testing.T) {
	conn, sourceDSN := testdb.BaruDSN(t)
	source := mustDBName(t, sourceDSN)
	mustExec(t, conn, `CREATE TABLE backup_fixture (id INT PRIMARY KEY, value VARCHAR(64) NOT NULL)`)
	mustExec(t, conn, `INSERT INTO backup_fixture (id, value) VALUES (1, 'satu'), (2, 'dua')`)

	admin, adminDSN := openAdmin(t)
	backupCnf := writeBackupCnf(t, admin, adminDSN, source)

	backupDir := t.TempDir()
	restoreCnf := writeCnf(t, mustDBUser(t, adminDSN), mustDBPassword(t, adminDSN), adminDSN)
	env := map[string]string{
		"CBT_BACKUP_DB":            source,
		"CBT_BACKUP_CNF":           backupCnf,
		"CBT_BACKUP_DIR":           backupDir,
		"CBT_BACKUP_SALINAN":       "",
		"CBT_BACKUP_RETENSI_MENIT": "1440",
		"CBT_BACKUP_WAJIB_MOUNT":   "0",
	}
	started := time.Now()
	runScript(t, "cbt-backup.sh", env)
	backupDuration := time.Since(started)
	backupPath := onlyBackup(t, backupDir, source)
	if info, err := os.Stat(backupPath); err != nil || info.Size() == 0 {
		t.Fatalf("backup tidak valid: %v", err)
	}

	target := randomName(t, "cbt_test_pulih_")
	started = time.Now()
	runScript(t, "cbt-restore.sh", map[string]string{"CBT_RESTORE_CNF": restoreCnf}, backupPath, target)
	restoreDuration := time.Since(started)
	t.Cleanup(func() { mustExec(t, admin, "DROP DATABASE IF EXISTS `"+target+"`") })

	compareTables(t, admin, source, target)
	t.Logf("backup=%s backup_duration=%s restore_duration=%s", backupPath, backupDuration, restoreDuration)
}

func TestBackupRestoreCycleDenganUnggahan(t *testing.T) {
	_, sourceDSN := testdb.BaruDSN(t)
	source := mustDBName(t, sourceDSN)
	admin, adminDSN := openAdmin(t)
	backupCnf := writeBackupCnf(t, admin, adminDSN, source)

	backupDir, uploadDir, restoreDir := t.TempDir(), t.TempDir(), t.TempDir()
	nama := strings.Repeat("a", 32) + ".png"
	isi := []byte{0, 1, 255, '\n', 0, 219}
	if err := os.WriteFile(filepath.Join(uploadDir, nama), isi, 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(uploadDir, "abaikan.txt"), isi, 0o640); err != nil {
		t.Fatal(err)
	}
	runScript(t, "cbt-backup.sh", map[string]string{
		"CBT_BACKUP_DB": source, "CBT_BACKUP_CNF": backupCnf,
		"CBT_BACKUP_DIR": backupDir, "CBT_BACKUP_UPLOAD_DIR": uploadDir, "CBT_BACKUP_SALINAN": "",
	})
	target := randomName(t, "cbt_test_pulih_")
	t.Cleanup(func() { mustExec(t, admin, "DROP DATABASE IF EXISTS `"+target+"`") })
	runScript(t, "cbt-restore.sh", map[string]string{
		"CBT_RESTORE_CNF":        writeCnf(t, mustDBUser(t, adminDSN), mustDBPassword(t, adminDSN), adminDSN),
		"CBT_RESTORE_UPLOAD_DIR": restoreDir,
	}, onlyBackup(t, backupDir, source), target)
	compareTables(t, admin, source, target)
	got, err := os.ReadFile(filepath.Join(restoreDir, nama))
	if err != nil || string(got) != string(isi) {
		t.Fatalf("gambar tidak pulih: %v", err)
	}
	if _, err := os.Stat(filepath.Join(restoreDir, "abaikan.txt")); !os.IsNotExist(err) {
		t.Fatalf("berkas di luar format gambar ikut pulih: %v", err)
	}
}

func TestBackupDatabaseTetapTerbitJikaUnggahanGagal(t *testing.T) {
	_, sourceDSN := testdb.BaruDSN(t)
	source := mustDBName(t, sourceDSN)
	admin, adminDSN := openAdmin(t)
	backupCnf := writeBackupCnf(t, admin, adminDSN, source)

	dir := t.TempDir()
	output, err := runScriptResult(t, "cbt-backup.sh", map[string]string{
		"CBT_BACKUP_DB": source, "CBT_BACKUP_CNF": backupCnf,
		"CBT_BACKUP_DIR": dir, "CBT_BACKUP_UPLOAD_DIR": filepath.Join(t.TempDir(), "hilang"), "CBT_BACKUP_SALINAN": "",
	})
	var keluar *exec.ExitError
	if !errors.As(err, &keluar) || keluar.ExitCode() != 2 {
		t.Fatalf("kode keluar harus 2 (sebagian), dapat %v: %s", err, output)
	}
	if !strings.Contains(output, "Backup SQL tersimpan tanpa unggahan") {
		t.Fatalf("tidak ada log backup tanpa unggahan: %s", output)
	}
	target := randomName(t, "cbt_test_pulih_")
	t.Cleanup(func() { mustExec(t, admin, "DROP DATABASE IF EXISTS `"+target+"`") })
	runScript(t, "cbt-restore.sh", map[string]string{
		"CBT_RESTORE_CNF":        writeCnf(t, mustDBUser(t, adminDSN), mustDBPassword(t, adminDSN), adminDSN),
		"CBT_RESTORE_UPLOAD_DIR": "",
	}, onlyBackup(t, dir, source), target)
	compareTables(t, admin, source, target)
	assertNoPart(t, dir)
}

func TestBackupRejectsLooseCnf(t *testing.T) {
	_, sourceDSN := testdb.BaruDSN(t)
	source := mustDBName(t, sourceDSN)
	_, adminDSN := openAdmin(t)
	cnf := writeCnf(t, mustDBUser(t, adminDSN), mustDBPassword(t, adminDSN), adminDSN)
	if err := os.Chmod(cnf, 0o644); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if output, err := runScriptResult(t, "cbt-backup.sh", map[string]string{
		"CBT_BACKUP_DB":  source,
		"CBT_BACKUP_CNF": cnf,
		"CBT_BACKUP_DIR": dir,
	}); err == nil {
		t.Fatalf("cnf longgar diterima, keluaran=%s", output)
	}
	assertEmptyDir(t, dir)
}

func TestBackupFailureKeepsPreviousFile(t *testing.T) {
	_, adminDSN := openAdmin(t)
	cnf := writeCnf(t, mustDBUser(t, adminDSN), mustDBPassword(t, adminDSN), adminDSN)
	dir := t.TempDir()
	old := filepath.Join(dir, "cbt_sekolah_go-20261210-000000.sql.gz")
	if err := os.WriteFile(old, []byte("previous"), 0o600); err != nil {
		t.Fatal(err)
	}
	if output, err := runScriptResult(t, "cbt-backup.sh", map[string]string{
		"CBT_BACKUP_DB":  "cbt_test_tidak_ada_" + randomName(t, ""),
		"CBT_BACKUP_CNF": cnf,
		"CBT_BACKUP_DIR": dir,
	}); err == nil {
		t.Fatalf("database tidak ada diterima, keluaran=%s", output)
	}
	if _, err := os.Stat(old); err != nil {
		t.Fatalf("backup lama hilang: %v", err)
	}
	assertNoPart(t, dir)
}

func TestBackupRotatesOnlyMatchingOldFiles(t *testing.T) {
	conn, sourceDSN := testdb.BaruDSN(t)
	source := mustDBName(t, sourceDSN)
	_, adminDSN := openAdmin(t)
	cnf := writeCnf(t, mustDBUser(t, adminDSN), mustDBPassword(t, adminDSN), adminDSN)
	dir := t.TempDir()
	old := filepath.Join(dir, source+"-20200101-000000.sql.gz")
	keep := filepath.Join(dir, source+"-20990101-000000.sql.gz")
	outside := filepath.Join(dir, "keep.sql.gz")
	for _, path := range []string{old, keep, outside} {
		if err := os.WriteFile(path, []byte("placeholder"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chtimes(old, time.Now().Add(-2*time.Hour), time.Now().Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	mustExec(t, conn, `CREATE TABLE backup_rotation_fixture (id INT PRIMARY KEY)`)
	runScript(t, "cbt-backup.sh", map[string]string{
		"CBT_BACKUP_DB":            source,
		"CBT_BACKUP_CNF":           cnf,
		"CBT_BACKUP_DIR":           dir,
		"CBT_BACKUP_RETENSI_MENIT": "60",
	})
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatalf("backup lama tidak dirotasi: %v", err)
	}
	for _, path := range []string{keep, outside} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("berkas di luar rotasi hilang %s: %v", path, err)
		}
	}
}

func TestBackupCopiesAtomicallyAndReportsMissingMedia(t *testing.T) {
	_, sourceDSN := testdb.BaruDSN(t)
	source := mustDBName(t, sourceDSN)
	_, adminDSN := openAdmin(t)
	cnf := writeCnf(t, mustDBUser(t, adminDSN), mustDBPassword(t, adminDSN), adminDSN)
	dir := t.TempDir()
	copyDir := t.TempDir()
	runScript(t, "cbt-backup.sh", map[string]string{
		"CBT_BACKUP_DB":          source,
		"CBT_BACKUP_CNF":         cnf,
		"CBT_BACKUP_DIR":         dir,
		"CBT_BACKUP_SALINAN":     copyDir,
		"CBT_BACKUP_WAJIB_MOUNT": "0",
	})
	mainPath := onlyBackup(t, dir, source)
	copyPath := onlyBackup(t, copyDir, source)
	mainBytes, err := os.ReadFile(mainPath)
	if err != nil {
		t.Fatal(err)
	}
	copyBytes, err := os.ReadFile(copyPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(mainBytes) != string(copyBytes) {
		t.Fatal("salinan backup berbeda dari berkas utama")
	}

	missing := filepath.Join(t.TempDir(), "belum-terpasang")
	mainDir := t.TempDir()
	if output, err := runScriptResult(t, "cbt-backup.sh", map[string]string{
		"CBT_BACKUP_DB":          source,
		"CBT_BACKUP_CNF":         cnf,
		"CBT_BACKUP_DIR":         mainDir,
		"CBT_BACKUP_SALINAN":     missing,
		"CBT_BACKUP_WAJIB_MOUNT": "0",
	}); exitCode(err) != 2 {
		t.Fatalf("media hilang exit=%d err=%v keluaran=%s", exitCode(err), err, output)
	}
	_ = onlyBackup(t, mainDir, source)
}

func TestRestoreRejectsNonEmptyDatabase(t *testing.T) {
	_, sourceDSN := testdb.BaruDSN(t)
	source := mustDBName(t, sourceDSN)
	admin, adminDSN := openAdmin(t)
	cnf := writeCnf(t, mustDBUser(t, adminDSN), mustDBPassword(t, adminDSN), adminDSN)
	backupDir := t.TempDir()
	runScript(t, "cbt-backup.sh", map[string]string{
		"CBT_BACKUP_DB":  source,
		"CBT_BACKUP_CNF": cnf,
		"CBT_BACKUP_DIR": backupDir,
	})
	backupPath := onlyBackup(t, backupDir, source)
	target := randomName(t, "cbt_test_tidak_kosong_")
	mustExec(t, admin, "CREATE DATABASE `"+target+"` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci")
	t.Cleanup(func() { mustExec(t, admin, "DROP DATABASE IF EXISTS `"+target+"`") })
	mustExec(t, admin, "CREATE TABLE `"+target+"`.tetap (id INT PRIMARY KEY)")
	mustExec(t, admin, "INSERT INTO `"+target+"`.tetap VALUES (7)")
	if output, err := runScriptResult(t, "cbt-restore.sh", map[string]string{"CBT_RESTORE_CNF": cnf}, backupPath, target); err == nil {
		t.Fatalf("restore ke DB bertabel diterima, keluaran=%s", output)
	}
	var count int
	if err := admin.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM `"+target+"`.tetap").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("data DB bertabel berubah, jumlah=%d", count)
	}
}

func runScript(t *testing.T, name string, env map[string]string, args ...string) string {
	t.Helper()
	output, err := runScriptResult(t, name, env, args...)
	if err != nil {
		t.Fatalf("%s gagal: %v\n%s", name, err, output)
	}
	return output
}

func runScriptResult(t *testing.T, name string, env map[string]string, args ...string) (string, error) {
	t.Helper()
	for _, tool := range []string{"bash", "gzip", "gunzip", "mysql", "mysqldump"} {
		if _, err := exec.LookPath(tool); err != nil {
			if os.Getenv("CBT_WAJIB_DB") == "1" {
				t.Fatalf("alat %s tidak tersedia", tool)
			}
			t.Skipf("alat %s tidak tersedia", tool)
		}
	}
	cmd := exec.Command("bash", append([]string{filepath.Join(".", name)}, args...)...)
	cmd.Env = os.Environ()
	for key, value := range env {
		cmd.Env = append(cmd.Env, key+"="+value)
	}
	output, err := cmd.CombinedOutput()
	return string(output), err
}

func openAdmin(t *testing.T) (*sql.DB, string) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		if os.Getenv("CBT_WAJIB_DB") == "1" {
			t.Fatal("TEST_DATABASE_DSN kosong")
		}
		t.Skip("TEST_DATABASE_DSN kosong")
	}
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("parse DSN: %v", err)
	}
	cfg.DBName = ""
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.PingContext(context.Background()); err != nil {
		t.Fatalf("ping admin: %v", err)
	}
	return db, cfg.FormatDSN()
}

// CI menyiapkan akun cadangan SELECT-only; uji lokal dapat tetap membuat akun sementara.
func writeBackupCnf(t *testing.T, admin *sql.DB, adminDSN, dbName string) string {
	t.Helper()
	user, password := os.Getenv("TEST_DATABASE_BACKUP_USER"), os.Getenv("TEST_DATABASE_BACKUP_PASSWORD")
	switch {
	case user == "" && password == "":
		user, password = createBackupUser(t, admin, dbName)
		t.Cleanup(func() { dropUser(t, admin, user) })
	case user == "" || password == "":
		t.Fatal("TEST_DATABASE_BACKUP_USER dan TEST_DATABASE_BACKUP_PASSWORD harus diisi bersama")
	}
	return writeCnf(t, user, password, adminDSN)
}

func createBackupUser(t *testing.T, admin *sql.DB, dbName string) (string, string) {
	t.Helper()
	user := randomName(t, "cbt_backup_test_")
	password := randomHex(t)
	mustExec(t, admin, fmt.Sprintf("CREATE USER '%s'@'127.0.0.1' IDENTIFIED BY '%s'", user, password))
	mustExec(t, admin, fmt.Sprintf("GRANT SELECT ON `%s`.* TO '%s'@'127.0.0.1'", dbName, user))
	return user, password
}

func dropUser(t *testing.T, admin *sql.DB, user string) {
	t.Helper()
	_, err := admin.ExecContext(context.Background(), "DROP USER IF EXISTS '"+user+"'@'127.0.0.1'")
	if err != nil {
		t.Errorf("drop user %s: %v", user, err)
	}
}

func writeCnf(t *testing.T, user, password, dsn string) string {
	t.Helper()
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	host, port, err := net.SplitHostPort(cfg.Addr)
	if err != nil {
		t.Fatalf("alamat DSN bukan host:port: %v", err)
	}
	path := filepath.Join(t.TempDir(), "client.cnf")
	contents := fmt.Sprintf("[client]\nhost=%s\nport=%s\nuser=%s\npassword=%s\n", host, port, user, password)
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func compareTables(t *testing.T, db *sql.DB, source, target string) {
	t.Helper()
	tables := []string{}
	rows, err := db.QueryContext(context.Background(), "SELECT TABLE_NAME FROM information_schema.tables WHERE TABLE_SCHEMA = ? AND TABLE_TYPE = 'BASE TABLE' ORDER BY TABLE_NAME", source)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, table)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	sort.Strings(tables)
	for _, table := range tables {
		var sourceCount, targetCount int64
		querySource := "SELECT COUNT(*) FROM `" + source + "`.`" + table + "`"
		queryTarget := "SELECT COUNT(*) FROM `" + target + "`.`" + table + "`"
		if err := db.QueryRowContext(context.Background(), querySource).Scan(&sourceCount); err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRowContext(context.Background(), queryTarget).Scan(&targetCount); err != nil {
			t.Fatal(err)
		}
		if sourceCount != targetCount {
			t.Fatalf("jumlah baris %s berbeda: sumber=%d tujuan=%d", table, sourceCount, targetCount)
		}
		var sourceChecksum, targetChecksum sql.NullInt64
		if err := db.QueryRowContext(context.Background(), "CHECKSUM TABLE `"+source+"`.`"+table+"`").Scan(new(string), &sourceChecksum); err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRowContext(context.Background(), "CHECKSUM TABLE `"+target+"`.`"+table+"`").Scan(new(string), &targetChecksum); err != nil {
			t.Fatal(err)
		}
		if sourceChecksum != targetChecksum {
			t.Fatalf("checksum %s berbeda: sumber=%v tujuan=%v", table, sourceChecksum, targetChecksum)
		}
	}
}

func onlyBackup(t *testing.T, dir, source string) string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	paths := []string{}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), source+"-") && strings.HasSuffix(entry.Name(), ".sql.gz") {
			paths = append(paths, filepath.Join(dir, entry.Name()))
		}
	}
	if len(paths) != 1 {
		t.Fatalf("jumlah backup sah=%d, isi=%v", len(paths), entries)
	}
	return paths[0]
}

func assertEmptyDir(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("folder seharusnya kosong: %v", entries)
	}
}

func assertNoPart(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".part") {
			t.Fatalf("berkas part tertinggal: %s", entry.Name())
		}
	}
}

func mustDBName(t *testing.T, dsn string) string {
	t.Helper()
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	return cfg.DBName
}

func mustDBUser(t *testing.T, dsn string) string {
	t.Helper()
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	return cfg.User
}

func mustDBPassword(t *testing.T, dsn string) string {
	t.Helper()
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	return cfg.Passwd
}

func mustExec(t *testing.T, db *sql.DB, query string) {
	t.Helper()
	if _, err := db.ExecContext(context.Background(), query); err != nil {
		t.Fatal(err)
	}
}

func randomName(t *testing.T, prefix string) string {
	t.Helper()
	return prefix + randomHex(t)
}

func randomHex(t *testing.T) string {
	t.Helper()
	var data [8]byte
	if _, err := rand.Read(data[:]); err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%x", data[:])
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		return exitErr.ExitCode()
	}
	return -1
}
