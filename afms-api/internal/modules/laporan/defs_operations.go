package laporan

// Kelompok "Operasional" (12 laporan).

var timeSlotOptions = []Option{
	opt("morning", "Pagi", toneNeutral), opt("midday", "Siang", toneNeutral), opt("evening", "Sore", toneNeutral), opt("night", "Malam", toneNeutral),
}

var supplyStatusOptions = []Option{opt("sufficient", "Cukup", toneSuccess), opt("low", "Menipis", toneWarning), opt("empty", "Habis", toneDanger)}

func operationsDefs() []*Def {
	return []*Def{
		{
			ID: "pens", Title: "Laporan Kandang", Group: "operations", Snapshot: true,
			Description: "Kapasitas, populasi, utilisasi, sakit, karantina, kematian.",
			Columns: []Column{
				col("pen", "Kandang", TText, 150), col("capacity", "Kapasitas", TInteger, 90), col("population", "Populasi", TInteger, 90),
				col("utilization", "Utilisasi", TPercent, 90), col("sick", "Sakit", TInteger, 70), col("quarantine", "Karantina", TInteger, 90),
				col("dead", "Kematian", TInteger, 90),
			},
			Totals: []string{"capacity", "population", "sick", "quarantine", "dead"},
			KPIs: []KPIDef{
				kSum("population", "Populasi", TInteger, "population", false), kSum("capacity", "Kapasitas", TInteger, "capacity", false),
				kSum("sick", "Sakit", TInteger, "sick", false), kSum("dead", "Kematian (periode)", TInteger, "dead", false),
			},
			Tone: func(r Row) map[string]string {
				if r.Nil("utilization") {
					return nil
				}
				switch u := r.Float("utilization"); {
				case u > 100:
					return map[string]string{"utilization": toneDanger}
				case u >= 90:
					return map[string]string{"utilization": toneWarning}
				}
				return nil
			},
			SQL: `
SELECT t.name, t.cap, t.pop, CASE WHEN t.cap > 0 THEN round(t.pop * 100.0 / t.cap, 1)::float8 END, t.sick, t.quar, t.dead
FROM (
  SELECT p.id, p.name,
    COALESCE((SELECT SUM(b.capacity) FROM blocks b WHERE b.pen_id = p.id AND b.is_active), 0)::bigint AS cap,
    (SELECT COUNT(*) FROM livestock l WHERE l.pen_id = p.id AND l.status = 'active')::bigint AS pop,
    (SELECT COUNT(*) FROM livestock l WHERE l.pen_id = p.id AND l.status = 'active' AND l.condition = 'sick')::bigint AS sick,
    (SELECT COUNT(*) FROM livestock l WHERE l.pen_id = p.id AND l.status = 'active' AND l.is_quarantined)::bigint AS quar,
    (SELECT COUNT(*) FROM mortalities m JOIN livestock lm ON lm.id = m.livestock_id LEFT JOIN livestock_exits x ON x.id = m.exit_id
       WHERE m.farm_id = $1 AND COALESCE(x.origin_pen_id, lm.pen_id) = p.id AND ` + dr("m.date") + `)::bigint AS dead
  FROM pens p WHERE p.farm_id = $1 AND p.is_active
) t ORDER BY t.name`,
		},
		{
			ID: "pen-transfers", Title: "Laporan Mutasi Kandang", Group: "operations",
			Description: "Mutasi antar kandang: asal, tujuan, jumlah, dan status.",
			Columns: []Column{
				col("date", "Tanggal", TDate, 100), col("number", "No. Mutasi", TText, 160),
				statusCol("type", "Tipe", 110, opt("pen", "Antar Kandang", toneNeutral), opt("block", "Antar Blok", toneNeutral), opt("animal", "Per Ternak", toneNeutral)),
				col("source", "Asal", TText, 170), col("dest", "Tujuan", TText, 170), col("count", "Jumlah", TInteger, 80),
				statusCol("reason", "Alasan", 110, opt("separation", "Pemisahan", toneNeutral), opt("capacity", "Kapasitas", toneNeutral), opt("quarantine", "Karantina", toneWarning), opt("other", "Lainnya", toneNeutral)),
				statusCol("quarantine_effect", "Efek Karantina", 130, opt("none", "Tidak Ada", toneNeutral), opt("started", "Mulai Karantina", toneWarning), opt("ended", "Selesai Karantina", toneSuccess)),
				statusCol("status", "Status", 110, opt("recorded", "Tercatat", toneInfo), opt("sent", "Terkirim", toneSuccess)),
			},
			Filters: []FilterDef{
				selectF("type", "Tipe", fopt("pen", "Antar Kandang"), fopt("block", "Antar Blok"), fopt("animal", "Per Ternak")),
				selectF("reason", "Alasan", fopt("separation", "Pemisahan"), fopt("capacity", "Kapasitas"), fopt("quarantine", "Karantina"), fopt("other", "Lainnya")),
				lookupF("pen_id", "Kandang (asal atau tujuan)", "pens"),
			},
			Totals: []string{"count"},
			KPIs:   []KPIDef{kCount("count", "Jumlah Mutasi"), kSum("animals", "Ternak Dipindah", TInteger, "count", false)},
			SQL: `
SELECT t.date, t.number, t.type, sp.name || COALESCE(' / ' || sb.name, ''), dp.name || COALESCE(' / ' || db.name, ''),
  t.livestock_count, t.reason, t.quarantine_effect, t.status
FROM transfers t
JOIN pens sp ON sp.id = t.source_pen_id LEFT JOIN blocks sb ON sb.id = t.source_block_id
JOIN pens dp ON dp.id = t.dest_pen_id LEFT JOIN blocks db ON db.id = t.dest_block_id
WHERE t.farm_id = $1 AND ` + dr("t.date") + `
  AND ($5::text IS NULL OR t.type = $5::text)
  AND ($6::text IS NULL OR t.reason = $6::text)
  AND ($7::text IS NULL OR t.source_pen_id::text = $7::text OR t.dest_pen_id::text = $7::text)
ORDER BY t.date DESC, t.number DESC`,
		},
		{
			ID: "shift-handovers", Title: "Laporan Serah Terima Shift", Group: "operations",
			Description: "Jumlah sistem dibanding hitung fisik dan selisihnya.",
			Columns: []Column{
				col("date", "Tanggal", TDate, 100), col("number", "No. Serah Terima", TText, 190), col("time", "Jam", TText, 70),
				col("from_shift", "Shift Asal", TText, 110), col("to_shift", "Shift Tujuan", TText, 110), col("pen", "Kandang", TText, 120), col("block", "Blok", TText, 120),
				col("system", "Sistem", TInteger, 80), col("physical", "Fisik", TInteger, 80), col("diff", "Selisih", TInteger, 80),
				col("sick", "Sakit", TInteger, 70), col("quarantine", "Karantina", TInteger, 90), col("dead", "Mati", TInteger, 70),
				statusCol("feed", "Pakan", 100, supplyStatusOptions...), statusCol("water", "Air", 100, supplyStatusOptions...),
				col("giver", "Pemberi", TText, 130), col("receiver", "Penerima", TText, 130),
			},
			Filters: []FilterDef{lookupF("pen_id", "Kandang", "pens")},
			Totals:  []string{"system", "physical", "diff", "sick", "quarantine", "dead"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Serah Terima"), kSum("diff", "Total Selisih", TInteger, "diff", false),
				kCountIf("with_diff", "Ada Selisih", func(r Row) bool { return r.Int("diff") != 0 }, "perlu ditinjau", toneDanger),
			},
			Tone: func(r Row) map[string]string {
				if r.Int("diff") != 0 {
					return map[string]string{"diff": toneDanger}
				}
				return nil
			},
			SQL: `
SELECT h.date, h.number, h.handover_time, fs.name, ts.name, p.name, COALESCE(b.name, 'Seluruh kandang'),
  h.system_count, h.physical_count, h.difference, h.sick_count, h.quarantine_count, h.dead_count, h.feed_status, h.water_status, gu.name, ru.name
FROM handovers h
JOIN shifts fs ON fs.id = h.from_shift_id JOIN shifts ts ON ts.id = h.to_shift_id
JOIN pens p ON p.id = h.pen_id LEFT JOIN blocks b ON b.id = h.block_id
JOIN users gu ON gu.id = h.giver_id JOIN users ru ON ru.id = h.receiver_id
WHERE h.farm_id = $1 AND ` + dr("h.date") + ` AND ($5::text IS NULL OR h.pen_id::text = $5::text)
ORDER BY h.date DESC, h.handover_time DESC, h.number DESC`,
		},
		{
			ID: "feed", Title: "Laporan Pakan", Group: "operations",
			Description: "Pembelian dan pemakaian pakan per item dan kandang.",
			Columns: []Column{
				col("item", "Item", TText, 170), col("pen", "Kandang", TText, 130), col("unit", "Satuan", TText, 80),
				col("purchased", "Pembelian", TNumber, 100), col("used", "Pemakaian", TNumber, 100),
				money("purchase_value", "Nilai Pembelian", 130), money("used_value", "Nilai Pemakaian", 130),
			},
			Filters: []FilterDef{lookupF("item_id", "Item", "stock-items"), lookupF("pen_id", "Kandang", "pens")},
			Totals:  []string{"purchase_value", "used_value"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Baris"), kSum("purchase_value", "Nilai Pembelian", TMoney, "purchase_value", true),
				kSum("used_value", "Nilai Pemakaian", TMoney, "used_value", true),
			},
			SQL: `
SELECT i.name, COALESCE(p.name, 'Tanpa kandang'), i.unit,
  COALESCE(SUM(m.qty) FILTER (WHERE m.type = 'purchase' AND m.qty > 0), 0)::float8,
  COALESCE(-SUM(m.qty) FILTER (WHERE m.type = 'usage' AND m.qty < 0), 0)::float8,
  COALESCE(SUM(m.value_amount) FILTER (WHERE m.type = 'purchase' AND m.qty > 0), 0)::bigint,
  COALESCE(SUM(m.value_amount) FILTER (WHERE m.type = 'usage' AND m.qty < 0), 0)::bigint
FROM stock_movements m
JOIN stock_items i ON i.id = m.item_id
JOIN stock_categories c ON c.id = i.category_id
LEFT JOIN pens p ON p.id = m.pen_id
WHERE m.farm_id = $1 AND m.deleted_at IS NULL AND c.kind = 'feed' AND ` + dr("m.date") + `
  AND ($5::text IS NULL OR m.item_id::text = $5::text) AND ($6::text IS NULL OR m.pen_id::text = $6::text)
GROUP BY i.id, i.name, i.unit, p.id, p.name
ORDER BY i.name, p.name NULLS LAST`,
		},
		{
			ID: "team-performance", Title: "Laporan Performa Tim Kandang", Group: "operations",
			Description: "Tugas, ketepatan waktu, dan aktivitas per ABK.",
			Columns: []Column{
				col("employee", "ABK", TText, 150), col("position", "Jabatan", TText, 130), col("total", "Total Tugas", TInteger, 100),
				col("done", "Selesai", TInteger, 80), col("on_time", "Tepat Waktu", TInteger, 100), col("late", "Terlambat", TInteger, 90),
				col("overdue", "Lewat Tanggal", TInteger, 110), col("completion", "Penyelesaian", TPercent, 110), col("punctuality", "Ketepatan Waktu", TPercent, 130),
			},
			Filters: []FilterDef{lookupF("employee_id", "ABK", "employees")},
			Totals:  []string{"total", "done", "on_time", "late", "overdue"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah ABK"), kSum("total", "Total Tugas", TInteger, "total", false), kAvg("completion", "Rata-rata Penyelesaian", TPercent, "completion"),
			},
			Tone: func(r Row) map[string]string {
				if r.Int("overdue") > 0 {
					return map[string]string{"overdue": toneDanger}
				}
				return nil
			},
			SQL: `
SELECT t.name, t.position, t.total, t.done, t.on_time, t.late, t.overdue,
  CASE WHEN t.total > 0 THEN round(t.done * 100.0 / t.total, 1)::float8 END,
  CASE WHEN t.done > 0 THEN round(t.on_time * 100.0 / t.done, 1)::float8 END
FROM (
  SELECT e.id, e.name, COALESCE(po.name, '') AS position,
    COUNT(tk.id)::bigint AS total,
    COUNT(tk.id) FILTER (WHERE tk.status IN ('completed', 'verified'))::bigint AS done,
    COUNT(tk.id) FILTER (WHERE tk.status IN ('completed', 'verified') AND tk.is_on_time)::bigint AS on_time,
    COUNT(tk.id) FILTER (WHERE tk.status IN ('completed', 'verified') AND tk.is_on_time IS FALSE)::bigint AS late,
    COUNT(tk.id) FILTER (WHERE tk.status NOT IN ('completed', 'verified') AND tk.task_date < $4::date)::bigint AS overdue
  FROM employees e
  LEFT JOIN positions po ON po.id = e.position_id
  LEFT JOIN task_assignees a ON a.employee_id = e.id
  LEFT JOIN tasks tk ON tk.id = a.task_id AND tk.farm_id = e.farm_id AND tk.status <> 'cancelled' AND ` + dr("tk.task_date") + `
  WHERE e.farm_id = $1 AND e.status = 'active' AND ($5::text IS NULL OR e.id::text = $5::text)
  GROUP BY e.id, e.name, po.name
) t ORDER BY t.name`,
		},
		{
			ID: "payroll", Title: "Laporan Gaji Tim Kandang", Group: "operations", MoneyOnly: true, MoneyPerm: PermPayroll,
			Description: "Slip gaji: pokok, insentif, lembur, potongan, total.",
			Columns: []Column{
				col("month", "Bulan", TText, 90), col("employee", "ABK", TText, 150),
				statusCol("status", "Status", 110, opt("draft", "Draft", toneNeutral), opt("approved", "Disetujui", toneInfo), opt("paid", "Dibayar", toneSuccess)),
				money("base", "Gaji Pokok", 120), money("incentive", "Insentif", 110), money("overtime", "Lembur", 110),
				money("bonus", "Bonus Performa", 130), money("deduction", "Potongan", 110), money("total", "Total", 130),
				col("paid_date", "Tanggal Bayar", TDate, 110),
				statusCol("method", "Metode", 100, opt("transfer", "Transfer", toneNeutral), opt("cash", "Tunai", toneNeutral)),
			},
			Filters: []FilterDef{
				selectF("status", "Status", fopt("draft", "Draft"), fopt("approved", "Disetujui"), fopt("paid", "Dibayar")),
				lookupF("employee_id", "ABK", "employees"),
			},
			Totals: []string{"base", "incentive", "overtime", "bonus", "deduction", "total"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Slip"), kSum("total", "Total Gaji", TMoney, "total", true),
				kSumIf("paid", "Sudah Dibayar", TMoney, "total", true, func(r Row) bool { return r.Str("status") == "paid" }, nil, ""),
			},
			SQL: `
SELECT pr.month, e.name, pr.status, l.base, l.incentive, l.overtime, l.bonus, l.deduction,
  (l.base + l.incentive + l.overtime + l.bonus - l.deduction), pr.paid_date, pr.payment_method
FROM payrolls pr
JOIN employees e ON e.id = pr.employee_id
LEFT JOIN LATERAL (
  SELECT COALESCE(SUM(amount) FILTER (WHERE kind = 'base_salary'), 0)::bigint AS base,
         COALESCE(SUM(amount) FILTER (WHERE kind = 'incentive'), 0)::bigint AS incentive,
         COALESCE(SUM(amount) FILTER (WHERE kind = 'overtime'), 0)::bigint AS overtime,
         COALESCE(SUM(amount) FILTER (WHERE kind = 'performance_bonus'), 0)::bigint AS bonus,
         COALESCE(SUM(amount) FILTER (WHERE kind = 'deduction'), 0)::bigint AS deduction
  FROM payroll_lines pl WHERE pl.payroll_id = pr.id) l ON true
WHERE pr.farm_id = $1
  AND ($2::date IS NULL OR pr.month >= to_char($2::date, 'YYYY-MM')) AND ($3::date IS NULL OR pr.month <= to_char($3::date, 'YYYY-MM'))
  AND ($5::text IS NULL OR pr.status = $5::text) AND ($6::text IS NULL OR pr.employee_id::text = $6::text)
ORDER BY pr.month DESC, e.name`,
		},
		{
			ID: "feed-stock-card", Title: "Laporan Kartu Stok Pakan", Group: "operations",
			Description: "Stok awal, masuk, terpakai, dan sisa per item per hari.",
			Columns: []Column{
				col("date", "Tanggal", TDate, 100), col("item", "Item", TText, 170), col("unit", "Satuan", TText, 80),
				col("opening", "Stok Awal", TNumber, 100), col("in", "Masuk", TNumber, 100), col("out", "Terpakai", TNumber, 100), col("balance", "Sisa", TNumber, 100),
			},
			Filters: []FilterDef{lookupF("item_id", "Item", "stock-items")},
			KPIs:    []KPIDef{kCount("count", "Jumlah Baris")},
			SQL: `
WITH d AS (
  SELECT m.item_id, m.date,
    SUM(m.qty) FILTER (WHERE m.qty > 0) AS qin, -SUM(m.qty) FILTER (WHERE m.qty < 0) AS qout, SUM(m.qty) AS net
  FROM stock_movements m WHERE m.farm_id = $1 AND m.deleted_at IS NULL GROUP BY m.item_id, m.date
), c AS (
  SELECT d.*, SUM(d.net) OVER (PARTITION BY d.item_id ORDER BY d.date) AS bal FROM d
)
SELECT c.date, i.name, i.unit, (c.bal - c.net)::float8, COALESCE(c.qin, 0)::float8, COALESCE(c.qout, 0)::float8, c.bal::float8
FROM c JOIN stock_items i ON i.id = c.item_id JOIN stock_categories cat ON cat.id = i.category_id
WHERE cat.kind = 'feed' AND ` + dr("c.date") + ` AND ($5::text IS NULL OR c.item_id::text = $5::text)
ORDER BY i.name, c.date`,
		},
		{
			ID: "feed-purchases", Title: "Laporan Pembelian Pakan", Group: "operations",
			Description: "Pembelian pakan dan obat: jumlah, harga, supplier.",
			Columns: []Column{
				col("date", "Tanggal", TDate, 100), col("invoice_no", "No. Faktur", TText, 130), col("supplier", "Supplier", TText, 150),
				col("item", "Item", TText, 170), col("category", "Kategori", TText, 120), col("qty", "Jumlah", TNumber, 90), col("unit", "Satuan", TText, 80),
				money("unit_price", "Harga Satuan", 120), money("amount", "Nilai", 130),
				statusCol("payment_status", "Status Bayar", 130, opt("unpaid", "Belum Dibayar", toneWarning), opt("paid", "Lunas", toneSuccess)),
				col("pen", "Kandang", TText, 120),
			},
			Filters: []FilterDef{
				lookupF("supplier_id", "Supplier", "suppliers"),
				selectF("payment_status", "Status Bayar", fopt("unpaid", "Belum Dibayar"), fopt("paid", "Lunas")),
				lookupF("item_id", "Item", "stock-items"),
			},
			Totals: []string{"amount"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Baris"), kSum("amount", "Total Pembelian", TMoney, "amount", true),
				kSumIf("unpaid", "Belum Dibayar", TMoney, "amount", true, func(r Row) bool { return r.Str("payment_status") == "unpaid" }, nil, toneWarning),
			},
			SQL: `
SELECT sp.delivery_date, sp.invoice_no, s.name, i.name, c.name, pi.qty::float8, i.unit, pi.unit_price, pi.line_amount, sp.payment_status, p.name
FROM stock_purchase_items pi
JOIN stock_purchases sp ON sp.id = pi.purchase_id
JOIN stock_items i ON i.id = pi.item_id
JOIN stock_categories c ON c.id = i.category_id
LEFT JOIN suppliers s ON s.id = sp.supplier_id
LEFT JOIN pens p ON p.id = sp.pen_id
WHERE sp.farm_id = $1 AND sp.deleted_at IS NULL AND ` + dr("sp.delivery_date") + `
  AND ($5::text IS NULL OR sp.supplier_id::text = $5::text) AND ($6::text IS NULL OR sp.payment_status = $6::text)
  AND ($7::text IS NULL OR pi.item_id::text = $7::text)
ORDER BY sp.delivery_date DESC, sp.invoice_no, pi.position`,
		},
		{
			ID: "feeding", Title: "Laporan Pemberian Pakan", Group: "operations",
			Description: "Pemakaian pakan harian per kandang dan waktu pemberian.",
			Columns: []Column{
				col("date", "Tanggal", TDate, 100), col("number", "No. Pakan", TText, 160), statusCol("time_slot", "Waktu", 90, timeSlotOptions...),
				col("pen", "Kandang", TText, 120), col("block", "Blok", TText, 90), col("item", "Item", TText, 170), col("qty", "Jumlah", TNumber, 90),
				col("unit", "Satuan", TText, 80), money("value", "Nilai", 120), col("officer", "Petugas", TText, 130), col("purpose", "Tujuan", TText, 150),
			},
			Filters: []FilterDef{
				lookupF("pen_id", "Kandang", "pens"),
				selectF("time_slot", "Waktu", fopt("morning", "Pagi"), fopt("midday", "Siang"), fopt("evening", "Sore"), fopt("night", "Malam")),
				lookupF("item_id", "Item", "stock-items"),
			},
			Totals: []string{"value"},
			KPIs:   []KPIDef{kCount("count", "Jumlah Baris"), kSum("value", "Nilai Pakan", TMoney, "value", true)},
			SQL: `
SELECT f.date, f.number, f.time_slot, p.name, b.name, i.name, fi.qty::float8, i.unit, fi.value_amount, u.name, f.purpose
FROM feeding_items fi
JOIN feedings f ON f.id = fi.feeding_id
JOIN stock_items i ON i.id = fi.item_id
JOIN pens p ON p.id = f.pen_id
LEFT JOIN blocks b ON b.id = f.block_id
JOIN users u ON u.id = f.officer_id
WHERE f.farm_id = $1 AND fi.deleted_at IS NULL AND ` + dr("f.date") + `
  AND ($5::text IS NULL OR f.pen_id::text = $5::text) AND ($6::text IS NULL OR f.time_slot = $6::text)
  AND ($7::text IS NULL OR fi.item_id::text = $7::text)
ORDER BY f.date DESC, f.number DESC, fi.position`,
		},
		{
			ID: "feeding-daily", Title: "Rekap Pemberian Pakan per Hari", Group: "operations",
			Description: "Total tiap jenis pakan per hari beserta nilainya.",
			Columns: []Column{
				col("date", "Tanggal", TDate, 100), col("item", "Item", TText, 170), col("unit", "Satuan", TText, 80),
				col("qty", "Jumlah", TNumber, 100), money("value", "Nilai", 130),
			},
			Filters: []FilterDef{lookupF("item_id", "Item", "stock-items"), lookupF("pen_id", "Kandang", "pens")},
			Totals:  []string{"value"},
			KPIs:    []KPIDef{kCount("count", "Jumlah Baris"), kSum("value", "Nilai Pakan", TMoney, "value", true)},
			SQL: `
SELECT f.date, i.name, i.unit, SUM(fi.qty)::float8, SUM(fi.value_amount)::bigint
FROM feeding_items fi JOIN feedings f ON f.id = fi.feeding_id JOIN stock_items i ON i.id = fi.item_id
WHERE f.farm_id = $1 AND fi.deleted_at IS NULL AND ` + dr("f.date") + `
  AND ($5::text IS NULL OR fi.item_id::text = $5::text) AND ($6::text IS NULL OR f.pen_id::text = $6::text)
GROUP BY f.date, i.id, i.name, i.unit ORDER BY f.date DESC, i.name`,
		},
		{
			ID: "feeding-monthly", Title: "Rekap Pemberian Pakan per Bulan", Group: "operations",
			Description: "Total tiap jenis pakan per bulan beserta nilainya.",
			Columns: []Column{
				col("month", "Bulan", TText, 90), col("item", "Item", TText, 170), col("unit", "Satuan", TText, 80),
				col("qty", "Jumlah", TNumber, 100), money("value", "Nilai", 130),
			},
			Filters: []FilterDef{lookupF("item_id", "Item", "stock-items"), lookupF("pen_id", "Kandang", "pens")},
			Totals:  []string{"value"},
			KPIs:    []KPIDef{kCount("count", "Jumlah Baris"), kSum("value", "Nilai Pakan", TMoney, "value", true)},
			SQL: `
SELECT to_char(f.date, 'YYYY-MM'), i.name, i.unit, SUM(fi.qty)::float8, SUM(fi.value_amount)::bigint
FROM feeding_items fi JOIN feedings f ON f.id = fi.feeding_id JOIN stock_items i ON i.id = fi.item_id
WHERE f.farm_id = $1 AND fi.deleted_at IS NULL AND ` + dr("f.date") + `
  AND ($5::text IS NULL OR fi.item_id::text = $5::text) AND ($6::text IS NULL OR f.pen_id::text = $6::text)
GROUP BY to_char(f.date, 'YYYY-MM'), i.id, i.name, i.unit ORDER BY 1 DESC, i.name`,
		},
		{
			ID: "feed-cost-by-batch", Title: "Laporan Biaya Pakan per Batch", Group: "operations",
			Description: "Nilai pakan per batch: per ekor dan per kg pertambahan bobot.",
			Columns: []Column{
				col("pen", "Kandang (batch)", TText, 150), col("head", "Populasi", TInteger, 90), money("value", "Nilai Pakan", 130),
				money("per_head", "Per Ekor", 120), col("gain", "Pertambahan Bobot", TWeight, 130), money("per_kg", "Per kg Pertambahan", 140),
			},
			Totals: []string{"head", "value", "gain"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Kandang"), kSum("value", "Nilai Pakan", TMoney, "value", true), kSum("gain", "Pertambahan Bobot", TWeight, "gain", false),
			},
			SQL: `
WITH cost AS (
  SELECT f.pen_id, SUM(fi.value_amount)::bigint AS v
  FROM feeding_items fi JOIN feedings f ON f.id = fi.feeding_id
  WHERE f.farm_id = $1 AND fi.deleted_at IS NULL AND ` + dr("f.date") + ` GROUP BY f.pen_id
), gain AS (
  SELECT l.pen_id, SUM(e.weight_g - f.weight_g)::bigint AS g
  FROM livestock l
  JOIN LATERAL (SELECT w.date, w.weight_g FROM weighings w WHERE w.livestock_id = l.id AND w.correction_state <> 'superseded' AND ($3::date IS NULL OR w.date <= $3::date) ORDER BY w.date DESC, w.seq_at DESC LIMIT 1) e ON true
  JOIN LATERAL (SELECT w.date, w.weight_g FROM weighings w WHERE w.livestock_id = l.id AND w.correction_state <> 'superseded' AND w.date <= e.date
                ORDER BY (w.date <= COALESCE($2::date, '0001-01-01'::date)) DESC, CASE WHEN w.date <= COALESCE($2::date, '0001-01-01'::date) THEN w.date END DESC, w.date ASC, w.seq_at ASC LIMIT 1) f ON true
  WHERE l.farm_id = $1 AND l.status = 'active'
  GROUP BY l.pen_id
), head AS (
  SELECT pen_id, COUNT(*)::bigint AS n FROM livestock WHERE farm_id = $1 AND status = 'active' GROUP BY pen_id
)
SELECT p.name, COALESCE(h.n, 0), c.v,
  CASE WHEN COALESCE(h.n, 0) > 0 THEN round(c.v::numeric / h.n)::bigint END,
  COALESCE(g.g, 0),
  CASE WHEN COALESCE(g.g, 0) > 0 THEN round(c.v::numeric / (g.g / 1000.0))::bigint END
FROM cost c JOIN pens p ON p.id = c.pen_id LEFT JOIN head h ON h.pen_id = c.pen_id LEFT JOIN gain g ON g.pen_id = c.pen_id
ORDER BY p.name`,
		},
	}
}
