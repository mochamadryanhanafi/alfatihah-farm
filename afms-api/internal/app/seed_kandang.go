package app

import (
	"context"
	"fmt"

	"afms-api/internal/platform/db"
)

// Dimiliki oleh agen modul "kandang". Data contoh KECIL tapi koheren; ID mengikuti dummy-data/_shared.json dan
// dummy-data/03-kandang-stok. Idempoten (ON CONFLICT DO NOTHING); hanya menyentuh tabel milik modul ini.

func devUUID(n int) string { return fmt.Sprintf("01930000-0000-7000-8000-%012d", n) }

func seedKandang(ctx context.Context, d *db.DB) error {
	q := d.Q(ctx)
	farm := DevFarmID

	pens := []struct {
		id        int
		name, cod string
		blocks    []string
		capacity  int
	}{
		{101, "Kandang 1", "K1", []string{"A1", "A2", "B1", "B2"}, 12},
		{102, "Kandang 2", "K2", []string{"A1", "A2", "B1", "B2"}, 12},
		{103, "Kandang 3", "K3", []string{"A1", "A2", "B1", "B2"}, 8},
	}
	blockBase := map[string]int{"K1": 201, "K2": 211, "K3": 221}
	for _, p := range pens {
		if _, err := q.Exec(ctx, `INSERT INTO pens (id, farm_id, name, code) VALUES ($1, $2, $3, $4) ON CONFLICT (id) DO NOTHING`, devUUID(p.id), farm, p.name, p.cod); err != nil {
			return err
		}
		// Blok: A1, A2, B1, B2 → id berurutan (K1: 201–204, K2: 211–214, K3: 221–224 di data contoh memakai 221, 222 …).
		for i, b := range p.blocks {
			if _, err := q.Exec(ctx, `INSERT INTO blocks (id, farm_id, pen_id, name, code, capacity) VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (id) DO NOTHING`,
				devUUID(blockBase[p.cod]+i), farm, devUUID(p.id), b, p.cod+"-"+b, p.capacity); err != nil {
				return err
			}
		}
	}
	for _, s := range []struct {
		id         int
		name, a, b string
		order      int
	}{{21201, "Pagi", "06:00", "14:00", 1}, {21202, "Siang", "14:00", "22:00", 2}, {21203, "Malam", "22:00", "06:00", 3}} {
		if _, err := q.Exec(ctx, `INSERT INTO shifts (id, farm_id, name, start_time, end_time, sort_order) VALUES ($1, $2, $3, $4::time, $5::time, $6) ON CONFLICT (id) DO NOTHING`,
			devUUID(s.id), farm, s.name, s.a, s.b, s.order); err != nil {
			return err
		}
	}
	for _, s := range []struct {
		id   int
		name string
	}{{3001, "CV Sumber Ternak Makmur"}, {3002, "CV Maju Berkah"}, {3003, "CV Pakan Nusantara"}, {3004, "CV Pakan Sejahtera"}} {
		if _, err := q.Exec(ctx, `INSERT INTO suppliers (id, farm_id, name) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, devUUID(s.id), farm, s.name); err != nil {
			return err
		}
	}
	for _, c := range []struct {
		id    int
		name  string
		kind  string
		order int
	}{{20001, "Pakan", "feed", 1}, {20002, "Obat", "medicine", 2}, {20003, "Vitamin", "vitamin", 3}, {20004, "Suplemen / Mineral", "supplement", 4}, {20005, "Lainnya", "other", 5}} {
		if _, err := q.Exec(ctx, `INSERT INTO stock_categories (id, farm_id, name, kind, sort_order) VALUES ($1, $2, $3, $4, $5) ON CONFLICT (id) DO NOTHING`,
			devUUID(c.id), farm, c.name, c.kind, c.order); err != nil {
			return err
		}
	}
	// Item dengan stok awal (dicatat sebagai penyesuaian "Stok awal" agar buku besar = saldo).
	items := []struct {
		id, cat               int
		code, name, unit, pkg string
		pkgSize               string
		supplier              int
		minQty, onHand        int64 // seperseribu satuan
		avg                   int64
	}{
		{20101, 20001, "PKN-001", "Konsentrat", "kg", "karung", "50", 3004, 100_000, 420_000, 6000},
		{20102, 20001, "PKN-002", "Rumput Odot", "kg", "", "", 0, 100_000, 180_000, 1000},
		{20103, 20001, "PKN-003", "Silase Jagung", "kg", "", "", 0, 100_000, 640_000, 1500},
		{20104, 20001, "PKN-004", "Ampas Tahu", "kg", "", "", 3003, 50_000, 35_000, 800},
		{20105, 20002, "PKN-005", "Obat Cacing", "botol", "", "", 0, 5_000, 12_000, 25_000},
		{20107, 20003, "PKN-007", "Vitamin B-Kompleks", "ml", "", "", 0, 50_000, 180_000, 350},
	}
	for i, it := range items {
		var pkg, pkgSize, sup any
		if it.pkg != "" {
			pkg, pkgSize = it.pkg, it.pkgSize
		}
		if it.supplier != 0 {
			sup = devUUID(it.supplier)
		}
		tag, err := q.Exec(ctx, `INSERT INTO stock_items (id, farm_id, code, name, category_id, unit, package_unit, package_size_qty, default_supplier_id, min_qty, on_hand_qty, avg_price, last_price, initial_last_price)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8::numeric, $9, $10::bigint / 1000.0, $11::bigint / 1000.0, $12, $12, $12) ON CONFLICT DO NOTHING`,
			devUUID(it.id), farm, it.code, it.name, devUUID(it.cat), it.unit, pkg, pkgSize, sup, it.minQty, it.onHand, it.avg)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			continue
		}
		mid := devUUID(20501 + i)
		if _, err := q.Exec(ctx, `INSERT INTO stock_movements (id, farm_id, item_id, type, source_type, source_id, date, qty, unit_price, value_amount, before_qty, after_qty, note)
			VALUES ($1, $2, $3, 'adjustment', 'adjustment', $1, '2026-11-01', $4::bigint / 1000.0, $6, $5, 0, $4::bigint / 1000.0, 'Stok awal') ON CONFLICT (id) DO NOTHING`,
			mid, farm, devUUID(it.id), it.onHand, it.onHand*it.avg/1000, it.avg); err != nil {
			return err
		}
	}
	return nil
}
