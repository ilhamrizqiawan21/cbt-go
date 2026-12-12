package halaman

import (
	"context"

	"cbt-go/internal/master"
)

type dataProfilGuru struct {
	Layout
	Mapel      []master.Mapel
	GalatMapel bool
}

// mapelDiampu membaca mapel yang diampu guru beserta KKM-nya; bool true bila gagal dibaca.
func mapelDiampu(ctx context.Context, d Deps, guruID uint64) ([]master.Mapel, bool) {
	if d.Mapel == nil {
		return nil, false
	}
	ids, err := d.Mapel.MapelGuru(ctx, guruID)
	if err == nil {
		var semua []master.Mapel
		if semua, err = d.Mapel.Daftar(ctx); err == nil {
			boleh := make(map[uint64]bool, len(ids))
			for _, id := range ids {
				boleh[id] = true
			}
			var hasil []master.Mapel
			for _, m := range semua {
				if boleh[m.ID] {
					hasil = append(hasil, m)
				}
			}
			return hasil, false
		}
	}
	if d.Log != nil {
		d.Log.Error("mapel guru profil", "err", err)
	}
	return nil, true
}
