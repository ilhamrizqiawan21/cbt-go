package tampilan

import (
	"fmt"
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"cbt-go/web"
)

// Batas 52 KB (naik dari 50 KB): BS-04 menambah validasi nama berkas gambar soal
// dan pesan fallback saat gambar gagal dimuat. Aset disajikan terkompresi dan
// di-cache per hash HEAD, jadi 2 KB mentah tidak menambah beban jaringan berarti.
// Naik lagi ke 56 KB: UI-09 menyimpan salinan soal sesi di perangkat (cache offline) dan
// HO-332 menambah penanganan ACK konflik; kode pratinjau UJ-03 sengaja di pratinjau.js
// (tidak dimuat siswa). Perlu persetujuan owner.
// Naik ke 60 KB (G-128, delegasi owner): EB-02/EB-06 menambah dialog PIN keluar dan jembatan
// APK di ujian.js/pelanggaran.js (+4,2 KB). Template menghitung semua <script> statis, jadi
// memecah kode khusus APK ke berkas lain tidak mengurangi angka ini.
// Naik ke 64 KB (G-133): perbaikan audit HO-359 (#1 pengumpulan otomatis dicek server,
// #3 timer muat soal terpisah, #4 berhenti kirim ulang setelah waktu_habis), +1,1 KB.
// Naik ke 68 KB (G-149, owner memilih GV-07 a): layar siswa menggambar benar/salah dan kotak
// ketik essay_ketik (BS-18).
const batasJSHalamanSiswa = 69632

var (
	polaTagScript    = regexp.MustCompile(`(?is)<script\b[^>]*>`)
	polaAtributSrc   = regexp.MustCompile(`(?is)\bsrc\s*=`)
	polaNilaiSrc     = regexp.MustCompile(`(?is)\bsrc\s*=\s*"([^"]+)"`)
	polaAsetTemplate = regexp.MustCompile(`\{\{\s*aset\s+"([^"]+)"\s*\}\}`)
	polaURLLuar      = regexp.MustCompile(`(?i)(?:https?:)?//`)
	polaDefer        = regexp.MustCompile(`(?i)\bdefer\b`)
)

var templateSiswaHalaman = []string{
	"layout/siswa.html",
	"halaman/siswa-sesi.html",
}

func TestAnggaranAset_HalamanSiswa(t *testing.T) {
	total, err := anggaranAsetHalamanSiswa()
	if err != nil {
		t.Fatal(err)
	}
	if total >= batasJSHalamanSiswa {
		t.Fatalf("total JS mentah = %d byte, harus kurang dari %d", total, batasJSHalamanSiswa)
	}
}

func anggaranAsetHalamanSiswa() (int, error) {
	paths, err := scriptAsetHalamanSiswa()
	if err != nil {
		return 0, err
	}
	var total int
	for p := range paths {
		isi, err := fs.ReadFile(web.Static(), p)
		if err != nil {
			return 0, fmt.Errorf("baca aset %s: %w", p, err)
		}
		total += len(isi)
	}
	return total, nil
}

func scriptAsetHalamanSiswa() (map[string]struct{}, error) {
	paths := make(map[string]struct{})
	for _, namaTemplate := range templateSiswaHalaman {
		isiByte, err := fs.ReadFile(web.Templates(), namaTemplate)
		if err != nil {
			return nil, fmt.Errorf("baca template %s: %w", namaTemplate, err)
		}
		isi := string(isiByte)
		matches := polaTagScript.FindAllString(isi, -1)
		if len(matches) == 0 {
			return nil, fmt.Errorf("template %s tidak memuat tag script src", namaTemplate)
		}
		adaSrc := false
		for _, tag := range matches {
			if !polaAtributSrc.MatchString(tag) {
				continue
			}
			adaSrc = true
			src, err := srcDariTag(tag)
			if err != nil {
				return nil, fmt.Errorf("template %s: %w", namaTemplate, err)
			}
			p, err := pathAsetLokal(src)
			if err != nil {
				return nil, fmt.Errorf("template %s: %w", namaTemplate, err)
			}
			if !strings.HasSuffix(p, ".js") {
				return nil, fmt.Errorf("template %s memuat script bukan JS: %s", namaTemplate, p)
			}
			if p != "js/tema-awal.js" && !polaDefer.MatchString(tag) {
				return nil, fmt.Errorf("script %s pada %s harus memakai defer", p, namaTemplate)
			}
			paths[p] = struct{}{}
		}
		if !adaSrc {
			return nil, fmt.Errorf("template %s tidak memuat tag script dengan src", namaTemplate)
		}
	}
	return paths, nil
}

func srcDariTag(tag string) (string, error) {
	if match := polaAsetTemplate.FindStringSubmatch(tag); len(match) == 2 {
		return `{{aset "` + match[1] + `"}}`, nil
	}
	if match := polaNilaiSrc.FindStringSubmatch(tag); len(match) == 2 {
		return match[1], nil
	}
	return "", fmt.Errorf("tag script src tidak memiliki nilai yang dapat dibaca: %s", tag)
}

func pathAsetLokal(src string) (string, error) {
	src = strings.TrimSpace(src)
	if polaURLLuar.MatchString(src) {
		return "", fmt.Errorf("URL aset non-lokal: %s", src)
	}
	if match := polaAsetTemplate.FindStringSubmatch(src); len(match) == 2 {
		src = match[1]
	} else if strings.HasPrefix(src, "/static/") {
		src = strings.TrimPrefix(src, "/static/")
	} else {
		return "", fmt.Errorf("URL aset tidak memakai path lokal atau fungsi aset: %s", src)
	}
	src = strings.TrimPrefix(src, "/")
	if src == "" || strings.Contains(src, "..") {
		return "", fmt.Errorf("path aset tidak aman: %s", src)
	}
	return src, nil
}

func asetHalamanSiswaLokal() error {
	for _, namaTemplate := range templateSiswaHalaman {
		isi, err := fs.ReadFile(web.Templates(), namaTemplate)
		if err != nil {
			return fmt.Errorf("baca template %s: %w", namaTemplate, err)
		}
		if match := polaURLLuar.FindString(string(isi)); match != "" {
			return fmt.Errorf("template %s memuat URL non-lokal: %s", namaTemplate, match)
		}
	}
	for _, namaCSS := range []string{"css/app.css", "css/token.css"} {
		isi, err := fs.ReadFile(web.Static(), namaCSS)
		if err != nil {
			return fmt.Errorf("baca CSS %s: %w", namaCSS, err)
		}
		if match := polaURLLuar.FindString(string(isi)); match != "" {
			return fmt.Errorf("CSS %s memuat URL non-lokal: %s", namaCSS, match)
		}
	}
	return nil
}

func TestAset_HalamanSiswaLokal(t *testing.T) {
	if err := asetHalamanSiswaLokal(); err != nil {
		t.Fatal(err)
	}
}
