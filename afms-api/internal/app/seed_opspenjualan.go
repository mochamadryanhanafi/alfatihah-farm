package app

import (
	"context"

	"afms-api/internal/platform/db"
)

// Data contoh dev: Catatan Jasa Aqiqah & Pupuk LAMA (sebelum digabung ke Sales Order; hanya-baca). Idempoten
// (ON CONFLICT DO NOTHING). Hanya menyentuh tabel milik modul ini; customer_id merujuk customer seed penjualan
// (seed penjualan berjalan lebih dulu) atau null untuk customer yang tak dimigrasikan.
func seedOpsPenjualan(ctx context.Context, d *db.DB) error {
	q := d.Q(ctx)
	notes := []struct {
		id, number, date, customerID, customerName, kind, note string
		total                                                  int64
		items                                                  []struct {
			name, qty, unit string
			price, subtotal int64
		}
	}{
		{devUUID(87001), "NJ-LAMA-0001", "2026-02-10", seedCustPTAqiqah, "PT Aqiqah Berkah Nusantara", "aqiqah", "Paket aqiqah 2 ekor (data lama).", 4_300_000, []struct {
			name, qty, unit string
			price, subtotal int64
		}{{"Jasa Potong Aqiqah", "2", "ekor", 150_000, 300_000}, {"Domba Aqiqah", "2", "ekor", 2_000_000, 4_000_000}}},
		{devUUID(87002), "NJ-LAMA-0002", "2026-03-05", "", "Bu Lastri (pelanggan lama)", "fertilizer", "", 300_000, []struct {
			name, qty, unit string
			price, subtotal int64
		}{{"Pupuk Kandang (Kohe)", "20", "karung", 15_000, 300_000}}},
		{devUUID(87003), "NJ-LAMA-0003", "2026-04-18", seedCustHadi, "Pak Hadi Wijaya", "aqiqah", "", 150_000, []struct {
			name, qty, unit string
			price, subtotal int64
		}{{"Jasa Potong Aqiqah", "1", "ekor", 150_000, 150_000}}},
	}
	for _, n := range notes {
		var cust any
		if n.customerID != "" {
			cust = n.customerID
		}
		if _, err := q.Exec(ctx, `INSERT INTO legacy_service_notes (id, farm_id, number, date, customer_id, customer_name, kind, total_amount, note)
			VALUES ($1, $2, $3, $4::date, $5, $6, $7, $8, NULLIF($9, '')) ON CONFLICT DO NOTHING`,
			n.id, DevFarmID, n.number, n.date, cust, n.customerName, n.kind, n.total, n.note); err != nil {
			return err
		}
		for i, it := range n.items {
			if _, err := q.Exec(ctx, `INSERT INTO legacy_service_note_items (id, farm_id, note_id, seq, name, qty, unit, unit_price, subtotal_amount)
				SELECT $1, $2, $3, $4, $5, $6::numeric, $7, $8, $9
				WHERE EXISTS (SELECT 1 FROM legacy_service_notes WHERE id = $3) AND NOT EXISTS (SELECT 1 FROM legacy_service_note_items WHERE id = $1)`,
				devUUID(87100+int(n.id[len(n.id)-1]-'0')*10+i), DevFarmID, n.id, i+1, it.name, it.qty, it.unit, it.price, it.subtotal); err != nil {
				return err
			}
		}
	}
	return nil
}
