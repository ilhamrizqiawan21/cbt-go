package master_test

import (
	"testing"

	"cbt-go/internal/master"
)

func TestPredikat(t *testing.T) {
	kasus := []struct {
		nilai float64
		kkm   int
		want  string
	}{
		{95, 75, "A"}, {90, 75, "A"}, {89.9, 75, "B"}, {80, 75, "B"},
		{79.9, 75, "C"}, {75, 75, "C"}, {74.9, 75, "D"}, {0, 75, "D"},
		// KKM di atas 80: nilai di bawah KKM tetap D, tidak jadi B.
		{82, 85, "D"}, {85, 85, "B"}, {91, 95, "D"}, {95, 95, "A"},
		{0, 0, "C"},
	}
	for _, k := range kasus {
		if got := master.Predikat(k.nilai, k.kkm); got != k.want {
			t.Errorf("Predikat(%v, %d) = %s, mau %s", k.nilai, k.kkm, got, k.want)
		}
	}
}
