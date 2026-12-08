package tampilan

// File ini KONTRAK MS-09 dari perancang (Claude, G-076). Implementasi di renderer.go oleh
// eksekutor. Jangan ubah file ini.
//
// Nama sekolah tampil di setiap halaman (judul tab, sidebar, kepala halaman siswa, layar
// login) tanpa setiap handler mengisinya: template memanggil fungsi `namaSekolah`.
//
//	// AturSumberNamaSekolah memasang sumber nama sekolah untuk fungsi template
//	// `namaSekolah`. Dipanggil SEKALI di cmd/server sebelum server menerima request.
//	// Sebelum dipasang (dan bila f nil), `namaSekolah` mengembalikan
//	// master.NamaSekolahBawaan ("CBT Sekolah"; tulis literal atau impor master, pilih yang
//	// tidak menimbulkan siklus impor). Aman dipanggil bersamaan dengan Render
//	// (atomic.Pointer atau sync.RWMutex): uji dengan -race.
//	func (r *Renderer) AturSumberNamaSekolah(f func() string)
//
// Fungsi template `namaSekolah` didaftarkan di buatFuncMap dan memanggil sumber yang
// terpasang pada SAAT eksekusi (bukan saat parse), sehingga perubahan di /admin/pengaturan
// langsung tampil tanpa restart.
