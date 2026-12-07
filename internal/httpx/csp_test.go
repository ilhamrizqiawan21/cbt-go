package httpx

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"cbt-go/web"
)

var (
	polaTagScript    = regexp.MustCompile(`(?is)<script\b[^>]*>`)
	polaAtributSrc   = regexp.MustCompile(`(?is)\bsrc\s*=`)
	polaTagStyle     = regexp.MustCompile(`(?is)<style\b`)
	polaAtributStyle = regexp.MustCompile(`(?is)\bstyle\s*=`)
	polaEventInline  = regexp.MustCompile(`(?is)\bon[a-z]+\s*=`)
)

func TestTanpaInline(t *testing.T) {
	sumber := []struct {
		nama string
		fsys fs.FS
	}{
		{"web/templates", web.Templates()},
		{"web/static", web.Static()},
	}

	for _, s := range sumber {
		err := fs.WalkDir(s.fsys, ".", func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(p, ".html") {
				return nil
			}
			isiByte, err := fs.ReadFile(s.fsys, p)
			if err != nil {
				return err
			}
			isi := string(isiByte)
			lokasi := s.nama + "/" + p

			for _, tag := range polaTagScript.FindAllString(isi, -1) {
				if !polaAtributSrc.MatchString(tag) {
					t.Errorf("%s memuat <script> tanpa src=: %s", lokasi, tag)
				}
			}
			if polaTagStyle.MatchString(isi) {
				t.Errorf("%s memuat tag <style>", lokasi)
			}
			if polaAtributStyle.MatchString(isi) {
				t.Errorf("%s memuat atribut style=", lokasi)
			}
			if m := polaEventInline.FindString(isi); m != "" {
				t.Errorf("%s memuat event handler inline: %s", lokasi, m)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("gagal memindai %s: %v", s.nama, err)
		}
	}
}
