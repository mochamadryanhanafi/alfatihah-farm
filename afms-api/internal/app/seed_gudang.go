package app

import (
	"context"

	"afms-api/internal/platform/db"
)

// Dimiliki oleh agen modul "gudang". Data contoh KECIL tapi koheren (ID dan nama mengikuti dummy-data/04-pemotongan-gudang);
// tanggal relatif terhadap hari ini agar status FEFO selalu bermakna. Idempoten (ON CONFLICT DO NOTHING).
// Hanya menyentuh tabel milik modul gudang (+ document_sequences). Rujukan ternak = uuid dari _shared.json (FK di 0900).
func seedGudang(ctx context.Context, d *db.DB) error {
	q := d.Q(ctx)
	farm := DevFarmID
	const (
		whCS  = "01930000-0000-7000-8000-000000006001" // Cold Storage Utama
		whCH  = "01930000-0000-7000-8000-000000006002" // Chiller Cadangan
		whFRZ = "01930000-0000-7000-8000-000000033001" // Freezer 1
	)
	if _, err := q.Exec(ctx, `INSERT INTO warehouses (id, farm_id, code, name, type) VALUES
		($2, $1, 'CS-1', 'Cold Storage Utama', 'cold_storage'), ($3, $1, 'CS-2', 'Chiller Cadangan', 'chiller'), ($4, $1, 'FRZ-1', 'Freezer 1', 'freezer')
		ON CONFLICT DO NOTHING`, farm, whCS, whCH, whFRZ); err != nil {
		return err
	}
	locs := []struct{ id, wh, code, zone string }{
		{"01930000-0000-7000-8000-000000033101", whCS, "R1-A", "Rak 1"}, {"01930000-0000-7000-8000-000000033102", whCS, "R1-B", "Rak 1"},
		{"01930000-0000-7000-8000-000000033103", whCS, "R2-A", "Rak 2"}, {"01930000-0000-7000-8000-000000033104", whCS, "R2-B", "Rak 2"},
		{"01930000-0000-7000-8000-000000033111", whCH, "C1-A", "Rak 1"}, {"01930000-0000-7000-8000-000000033112", whCH, "C1-B", "Rak 1"},
		{"01930000-0000-7000-8000-000000033121", whFRZ, "F1-A", "Rak F1"}, {"01930000-0000-7000-8000-000000033122", whFRZ, "F1-B", "Rak F1"},
		{"01930000-0000-7000-8000-000000033123", whFRZ, "F1-C", "Rak F1"},
	}
	for _, l := range locs {
		if _, err := q.Exec(ctx, `INSERT INTO storage_locations (id, farm_id, warehouse_id, code, zone_name, capacity_weight_g) VALUES ($1, $2, $3, $4, $5, 125000)
			ON CONFLICT DO NOTHING`, l.id, farm, l.wh, l.code, l.zone); err != nil {
			return err
		}
	}
	types := []struct {
		id, code, name, cat, unit string
		shelf                     int
		def                       bool
	}{
		{"01930000-0000-7000-8000-000000034001", "PRD-KRK", "Karkas Domba", "Karkas", "ekor", 5, true},
		{"01930000-0000-7000-8000-000000034002", "PRD-DGG", "Daging Domba Potong", "Daging", "pcs", 90, false},
		{"01930000-0000-7000-8000-000000034003", "PRD-KPL", "Kepala Domba", "By-product", "pcs", 30, false},
		{"01930000-0000-7000-8000-000000034004", "PRD-KKI", "Kaki Domba", "By-product", "set", 30, false},
		{"01930000-0000-7000-8000-000000034005", "PRD-JRN", "Jeroan", "By-product", "pack", 14, false},
		{"01930000-0000-7000-8000-000000034006", "PRD-KLT", "Kulit", "By-product", "pcs", 30, false},
	}
	for _, t := range types {
		if _, err := q.Exec(ctx, `INSERT INTO product_types (id, farm_id, code, name, category_name, unit, shelf_life_days, is_default_carcass_product)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8) ON CONFLICT DO NOTHING`, t.id, farm, t.code, t.name, t.cat, t.unit, t.shelf, t.def); err != nil {
			return err
		}
	}

	// Stok produk (manual, tanpa karkas) + mutasi penerimaan. Nomor 00001–00004.
	stocks := []struct {
		id, mid, num, pt, loc string
		qty                   string
		weight                int64
		recvAgo, expIn        int
		cpk                   any
	}{
		{"01930000-0000-7000-8000-000000030001", "01930000-0000-7000-8000-00000003a001", "00001", "01930000-0000-7000-8000-000000034001", "01930000-0000-7000-8000-000000033101", "1", 21900, 4, 1, int64(90000)},
		{"01930000-0000-7000-8000-000000030002", "01930000-0000-7000-8000-00000003a002", "00002", "01930000-0000-7000-8000-000000034002", "01930000-0000-7000-8000-000000033121", "5", 15200, 10, 80, int64(120000)},
		{"01930000-0000-7000-8000-000000030003", "01930000-0000-7000-8000-00000003a003", "00003", "01930000-0000-7000-8000-000000034004", "01930000-0000-7000-8000-000000033123", "6", 9600, 3, 27, nil},
		{"01930000-0000-7000-8000-000000030004", "01930000-0000-7000-8000-00000003a004", "00004", "01930000-0000-7000-8000-000000034003", "", "3", 12000, 2, 28, nil},
	}
	for _, s := range stocks {
		var loc any
		if s.loc != "" {
			loc = s.loc
		}
		tag, err := q.Exec(ctx, `INSERT INTO product_stocks (id, farm_id, number, product_type_id, qty, weight_g, initial_weight_g, location_id,
				received_on, expires_on, cost_per_kg_price)
			VALUES ($1, $2, $3, $4, $5::numeric, $6, $6, $7, current_date - $8::int, current_date + $9::int, $10) ON CONFLICT DO NOTHING`,
			s.id, farm, s.num, s.pt, s.qty, s.weight, loc, s.recvAgo, s.expIn, s.cpk)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 1 {
			if _, err := q.Exec(ctx, `INSERT INTO product_movements (id, farm_id, product_stock_id, type, occurred_at, qty_delta, weight_delta_g, balance_qty, balance_weight_g, to_location_id, actor_name)
				VALUES ($1, $2, $3, 'receipt', now() - ($4::int * interval '1 day'), $5::numeric, $6, $5::numeric, $6, $7, 'Seed')`,
				s.mid, farm, s.id, s.recvAgo, s.qty, s.weight, loc); err != nil {
				return err
			}
		}
	}
	if _, err := q.Exec(ctx, `INSERT INTO product_stock_counters (farm_id, last) VALUES ($1, 4)
		ON CONFLICT (farm_id) DO UPDATE SET last = GREATEST(product_stock_counters.last, 4)`, farm); err != nil {
		return err
	}

	// Batch potong (butuh akun manajer contoh; dilewati bila belum ada).
	var mgr string
	if err := q.QueryRow(ctx, `SELECT id FROM users WHERE lower(email) = 'manager@afms.test'`).Scan(&mgr); err != nil {
		if db.IsNoRows(err) {
			return nil
		}
		return err
	}
	const (
		bDone  = "01930000-0000-7000-8000-000000032003"
		bSched = "01930000-0000-7000-8000-000000032001"
	)
	if _, err := q.Exec(ctx, `INSERT INTO document_sequences (farm_id, prefix, year, month, last)
		SELECT $1, p, extract(year FROM current_date)::int, extract(month FROM current_date)::int, 2 FROM unnest(ARRAY['POTONG', 'KARKAS']) p
		ON CONFLICT (farm_id, prefix, year, month) DO UPDATE SET last = GREATEST(document_sequences.last, 2)`, farm); err != nil {
		return err
	}
	if _, err := q.Exec(ctx, `INSERT INTO slaughter_batches (id, farm_id, number, status, slaughter_date, reason, note, created_by, completed_at, completion_note, version) VALUES
		($2, $1, 'POTONG-' || to_char(current_date, 'YYYY-MM') || '-0001', 'completed', current_date - 1, 'sale', 'Pesanan CV Daging Segar Jogja', $4, now() - interval '1 day', 'Karkas menunggu diterima ke cold storage', 3),
		($3, $1, 'POTONG-' || to_char(current_date, 'YYYY-MM') || '-0002', 'scheduled', current_date + 1, 'sale', NULL, $4, NULL, NULL, 1)
		ON CONFLICT DO NOTHING`, farm, bDone, bSched, mgr); err != nil {
		return err
	}
	items := []struct {
		id, batch, livestock, eartag, pen, block string
		status                                   string
		live, carcass                            any
		active                                   bool
	}{
		{"01930000-0000-7000-8000-000000035012", bDone, "01930000-0000-7000-8000-000000001005", "DMB-0094", "Kandang 1", "A1", "slaughtered", int64(36000), int64(18200), false},
		{"01930000-0000-7000-8000-000000035013", bDone, "01930000-0000-7000-8000-000000001006", "DMB-0095", "Kandang 1", "A2", "slaughtered", int64(41000), int64(20600), false},
		{"01930000-0000-7000-8000-000000035001", bSched, "01930000-0000-7000-8000-000000001007", "DMB-0096", "Kandang 1", "B1", "scheduled", nil, nil, true},
		{"01930000-0000-7000-8000-000000035002", bSched, "01930000-0000-7000-8000-000000001008", "DMB-0097", "Kandang 1", "B2", "scheduled", nil, nil, true},
	}
	for _, it := range items {
		if _, err := q.Exec(ctx, `INSERT INTO slaughter_batch_items (id, farm_id, batch_id, livestock_id, eartag, pen_name, block_name, last_weight_g, status, live_weight_g, carcass_weight_g, active, version)
			VALUES ($1, $2, $3, $4, $5, $6, $7, coalesce($8::bigint, 30000), $9, $8::bigint, $10::bigint, $11, CASE WHEN $9 = 'slaughtered' THEN 2 ELSE 1 END) ON CONFLICT DO NOTHING`,
			it.id, farm, it.batch, it.livestock, it.eartag, it.pen, it.block, it.live, it.status, it.carcass, it.active); err != nil {
			return err
		}
	}
	cars := []struct {
		id, num, item, livestock, eartag string
		live, carcass                    int64
	}{
		{"01930000-0000-7000-8000-000000031001", "0001", "01930000-0000-7000-8000-000000035012", "01930000-0000-7000-8000-000000001005", "DMB-0094", 36000, 18200},
		{"01930000-0000-7000-8000-000000031002", "0002", "01930000-0000-7000-8000-000000035013", "01930000-0000-7000-8000-000000001006", "DMB-0095", 41000, 20600},
	}
	for _, c := range cars {
		if _, err := q.Exec(ctx, `INSERT INTO carcasses (id, farm_id, number, status, slaughter_batch_id, slaughter_item_id, livestock_id, eartag, slaughter_date, live_weight_g, carcass_weight_g)
			VALUES ($1, $2, 'KARKAS-' || to_char(current_date, 'YYYY-MM') || '-' || $3, 'fresh', $4, $5, $6, $7, current_date - 1, $8, $9) ON CONFLICT DO NOTHING`,
			c.id, farm, c.num, bDone, c.item, c.livestock, c.eartag, c.live, c.carcass); err != nil {
			return err
		}
		if _, err := q.Exec(ctx, `UPDATE slaughter_batch_items SET carcass_id = $2 WHERE id = $1 AND carcass_id IS NULL`, c.item, c.id); err != nil {
			return err
		}
	}
	return nil
}
