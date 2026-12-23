package masterdata

import (
	"context"
	"fmt"
	"strings"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
)

// Hook per dataset. PENTING: hook tidak boleh merujuk `catalog`/`find` (siklus inisialisasi paket).

func countOne(ctx context.Context, q db.Querier, sql string, args ...any) (int64, error) {
	var n int64
	if err := q.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
		return 0, apperr.Internal(err)
	}
	return n, nil
}

// ---- pens ------------------------------------------------------------------------------------

var penHooks = hooks{
	validate: func(sc *saveCtx) error {
		if sc.create || !sc.changed("is_active") || sc.boolean("is_active") {
			return nil
		}
		n, err := countOne(sc.ctx, sc.q, `SELECT count(*) FROM livestock WHERE farm_id = $1 AND pen_id = $2 AND status = 'active'`, sc.farmID, sc.rowID)
		if err != nil {
			return err
		}
		if n > 0 {
			return inUse(fmt.Sprintf("Kandang masih berisi %d ternak aktif. Pindahkan ternak terlebih dahulu.", n))
		}
		return nil
	},
	// Kode blok = "{kode kandang}-{nama blok}": ikut berubah saat kode kandang berubah.
	after: func(sc *saveCtx) error {
		if sc.create || !sc.changed("code") {
			return nil
		}
		code, _ := sc.in["code"].(string)
		if code == "" {
			return nil
		}
		if _, err := sc.q.Exec(sc.ctx, `UPDATE blocks SET code = $1 || '-' || name, updated_at = now() WHERE farm_id = $2 AND pen_id = $3`, code, sc.farmID, sc.rowID); err != nil {
			if db.IsUnique(err, "") {
				return dupErr("code", "Kode sudah dipakai.")
			}
			return apperr.Internal(err)
		}
		return nil
	},
}

// ---- blocks ----------------------------------------------------------------------------------

var blockHooks = hooks{
	validate: func(sc *saveCtx) error {
		penID := sc.str("pen_id")
		var penCode string
		if err := sc.q.QueryRow(sc.ctx, `SELECT code FROM pens WHERE farm_id = $1 AND id = $2 FOR SHARE`, sc.farmID, penID).Scan(&penCode); err != nil {
			return apperr.Internal(err)
		}
		pop := int64(0)
		if !sc.create {
			var err error
			if pop, err = countOne(sc.ctx, sc.q, `SELECT count(*) FROM livestock WHERE farm_id = $1 AND block_id = $2 AND status = 'active'`, sc.farmID, sc.rowID); err != nil {
				return err
			}
		}
		if c, ok := sc.num("capacity"); ok && !sc.create && sc.changed("capacity") && c < pop {
			sc.v.Add("capacity", apperr.FieldTooSmall, fmt.Sprintf("Kapasitas tidak boleh di bawah jumlah ternak saat ini (%d).", pop))
		}
		if sc.v.Failed() {
			return nil
		}
		if !sc.create && pop > 0 {
			switch {
			case sc.changed("is_quarantine"):
				return inUse(fmt.Sprintf("Status karantina tidak dapat diubah selama blok masih berisi %d ternak.", pop))
			case sc.changed("pen_id"):
				return inUse(fmt.Sprintf("Kandang blok tidak dapat diubah selama blok masih berisi %d ternak.", pop))
			case sc.changed("is_active") && !sc.boolean("is_active"):
				return inUse(fmt.Sprintf("Blok masih berisi %d ternak aktif. Pindahkan ternak terlebih dahulu.", pop))
			}
		}
		if sc.create || sc.changed("name") || sc.changed("pen_id") {
			sc.extra["code"] = penCode + "-" + sc.str("name")
		}
		return nil
	},
}

// ---- stock-categories ------------------------------------------------------------------------

var stockCategoryHooks = hooks{
	validate: func(sc *saveCtx) error {
		if sc.create || !sc.changed("kind") {
			return nil
		}
		n, err := countOne(sc.ctx, sc.q, `SELECT count(*) FROM stock_items WHERE farm_id = $1 AND category_id = $2`, sc.farmID, sc.rowID)
		if err != nil {
			return err
		}
		if n > 0 {
			return inUse(fmt.Sprintf("Jenis tidak dapat diubah karena kategori sudah dipakai oleh %d item stok.", n))
		}
		return nil
	},
}

// ---- sales-services --------------------------------------------------------------------------

// Jenis menentukan tab, kartu, dan laporan order lama (tidak dicuplik di baris SO), jadi terkunci setelah dipakai.
var salesServiceHooks = hooks{
	validate: func(sc *saveCtx) error {
		if sc.create || !sc.changed("kind") {
			return nil
		}
		n, err := countOne(sc.ctx, sc.q, `SELECT count(*) FROM sales_order_items WHERE farm_id = $1 AND service_id = $2`, sc.farmID, sc.rowID)
		if err != nil {
			return err
		}
		if n > 0 {
			return inUse(fmt.Sprintf("Jenis tidak dapat diubah karena jasa sudah dipakai di %d baris sales order.", n))
		}
		return nil
	},
}

// ---- kpi-definitions -------------------------------------------------------------------------

