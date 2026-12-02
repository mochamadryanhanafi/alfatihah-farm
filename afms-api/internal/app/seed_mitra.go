package app

import (
	"context"

	"afms-api/internal/platform/db"
)

// Fixed id seed mitra (rentang ...0000-00000088xxxx; migrasi 0880).
const (
	seedMitraClaimOpen     = "01930000-0000-7000-8000-000000088001"
	seedMitraClaimRejected = "01930000-0000-7000-8000-000000088002"
	seedMitraSettlement    = "01930000-0000-7000-8000-000000088101"
	seedMitraSettlementLn  = "01930000-0000-7000-8000-000000088111"
)

// seedMitra mengisi data contoh KECIL untuk web: dua klaim (terbuka, ditolak), satu settlement draft pada kontrak
// aktif Pak Hasan, dan rekening bank Pak Hasan. TIDAK memposting entri ledger (saldo mitra milik seed keuangan tetap
// utuh) dan hanya menyentuh tabel milik modul ini serta kolom rekening mitra. Idempoten (ON CONFLICT DO NOTHING).
// Bergantung pada seedKeuangan (mitra Hasan + kontrak KTR-2026-0007) dan SeedDev (user Finance).
func seedMitra(ctx context.Context, d *db.DB) error {
	q := d.Q(ctx)
	farm := DevFarmID
	var exists bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM partners WHERE id = $1 AND farm_id = $2)`, seedPartnerHasan, farm).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return nil // seed keuangan belum jalan di lingkungan ini
	}
	if _, err := q.Exec(ctx, `UPDATE partners SET bank_name = 'BRI', bank_account_number = '0123-01-004567-50-1', bank_account_holder = 'Hasan'
		WHERE id = $1 AND farm_id = $2 AND bank_account_number IS NULL`, seedPartnerHasan, farm); err != nil {
		return err
	}
	if _, err := q.Exec(ctx, `INSERT INTO partner_claims (id, farm_id, partner_id, number, kind, status, direction, amount, date, description, contract_id, decided_at, decision_note)
		VALUES ($1, $3, $4, 'KLM-2026-0001', 'mortality', 'open', 'decrease', 1500000, '2026-11-10', 'Kematian ternak titipan (selisih bobot)', $5, NULL, NULL),
		       ($2, $3, $4, 'KLM-2026-0002', 'cost', 'rejected', 'increase', 800000, '2026-11-05', 'Biaya obat tambahan', $5, '2026-11-06T09:00:00+07', 'Tidak ada bukti biaya.')
		ON CONFLICT DO NOTHING`, seedMitraClaimOpen, seedMitraClaimRejected, farm, seedPartnerHasan, "01930000-0000-7000-8000-000000050353"); err != nil {
		return err
	}
	if _, err := q.Exec(ctx, `INSERT INTO partner_settlements (id, farm_id, partner_id, contract_id, number, status, period_from, period_to, net_amount, note)
		VALUES ($1, $2, $3, $4, 'STL-2026-11-0001', 'draft', '2026-09-01', '2026-10-31', 2500000, 'Contoh draft settlement')
		ON CONFLICT DO NOTHING`, seedMitraSettlement, farm, seedPartnerHasan, "01930000-0000-7000-8000-000000050353"); err != nil {
		return err
	}
	if _, err := q.Exec(ctx, `INSERT INTO partner_settlement_lines (id, farm_id, settlement_id, seq, kind, description, amount)
		VALUES ($1, $2, $3, 1, 'manual', 'Bagi hasil siklus September–Oktober', 2500000) ON CONFLICT DO NOTHING`,
		seedMitraSettlementLn, farm, seedMitraSettlement); err != nil {
		return err
	}
	return nil
}
