package laporan

// LabelStatus memberi label Indonesia satu baris rekap: status koreksi bila sesi
// selesai, status sesi bila belum. Dipakai layar rekap dan ekspor (G-090).
func LabelStatus(b BarisRekap) string {
	switch b.Status {
	case StatusSelesai:
		switch b.StatusKoreksi {
		case "final":
			return "Final"
		case "menunggu_essay":
			return "Menunggu essay"
		default:
			return "Belum"
		}
	case StatusSedangUjian:
		return "Sedang ujian"
	case StatusKeluarPaksa:
		return "Terkunci"
	case StatusBelumMulai:
		return "Belum mulai"
	default:
		return "Belum ikut"
	}
}

// LabelCaraSelesai memberi label Indonesia kolom sesi_ujian.cara_selesai.
func LabelCaraSelesai(s string) string {
	switch s {
	case "siswa":
		return "Dikirim siswa"
	case "waktu_habis":
		return "Waktu habis"
	case "paksa_pengawas":
		return "Dihentikan pengawas"
	case "autofinalize_kunci":
		return "Dikunci otomatis"
	default:
		return ""
	}
}
