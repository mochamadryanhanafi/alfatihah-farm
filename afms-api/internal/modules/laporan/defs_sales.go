package laporan

// Kelompok "Penjualan & Keuangan" (10 laporan), "Mitra" (2), "Kontrol" (2).

var invoiceStatusOptions = []Option{
	opt("issued", "Belum Lunas", toneInfo), opt("partial", "Dibayar Sebagian", toneWarning), opt("paid", "Lunas", toneSuccess),
	opt("overdue", "Jatuh Tempo", toneDanger), opt("cancelled", "Dibatalkan", toneNeutral),
}

var expenseGroupOptions = []Option{
	opt("purchase", "Pembelian Ternak", toneNeutral), opt("feed", "Pakan", toneNeutral), opt("medical", "Obat & Vaksin", toneNeutral),
	opt("slaughter", "Pemotongan", toneNeutral), opt("transport", "Transport", toneNeutral), opt("labor", "Tenaga Kerja/ABK", toneNeutral),
	opt("operational", "Operasional", toneNeutral), opt("other", "Lainnya", toneNeutral),
}

func filterOptsOf(os []Option) []FilterOption {
	out := make([]FilterOption, 0, len(os))
	for _, o := range os {
		out = append(out, FilterOption{Value: o.Value, Label: o.Label})
	}
	return out
}

func notCancelled(r Row) bool { return r.Str("status") != "cancelled" }

