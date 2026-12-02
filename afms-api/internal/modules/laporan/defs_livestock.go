package laporan

// Kelompok "Ternak" (11 laporan).

var sexOptions = []Option{opt("male", "Jantan", toneNeutral), opt("female", "Betina", toneNeutral)}

func livestockDefs() []*Def {
	return []*Def{
		{
			ID: "livestock-population", Title: "Laporan Populasi Ternak", Group: "livestock",
			Description: "Posisi stok per kandang: awal, masuk, mutasi, keluar, akhir.",
			Columns: []Column{
				col("pen", "Kandang", TText, 160), col("opening", "Awal", TInteger, 80), col("in", "Masuk", TInteger, 80),
				col("transfer", "Mutasi", TInteger, 80), col("out", "Keluar", TInteger, 80), col("closing", "Akhir", TInteger, 80),
			},
			Totals: []string{"opening", "in", "transfer", "out", "closing"},
			KPIs: []KPIDef{
				kSum("closing", "Populasi Akhir", TInteger, "closing", false), kSum("in", "Masuk", TInteger, "in", false),
				kSum("out", "Keluar", TInteger, "out", false),
			},
			Tone: func(r Row) map[string]string {
				if r.Int("closing") < 0 {
					return map[string]string{"closing": toneDanger}
				}
				return nil
			},
			SQL: `
WITH ev AS (
  SELECT to_pen_id AS pen_id, date, 'in'::text AS k, 1 AS d FROM livestock_movements WHERE farm_id = $1 AND type = 'intake'
  UNION ALL
  SELECT to_pen_id, date, 'mv', 1 FROM livestock_movements WHERE farm_id = $1 AND type <> 'intake' AND from_pen_id IS DISTINCT FROM to_pen_id
  UNION ALL
  SELECT from_pen_id, date, 'mv', -1 FROM livestock_movements WHERE farm_id = $1 AND type <> 'intake' AND from_pen_id IS NOT NULL AND from_pen_id IS DISTINCT FROM to_pen_id
  UNION ALL
  SELECT origin_pen_id, date, 'out', -1 FROM livestock_exits WHERE farm_id = $1 AND origin_pen_id IS NOT NULL
)
SELECT p.name,
  COALESCE(SUM(e.d) FILTER (WHERE $2::date IS NOT NULL AND e.date < $2::date), 0)::bigint,
  COALESCE(SUM(e.d) FILTER (WHERE e.k = 'in' AND ` + dr("e.date") + `), 0)::bigint,
  COALESCE(SUM(e.d) FILTER (WHERE e.k = 'mv' AND ` + dr("e.date") + `), 0)::bigint,
  COALESCE(-SUM(e.d) FILTER (WHERE e.k = 'out' AND ` + dr("e.date") + `), 0)::bigint,
  COALESCE(SUM(e.d) FILTER (WHERE $3::date IS NULL OR e.date <= $3::date), 0)::bigint
FROM pens p LEFT JOIN ev e ON e.pen_id = p.id
WHERE p.farm_id = $1 AND p.is_active
GROUP BY p.id, p.name ORDER BY p.name`,
		},
		{
			ID: "livestock-population-by-block", Title: "Laporan Populasi per Blok", Group: "livestock",
			Description: "Posisi stok per blok dari catatan mutasi.",
			Columns: []Column{
				col("pen", "Kandang", TText, 150), col("block", "Blok", TText, 110), col("opening", "Awal", TInteger, 80),
				col("in", "Masuk", TInteger, 80), col("transfer", "Mutasi", TInteger, 80), col("out", "Keluar", TInteger, 80),
				col("closing", "Akhir", TInteger, 80), col("capacity", "Kapasitas", TInteger, 90),
			},
			Totals: []string{"opening", "in", "transfer", "out", "closing", "capacity"},
			KPIs:   []KPIDef{kSum("closing", "Populasi Akhir", TInteger, "closing", false), kSum("capacity", "Kapasitas", TInteger, "capacity", false)},
			Tone: func(r Row) map[string]string {
				if r.Int("capacity") > 0 && r.Int("closing") > r.Int("capacity") {
					return map[string]string{"closing": toneDanger}
				}
				return nil
			},
			SQL: `
WITH ev AS (
  SELECT to_block_id AS block_id, date, 'in'::text AS k, 1 AS d FROM livestock_movements WHERE farm_id = $1 AND type = 'intake' AND to_block_id IS NOT NULL
  UNION ALL
  SELECT to_block_id, date, 'mv', 1 FROM livestock_movements WHERE farm_id = $1 AND type <> 'intake' AND to_block_id IS NOT NULL AND from_block_id IS DISTINCT FROM to_block_id
  UNION ALL
  SELECT from_block_id, date, 'mv', -1 FROM livestock_movements WHERE farm_id = $1 AND type <> 'intake' AND from_block_id IS NOT NULL AND from_block_id IS DISTINCT FROM to_block_id
  UNION ALL
  SELECT origin_block_id, date, 'out', -1 FROM livestock_exits WHERE farm_id = $1 AND origin_block_id IS NOT NULL
)
SELECT p.name, b.name,
  COALESCE(SUM(e.d) FILTER (WHERE $2::date IS NOT NULL AND e.date < $2::date), 0)::bigint,
  COALESCE(SUM(e.d) FILTER (WHERE e.k = 'in' AND ` + dr("e.date") + `), 0)::bigint,
  COALESCE(SUM(e.d) FILTER (WHERE e.k = 'mv' AND ` + dr("e.date") + `), 0)::bigint,
  COALESCE(-SUM(e.d) FILTER (WHERE e.k = 'out' AND ` + dr("e.date") + `), 0)::bigint,
  COALESCE(SUM(e.d) FILTER (WHERE $3::date IS NULL OR e.date <= $3::date), 0)::bigint,
  b.capacity::bigint
FROM blocks b JOIN pens p ON p.id = b.pen_id LEFT JOIN ev e ON e.block_id = b.id
WHERE b.farm_id = $1 AND b.is_active
GROUP BY p.name, b.id, b.name, b.capacity ORDER BY p.name, b.name`,
		},
		{
			ID: "livestock-entries", Title: "Laporan Ternak Masuk", Group: "livestock",
			Description: "Ternak masuk beserta asal, supplier, dan bobot awal.",
			Columns: []Column{
				col("date", "Tanggal", TDate, 100), col("eartag", "Eartag", TText, 120),
				statusCol("sex", "Jenis Kelamin", 110, sexOptions...),
				statusCol("origin", "Asal", 130, opt("purchase", "Beli", toneInfo), opt("born_on_farm", "Lahir di Farm", toneSuccess), opt("partner_consignment", "Titipan Mitra", toneNeutral)),
				col("source", "Supplier / Sumber", TText, 170), col("pen", "Kandang", TText, 130), col("block", "Blok", TText, 90),
				col("initial_weight", "Bobot Awal", TWeight, 110),
			},
			Filters: []FilterDef{
				lookupF("supplier_id", "Supplier", "suppliers"),
				selectF("origin", "Asal", fopt("purchase", "Beli"), fopt("born_on_farm", "Lahir di Farm"), fopt("partner_consignment", "Titipan Mitra")),
				lookupF("pen_id", "Kandang", "pens"),
			},
			Totals: []string{"initial_weight"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Ternak"), kSum("weight", "Total Bobot Awal", TWeight, "initial_weight", false),
				kAvg("avg", "Rata-rata Bobot", TWeight, "initial_weight"),
			},
			SQL: `
SELECT i.entry_date, l.eartag, l.sex, i.origin, COALESCE(s.name, i.source_name, pt.name), p.name, b.name, i.initial_weight_g
FROM livestock_intakes i
JOIN livestock l ON l.id = i.livestock_id
LEFT JOIN suppliers s ON s.id = i.supplier_id
LEFT JOIN partners pt ON pt.id = l.partner_id
LEFT JOIN pens p ON p.id = i.placement_pen_id
LEFT JOIN blocks b ON b.id = i.placement_block_id
WHERE i.farm_id = $1 AND ` + dr("i.entry_date") + `
  AND ($5::text IS NULL OR i.supplier_id::text = $5::text)
  AND ($6::text IS NULL OR i.origin = $6::text)
  AND ($7::text IS NULL OR i.placement_pen_id::text = $7::text)
ORDER BY i.entry_date DESC, l.eartag`,
		},
		{
			ID: "livestock-exits", Title: "Laporan Ternak Keluar", Group: "livestock",
			Description: "Terjual, dipotong, dan mati beserta bobot terakhir.",
			Columns: []Column{
				col("date", "Tanggal", TDate, 100), col("number", "No. Keluar", TText, 150), col("eartag", "Eartag", TText, 120),
				statusCol("category", "Kategori", 120, opt("sold", "Terjual", toneSuccess), opt("slaughtered", "Dipotong", toneInfo),
					opt("dead", "Mati", toneDanger), opt("grant", "Hibah", toneNeutral), opt("farm_transfer", "Pindah Farm", toneNeutral), opt("other", "Lainnya", toneNeutral)),
				col("source_number", "Dokumen Sumber", TText, 150), col("party", "Customer / Tujuan", TText, 170), col("pen", "Kandang Asal", TText, 130),
				col("exit_weight", "Bobot Keluar", TWeight, 110), col("last_weight", "Bobot Terakhir", TWeight, 120),
			},
			Filters: []FilterDef{
				selectF("category", "Kategori", fopt("sold", "Terjual"), fopt("slaughtered", "Dipotong"), fopt("dead", "Mati"), fopt("grant", "Hibah"), fopt("farm_transfer", "Pindah Farm"), fopt("other", "Lainnya")),
				lookupF("pen_id", "Kandang", "pens"),
			},
			Totals: []string{"exit_weight"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Keluar"),
				kCountIf("sold", "Terjual", func(r Row) bool { return r.Str("category") == "sold" }, "", ""),
				kCountIf("slaughtered", "Dipotong", func(r Row) bool { return r.Str("category") == "slaughtered" }, "", ""),
				kCountIf("dead", "Mati", func(r Row) bool { return r.Str("category") == "dead" }, "", ""),
			},
			SQL: `
SELECT x.date, x.number, l.eartag, x.category, x.source_number, COALESCE(x.customer_name, x.destination), p.name, x.exit_weight_g, x.last_weight_g
FROM livestock_exits x
JOIN livestock l ON l.id = x.livestock_id
LEFT JOIN pens p ON p.id = x.origin_pen_id
WHERE x.farm_id = $1 AND ` + dr("x.date") + `
  AND ($5::text IS NULL OR x.category = $5::text)
  AND ($6::text IS NULL OR x.origin_pen_id::text = $6::text)
ORDER BY x.date DESC, x.number DESC`,
		},
		{
			ID: "livestock-mortality", Title: "Laporan Kematian Ternak", Group: "livestock",
			Description: "Kematian per kandang, penyebab, dan estimasi kerugian.",
			Columns: []Column{
				col("date", "Tanggal", TDate, 100), col("number", "No. Kematian", TText, 150), col("eartag", "Eartag", TText, 120),
				col("pen", "Kandang", TText, 130), col("cause", "Penyebab", TText, 180), col("weight", "Bobot", TWeight, 100),
				money("loss", "Estimasi Kerugian", 140), col("officer", "Petugas", TText, 130),
				statusCol("status", "Status", 120, opt("reported", "Dilaporkan", toneWarning), opt("approved", "Disetujui", toneSuccess)),
			},
			Filters: []FilterDef{
				lookupF("pen_id", "Kandang", "pens"),
				selectF("status", "Status", fopt("reported", "Dilaporkan"), fopt("approved", "Disetujui")),
			},
			Totals: []string{"weight", "loss"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Kematian"), kSum("weight", "Total Bobot", TWeight, "weight", false),
				{Key: "loss", Label: "Estimasi Kerugian", Type: TMoney, Money: true, Calc: func(rows []Row) (any, *string, *string) {
					n := int64(sumOf(rows, "loss"))
					if n > 0 {
						return n, nil, sp(toneDanger)
					}
					return n, nil, nil
				}},
			},
			SQL: `
SELECT m.date, m.number, l.eartag, p.name, m.cause, m.death_weight_g, m.loss_amount, m.officer_name, m.status
FROM mortalities m
JOIN livestock l ON l.id = m.livestock_id
LEFT JOIN livestock_exits x ON x.id = m.exit_id
LEFT JOIN pens p ON p.id = COALESCE(x.origin_pen_id, l.pen_id)
WHERE m.farm_id = $1 AND ` + dr("m.date") + `
  AND ($5::text IS NULL OR COALESCE(x.origin_pen_id, l.pen_id)::text = $5::text)
  AND ($6::text IS NULL OR m.status = $6::text)
ORDER BY m.date DESC, m.number DESC`,
		},
		{
			ID: "weight-growth", Title: "Laporan Bobot & Pertumbuhan", Group: "livestock",
			Description: "Bobot awal dan akhir periode, kenaikan, dan ADG per ternak.",
			Columns: []Column{
				col("eartag", "Eartag", TText, 120), col("pen", "Kandang", TText, 130), col("block", "Blok", TText, 90),
				col("start_date", "Tanggal Awal", TDate, 110), col("start_weight", "Bobot Awal", TWeight, 110),
				col("end_date", "Tanggal Akhir", TDate, 110), col("end_weight", "Bobot Akhir", TWeight, 110),
				col("gain", "Kenaikan", TWeight, 100), col("days", "Hari", TInteger, 70), col("adg", "ADG (kg/hari)", TNumber, 110),
			},
			Filters: []FilterDef{lookupF("pen_id", "Kandang", "pens")},
			Totals:  []string{"gain"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Ternak"), kAvg("adg", "Rata-rata ADG (kg/hari)", TNumber, "adg"),
				kSum("gain", "Total Kenaikan", TWeight, "gain", false),
			},
			Tone: func(r Row) map[string]string {
				if r.Int("gain") < 0 {
					return map[string]string{"gain": toneDanger, "adg": toneDanger}
				}
				return nil
			},
			SQL: `
SELECT l.eartag, p.name, b.name, f.date, f.weight_g, e.date, e.weight_g, (e.weight_g - f.weight_g), (e.date - f.date),
  CASE WHEN e.date > f.date THEN round(((e.weight_g - f.weight_g) / 1000.0) / (e.date - f.date), 3)::float8 END
FROM livestock l
LEFT JOIN pens p ON p.id = l.pen_id
LEFT JOIN blocks b ON b.id = l.block_id
JOIN LATERAL (
  SELECT w.date, w.weight_g FROM weighings w
  WHERE w.livestock_id = l.id AND w.correction_state <> 'superseded' AND ($3::date IS NULL OR w.date <= $3::date)
  ORDER BY w.date DESC, w.seq_at DESC LIMIT 1) e ON true
JOIN LATERAL (
  SELECT w.date, w.weight_g FROM weighings w
  WHERE w.livestock_id = l.id AND w.correction_state <> 'superseded' AND w.date <= e.date
  ORDER BY (w.date <= COALESCE($2::date, '0001-01-01'::date)) DESC,
           CASE WHEN w.date <= COALESCE($2::date, '0001-01-01'::date) THEN w.date END DESC, w.date ASC, w.seq_at ASC
  LIMIT 1) f ON true
WHERE l.farm_id = $1 AND ($5::text IS NULL OR l.pen_id::text = $5::text)
  AND EXISTS (SELECT 1 FROM weighings w WHERE w.livestock_id = l.id AND w.correction_state <> 'superseded' AND ` + dr("w.date") + `)
ORDER BY l.eartag`,
		},
		{
			ID: "weighing-log", Title: "Laporan Log Penimbangan", Group: "livestock", MaxPDF: 400,
			Description: "Semua catatan timbang: bobot, selisih, ADG, dan sesi.",
			Columns: []Column{
				col("date", "Tanggal", TDate, 100), col("eartag", "Eartag", TText, 120), col("pen", "Kandang", TText, 120), col("block", "Blok", TText, 80),
				col("weight", "Bobot (kg)", TWeight, 100), col("prev_weight", "Bobot Sebelumnya (kg)", TWeight, 150),
				col("prev_date", "Tanggal Sebelumnya", TDate, 130), col("diff", "Selisih (kg)", TWeight, 100), col("adg", "ADG (kg/hari)", TNumber, 110),
				col("officer", "Operator", TText, 130), col("notes", "Catatan", TText, 180),
				statusCol("type", "Tipe", 110, opt("initial", "Bobot Awal", toneInfo), opt("routine", "Rutin", toneNeutral)),
				col("is_unusual", "Tidak Wajar", TBoolean, 100),
			},
			Filters: []FilterDef{
				lookupF("pen_id", "Kandang", "pens"),
				{Key: "block_id", Label: "Blok", Type: "lookup", Lookup: "blocks", DependsOn: "pen_id"},
				selectF("type", "Tipe", fopt("initial", "Bobot Awal"), fopt("routine", "Rutin")),
				boolF("is_unusual", "Tidak Wajar"),
			},
			Totals: []string{"diff"},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Penimbangan"), kAvg("avg", "Rata-rata Bobot", TWeight, "weight"), kSum("diff", "Total Selisih", TWeight, "diff", false),
				kCountIf("unusual", "Tidak Wajar", func(r Row) bool { return r.Bool("is_unusual") }, "perlu verifikasi", toneDanger),
			},
			Tone: func(r Row) map[string]string {
				t := map[string]string{}
				if !r.Nil("diff") && r.Int("diff") < 0 {
					t["diff"], t["adg"] = toneDanger, toneDanger
				}
				if r.Bool("is_unusual") {
					t["is_unusual"] = toneDanger
				}
				return t
			},
			SQL: `
WITH wl AS (
  SELECT w.id, w.livestock_id, w.date, w.weight_g, w.type, w.is_unusual, w.officer_name, w.notes,
    LAG(w.weight_g) OVER (PARTITION BY w.livestock_id ORDER BY w.date, w.seq_at) AS prev_w,
    LAG(w.date) OVER (PARTITION BY w.livestock_id ORDER BY w.date, w.seq_at) AS prev_d
  FROM weighings w WHERE w.farm_id = $1 AND w.correction_state <> 'superseded'
)
SELECT wl.date, l.eartag, p.name, b.name, wl.weight_g, wl.prev_w, wl.prev_d, (wl.weight_g - wl.prev_w),
  CASE WHEN wl.prev_d IS NOT NULL AND wl.date > wl.prev_d THEN round(((wl.weight_g - wl.prev_w) / 1000.0) / (wl.date - wl.prev_d), 3)::float8 END,
  wl.officer_name, wl.notes, wl.type, wl.is_unusual
FROM wl
JOIN livestock l ON l.id = wl.livestock_id
LEFT JOIN pens p ON p.id = l.pen_id
LEFT JOIN blocks b ON b.id = l.block_id
WHERE ` + dr("wl.date") + `
  AND ($5::text IS NULL OR l.pen_id::text = $5::text)
  AND ($6::text IS NULL OR l.block_id::text = $6::text)
  AND ($7::text IS NULL OR wl.type = $7::text)
  AND ($8::text IS NULL OR wl.is_unusual = ($8::text = 'true'))
ORDER BY wl.date DESC, l.eartag`,
		},
		{
			ID: "weighing-session-comparison", Title: "Perbandingan Sesi Timbang", Group: "livestock", Snapshot: true,
			Description: "Bobot tiga sesi timbang terakhir per ternak.",
			Columns: []Column{
				col("eartag", "Eartag", TText, 120), col("pen", "Kandang", TText, 130),
				col("d1", "Tanggal Terakhir", TDate, 120), col("w1", "Bobot Terakhir", TWeight, 110),
				col("d2", "Tanggal Sebelumnya", TDate, 130), col("w2", "Bobot Sebelumnya", TWeight, 120),
				col("d3", "Tanggal Sebelum Itu", TDate, 130), col("w3", "Bobot Sebelum Itu", TWeight, 130),
				col("diff", "Selisih Terakhir", TWeight, 110),
			},
			Filters: []FilterDef{lookupF("pen_id", "Kandang", "pens")},
			KPIs:    []KPIDef{kCount("count", "Jumlah Ternak"), kAvg("avg", "Rata-rata Bobot Terakhir", TWeight, "w1")},
			Tone: func(r Row) map[string]string {
				if !r.Nil("diff") && r.Int("diff") < 0 {
					return map[string]string{"diff": toneDanger}
				}
				return nil
			},
			SQL: `
WITH r AS (
  SELECT w.livestock_id, w.date, w.weight_g,
    ROW_NUMBER() OVER (PARTITION BY w.livestock_id ORDER BY w.date DESC, w.seq_at DESC) AS rn
  FROM weighings w WHERE w.farm_id = $1 AND w.correction_state <> 'superseded' AND ($3::date IS NULL OR w.date <= $3::date)
)
SELECT l.eartag, p.name, r1.date, r1.weight_g, r2.date, r2.weight_g, r3.date, r3.weight_g, (r1.weight_g - r2.weight_g)
FROM livestock l
JOIN r r1 ON r1.livestock_id = l.id AND r1.rn = 1
LEFT JOIN r r2 ON r2.livestock_id = l.id AND r2.rn = 2
LEFT JOIN r r3 ON r3.livestock_id = l.id AND r3.rn = 3
LEFT JOIN pens p ON p.id = l.pen_id
WHERE l.farm_id = $1 AND l.status = 'active' AND ($5::text IS NULL OR l.pen_id::text = $5::text)
ORDER BY l.eartag`,
		},
		{
			ID: "livestock-health", Title: "Laporan Kesehatan Ternak", Group: "livestock",
			Description: "Catatan kesehatan: penyakit, tindakan, obat, petugas.",
			Columns: []Column{
				col("date", "Tanggal", TDate, 100), col("eartag", "Eartag", TText, 120), col("pen", "Kandang", TText, 120),
				col("treatment", "Penanganan", TText, 130), col("complaint", "Keluhan / Penyakit", TText, 170), col("action", "Tindakan", TText, 170),
				col("medicine", "Obat", TText, 140), col("dose", "Dosis", TText, 90), col("officer", "Petugas", TText, 130),
				statusCol("status_after", "Status Setelah", 120, opt("active", "Aktif", toneSuccess), opt("quarantine", "Karantina", toneWarning)),
				col("is_recovered", "Sembuh", TBoolean, 80),
			},
			Filters: []FilterDef{
				lookupF("pen_id", "Kandang", "pens"),
				selectF("status_after", "Status Setelah", fopt("active", "Aktif"), fopt("quarantine", "Karantina")),
				boolF("is_recovered", "Sembuh"),
			},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Catatan"),
				kCountIf("quarantine", "Karantina", func(r Row) bool { return r.Str("status_after") == "quarantine" }, "", ""),
				kCountIf("recovered", "Sembuh", func(r Row) bool { return r.Bool("is_recovered") }, "", ""),
			},
			SQL: `
SELECT h.date, l.eartag, p.name, tt.name, h.complaint, h.action, h.medicine_name, h.dose, h.officer_name, h.status_after, h.is_recovered
FROM health_records h
JOIN livestock l ON l.id = h.livestock_id
JOIN treatment_types tt ON tt.id = h.treatment_type_id
LEFT JOIN pens p ON p.id = l.pen_id
WHERE h.farm_id = $1 AND ` + dr("h.date") + `
  AND ($5::text IS NULL OR l.pen_id::text = $5::text)
  AND ($6::text IS NULL OR h.status_after = $6::text)
  AND ($7::text IS NULL OR h.is_recovered = ($7::text = 'true'))
ORDER BY h.date DESC, l.eartag`,
		},
		{
			ID: "treatments", Title: "Laporan Treatment", Group: "livestock",
			Description: "Sesi treatment: suntik, obat, vitamin, cukur, potong kuku.",
			Columns: []Column{
				col("date", "Tanggal", TDate, 100), col("treatment", "Jenis Penanganan", TText, 170), col("count", "Jumlah Ternak", TInteger, 110),
				col("medicines", "Obat", TText, 220), col("officers", "Petugas", TText, 180),
			},
			Filters: []FilterDef{lookupF("treatment_type_id", "Jenis Penanganan", "treatment-types")},
			Totals:  []string{"count"},
			KPIs:    []KPIDef{kCount("sessions", "Jumlah Sesi"), kSum("animals", "Ternak Ditangani", TInteger, "count", false)},
			SQL: `
SELECT h.date, tt.name, COUNT(*)::bigint,
  COALESCE(string_agg(DISTINCT h.medicine_name, ', ') FILTER (WHERE h.medicine_name IS NOT NULL), ''),
  COALESCE(string_agg(DISTINCT h.officer_name, ', '), '')
FROM health_records h JOIN treatment_types tt ON tt.id = h.treatment_type_id
WHERE h.farm_id = $1 AND ` + dr("h.date") + ` AND ($5::text IS NULL OR h.treatment_type_id::text = $5::text)
GROUP BY h.date, tt.id, tt.name ORDER BY h.date DESC, tt.name`,
		},
		{
			ID: "quarantine", Title: "Laporan Karantina", Group: "livestock",
			Description: "Episode karantina: asal, tanggal mulai dan selesai.",
			Columns: []Column{
				col("eartag", "Eartag", TText, 120), col("pen", "Kandang Karantina", TText, 150), col("block", "Blok", TText, 90),
				col("origin", "Kandang Asal", TText, 130), col("start_date", "Mulai", TDate, 100), col("end_date", "Selesai", TDate, 100),
				col("days", "Lama (hari)", TInteger, 100), col("complaint", "Keluhan", TText, 180),
				statusCol("status", "Status", 110, opt("active", "Berjalan", toneWarning), opt("cleared", "Selesai", toneSuccess), opt("dead", "Mati", toneDanger)),
			},
			Filters: []FilterDef{
				selectF("status", "Status", fopt("active", "Berjalan"), fopt("cleared", "Selesai"), fopt("dead", "Mati")),
				lookupF("pen_id", "Kandang Karantina", "pens"),
			},
			KPIs: []KPIDef{
				kCount("count", "Jumlah Episode"),
				kCountIf("active", "Sedang Karantina", func(r Row) bool { return r.Str("status") == "active" }, "", toneWarning),
				kAvg("avg_days", "Rata-rata Lama (hari)", TInteger, "days"),
			},
			SQL: `
SELECT l.eartag, qp.name, qb.name, op.name, q.start_date, q.end_date, (COALESCE(q.end_date, $4::date) - q.start_date), q.complaint, q.status
FROM quarantines q
JOIN livestock l ON l.id = q.livestock_id
LEFT JOIN pens qp ON qp.id = q.quarantine_pen_id
LEFT JOIN blocks qb ON qb.id = q.quarantine_block_id
LEFT JOIN pens op ON op.id = q.origin_pen_id
WHERE q.farm_id = $1
  AND ($3::date IS NULL OR q.start_date <= $3::date)
  AND ($2::date IS NULL OR q.end_date IS NULL OR q.end_date >= $2::date)
  AND ($5::text IS NULL OR q.status = $5::text)
  AND ($6::text IS NULL OR q.quarantine_pen_id::text = $6::text)
ORDER BY q.start_date DESC, l.eartag`,
		},
	}
}
