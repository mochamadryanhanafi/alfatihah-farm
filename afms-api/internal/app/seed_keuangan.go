package app

import (
	"context"
	"time"

	"afms-api/internal/modules/keuangan"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/id"
)

// ID contoh mengikuti dummy-data/06-keuangan-tim-laporan (mitra, kontrak, kategori) dan _shared.json (kandang).
const (
	seedPartnerYusuf = "01930000-0000-7000-8000-000000004001"
	seedPartnerHasan = "01930000-0000-7000-8000-000000004002"
	seedPartnerRatna = "01930000-0000-7000-8000-000000050301"

	seedPen1 = "01930000-0000-7000-8000-000000000101"
	seedPen2 = "01930000-0000-7000-8000-000000000102"
)

func seedDate(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

// seedKeuangan mengisi data contoh kecil: kategori biaya, mitra + kontrak + ledger, dan pendapatan.
// Idempoten. Hanya menyentuh tabel milik modul ini, ditambah master kategori biaya (tabel inti) yang
// dilayani lookup modul ini.
func seedKeuangan(ctx context.Context, d *db.DB) error {
	q := d.Q(ctx)
	farm := DevFarmID

	for _, c := range []struct{ id, name, group string }{
		{"01930000-0000-7000-8000-000000050001", "Pembelian Ternak", "purchase"},
		{"01930000-0000-7000-8000-000000050002", "Pakan", "feed"},
		{"01930000-0000-7000-8000-000000050003", "Obat-obatan", "medical"},
		{"01930000-0000-7000-8000-000000050004", "Vaksin", "medical"},
		{"01930000-0000-7000-8000-000000050005", "Jasa Pemotongan", "slaughter"},
		{"01930000-0000-7000-8000-000000050006", "Packaging", "slaughter"},
		{"01930000-0000-7000-8000-000000050007", "Transportasi", "transport"},
		{"01930000-0000-7000-8000-000000050008", "Gaji ABK / Karyawan", "labor"},
		{"01930000-0000-7000-8000-000000050009", "Listrik & Air", "operational"},
		{"01930000-0000-7000-8000-000000050010", "Maintenance", "operational"},
		{"01930000-0000-7000-8000-000000050012", "Biaya Lain-lain", "other"},
	} {
		if _, err := q.Exec(ctx, `INSERT INTO expense_categories (id, farm_id, name, "group") VALUES ($1, $2, $3, $4) ON CONFLICT (id) DO NOTHING`,
			c.id, farm, c.name, c.group); err != nil {
			return err
		}
	}

	for _, p := range []struct{ id, code, name, status, scheme, pic string }{
		{seedPartnerYusuf, "MTR-001", "Pak Yusuf", "active", "custody", "Yusuf"},
		{seedPartnerHasan, "MTR-002", "Pak Hasan", "active", "profit_sharing", "Hasan"},
		{seedPartnerRatna, "MTR-003", "Ibu Ratna", "settled", "profit_sharing", "Ratna"},
	} {
		if _, err := q.Exec(ctx, `INSERT INTO partners (id, farm_id, code, name, status, scheme, pic_name) VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT DO NOTHING`,
			p.id, farm, p.code, p.name, p.status, p.scheme, p.pic); err != nil {
			return err
		}
	}

	i := func(v int) *int { return &v }
	for _, c := range []struct {
		id, partner, number, status, scheme string
		first, second                       *int
		start, end                          time.Time
	}{
		{"01930000-0000-7000-8000-000000050351", seedPartnerYusuf, "KTR-2026-0009", "active", "custody", nil, nil, seedDate(2026, 9, 1), seedDate(2026, 12, 31)},
		{"01930000-0000-7000-8000-000000050352", seedPartnerYusuf, "KTR-2026-0004", "completed", "custody", nil, nil, seedDate(2026, 3, 1), seedDate(2026, 8, 31)},
		{"01930000-0000-7000-8000-000000050353", seedPartnerHasan, "KTR-2026-0007", "active", "profit_sharing", i(60), i(40), seedDate(2026, 9, 1), seedDate(2026, 12, 31)},
		{"01930000-0000-7000-8000-000000050354", seedPartnerHasan, "KTR-2026-0002", "completed", "profit_sharing", i(60), i(40), seedDate(2026, 3, 1), seedDate(2026, 8, 31)},
		{"01930000-0000-7000-8000-000000050355", seedPartnerRatna, "KTR-2026-0005", "completed", "profit_sharing", i(50), i(50), seedDate(2026, 2, 1), seedDate(2026, 7, 31)},
	} {
		if _, err := q.Exec(ctx, `INSERT INTO partner_contracts (id, farm_id, partner_id, number, status, scheme, share_first, share_second, start_date, end_date)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) ON CONFLICT DO NOTHING`,
			c.id, farm, c.partner, c.number, c.status, c.scheme, c.first, c.second, c.start, c.end); err != nil {
			return err
		}
	}

	for _, e := range []keuangan.LedgerInput{
		{PartnerID: seedPartnerYusuf, Date: seedDate(2026, 10, 15), Description: "Pembelian ternak tambahan", Direction: keuangan.DirIncrease, Amount: 6_000_000, SourceRef: "seed-ledger-1"},
		{PartnerID: seedPartnerYusuf, Date: seedDate(2026, 10, 28), Description: "Pembayaran sebagian", Direction: keuangan.DirDecrease, Amount: 3_000_000, SourceRef: "seed-ledger-2"},
		{PartnerID: seedPartnerYusuf, Date: seedDate(2026, 11, 2), Description: "Bagi hasil siklus Oktober", Direction: keuangan.DirIncrease, Amount: 4_200_000, SourceRef: "seed-ledger-3"},
		{PartnerID: seedPartnerHasan, Date: seedDate(2026, 9, 15), Description: "Pembelian ternak awal kontrak", Direction: keuangan.DirIncrease, Amount: 20_000_000, SourceRef: "seed-ledger-4"},
		{PartnerID: seedPartnerHasan, Date: seedDate(2026, 10, 29), Description: "Pembayaran sebagian", Direction: keuangan.DirDecrease, Amount: 5_000_000, SourceRef: "seed-ledger-5"},
	} {
		e.FarmID = farm
		if _, err := keuangan.PostLedger(ctx, q, e); err != nil {
			return err
		}
	}

	// Pendapatan dari invoice TIDAK di-seed di sini: revenues.invoice_id berkunci asing ke invoices (0900) dan
	// barisnya lahir dari alur nyata (submit SO → invoice → keuangan.PostRevenue lewat adaptor penjualan).

	// Satu pendapatan manual lama (tanpa invoice).
	var exists bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM revenues WHERE farm_id = $1 AND source_ref = 'seed-manual-1')`, farm).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		date := seedDate(2026, 11, 3)
		number, err := docseq.Next(ctx, q, farm, "REV", date)
		if err != nil {
			return err
		}
		rid := id.New()
		if _, err := q.Exec(ctx, `INSERT INTO revenues (id, farm_id, number, date, status, source, source_ref, party_name, category_name, description, total_amount)
			VALUES ($1, $2, $3, $4, 'posted', 'manual', 'seed-manual-1', 'Pemasukan lain', 'Lain-lain', 'Jasa angkut', 350000)`, rid, farm, number, date); err != nil {
			return err
		}
		if _, err := q.Exec(ctx, `INSERT INTO revenue_lines (id, farm_id, revenue_id, pen_id, product_group, amount) VALUES ($1, $2, $3, NULL, 'service', 350000)`,
			id.New(), farm, rid); err != nil {
			return err
		}
	}
	return nil
}
