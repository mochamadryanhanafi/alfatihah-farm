package laporan

// Kelompok "Pemotongan & Gudang" (7 laporan).

func warehouseDefs() []*Def {
	return []*Def{
		{
			ID: "slaughter", Title: "Laporan Pemotongan", Group: "slaughter_warehouse",
			Description: "Batch potong: rencana, dipotong, bobot hidup, total karkas.",
			Columns: []Column{
				col("date", "Tanggal", TDate, 100), col("number", "No. Batch", TText, 160),
				statusCol("status", "Status", 130, opt("scheduled", "Dijadwalkan", toneInfo), opt("slaughtering", "Berlangsung", toneWarning),
					opt("carcass_recorded", "Karkas Dicatat", toneInfo), opt("completed", "Selesai", toneSuccess), opt("cancelled", "Dibatalkan", toneNeutral)),
				statusCol("reason", "Alasan", 110, opt("sale", "Penjualan", toneNeutral), opt("sick", "Sakit", toneWarning)),
				col("planned", "Rencana", TInteger, 90), col("done", "Dipotong", TInteger, 90),
				col("live_weight", "Bobot Hidup", TWeight, 110), col("carcass_weight", "Total Karkas", TWeight, 110), money("fee", "Biaya Jasa", 120),
			},
			Filters: []FilterDef{
				selectF("status", "Status", fopt("scheduled", "Dijadwalkan"), fopt("slaughtering", "Berlangsung"), fopt("carcass_recorded", "Karkas Dicatat"), fopt("completed", "Selesai"), fopt("cancelled", "Dibatalkan")),
				selectF("reason", "Alasan", fopt("sale", "Penjualan"), fopt("sick", "Sakit")),
			},
			Totals: []string{"planned", "done", "live_weight", "carcass_weight", "fee"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Batch"), kSum("done", "Ekor Dipotong", TInteger, "done", false), kSum("carcass", "Total Karkas", TWeight, "carcass_weight", false),
			},
			SQL: `
SELECT sb.slaughter_date, sb.number, sb.status, sb.reason, it.planned, it.done, it.live, it.carcass, sb.service_fee_total_amount
FROM slaughter_batches sb
LEFT JOIN LATERAL (
  SELECT COUNT(*)::bigint AS planned, COUNT(*) FILTER (WHERE i.status = 'slaughtered')::bigint AS done,
         COALESCE(SUM(i.live_weight_g), 0)::bigint AS live, COALESCE(SUM(i.carcass_weight_g), 0)::bigint AS carcass
  FROM slaughter_batch_items i WHERE i.batch_id = sb.id) it ON true
WHERE sb.farm_id = $1 AND ` + dr("sb.slaughter_date") + `
  AND ($5::text IS NULL OR sb.status = $5::text) AND ($6::text IS NULL OR sb.reason = $6::text)
ORDER BY sb.slaughter_date DESC, sb.number DESC`,
		},
		{
			ID: "slaughter-yield", Title: "Laporan Yield Pemotongan", Group: "slaughter_warehouse",
			Description: "Bobot hidup, karkas, kepala, kaki, jeroan, dan yield.",
			Columns: []Column{
				col("date", "Tanggal", TDate, 100), col("batch", "No. Batch", TText, 160), col("eartag", "Eartag", TText, 120),
				col("live_weight", "Bobot Hidup", TWeight, 110), col("carcass_weight", "Bobot Karkas", TWeight, 110),
				col("shrink", "Susut", TWeight, 100), col("yield", "Yield", TPercent, 90),
			},
			Totals: []string{"live_weight", "carcass_weight", "shrink"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Karkas"),
				{Key: "yield", Label: "Yield Rata-rata (tertimbang)", Type: TPercent, Calc: func(rows []Row) (any, *string, *string) {
					live := sumOf(rows, "live_weight")
					if live == 0 {
						return float64(0), nil, nil
					}
					return round(sumOf(rows, "carcass_weight")*100/live, 1), nil, nil
				}},
			},
			SQL: `
SELECT c.slaughter_date, sb.number, c.eartag, c.live_weight_g, c.carcass_weight_g, (c.live_weight_g - c.carcass_weight_g),
  round(c.carcass_weight_g * 100.0 / c.live_weight_g, 1)::float8
FROM carcasses c JOIN slaughter_batches sb ON sb.id = c.slaughter_batch_id
WHERE c.farm_id = $1 AND sb.status <> 'cancelled' AND ` + dr("c.slaughter_date") + `
ORDER BY c.slaughter_date DESC, sb.number DESC, c.eartag`,
		},
		{
			ID: "carcasses", Title: "Laporan Karkas", Group: "slaughter_warehouse",
			Description: "Karkas pada periode: ternak asal, bobot, dan status.",
			Columns: []Column{
				col("date", "Tanggal Potong", TDate, 110), col("number", "No. Karkas", TText, 160), col("eartag", "Eartag Asal", TText, 120),
				col("batch", "No. Batch", TText, 160), col("live_weight", "Bobot Hidup", TWeight, 110), col("carcass_weight", "Bobot Karkas", TWeight, 110),
				statusCol("status", "Status", 110, opt("fresh", "Segar", toneInfo), opt("stored", "Tersimpan", toneSuccess), opt("processed", "Diproses", toneNeutral),
					opt("shipped", "Dikirim", toneNeutral), opt("rejected", "Ditolak", toneDanger)),
				col("location", "Lokasi", TText, 110),
			},
			Filters: []FilterDef{selectF("status", "Status", fopt("fresh", "Segar"), fopt("stored", "Tersimpan"), fopt("processed", "Diproses"), fopt("shipped", "Dikirim"), fopt("rejected", "Ditolak"))},
			Totals:  []string{"live_weight", "carcass_weight"},
			KPIs:    []KPIDef{kCount("count", "Jumlah Karkas"), kSum("carcass", "Total Bobot Karkas", TWeight, "carcass_weight", false)},
			SQL: `
SELECT c.slaughter_date, c.number, c.eartag, sb.number, c.live_weight_g, c.carcass_weight_g, c.status, sl.code
FROM carcasses c JOIN slaughter_batches sb ON sb.id = c.slaughter_batch_id LEFT JOIN storage_locations sl ON sl.id = c.location_id
WHERE c.farm_id = $1 AND ` + dr("c.slaughter_date") + ` AND ($5::text IS NULL OR c.status = $5::text)
ORDER BY c.slaughter_date DESC, c.number DESC`,
		},
		{
			ID: "cold-storage-stock", Title: "Laporan Stok Cold Storage", Group: "slaughter_warehouse", Snapshot: true,
			Description: "Stok produk yang masih ada: lokasi, bobot, kedaluwarsa.",
			Columns: []Column{
				col("number", "No. Stok", TText, 100), col("product", "Produk", TText, 170), col("category", "Kategori", TText, 120), col("location", "Lokasi", TText, 160),
				col("qty", "Jumlah", TNumber, 90), col("weight", "Bobot", TWeight, 100), col("received_on", "Diterima", TDate, 100), col("expires_on", "Kedaluwarsa", TDate, 110),
				money("cost_per_kg", "HPP per kg", 120), money("value", "Nilai Stok", 130),
			},
			Filters: []FilterDef{lookupF("product_id", "Produk", "products"), lookupF("location_id", "Lokasi", "storage-locations")},
			Totals:  []string{"weight", "value"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Stok"), kSum("weight", "Total Bobot", TWeight, "weight", false), kSum("value", "Nilai Stok", TMoney, "value", true),
			},
			Tone: func(r Row) map[string]string {
				if d, ok := r.DaysUntil("expires_on"); ok {
					switch {
					case d < 0:
						return map[string]string{"expires_on": toneDanger}
					case d <= 7:
						return map[string]string{"expires_on": toneWarning}
					}
				}
				return nil
			},
			SQL: `
SELECT ps.number, pt.name, pt.category_name, COALESCE(w.name || ' / ' || sl.code, ''), ps.qty::float8, ps.weight_g, ps.received_on, ps.expires_on,
  ps.cost_per_kg_price, CASE WHEN ps.cost_per_kg_price IS NOT NULL THEN round(ps.weight_g / 1000.0 * ps.cost_per_kg_price)::bigint END
FROM product_stocks ps
JOIN product_types pt ON pt.id = ps.product_type_id
LEFT JOIN storage_locations sl ON sl.id = ps.location_id
LEFT JOIN warehouses w ON w.id = sl.warehouse_id
WHERE ps.farm_id = $1 AND (ps.weight_g > 0 OR ps.qty > 0)
  AND ($5::text IS NULL OR ps.product_type_id::text = $5::text) AND ($6::text IS NULL OR ps.location_id::text = $6::text)
ORDER BY pt.name, ps.expires_on, ps.number`,
		},
		{
			ID: "warehouse-movements", Title: "Laporan Mutasi Stok Gudang", Group: "slaughter_warehouse",
			Description: "Penerimaan, pengiriman, penyesuaian, dan opname stok.",
			Columns: []Column{
				col("at", "Waktu", TDateTime, 150), col("number", "No. Stok", TText, 100), col("product", "Produk", TText, 160),
				statusCol("type", "Jenis", 130, opt("receipt", "Penerimaan", toneSuccess), opt("transfer", "Pindah Lokasi", toneInfo), opt("adjustment", "Penyesuaian", toneWarning),
					opt("process_out", "Proses Keluar", toneNeutral), opt("process_in", "Proses Masuk", toneNeutral), opt("shipment", "Pengiriman", toneNeutral)),
				col("qty_delta", "Perubahan Jumlah", TNumber, 130), col("weight_delta", "Perubahan Bobot", TWeight, 130), col("balance", "Saldo Bobot", TWeight, 110),
				col("from", "Dari", TText, 90), col("to", "Ke", TText, 90), col("actor", "Petugas", TText, 130), col("ref", "Rujukan", TText, 150), col("note", "Catatan", TText, 180),
			},
			Filters: []FilterDef{
				selectF("type", "Jenis", fopt("receipt", "Penerimaan"), fopt("transfer", "Pindah Lokasi"), fopt("adjustment", "Penyesuaian"), fopt("process_out", "Proses Keluar"), fopt("process_in", "Proses Masuk"), fopt("shipment", "Pengiriman")),
				lookupF("product_id", "Produk", "products"),
			},
			Totals: []string{"weight_delta"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Mutasi"),
				kSumIf("in", "Bobot Masuk", TWeight, "weight_delta", false, func(r Row) bool { return r.Int("weight_delta") > 0 }, nil, ""),
			},
			SQL: `
SELECT pm.occurred_at, ps.number, pt.name, pm.type, pm.qty_delta::float8, pm.weight_delta_g, pm.balance_weight_g, fl.code, tl.code, pm.actor_name, pm.ref_number, pm.note
FROM product_movements pm
JOIN product_stocks ps ON ps.id = pm.product_stock_id
JOIN product_types pt ON pt.id = ps.product_type_id
LEFT JOIN storage_locations fl ON fl.id = pm.from_location_id
LEFT JOIN storage_locations tl ON tl.id = pm.to_location_id
WHERE pm.farm_id = $1 AND ` + drTS("pm.occurred_at") + `
  AND ($5::text IS NULL OR pm.type = $5::text) AND ($6::text IS NULL OR ps.product_type_id::text = $6::text)
ORDER BY pm.occurred_at DESC, pm.seq DESC`,
		},
		{
			ID: "expiry", Title: "Laporan Expired & Hampir Expired", Group: "slaughter_warehouse", Snapshot: true,
			Description: "Stok yang sudah atau segera kedaluwarsa.",
			Columns: []Column{
				col("number", "No. Stok", TText, 100), col("product", "Produk", TText, 170), col("location", "Lokasi", TText, 160),
				col("weight", "Bobot", TWeight, 100), col("expires_on", "Kedaluwarsa", TDate, 110), col("days_left", "Sisa Hari", TInteger, 90),
				statusCol("status", "Status", 120, opt("expired", "Sudah Kedaluwarsa", toneDanger), opt("soon", "Segera (≤ 7 hari)", toneWarning)),
			},
			Filters: []FilterDef{selectF("status", "Status", fopt("expired", "Sudah Kedaluwarsa"), fopt("soon", "Segera (≤ 7 hari)"))},
			Totals:  []string{"weight"},
			KPIs: []KPIDef{
				kCountIf("expired", "Sudah Kedaluwarsa", func(r Row) bool { return r.Str("status") == "expired" }, "", toneDanger),
				kCountIf("soon", "Segera Kedaluwarsa", func(r Row) bool { return r.Str("status") == "soon" }, "dalam 7 hari", toneWarning),
				kSum("weight", "Total Bobot", TWeight, "weight", false),
			},
			Tone: func(r Row) map[string]string {
				if r.Str("status") == "expired" {
					return map[string]string{"expires_on": toneDanger, "days_left": toneDanger}
				}
				return map[string]string{"expires_on": toneWarning}
			},
			SQL: `
SELECT ps.number, pt.name, COALESCE(w.name || ' / ' || sl.code, ''), ps.weight_g, ps.expires_on, (ps.expires_on - $4::date),
  CASE WHEN ps.expires_on < $4::date THEN 'expired' ELSE 'soon' END
FROM product_stocks ps
JOIN product_types pt ON pt.id = ps.product_type_id
LEFT JOIN storage_locations sl ON sl.id = ps.location_id
LEFT JOIN warehouses w ON w.id = sl.warehouse_id
WHERE ps.farm_id = $1 AND ps.weight_g > 0 AND ps.expires_on <= $4::date + 7
  AND ($5::text IS NULL OR (CASE WHEN ps.expires_on < $4::date THEN 'expired' ELSE 'soon' END) = $5::text)
ORDER BY ps.expires_on, ps.number`,
		},
		{
			ID: "shipments", Title: "Laporan Pengiriman", Group: "slaughter_warehouse",
			Description: "Jumlah dan bobot dikirim dibanding diterima customer.",
			Columns: []Column{
				col("date", "Tanggal", TDate, 100), col("number", "No. Kirim", TText, 160), col("dn_number", "No. Surat Jalan", TText, 150), col("customer", "Customer", TText, 170),
				statusCol("status", "Status", 140, opt("not_departed", "Belum Berangkat", toneNeutral), opt("in_transit", "Dalam Perjalanan", toneInfo),
					opt("received", "Diterima", toneSuccess), opt("completed", "Selesai", toneSuccess), opt("cancelled", "Dibatalkan", toneNeutral)),
				col("departed_at", "Berangkat", TDateTime, 150), col("received_at", "Diterima Pada", TDateTime, 150),
				col("sent_qty", "Jumlah Dikirim", TNumber, 120), col("sent_weight", "Bobot Dikirim", TWeight, 120),
				col("received_qty", "Jumlah Diterima", TNumber, 130), col("received_weight", "Bobot Diterima", TWeight, 130),
				col("qty_diff", "Selisih Jumlah", TNumber, 120), col("weight_diff", "Selisih Bobot", TWeight, 120), col("has_variance", "Ada Selisih", TBoolean, 100),
			},
			Filters: []FilterDef{
				selectF("status", "Status", fopt("not_departed", "Belum Berangkat"), fopt("in_transit", "Dalam Perjalanan"), fopt("received", "Diterima"), fopt("completed", "Selesai"), fopt("cancelled", "Dibatalkan")),
				lookupF("customer_id", "Customer", "customers"),
			},
			Totals: []string{"sent_weight", "received_weight", "weight_diff"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Pengiriman"), kSum("sent", "Bobot Dikirim", TWeight, "sent_weight", false),
				kCountIf("variance", "Ada Selisih", func(r Row) bool { return r.Bool("has_variance") }, "perlu ditinjau", toneDanger),
			},
			Tone: func(r Row) map[string]string {
				if r.Bool("has_variance") {
					return map[string]string{"qty_diff": toneDanger, "weight_diff": toneDanger, "has_variance": toneDanger}
				}
				return nil
			},
			SQL: `
SELECT dn.date, sh.number, dn.number, c.name, sh.status, sh.departed_at, sh.received_at, it.q, it.w,
  sh.received_qty::float8, sh.received_weight_g, sh.qty_diff::float8, sh.weight_diff_g, sh.has_variance
FROM shipments sh
JOIN delivery_notes dn ON dn.id = sh.delivery_note_id
JOIN customers c ON c.id = dn.customer_id
LEFT JOIN LATERAL (SELECT SUM(qty)::float8 AS q, SUM(weight_g)::bigint AS w FROM delivery_note_items WHERE delivery_note_id = dn.id) it ON true
WHERE sh.farm_id = $1 AND ` + dr("dn.date") + `
  AND ($5::text IS NULL OR sh.status = $5::text) AND ($6::text IS NULL OR dn.customer_id::text = $6::text)
ORDER BY dn.date DESC, dn.number DESC`,
		},
	}
}
