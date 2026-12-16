package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"cbt-go/internal/gambar"

	"github.com/go-sql-driver/mysql"
)

func buatMediaDemo(ctx context.Context, dir string) (string, string, string, error) {
	simpan := gambar.Baru(dir)
	f, err := os.Open("assets/landing/lab-komputer-cbt.png")
	if err != nil {
		return "", "", "", err
	}
	defer f.Close()
	latar, err := simpan.SimpanLatar(ctx, f)
	if err != nil {
		return "", "", "", err
	}

	img := image.NewRGBA(image.Rect(0, 0, 512, 320))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{239, 245, 252, 255}), image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(80, 70, 432, 260), image.NewUniform(color.RGBA{38, 101, 161, 255}), image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(104, 94, 408, 236), image.NewUniform(color.RGBA{229, 244, 248, 255}), image.Point{}, draw.Src)
	for x := 121; x < 408; x += 32 {
		draw.Draw(img, image.Rect(x, 94, x+1, 236), image.NewUniform(color.RGBA{132, 177, 195, 255}), image.Point{}, draw.Src)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", "", "", err
	}
	foto, err := simpan.Simpan(ctx, bytes.NewReader(buf.Bytes()))
	if err != nil {
		return "", "", "", err
	}
	logo := image.NewRGBA(image.Rect(0, 0, 160, 160))
	for y := 0; y < 160; y++ {
		for x := 0; x < 160; x++ {
			dx, dy := x-80, y-80
			if dx*dx+dy*dy <= 72*72 {
				logo.SetRGBA(x, y, color.RGBA{29, 93, 148, 255})
			}
		}
	}
	for i := range 3 {
		draw.Draw(logo, image.Rect(41+i*29, 100-i*14, 61+i*29, 114), image.NewUniform(color.RGBA{216, 242, 243, 255}), image.Point{}, draw.Src)
	}
	buf.Reset()
	if err := png.Encode(&buf, logo); err != nil {
		return "", "", "", err
	}
	return latar, foto, base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

func buatArsipDemo(cfg *mysql.Config, arsip, unggahan string) error {
	if !namaSchema.MatchString(cfg.DBName) {
		return fmt.Errorf("arsip hanya untuk skema sintetis")
	}
	h, port, err := net.SplitHostPort(cfg.Addr)
	if err != nil {
		return err
	}
	sql, err := os.CreateTemp(filepath.Dir(arsip), "snapshot-*.sql.gz")
	if err != nil {
		return err
	}
	defer os.Remove(sql.Name())
	dump := exec.Command("mysqldump", "--no-defaults", "--host="+h, "--port="+port, "--user="+cfg.User,
		"--single-transaction", "--quick", "--no-tablespaces", "--skip-triggers",
		"--set-gtid-purged=OFF", "--quote-names", "--complete-insert", "--skip-extended-insert", cfg.DBName)
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "TEST_DATABASE_DSN=") && !strings.HasPrefix(entry, "MYSQL_PWD=") {
			dump.Env = append(dump.Env, entry)
		}
	}
	dump.Env = append(dump.Env, "MYSQL_PWD="+cfg.Passwd)
	zw := gzip.NewWriter(sql)
	dump.Stdout, dump.Stderr = zw, os.Stderr
	dumpErr := dump.Run()
	zipErr, closeErr := zw.Close(), sql.Close()
	for _, e := range []error{dumpErr, zipErr, closeErr} {
		if e != nil {
			return e
		}
	}
	part, err := os.CreateTemp(filepath.Dir(arsip), "media-*.part")
	if err != nil {
		return err
	}
	part.Close()
	defer os.Remove(part.Name())
	paket := exec.Command("python3", "deploy/cbt-backup-media.py", sql.Name(), unggahan, part.Name())
	paket.Stderr = os.Stderr
	if err := paket.Run(); err != nil {
		return err
	}
	akhir, err := os.OpenFile(part.Name(), os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	input, err := os.Open(sql.Name())
	if err != nil {
		akhir.Close()
		return err
	}
	_, copyErr := io.Copy(akhir, input)
	input.Close()
	closeErr = akhir.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	nama := cfg.DBName + "-" + time.Now().Format("20060102-150405") + ".sql.gz"
	return os.Rename(part.Name(), filepath.Join(arsip, nama))
}

func tulisContoh(dir string) error {
	files := map[string]string{
		"impor-siswa.csv":      "nis,nama,kelas\nLAB-IMP-001,Peserta Impor Satu,VII-A Lab\nLAB-IMP-002,Peserta Impor Dua,VIII-A Lab\nLAB-IMP-003,Peserta Impor Tiga,IX-A Lab\n",
		"impor-bank.csv":       "tipe;pertanyaan;a;b;c;d;kunci;bobot\npg;\"Berapa hasil 8 × 7; pilih jawaban yang benar.\";56;48;54;64;A;2,50\nessay_kertas;Jelaskan cara memeriksa jawaban perkalian.;;;;;;4\n",
		"impor-nilai-esai.csv": "nis,nama,soal 16,soal 17\nLAB-08-006,Faris 08 Demo,3,4\nLAB-08-007,Gita 08 Demo,2,3.5\n",
	}
	for nama, isi := range files {
		if err := os.WriteFile(filepath.Join(dir, nama), []byte(isi), 0600); err != nil {
			return err
		}
	}
	return nil
}