var kpiHooks = hooks{
	warnings: func(ctx context.Context, q db.Querier, farmID string) ([]httpx.Warning, error) {
		var total int64
		if err := q.QueryRow(ctx, `SELECT COALESCE(sum(weight), 0) FROM kpi_definitions WHERE farm_id = $1 AND is_active`, farmID).Scan(&total); err != nil {
			return nil, err
		}
		if total == 100 {
			return nil, nil
		}
		return []httpx.Warning{{Code: "kpi_weight_sum", Message: fmt.Sprintf("Total bobot KPI aktif %d; harus 100 agar skor dihitung tepat.", total)}}, nil
	},
}

// ---- weight-grades ---------------------------------------------------------------------------

var gradeHooks = hooks{
	validate: func(sc *saveCtx) error {
		min, _ := sc.num("min_weight_g")
		max, hasMax := sc.num("max_weight_g")
		if hasMax && max <= min {
			sc.v.Add("max_weight_g", apperr.FieldOutOfRange, "Bobot Maksimum harus lebih besar dari Bobot Minimum.")
			return nil
		}
		if !sc.boolean("is_active") {
			return nil
		}
		// Rentang setengah terbuka [min, max): rentang bersebelahan tidak bertumpuk; max kosong = tanpa batas atas.
		var other string
		err := sc.q.QueryRow(sc.ctx, `SELECT name FROM weight_grades
			WHERE farm_id = $1 AND is_active AND id <> COALESCE(NULLIF($2, '')::uuid, '00000000-0000-0000-0000-000000000000')
			  AND min_weight_g < COALESCE($4::bigint, 9223372036854775807) AND $3::bigint < COALESCE(max_weight_g, 9223372036854775807)
			ORDER BY min_weight_g LIMIT 1`, sc.farmID, sc.rowID, min, nullable(max, hasMax)).Scan(&other)
		if err == nil {
			sc.v.Add("min_weight_g", apperr.FieldOutOfRange, fmt.Sprintf("Rentang bobot bertumpuk dengan grade %s.", other))
		} else if !db.IsNoRows(err) {
			return apperr.Internal(err)
		}
		return nil
	},
}

func nullable(v int64, ok bool) any {
	if !ok {
		return nil
	}
	return v
}

// ---- warehouses ------------------------------------------------------------------------------

func formatKg(g int64) string {
	s := fmt.Sprintf("%d,%03d", g/1000, g%1000)
	s = strings.TrimRight(s, "0")
	return strings.TrimSuffix(s, ",")
}

var warehouseHooks = hooks{
	validate: func(sc *saveCtx) error {
		if sc.create || !sc.changed("capacity_weight_g") {
			return nil
		}
		c, _ := sc.num("capacity_weight_g")
		stock, err := countOne(sc.ctx, sc.q, `SELECT COALESCE(sum(ps.weight_g), 0)::bigint FROM product_stocks ps
			JOIN storage_locations sl ON sl.id = ps.location_id WHERE ps.farm_id = $1 AND sl.warehouse_id = $2`, sc.farmID, sc.rowID)
		if err != nil {
			return err
		}
		if c < stock {
			sc.v.Add("capacity_weight_g", apperr.FieldTooSmall, fmt.Sprintf("Kapasitas tidak boleh di bawah stok saat ini (%s kg).", formatKg(stock)))
		}
		return nil
	},
}

// ---- storage-locations -----------------------------------------------------------------------

var locationHooks = hooks{
	validate: func(sc *saveCtx) error {
		if !sc.create && !sc.changed("zone") && !sc.changed("rack") && !sc.changed("bin") && !sc.changed("warehouse_id") {
			return nil
		}
		code := sc.str("zone") + "-" + sc.str("rack")
		if bin := sc.str("bin"); bin != "" {
			code += "-" + bin
		}
		var one int
		err := sc.q.QueryRow(sc.ctx, `SELECT 1 FROM storage_locations WHERE farm_id = $1 AND warehouse_id = $2 AND code = $3
			AND id <> COALESCE(NULLIF($4, '')::uuid, '00000000-0000-0000-0000-000000000000')`, sc.farmID, sc.str("warehouse_id"), code, sc.rowID).Scan(&one)
		switch {
		case err == nil:
			return dupErr("code", "Kode sudah dipakai.")
		case !db.IsNoRows(err):
			return apperr.Internal(err)
		}
		sc.extra["code"] = code
		sc.extra["zone_name"] = sc.str("zone")
		return nil
	},
}

// ---- farms -----------------------------------------------------------------------------------

// Farm baru langsung dapat diakses pembuatnya: pembuat menjadi anggota farm baru dengan role yang sama seperti
// di farm aktif (X-Farm-Id). Tanpa ini tak seorang pun bisa menautkan user ke farm baru, karena menautkan
// keanggotaan butuh `user.manage` DI farm itu (07 §6.3.1). Tidak ada eskalasi: role yang sama, bukan role baru.
var farmHooks = hooks{
	after: func(sc *saveCtx) error {
		if !sc.create {
			return nil
		}
		p := auth.From(sc.ctx)
		if p == nil || p.UserID == "" {
			return nil
		}
		if _, err := sc.q.Exec(sc.ctx, `INSERT INTO farm_members (farm_id, user_id, role_id)
			SELECT $1, m.user_id, m.role_id FROM farm_members m
			WHERE m.farm_id = $2 AND m.user_id = $3 AND m.is_active
			ON CONFLICT (farm_id, user_id) DO NOTHING`, sc.rowID, sc.farmID, p.UserID); err != nil {
			return apperr.Internal(err)
		}
		return nil
	},
}