func salesFinanceDefs() []*Def {
	return []*Def{
		{
			ID: "sales", Title: "Laporan Penjualan", Group: "sales_finance",
			Description: "Rincian item invoice terbit: customer, produk, bobot, nilai.",
			Columns: []Column{
				col("date", "Tanggal", TDate, 100), col("invoice", "No. Invoice", TText, 150), col("customer", "Customer", TText, 170),
				col("item", "Item", TText, 190), col("eartag", "Eartag", TText, 110), col("qty", "Jumlah", TNumber, 90), col("unit", "Satuan", TText, 80),
				col("weight", "Bobot", TWeight, 100), money("unit_price", "Harga", 120), money("subtotal", "Subtotal", 130),
			},
			Filters: []FilterDef{
				lookupF("customer_id", "Customer", "customers"),
				selectF("item_type", "Jenis Item", fopt("livestock", "Ternak"), fopt("product_weight", "Produk (berbobot)"), fopt("product_unit", "Produk (satuan)"), fopt("carcass", "Karkas"), fopt("service", "Jasa"), fopt("custom", "Lainnya")),
			},
			Totals: []string{"weight", "subtotal"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Item"), kSum("weight", "Total Bobot", TWeight, "weight", false), kSum("subtotal", "Total Nilai", TMoney, "subtotal", true),
			},
			SQL: `
SELECT i.invoice_date, i.number, c.name, ii.title, ii.eartag, ii.qty::float8, ii.unit, ii.weight_g, ii.unit_price, ii.subtotal_amount
FROM invoice_items ii
JOIN invoices i ON i.id = ii.invoice_id
JOIN customers c ON c.id = i.customer_id
WHERE ii.farm_id = $1 AND i.status <> 'cancelled' AND ` + dr("i.invoice_date") + `
  AND ($5::text IS NULL OR i.customer_id::text = $5::text) AND ($6::text IS NULL OR ii.item_type = $6::text)
ORDER BY i.invoice_date DESC, i.number DESC, ii.seq`,
		},
		{
			ID: "sales-batches", Title: "Laporan Batch Penjualan", Group: "sales_finance",
			Description: "Sales order yang di-submit per batch penjualan.",
			Columns: []Column{
				col("batch", "Batch Penjualan", TText, 150), col("date", "Tanggal", TDate, 100), col("number", "No. SO", TText, 150), col("customer", "Customer", TText, 170),
				statusCol("sale_type", "Jenis", 130, opt("live_animal", "Hewan Hidup", toneNeutral), opt("meat_cut", "Daging Potong", toneNeutral), opt("carcass", "Karkas", toneNeutral),
					opt("aqiqah_service", "Jasa Aqiqah", toneNeutral), opt("fertilizer", "Pupuk", toneNeutral), opt("mixed", "Campuran", toneNeutral)),
				statusCol("status", "Status", 110, opt("draft", "Draft", toneNeutral), opt("proposed", "Diajukan", toneInfo), opt("processing", "Diproses", toneWarning),
					opt("shipped", "Dikirim", toneInfo), opt("completed", "Selesai", toneSuccess), opt("cancelled", "Dibatalkan", toneNeutral)),
				col("qty", "Jumlah", TNumber, 90), col("weight", "Bobot", TWeight, 100), money("total", "Total", 130),
			},
			Filters: []FilterDef{
				lookupF("customer_id", "Customer", "customers"),
				{Key: "status", Label: "Status", Type: "select", Help: "Bawaan: SO yang sudah di-submit (tanpa draft dan batal).", Options: []FilterOption{
					fopt("draft", "Draft"), fopt("proposed", "Diajukan"), fopt("processing", "Diproses"), fopt("shipped", "Dikirim"), fopt("completed", "Selesai"), fopt("cancelled", "Dibatalkan")}},
			},
			Totals: []string{"weight", "total"},
			KPIs:   []KPIDef{kCount("count", "Jumlah SO"), kSum("total", "Total Nilai", TMoney, "total", true), kSum("weight", "Total Bobot", TWeight, "weight", false)},
			SQL: `
SELECT so.sales_batch_number, so.order_date, so.number, c.name, so.sale_type, so.status, so.total_qty::float8, so.total_weight_g, so.total_amount
FROM sales_orders so JOIN customers c ON c.id = so.customer_id
WHERE so.farm_id = $1 AND ` + dr("so.order_date") + ` AND ($5::text IS NULL OR so.customer_id::text = $5::text)
  AND (CASE WHEN $6::text IS NULL THEN so.status NOT IN ('draft', 'cancelled') ELSE so.status = $6::text END)
ORDER BY so.sales_batch_number NULLS LAST, so.order_date DESC, so.number DESC`,
		},
		{
			ID: "aqiqah-fertilizer", Title: "Laporan Jasa Aqiqah & Pupuk", Group: "sales_finance",
			Description: "Transaksi jasa potong aqiqah dan penjualan pupuk.",
			Columns: []Column{
				col("date", "Tanggal", TDate, 100), col("invoice", "No. Invoice", TText, 150), col("customer", "Customer", TText, 170), col("item", "Jasa / Produk", TText, 190),
				statusCol("kind", "Jenis", 100, opt("aqiqah", "Aqiqah", toneInfo), opt("fertilizer", "Pupuk", toneSuccess)),
				col("qty", "Jumlah", TNumber, 90), col("unit", "Satuan", TText, 80), money("unit_price", "Harga", 120), money("subtotal", "Subtotal", 130),
			},
			Filters: []FilterDef{
				selectF("kind", "Jenis", fopt("aqiqah", "Aqiqah"), fopt("fertilizer", "Pupuk")),
				lookupF("customer_id", "Customer", "customers"),
			},
			Totals: []string{"subtotal"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Transaksi"), kSum("subtotal", "Total Nilai", TMoney, "subtotal", true),
				kCountIf("aqiqah", "Jasa Aqiqah", func(r Row) bool { return r.Str("kind") == "aqiqah" }, "", ""),
			},
			SQL: `
SELECT i.invoice_date, i.number, c.name, ii.title, ss.kind, ii.qty::float8, ii.unit, ii.unit_price, ii.subtotal_amount
FROM invoice_items ii
JOIN invoices i ON i.id = ii.invoice_id
JOIN customers c ON c.id = i.customer_id
LEFT JOIN sales_order_items soi ON soi.id = ii.sales_order_item_id
LEFT JOIN sales_services ss ON ss.id = soi.service_id
WHERE ii.farm_id = $1 AND i.status <> 'cancelled' AND (ii.item_type = 'service' OR ss.id IS NOT NULL) AND ` + dr("i.invoice_date") + `
  AND ($5::text IS NULL OR ss.kind = $5::text) AND ($6::text IS NULL OR i.customer_id::text = $6::text)
ORDER BY i.invoice_date DESC, i.number DESC, ii.seq`,
		},
		{
			ID: "invoices", Title: "Laporan Invoice", Group: "sales_finance",
			Description: "Invoice: jatuh tempo, total, terbayar, sisa, dan status.",
			Columns: []Column{
				col("number", "No. Invoice", TText, 142), col("date", "Tanggal", TDate, 100), col("due_date", "Jatuh Tempo", TDate, 100),
				col("customer", "Customer", TText, 172), col("customer_po", "PO Customer", TText, 112),
				money("subtotal", "Subtotal", 118), money("extra", "Biaya Tambahan", 120), money("total", "Total", 118), money("paid", "Terbayar", 118), money("balance", "Sisa", 118),
				statusCol("status", "Status", 136, invoiceStatusOptions...),
			},
			Filters: []FilterDef{
				lookupF("customer_id", "Customer", "customers"),
				{Key: "status", Label: "Status", Type: "select", Help: "Bawaan: hanya invoice terbit. Draft dan batal muncul lewat pilihan status.",
					Options: append([]FilterOption{fopt("all", "Semua (termasuk draft & batal)")}, filterOptsOf(invoiceStatusOptions)...)},
			},
			Totals: []string{"subtotal", "extra", "total", "paid", "balance"},
			KPIs: []KPIDef{
				kCount("invoice_count", "Jumlah Invoice"),
				kSumIf("total_amount", "Total Tagihan", TMoney, "total", true, notCancelled, nil, ""),
				kSumIf("paid_amount", "Terbayar", TMoney, "paid", true, notCancelled, nil, ""),
				kSumIf("balance_amount", "Sisa Piutang", TMoney, "balance", true, notCancelled, nil, ""),
				kSumIf("overdue_amount", "Jatuh Tempo", TMoney, "balance", true, func(r Row) bool { return r.Str("status") == "overdue" },
					func(n int) string { return itoa(n) + " invoice" }, toneDanger),
			},
			Tone: func(r Row) map[string]string {
				t := map[string]string{}
				if r.Str("status") == "overdue" {
					t["due_date"] = toneDanger
				}
				if r.Int("balance") == 0 {
					t["balance"] = toneNeutral
				}
				return t
			},
			SQL: `
SELECT q.number, q.invoice_date, q.due_date, q.customer, q.customer_po, q.subtotal, q.extra, q.total, q.paid, q.balance, q.status
FROM (
  SELECT i.number, i.invoice_date, i.due_date, c.name AS customer, i.customer_po, i.subtotal_amount AS subtotal, i.extra_cost_amount AS extra,
    i.total_amount AS total, i.paid_amount AS paid, GREATEST(i.total_amount - i.paid_amount, 0) AS balance, i.customer_id,
    CASE WHEN i.status = 'cancelled' THEN 'cancelled' WHEN i.status = 'paid' THEN 'paid' WHEN i.due_date < $4::date THEN 'overdue'
         WHEN i.status = 'partially_paid' THEN 'partial' ELSE 'issued' END AS status
  FROM invoices i JOIN customers c ON c.id = i.customer_id
  WHERE i.farm_id = $1 AND ` + dr("i.invoice_date") + `
) q
WHERE ($5::text IS NULL OR q.customer_id::text = $5::text)
  AND (CASE WHEN $6::text IS NULL THEN q.status <> 'cancelled' WHEN $6::text = 'all' THEN true ELSE q.status = $6::text END)
ORDER BY q.invoice_date DESC, q.number DESC`,
		},
		{
			ID: "payments", Title: "Laporan Pembayaran", Group: "sales_finance", MoneyOnly: true,
			Description: "Pembayaran customer: metode, invoice, dan nominal.",
			Columns: []Column{
				col("date", "Tanggal", TDate, 100), col("number", "No. Bayar", TText, 150), col("invoice", "No. Invoice", TText, 150), col("customer", "Customer", TText, 170),
				statusCol("method", "Metode", 100, opt("cash", "Tunai", toneNeutral), opt("transfer", "Transfer", toneNeutral), opt("qris", "QRIS", toneNeutral), opt("giro", "Giro", toneNeutral), opt("other", "Lainnya", toneNeutral)),
				col("reference", "Referensi", TText, 140), money("amount", "Nominal", 130),
				statusCol("status", "Status", 110, opt("posted", "Tercatat", toneSuccess), opt("void", "Dibatalkan", toneNeutral)),
			},
			Filters: []FilterDef{
				lookupF("customer_id", "Customer", "customers"),
				selectF("method", "Metode", fopt("cash", "Tunai"), fopt("transfer", "Transfer"), fopt("qris", "QRIS"), fopt("giro", "Giro"), fopt("other", "Lainnya")),
				{Key: "status", Label: "Status", Type: "select", Help: "Bawaan: hanya pembayaran tercatat.", Options: []FilterOption{fopt("all", "Semua (termasuk yang dibatalkan)"), fopt("posted", "Tercatat"), fopt("void", "Dibatalkan")}},
			},
			Totals: []string{"amount"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Pembayaran"),
				kSumIf("amount", "Total Diterima", TMoney, "amount", true, func(r Row) bool { return r.Str("status") == "posted" }, nil, ""),
			},
			SQL: `
SELECT py.payment_date, py.number, i.number, c.name, py.method, py.reference_number, py.amount, py.status
FROM payments py JOIN invoices i ON i.id = py.invoice_id JOIN customers c ON c.id = py.customer_id
WHERE py.farm_id = $1 AND ` + dr("py.payment_date") + `
  AND ($5::text IS NULL OR py.customer_id::text = $5::text) AND ($6::text IS NULL OR py.method = $6::text)
  AND (CASE WHEN $7::text IS NULL THEN py.status = 'posted' WHEN $7::text = 'all' THEN true ELSE py.status = $7::text END)
ORDER BY py.payment_date DESC, py.number DESC`,
		},
		{
			ID: "receivables-aging", Title: "Laporan Umur Piutang", Group: "sales_finance", MoneyOnly: true, Snapshot: true,
			Description: "Piutang belum lunas menurut umur: 1–30, 31–60, 61–90 hari.",
			Columns: []Column{
				col("invoice", "No. Invoice", TText, 150), col("customer", "Customer", TText, 170), col("date", "Tanggal", TDate, 100), col("due_date", "Jatuh Tempo", TDate, 100),
				col("age", "Umur (hari)", TInteger, 100), money("current", "Belum Jatuh Tempo", 140), money("b1", "1–30 Hari", 120), money("b2", "31–60 Hari", 120),
				money("b3", "61–90 Hari", 120), money("b4", "> 90 Hari", 120), money("balance", "Total Sisa", 130),
			},
			Filters: []FilterDef{lookupF("customer_id", "Customer", "customers")},
			Totals:  []string{"current", "b1", "b2", "b3", "b4", "balance"},
			KPIs: []KPIDef{
				kSum("balance", "Total Piutang", TMoney, "balance", true),
				kSumIf("overdue", "Jatuh Tempo", TMoney, "balance", true, func(r Row) bool { return r.Int("age") > 0 }, func(n int) string { return itoa(n) + " invoice" }, toneDanger),
			},
			Tone: func(r Row) map[string]string {
				if r.Int("age") > 60 {
					return map[string]string{"age": toneDanger}
				}
				return nil
			},
			SQL: `
SELECT q.number, q.customer, q.invoice_date, q.due_date, GREATEST(q.age, 0),
  CASE WHEN q.age <= 0 THEN q.bal ELSE 0 END, CASE WHEN q.age BETWEEN 1 AND 30 THEN q.bal ELSE 0 END,
  CASE WHEN q.age BETWEEN 31 AND 60 THEN q.bal ELSE 0 END, CASE WHEN q.age BETWEEN 61 AND 90 THEN q.bal ELSE 0 END,
  CASE WHEN q.age > 90 THEN q.bal ELSE 0 END, q.bal
FROM (
  SELECT i.number, c.name AS customer, i.invoice_date, i.due_date, ($4::date - i.due_date) AS age, (i.total_amount - i.paid_amount) AS bal, i.customer_id
  FROM invoices i JOIN customers c ON c.id = i.customer_id
  WHERE i.farm_id = $1 AND i.status IN ('unpaid', 'partially_paid') AND i.total_amount > i.paid_amount AND ($3::date IS NULL OR i.invoice_date <= $3::date)
) q
WHERE ($5::text IS NULL OR q.customer_id::text = $5::text)
ORDER BY q.age DESC, q.number`,
		},
		{
			ID: "expenses", Title: "Laporan Biaya", Group: "sales_finance", MoneyOnly: true,
			Description: "Biaya per kategori, kelompok, dan alokasi.",
			Columns: []Column{
				col("date", "Tanggal", TDate, 100), col("number", "No. Biaya", TText, 160), col("category", "Kategori", TText, 160),
				statusCol("group", "Kelompok", 150, expenseGroupOptions...), col("description", "Keterangan", TText, 200), col("pen", "Kandang", TText, 120), col("supplier", "Supplier", TText, 150),
				money("amount", "Jumlah", 130),
				statusCol("source", "Sumber", 90, opt("manual", "Manual", toneNeutral), opt("system", "Sistem", toneInfo)),
				statusCol("status", "Status", 90, opt("posted", "Tercatat", toneSuccess), opt("void", "Dibatalkan", toneNeutral)),
			},
			Filters: []FilterDef{
				lookupF("category_id", "Kategori", "expense-categories"),
				selectF("group", "Kelompok", filterOptsOf(expenseGroupOptions)...),
				lookupF("pen_id", "Kandang", "pens"),
				{Key: "status", Label: "Status", Type: "select", Help: "Bawaan: hanya biaya tercatat.", Options: []FilterOption{fopt("all", "Semua (termasuk yang dibatalkan)"), fopt("posted", "Tercatat"), fopt("void", "Dibatalkan")}},
			},
			Totals: []string{"amount"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Biaya"),
				kSumIf("amount", "Total Biaya", TMoney, "amount", true, func(r Row) bool { return r.Str("status") == "posted" }, nil, ""),
			},
			SQL: `
SELECT e.date, e.number, ec.name, ec."group", e.description, p.name, s.name, e.amount, e.source, e.status
FROM expenses e
JOIN expense_categories ec ON ec.id = e.category_id
LEFT JOIN pens p ON p.id = e.pen_id
LEFT JOIN suppliers s ON s.id = e.supplier_id
WHERE e.farm_id = $1 AND ` + dr("e.date") + `
  AND ($5::text IS NULL OR e.category_id::text = $5::text) AND ($6::text IS NULL OR ec."group" = $6::text) AND ($7::text IS NULL OR e.pen_id::text = $7::text)
  AND (CASE WHEN $8::text IS NULL THEN e.status = 'posted' WHEN $8::text = 'all' THEN true ELSE e.status = $8::text END)
ORDER BY e.date DESC, e.number DESC`,
		},
		{
			ID: "revenues", Title: "Laporan Pendapatan", Group: "sales_finance", MoneyOnly: true,
			Description: "Pendapatan per kategori, customer, dan invoice sumber.",
			Columns: []Column{
				col("date", "Tanggal", TDate, 100), col("number", "No. Pendapatan", TText, 160), col("category", "Kategori", TText, 160), col("party", "Customer / Pihak", TText, 170),
				col("invoice", "Invoice Sumber", TText, 150), col("description", "Keterangan", TText, 200), money("amount", "Jumlah", 130),
				statusCol("source", "Sumber", 90, opt("invoice", "Invoice", toneInfo), opt("manual", "Manual", toneNeutral)),
				statusCol("status", "Status", 110, opt("posted", "Tercatat", toneSuccess), opt("void", "Dibatalkan", toneNeutral)),
			},
			Filters: []FilterDef{
				selectF("source", "Sumber", fopt("invoice", "Invoice"), fopt("manual", "Manual")),
				{Key: "status", Label: "Status", Type: "select", Help: "Bawaan: hanya pendapatan tercatat.", Options: []FilterOption{fopt("all", "Semua (termasuk yang dibatalkan)"), fopt("posted", "Tercatat"), fopt("void", "Dibatalkan")}},
			},
			Totals: []string{"amount"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Pendapatan"),
				kSumIf("amount", "Total Pendapatan", TMoney, "amount", true, func(r Row) bool { return r.Str("status") == "posted" }, nil, ""),
			},
			SQL: `
SELECT r.date, r.number, r.category_name, r.party_name, r.invoice_number, r.description, r.total_amount, r.source, r.status
FROM revenues r
WHERE r.farm_id = $1 AND ` + dr("r.date") + ` AND ($5::text IS NULL OR r.source = $5::text)
  AND (CASE WHEN $6::text IS NULL THEN r.status = 'posted' WHEN $6::text = 'all' THEN true ELSE r.status = $6::text END)
ORDER BY r.date DESC, r.number DESC`,
		},
		{
			ID: "profit-loss", Title: "Laporan Laba Rugi", Group: "sales_finance", MoneyOnly: true,
			Description: "Pendapatan per kategori dikurangi biaya per kelompok.",
			Columns: []Column{
				col("section", "Bagian", TText, 130), col("label", "Uraian", TText, 220), money("amount", "Jumlah", 150),
			},
			KPIs: []KPIDef{
				{Key: "revenue", Label: "Total Pendapatan", Type: TMoney, Money: true, Calc: func(rows []Row) (any, *string, *string) { return plSum(rows, "Pendapatan"), nil, nil }},
				{Key: "expense", Label: "Total Biaya", Type: TMoney, Money: true, Calc: func(rows []Row) (any, *string, *string) { return plSum(rows, "Biaya"), nil, nil }},
				{Key: "profit", Label: "Laba / Rugi", Type: TMoney, Money: true, Calc: func(rows []Row) (any, *string, *string) {
					v := plSum(rows, "Laba / Rugi")
					if v < 0 {
						return v, nil, sp(toneDanger)
					}
					return v, nil, sp(toneSuccess)
				}},
				{Key: "margin", Label: "Margin", Type: TPercent, Money: true, Calc: func(rows []Row) (any, *string, *string) {
					rev := plSum(rows, "Pendapatan")
					if rev == 0 {
						return float64(0), nil, nil
					}
					return round(float64(plSum(rows, "Laba / Rugi"))*100/float64(rev), 1), nil, nil
				}},
			},
			Tone: func(r Row) map[string]string {
				if r.Str("section") == "Laba / Rugi" {
					if r.Int("amount") < 0 {
						return map[string]string{"amount": toneDanger}
					}
					return map[string]string{"amount": toneSuccess}
				}
				return nil
			},
			SQL: `
SELECT u.section, u.label, u.amount FROM (
  SELECT 1 AS ord, 'Pendapatan'::text AS section, r.category_name AS label, SUM(r.total_amount)::bigint AS amount
  FROM revenues r WHERE r.farm_id = $1 AND r.status = 'posted' AND ` + dr("r.date") + ` GROUP BY r.category_name
  UNION ALL
  SELECT 2, 'Biaya', CASE ec."group" WHEN 'purchase' THEN 'Pembelian Ternak' WHEN 'feed' THEN 'Pakan' WHEN 'medical' THEN 'Obat & Vaksin'
      WHEN 'slaughter' THEN 'Pemotongan' WHEN 'transport' THEN 'Transport' WHEN 'labor' THEN 'Tenaga Kerja/ABK' WHEN 'operational' THEN 'Operasional' ELSE 'Lainnya' END,
    SUM(e.amount)::bigint
  FROM expenses e JOIN expense_categories ec ON ec.id = e.category_id
  WHERE e.farm_id = $1 AND e.status = 'posted' AND ` + dr("e.date") + ` GROUP BY ec."group"
  UNION ALL
  SELECT 3, 'Laba / Rugi', 'Laba (Rugi) Bersih',
    COALESCE((SELECT SUM(r.total_amount) FROM revenues r WHERE r.farm_id = $1 AND r.status = 'posted' AND ` + dr("r.date") + `), 0)::bigint
    - COALESCE((SELECT SUM(e.amount) FROM expenses e WHERE e.farm_id = $1 AND e.status = 'posted' AND ` + dr("e.date") + `), 0)::bigint
) u ORDER BY u.ord, u.amount DESC`,
		},
		{
			ID: "profit-loss-batch-history", Title: "Laporan Laba Rugi — Riwayat Batch", Group: "sales_finance", MoneyOnly: true,
			Description: "Laba dan margin per batch lama.",
			Columns: []Column{
				col("batch", "Batch Penjualan", TText, 160), col("first_date", "Tanggal Pertama", TDate, 120), col("invoices", "Invoice", TInteger, 80),
				money("revenue", "Pendapatan", 140), money("cost", "Modal Ternak", 140), money("profit", "Laba", 140),
				{Key: "margin", Label: "Margin", Type: TPercent, Width: 90, Money: true},
			},
			Totals: []string{"invoices", "revenue", "cost", "profit"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Batch"), kSum("revenue", "Pendapatan", TMoney, "revenue", true), kSum("profit", "Laba", TMoney, "profit", true),
			},
			Tone: func(r Row) map[string]string {
				if r.Int("profit") < 0 {
					return map[string]string{"profit": toneDanger, "margin": toneDanger}
				}
				return nil
			},
			SQL: `
WITH inv AS (
  SELECT so.sales_batch_number AS batch, i.id, i.total_amount, i.invoice_date
  FROM invoices i JOIN sales_orders so ON so.id = i.sales_order_id
  WHERE i.farm_id = $1 AND i.status <> 'cancelled' AND so.sales_batch_number IS NOT NULL AND ` + dr("i.invoice_date") + `
), cost AS (
  SELECT inv.batch, COALESCE(SUM(l.purchase_price_amount), 0)::bigint AS c
  FROM inv JOIN invoice_items ii ON ii.invoice_id = inv.id JOIN livestock l ON l.id = ii.livestock_id GROUP BY inv.batch
), agg AS (
  SELECT inv.batch, MIN(inv.invoice_date) AS first_date, COUNT(*)::bigint AS n, SUM(inv.total_amount)::bigint AS rev, COALESCE(MAX(cost.c), 0)::bigint AS cost
  FROM inv LEFT JOIN cost ON cost.batch = inv.batch GROUP BY inv.batch
)
SELECT a.batch, a.first_date, a.n, a.rev, a.cost, (a.rev - a.cost), CASE WHEN a.rev > 0 THEN round((a.rev - a.cost) * 100.0 / a.rev, 1)::float8 END
FROM agg a ORDER BY a.first_date DESC, a.batch`,
		},
	}
}

