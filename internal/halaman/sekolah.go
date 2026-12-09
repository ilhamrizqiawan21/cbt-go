package halaman

import "cbt-go/internal/master"

// BaruSumberSekolah membuat sumber dengan nilai awal dari AmbilPengaturan saat start.
func BaruSumberSekolah(awal master.Pengaturan) *SumberSekolah {
	s := &SumberSekolah{}
	s.p.Store(&awal)
	return s
}

// Ambil mengembalikan salinan pengaturan terakhir. Receiver nil -> nilai bawaan.
func (s *SumberSekolah) Ambil() master.Pengaturan {
	if s == nil {
		return master.Pengaturan{NamaSekolah: master.NamaSekolahBawaan}
	}
	if p := s.p.Load(); p != nil {
		return *p
	}
	return master.Pengaturan{NamaSekolah: master.NamaSekolahBawaan}
}

// Nama mengembalikan nama sekolah terakhir.
func (s *SumberSekolah) Nama() string { return s.Ambil().NamaSekolah }

// Simpan mengganti pengaturan; dipanggil sesudah UbahPengaturan sukses.
func (s *SumberSekolah) Simpan(p master.Pengaturan) { s.p.Store(&p) }
