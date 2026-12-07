package sesi

func TransisiSah(asal, tujuan Status) bool {
	switch asal {
	case StatusBelumMulai:
		return tujuan == StatusSedangUjian
	case StatusSedangUjian:
		return tujuan == StatusKeluarPaksa || tujuan == StatusSelesai
	case StatusKeluarPaksa:
		return tujuan == StatusSedangUjian || tujuan == StatusSelesai
	default:
		return false
	}
}

func CaraSah(asal Status, cara CaraSelesai) bool {
	switch asal {
	case StatusSedangUjian:
		return cara == CaraSiswa || cara == CaraWaktuHabis || cara == CaraPaksaPengawas
	case StatusKeluarPaksa:
		return cara == CaraAutofinalizeKunci || cara == CaraPaksaPengawas
	default:
		return false
	}
}