func plSum(rows []Row, section string) int64 {
	var n int64
	for _, r := range rows {
		if r.Str("section") == section {
			n += r.Int("amount")
		}
	}
	return n
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	if neg {
		return "-" + string(b)
	}
	return string(b)
}

func partnerControlDefs() []*Def {
	return []*Def{
		{
			ID: "partners", Title: "Laporan Mitra", Group: "partner", Perms: []string{"partner.view"},
			Description: "Jumlah ternak, bobot stok, dan biaya per mitra.",
			Columns: []Column{
				col("name", "Mitra", TText, 170),
				statusCol("scheme", "Skema", 120, opt("profit_sharing", "Bagi Hasil", toneNeutral), opt("custody", "Titip Pelihara", toneNeutral)),
				statusCol("status", "Status", 100, opt("active", "Aktif", toneSuccess), opt("settled", "Selesai", toneNeutral)),
				col("animals", "Ternak Aktif", TInteger, 100), col("weight", "Bobot Stok", TWeight, 110), money("expense", "Biaya", 130),
			},
			Filters: []FilterDef{
				selectF("status", "Status", fopt("active", "Aktif"), fopt("settled", "Selesai")),
				selectF("scheme", "Skema", fopt("profit_sharing", "Bagi Hasil"), fopt("custody", "Titip Pelihara")),
			},
			Totals: []string{"animals", "weight", "expense"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Mitra"), kSum("animals", "Ternak Aktif", TInteger, "animals", false), kSum("expense", "Biaya", TMoney, "expense", true),
			},
			SQL: `
SELECT pt.name, pt.scheme, pt.status, COALESCE(l.n, 0), COALESCE(l.w, 0), COALESCE(e.amt, 0)
FROM partners pt
LEFT JOIN (SELECT partner_id, COUNT(*)::bigint AS n, SUM(COALESCE(last_weight_g, initial_weight_g))::bigint AS w
           FROM livestock WHERE farm_id = $1 AND status = 'active' AND partner_id IS NOT NULL GROUP BY partner_id) l ON l.partner_id = pt.id
LEFT JOIN (SELECT partner_id, SUM(amount)::bigint AS amt FROM expenses
           WHERE farm_id = $1 AND status = 'posted' AND partner_id IS NOT NULL AND ` + dr("date") + ` GROUP BY partner_id) e ON e.partner_id = pt.id
WHERE pt.farm_id = $1 AND ($5::text IS NULL OR pt.status = $5::text) AND ($6::text IS NULL OR pt.scheme = $6::text)
ORDER BY pt.name`,
		},
		{
			ID: "partner-settlements", Title: "Laporan Settlement Mitra", Group: "partner", Perms: []string{"partner.view"}, MoneyOnly: true,
			Description: "Angka sistem, klaim mitra, selisih, dan nominal disepakati.",
			Columns: []Column{
				col("date", "Tanggal", TDate, 100), col("partner", "Mitra", TText, 170), col("description", "Keterangan", TText, 240),
				statusCol("direction", "Arah", 150, opt("increase", "Kewajiban Bertambah", toneWarning), opt("decrease", "Kewajiban Berkurang", toneSuccess)),
				money("amount", "Nominal", 130), money("balance", "Saldo Berjalan", 140),
			},
			Filters: []FilterDef{lookupF("partner_id", "Mitra", "partners")},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Catatan"),
				kSumIf("increase", "Kewajiban Bertambah", TMoney, "amount", true, func(r Row) bool { return r.Str("direction") == "increase" }, nil, ""),
				kSumIf("decrease", "Kewajiban Berkurang", TMoney, "amount", true, func(r Row) bool { return r.Str("direction") == "decrease" }, nil, ""),
			},
			SQL: `
SELECT le.date, pt.name, le.description, le.direction, le.amount, le.balance_after_amount
FROM partner_ledger_entries le JOIN partners pt ON pt.id = le.partner_id
WHERE le.farm_id = $1 AND ` + dr("le.date") + ` AND ($5::text IS NULL OR le.partner_id::text = $5::text)
ORDER BY le.date DESC, le.seq DESC`,
		},
		{
			ID: "variance", Title: "Laporan Selisih (Variance)", Group: "control", Perms: []string{"variance.view"},
			Description: "Selisih angka sistem dan hasil fisik beserta penyelesaiannya.",
			Columns: []Column{
				col("date", "Tanggal", TDate, 100), col("number", "No. Selisih", TText, 160),
				statusCol("source", "Sumber", 150, opt("handover", "Serah Terima Shift", toneInfo), opt("shipment", "Pengiriman", toneInfo)),
				col("ref", "Rujukan", TText, 170), col("place", "Lokasi / Customer", TText, 170),
				col("system", "Angka Sistem", TNumber, 110), col("physical", "Hasil Fisik", TNumber, 110), col("diff", "Selisih", TNumber, 100),
			},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Selisih"),
				kCountIf("handover", "Serah Terima", func(r Row) bool { return r.Str("source") == "handover" }, "", ""),
				kCountIf("shipment", "Pengiriman", func(r Row) bool { return r.Str("source") == "shipment" }, "", ""),
			},
			Tone: func(r Row) map[string]string { return map[string]string{"diff": toneDanger} },
			SQL: `
SELECT u.date, u.number, u.source, u.ref, u.place, u.sys, u.phys, u.diff FROM (
  SELECT h.date, NULLIF(h.variance_number, '') AS number, 'handover'::text AS source, h.number AS ref,
    p.name || COALESCE(' / ' || b.name, '') AS place, h.system_count::float8 AS sys, h.physical_count::float8 AS phys, h.difference::float8 AS diff
  FROM handovers h JOIN pens p ON p.id = h.pen_id LEFT JOIN blocks b ON b.id = h.block_id
  WHERE h.farm_id = $1 AND h.difference <> 0 AND ` + dr("h.date") + `
  UNION ALL
  SELECT dn.date, NULLIF(sh.variance_number, ''), 'shipment', COALESCE(sh.number, dn.number), c.name, it.q, sh.received_qty::float8, sh.qty_diff::float8
  FROM shipments sh JOIN delivery_notes dn ON dn.id = sh.delivery_note_id JOIN customers c ON c.id = dn.customer_id
  LEFT JOIN LATERAL (SELECT SUM(qty)::float8 AS q FROM delivery_note_items WHERE delivery_note_id = dn.id) it ON true
  WHERE sh.farm_id = $1 AND sh.has_variance AND ` + dr("dn.date") + `
) u ORDER BY u.date DESC, u.ref DESC`,
		},
		{
			ID: "audit-trail", Title: "Laporan Audit Trail", Group: "control", Perms: []string{PermAudit}, MaxPDF: 3000,
			Description: "Jejak audit: user, aksi, modul, dan alasan.",
			Columns: []Column{
				col("at", "Waktu", TDateTime, 150), col("user", "Pengguna", TText, 150), col("action", "Aksi", TText, 170), col("module", "Modul", TText, 130),
				col("reason", "Alasan", TText, 200), col("label", "Rujukan", TText, 180),
			},
			KPIs: []KPIDef{kCount("count", "Jumlah Catatan")},
			SQL: `
SELECT a.created_at, COALESCE(u.name, 'Sistem'), a.action, a.entity_type, NULLIF(a.changes->>'_reason', ''), NULLIF(a.changes->>'_label', '')
FROM audit_log a LEFT JOIN users u ON u.id = a.user_id
WHERE a.farm_id = $1 AND ` + drTS("a.created_at") + `
ORDER BY a.created_at DESC`,
		},
	}
}
