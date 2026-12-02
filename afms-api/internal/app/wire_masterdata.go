package app

import (
	"context"
	"strings"

	"afms-api/internal/modules/masterdata"
	"afms-api/internal/platform/db"
)

// Dimiliki oleh agen modul "masterdata": 6 endpoint /v1/master-data (21 dataset generik, docs/endpoints/07 §6.2).
func registerMasterData(w wireDeps) {
	registerMasterDataLookups(w.DB) // lookup generik dataset master data baru (lookups_masterdata.go)
	h := masterdata.NewHandler(masterdata.NewService(w.DB))
	for route, fn := range h.Handlers() {
		method, path, _ := strings.Cut(route, " ")
		w.Handle(method, path, fn)
	}
}

// seedMasterData mengisi contoh kecil untuk tabel baru milik master data (jenis hewan & harga, grade bobot,
// kategori pendapatan). Baris KPI dibuat trigger migrasi 0820. Idempoten; hanya menyentuh tabel milik modul ini.
// Nilai contoh mengikuti afms-web/src/lib/pengaturan/sample.ts — data dev, bukan data produksi.
func seedMasterData(ctx context.Context, d *db.DB) error {
	q := d.Q(ctx)
	farm := DevFarmID
	for _, t := range []struct {
		n          int
		code, name string
		basis      string
		price      int64
	}{{82001, "JNS-001", "Domba Jantan", "per_kg", 62000}, {82002, "JNS-002", "Domba Betina", "per_head", 2500000}} {
		if _, err := q.Exec(ctx, `INSERT INTO animal_types (id, farm_id, code, name, default_price_basis, default_price_amount)
			VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT DO NOTHING`, devUUID(t.n), farm, t.code, t.name, t.basis, t.price); err != nil {
			return err
		}
	}
	for i, g := range []struct {
		code, name string
		min        int64
		max        *int64
	}{{"GRD-001", "Grade C", 0, i64p(25000)}, {"GRD-002", "Grade B", 25000, i64p(35000)}, {"GRD-003", "Grade A", 35000, nil}} {
		if _, err := q.Exec(ctx, `INSERT INTO weight_grades (id, farm_id, code, name, min_weight_g, max_weight_g, sort_order)
			VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT DO NOTHING`, devUUID(82011+i), farm, g.code, g.name, g.min, g.max, i+1); err != nil {
			return err
		}
	}
	for i, c := range []struct{ code, name string }{
		{"PND-001", "Penjualan Ternak Hidup"}, {"PND-002", "Penjualan Karkas"}, {"PND-003", "Penjualan Potongan Daging"}, {"PND-004", "Jasa"},
	} {
		if _, err := q.Exec(ctx, `INSERT INTO revenue_categories (id, farm_id, code, name) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
			devUUID(82021+i), farm, c.code, c.name); err != nil {
			return err
		}
	}
	return nil
}

func i64p(n int64) *int64 { return &n }
