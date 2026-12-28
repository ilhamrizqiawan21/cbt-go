package master

import (
	"context"
	"database/sql"
	"fmt"

	"cbt-go/internal/audit"
	"cbt-go/internal/bank"
	"cbt-go/internal/db"
	"cbt-go/internal/galat"
)

// BobotMapel adalah poin tiap soal per tipe untuk satu mapel (G-143), satuan seratusan
// (200 = 2 poin). Essay berlaku untuk essay_kertas dan essay_ketik.
type BobotMapel struct {
	PG    int
	Jodoh int
	BS    int
	Essay int
}

// bobotBawaan sama dengan DEFAULT kolom migrasi 00018 dan bank.BawaanBobotSeratus.
var bobotBawaan = BobotMapel{PG: bank.BawaanBobotSeratus, Jodoh: bank.BawaanBobotSeratus, BS: bank.BawaanBobotSeratus, Essay: bank.BawaanBobotSeratus}

// ErrBobotTidakSah: bobot di luar 0,01..100 poin (400).
var ErrBobotTidakSah = fmt.Errorf("master: bobot soal harus 0,01 sampai 100 poin: %w", galat.ErrTidakValid)

func (b BobotMapel) sah() bool {
	for _, v := range []int{b.PG, b.Jodoh, b.BS, b.Essay} {
		if v < 1 || v > bank.MaksBobotSeratus {
			return false
		}
	}
	return true
}

func poin(seratus int) string { return fmt.Sprintf("%d.%02d", seratus/100, seratus%100) }

// AturBobot menyimpan bobot per tipe mapel lalu menyalinnya ke soal semua ujian mapel itu
// yang belum berjalan, dalam satu transaksi; audit mapel.atur_bobot.
func (l *Layanan) AturBobot(ctx context.Context, pelakuID, id uint64, b BobotMapel) error {
	if !b.sah() {
		return ErrBobotTidakSah
	}
	return db.DalamTx(ctx, l.conn, func(tx *sql.Tx) error {
		lama, err := kunciMapel(ctx, tx, id)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE mapel SET bobot_pg = ?, bobot_jodoh = ?, bobot_bs = ?, bobot_essay = ? WHERE id = ?`,
			poin(b.PG), poin(b.Jodoh), poin(b.BS), poin(b.Essay), id); err != nil {
			return fmt.Errorf("master: simpan bobot mapel: %w", err)
		}
		n, err := bank.SelaraskanBobotMapel(ctx, tx, id)
		if err != nil {
			return err
		}
		return catat(ctx, tx, pelakuID, audit.AksiMapelAturBobot, id, map[string]any{
			"lama":              map[string]int{"pg": lama.Bobot.PG, "jodoh": lama.Bobot.Jodoh, "bs": lama.Bobot.BS, "essay": lama.Bobot.Essay},
			"baru":              map[string]int{"pg": b.PG, "jodoh": b.Jodoh, "bs": b.BS, "essay": b.Essay},
			"soal_diselaraskan": n,
		})
	})
}
