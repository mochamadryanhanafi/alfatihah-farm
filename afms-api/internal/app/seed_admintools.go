package app

import (
	"context"

	"afms-api/internal/platform/db"
)

// Id tetap seed admintools (rentang akhiran 0x75xx agar tak bentrok dengan seed domain lain).
const (
	seedPeriodMay2026 = "01930000-0000-7000-8000-000000007501"
)

// seedAdminTools mengisi data contoh KECIL: periode Mei 2026 ditutup (tanpa transaksi, agar tidak memengaruhi daftar domain lain).
func seedAdminTools(ctx context.Context, d *db.DB) error {
	q := d.Q(ctx)
	if _, err := q.Exec(ctx, `INSERT INTO accounting_periods (farm_id, year, month, status, closed_at, closed_by, note, id)
		VALUES ($1, 2026, 5, 'closed', '2026-06-03 09:00:00+07', (SELECT id FROM users WHERE id = $3), 'Penutupan buku contoh', $2)
		ON CONFLICT DO NOTHING`, DevFarmID, seedPeriodMay2026, "01930000-0000-7000-8000-0000000000a4"); err != nil {
		return err
	}
	return nil
}
