package ujian

import (
	"slices"
	"testing"
)

func TestPecahSel(t *testing.T) {
	for _, tc := range []struct {
		nama, baris string
		mau         []string
		tolak       bool
	}{
		{"tab", "30/12/2026\t07:30\t09:00\tMTK\t7,8\t90", []string{"30/12/2026", "07:30", "09:00", "MTK", "7,8", "90"}, false},
		{"titik koma", "30/12/2026;07:30;09:00;MTK;7,8", []string{"30/12/2026", "07:30", "09:00", "MTK", "7,8"}, false},
		{"koma satu jenjang", "30/12/2026,07:30,09:00,MTK,7", []string{"30/12/2026", "07:30", "09:00", "MTK", "7"}, false},
		{"koma jenjang berkutip", `30/12/2026,07:30,09:00,MTK,"7,8"`, []string{"30/12/2026", "07:30", "09:00", "MTK", "7,8"}, false},
		{"koma berkutip dan durasi", `30/12/2026,07:30,09:00,MTK,"7,8",90`, []string{"30/12/2026", "07:30", "09:00", "MTK", "7,8", "90"}, false},
		{"koma tiga jenjang", "30/12/2026,07:30,09:00,MTK,7,8,9", []string{"30/12/2026", "07:30", "09:00", "MTK", "7 8 9"}, false},
		{"koma dua angka ambigu", "30/12/2026,07:30,09:00,MTK,7,8", nil, true},
		{"judul kolom", "Tanggal,Jam mulai,Jam selesai,Mapel,Jenjang,Durasi", []string{"Tanggal", "Jam mulai", "Jam selesai", "Mapel", "Jenjang", "Durasi"}, false},
	} {
		sel, pesan := pecahSel(tc.baris)
		if tc.tolak {
			if pesan == "" {
				t.Errorf("%s: harus ditolak, dapat %q", tc.nama, sel)
			}
			continue
		}
		if pesan != "" || !slices.Equal(sel, tc.mau) {
			t.Errorf("%s: dapat %q (pesan %q), harap %q", tc.nama, sel, pesan, tc.mau)
		}
	}
}
