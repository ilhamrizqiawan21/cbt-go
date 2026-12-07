package sesi

import "testing"

func TestTransisiSah(t *testing.T) {
	sah := map[[2]Status]bool{
		{StatusBelumMulai, StatusSedangUjian}:  true,
		{StatusSedangUjian, StatusKeluarPaksa}: true,
		{StatusKeluarPaksa, StatusSedangUjian}: true,
		{StatusSedangUjian, StatusSelesai}:     true,
		{StatusKeluarPaksa, StatusSelesai}:     true,
	}
	statuses := []Status{StatusBelumMulai, StatusSedangUjian, StatusKeluarPaksa, StatusSelesai, "asing"}
	for _, a := range statuses {
		for _, b := range statuses {
			t.Run(string(a)+"/"+string(b), func(t *testing.T) {
				if got := TransisiSah(a, b); got != sah[[2]Status{a, b}] {
					t.Fatalf("TransisiSah(%q,%q)=%v", a, b, got)
				}
			})
		}
	}
}
func TestCaraSah(t *testing.T) {
	sah := map[Status]map[CaraSelesai]bool{
		StatusSedangUjian: {CaraSiswa: true, CaraWaktuHabis: true, CaraPaksaPengawas: true},
		StatusKeluarPaksa: {CaraAutofinalizeKunci: true, CaraPaksaPengawas: true},
	}
	for _, s := range []Status{StatusBelumMulai, StatusSedangUjian, StatusKeluarPaksa, StatusSelesai, "asing"} {
		for _, c := range []CaraSelesai{CaraSiswa, CaraWaktuHabis, CaraPaksaPengawas, CaraAutofinalizeKunci, "asing"} {
			t.Run(string(s)+"/"+string(c), func(t *testing.T) {
				if got := CaraSah(s, c); got != sah[s][c] {
					t.Fatalf("CaraSah(%q,%q)=%v", s, c, got)
				}
			})
		}
	}
}
