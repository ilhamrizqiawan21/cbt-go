package main

import (
	"net"
	"testing"
)

func TestProfilDemoMemakaiKredensialTetap(t *testing.T) {
	if demoAdminUser == "" || demoAdminPassword == "" || demoGuruUser == "" || demoGuruPassword == "" {
		t.Fatal("profil demo harus memiliki kredensial staf untuk login manual")
	}
	if demoStudentNIS == "" || demoStudentPIN == "" {
		t.Fatal("profil demo harus memiliki kredensial siswa untuk login manual")
	}
}

func TestValidasiNamaDatabaseFixture(t *testing.T) {
	tests := []struct {
		nama, databaseKonfigurasi string
		wantErr                   bool
	}{
		{nama: "cbt_test_ui081234", databaseKonfigurasi: "cbt_go", wantErr: false},
		{nama: "cbt_go", databaseKonfigurasi: "cbt_go", wantErr: true},
		{nama: "cbt_test_ui081234", databaseKonfigurasi: "cbt_test_ui081234", wantErr: true},
		{nama: "cbt_test_", databaseKonfigurasi: "cbt_go", wantErr: true},
		{nama: "cbt_other_1234", databaseKonfigurasi: "cbt_go", wantErr: true},
		{nama: "cbt_test_ui08-1234", databaseKonfigurasi: "cbt_go", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.nama+"/"+tt.databaseKonfigurasi, func(t *testing.T) {
			err := validasiNamaDatabaseFixture(tt.nama, tt.databaseKonfigurasi)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validasiNamaDatabaseFixture() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestPastikanPortBebas_MenolakPortTerpakai(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if err := pastikanPortBebas(l.Addr().String()); err == nil {
		t.Fatal("port terpakai harus ditolak")
	}
	l.Close()
	if err := pastikanPortBebas(l.Addr().String()); err != nil {
		t.Fatalf("port bebas harus diterima: %v", err)
	}
}
