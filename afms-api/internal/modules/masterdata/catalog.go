package masterdata

import "strings"

func ip(n int) *int      { return &n }
func i64(n int64) *int64 { return &n }

// Konstruktor field.
func fStr(key, label string, max int) Field {
	return Field{Key: key, Label: label, Type: TString, MaxLen: ip(max)}
}
func fText(key, label string, max int) Field {
	return Field{Key: key, Label: label, Type: TText, MaxLen: ip(max)}
}
func (f Field) req() Field { f.Required = true; return f }
func (f Field) ro() Field  { f.ReadOnly = true; return f }
func (f Field) bounds(min, max *int64) Field {
	f.Min, f.Max = min, max
	return f
}
func fInt(key, label string) Field { return Field{Key: key, Label: label, Type: TInteger} }
func fEnum(key, label string, vals ...string) Field {
	return Field{Key: key, Label: label, Type: TEnum, Enum: vals}
}
func fRef(key, label, ref string) Field { return Field{Key: key, Label: label, Type: TRef, Ref: ref} }

var fNotes = fText("notes", "Catatan", 500)

// cnt membuat subkueri jumlah baris yang merujuk t.id lewat salah satu kolom.
func cnt(table string, cols ...string) string {
	conds := make([]string, len(cols))
	for i, c := range cols {
		conds[i] = "x." + c + " = t.id"
	}
	return "(SELECT count(*) FROM " + table + " x WHERE " + strings.Join(conds, " OR ") + ")"
}

func sum(parts ...string) string { return strings.Join(parts, " + ") }

const (
	sysExpenseCat = `(t.is_system OR t.name LIKE '% (Sistem)' OR t.name = 'Gaji ABK / Karyawan')`
)

// Katalog adalah daftar 24 dataset berurutan (grup, lalu urutan tampil Master Data web).
// Label mengikuti afms-web/src/lib/pengaturan/sample.ts (turunan DESIGN web §12.2).
var catalog = buildCatalog()

func buildCatalog() []*Dataset {
	ds := []*Dataset{
		{Key: "farms", Group: "location", Label: "Farm", Table: "farms", Scope: "organization", CanCreate: true, WritePerm: PermFarm,
			CodePrefix: "FRM",
			Fields:     []Field{fStr("short_name", "Nama Singkat", 20).req(), fStr("location", "Lokasi", 120), fText("address", "Alamat", 300), fStr("phone", "Telepon", 30)},
			Usage:      sum(cnt("pens", "farm_id"), cnt("farm_members", "farm_id")),
			hooks:      farmHooks,
		},
		{Key: "pens", Group: "location", Label: "Kandang", Table: "pens", Scope: "farm", CanCreate: true, CanDelete: true, WritePerm: PermManage,
			CodePrefix: "K", CodeNoDash: true, LockKey: "pens",
			Fields: []Field{
				fStr("type_label", "Jenis Kandang", 30),
				fInt("capacity", "Kapasitas").ro().sel(`(SELECT COALESCE(sum(b.capacity), 0) FROM blocks b WHERE b.pen_id = t.id)`),
				fInt("block_count", "Jumlah Blok").ro().sel(`(SELECT count(*) FROM blocks b WHERE b.pen_id = t.id)`),
			},
			Usage: sum(cnt("blocks", "pen_id"), cnt("livestock", "pen_id"), cnt("feedings", "pen_id"), cnt("stock_purchases", "pen_id"),
				cnt("handovers", "pen_id"), cnt("transfers", "source_pen_id", "dest_pen_id"), cnt("tasks", "pen_id"), cnt("expenses", "pen_id"),
				cnt("employee_placements", "pen_id")),
			hooks: penHooks,
		},
		{Key: "blocks", Group: "location", Label: "Blok Kandang", Table: "blocks", Scope: "farm", CanCreate: true, CanDelete: true, WritePerm: PermManage,
			CodeLocked: true, NameScope: "pen_id", LockKey: "pens",
			Fields: []Field{
				fRef("pen_id", "Kandang", "pens").req(),
				fInt("capacity", "Kapasitas").req().bounds(i64(1), i64(1000)),
				{Key: "is_quarantine", Label: "Blok Karantina", Type: TBoolean},
				fInt("line_no", "Baris").req().bounds(i64(1), nil),
				fInt("row_no", "Deret").req().bounds(i64(1), nil),
				fEnum("side", "Sisi", "left", "right").req(),
			},
			Filters: []Filter{{Key: "pen_id", Col: "pen_id"}},
			Usage: sum(cnt("livestock", "block_id"), cnt("feedings", "block_id"), cnt("handovers", "block_id"), cnt("handover_counts", "block_id"),
				cnt("transfers", "source_block_id", "dest_block_id"), cnt("tasks", "block_id"), cnt("employee_placements", "block_id")),
			hooks: blockHooks,
		},
		{Key: "shifts", Group: "operations", Label: "Shift Kerja", Table: "shifts", Scope: "farm", WritePerm: PermManage, CodePrefix: "SHF",
			Fields: []Field{
				fEnum("shift_key", "Kunci Shift", "morning", "afternoon", "night").ro().sel(
					`COALESCE(t.shift_key, CASE WHEN extract(hour FROM t.start_time) BETWEEN 4 AND 11 THEN 'morning' WHEN extract(hour FROM t.start_time) BETWEEN 12 AND 19 THEN 'afternoon' ELSE 'night' END)`),
				{Key: "start_time", Label: "Jam Mulai", Type: TTime, Required: true},
				{Key: "end_time", Label: "Jam Selesai", Type: TTime, Required: true},
			},
			Usage: cnt("handovers", "from_shift_id", "to_shift_id"),
		},
		{Key: "task-categories", Group: "operations", Label: "Kategori Tugas", Table: "task_categories", Scope: "farm", CanCreate: true, CanDelete: true, WritePerm: PermManage,
			CodePrefix: "KTG", Usage: sum(cnt("task_templates", "category_id"), cnt("tasks", "category_id")),
		},
		{Key: "task-templates", Group: "operations", Label: "Master Tugas", Table: "task_templates", Scope: "farm", CanCreate: true, CanDelete: true, WritePerm: PermManage,
			CodePrefix: "MTG", NameMax: 150,
			Fields:  []Field{fRef("category_id", "Kategori", "task-categories").req(), fText("description", "Deskripsi", 500)},
			Filters: []Filter{{Key: "category_id", Col: "category_id"}},
			Usage:   cnt("tasks", "template_id"),
		},
		{Key: "stock-categories", Group: "operations", Label: "Kategori Persediaan", Table: "stock_categories", Scope: "farm", CanCreate: true, CanDelete: true, WritePerm: PermManage,
			CodePrefix: "KPS",
			Fields:     []Field{fEnum("kind", "Jenis", "feed", "medicine", "vitamin", "supplement", "other").req()},
			Filters:    []Filter{{Key: "kind", Col: "kind", Enum: []string{"feed", "medicine", "vitamin", "supplement", "other"}}},
			Usage:      cnt("stock_items", "category_id"),
			hooks:      stockCategoryHooks,
		},
		{Key: "kpi-definitions", Group: "operations", Label: "KPI ABK", Table: "kpi_definitions", Scope: "farm", WritePerm: PermManage, CodePrefix: "KPI",
			Fields: []Field{
				fEnum("kpi_key", "Kunci KPI", "task_completion", "punctuality", "shift_attendance").ro(),
				fInt("weight", "Bobot").req().bounds(i64(0), i64(100)),
			},
			hooks: kpiHooks,
		},
		{Key: "positions", Group: "operations", Label: "Jabatan ABK", Table: "positions", Scope: "farm", CanCreate: true, CanDelete: true, WritePerm: PermManage,
			CodePrefix: "JBT", Usage: cnt("employees", "position_id"),
		},
		{Key: "diseases", Group: "health", Label: "Master Penyakit", Table: "health_complaints", Scope: "farm", CanCreate: true, CanDelete: true, WritePerm: PermManage,
			CodePrefix: "PNY", Fields: []Field{fNotes},
		},
		// Jenis kegiatan kesehatan = tabel treatment_types yang wajib di tiap catatan kesehatan (AFMS-110); lookup ternak ikut berubah.
		{Key: "treatment-types", Group: "health", Label: "Jenis Kegiatan Kesehatan", Table: "treatment_types", Scope: "farm", CanCreate: true, CanDelete: true, WritePerm: PermManage,
			CodePrefix: "KKS", Fields: []Field{fInt("sort_order", "Urutan").nullZero(), fNotes}, Usage: cnt("health_records", "treatment_type_id"),
		},
		// Penyebab kematian: SARAN untuk form Catat Kematian; catatan kematian tetap menyimpan teks `cause` (tanpa FK).
		// Pemakaian = catatan kematian dengan penyebab bernama sama (tanpa peka huruf).
		{Key: "mortality-causes", Group: "health", Label: "Penyebab Kematian", Table: "mortality_causes", Scope: "farm", CanCreate: true, CanDelete: true, WritePerm: PermManage,
			CodePrefix: "PKM", Fields: []Field{fNotes},
			Usage: `(SELECT count(*) FROM mortalities x WHERE x.farm_id = t.farm_id AND lower(btrim(x.cause)) = lower(t.name))`,
		},
		{Key: "medicines", Group: "health", Label: "Master Obat", Table: "medicines", Scope: "farm", CanCreate: true, CanDelete: true, WritePerm: PermManage,
			CodePrefix: "OBT", Fields: []Field{fStr("unit", "Satuan", 20), fRef("stock_item_id", "Item Stok", "stock-items"), fNotes},
		},
		{Key: "vaccines", Group: "health", Label: "Master Vaksin", Table: "vaccines", Scope: "farm", CanCreate: true, CanDelete: true, WritePerm: PermManage,
			CodePrefix: "VKS", Fields: []Field{fRef("stock_item_id", "Item Stok", "stock-items"), fNotes},
		},
		{Key: "breeds", Group: "livestock", Label: "Ras Ternak", Table: "breeds", Scope: "farm", CanCreate: true, CanDelete: true, WritePerm: PermManage,
			CodePrefix: "RAS", Fields: []Field{fNotes}, Usage: cnt("livestock", "breed_id"),
		},
		{Key: "weight-grades", Group: "livestock", Label: "Grade Bobot", Table: "weight_grades", Scope: "farm", CanCreate: true, CanDelete: true, WritePerm: PermManage,
			CodePrefix: "GRD",
			Fields: []Field{
				{Key: "min_weight_g", Label: "Bobot Minimum", Type: TGram, Required: true, Min: i64(0)},
				{Key: "max_weight_g", Label: "Bobot Maksimum", Type: TGram},
				fInt("sort_order", "Urutan"),
			},
			hooks: gradeHooks,
		},
		{Key: "animal-types", Group: "livestock", Label: "Jenis Hewan & Harga", Table: "animal_types", Scope: "farm", CanCreate: true, CanDelete: true, WritePerm: PermManage,
			CodePrefix: "JNS",
			Fields: []Field{
				fEnum("default_price_basis", "Dasar Harga", "per_kg", "per_head").req(),
				{Key: "default_price_amount", Label: "Harga Bawaan", Type: TMoney, Required: true, Min: i64(0)},
			},
		},
		{Key: "suppliers", Group: "relations", Label: "Supplier", Table: "suppliers", Scope: "farm", CanCreate: true, CanDelete: true, WritePerm: PermManage,
			CodePrefix: "SUP",
			Fields:     []Field{fStr("contact_name", "Nama Kontak", 100), fStr("phone", "Telepon", 30), fText("address", "Alamat", 300), fNotes},
			Usage: sum(cnt("livestock", "supplier_id"), cnt("livestock_intakes", "supplier_id"), cnt("stock_items", "default_supplier_id"),
				cnt("stock_purchases", "supplier_id"), cnt("stock_movements", "supplier_id"), cnt("expenses", "supplier_id")),
		},
		{Key: "products", Group: "product_warehouse", Label: "Produk", Table: "product_types", Scope: "farm", CanCreate: true, CanDelete: true, WritePerm: PermManage,
			CodePrefix: "PRD",
			Fields: []Field{
				fEnum("unit", "Satuan", "kg", "pcs").req().sel(`CASE WHEN t.unit IN ('kg', 'pcs') THEN t.unit ELSE 'pcs' END`),
				fInt("shelf_life_days", "Masa Simpan (hari)").bounds(i64(0), i64(3650)).nullZero(),
				{Key: "default_price_amount", Label: "Harga Bawaan", Type: TMoney, Min: i64(0)},
			},
			InsertExtra: map[string]any{"category_name": "Lainnya"},
			Usage:       sum(cnt("product_stocks", "product_type_id"), cnt("cold_storage_receipts", "product_type_id"), cnt("expenses", "product_id"), cnt("invoice_items", "product_id")),
		},
		// Jasa di sales order. Nama, satuan, dan harga dicuplik ke baris SO, jadi mengubah master tidak mengubah dokumen lama.
		{Key: "sales-services", Group: "product_warehouse", Label: "Jasa Aqiqah & Pupuk", Table: "sales_services", Scope: "farm", CanCreate: true, CanDelete: true, WritePerm: PermManage,
			CodePrefix: "JSA",
			Fields: []Field{
				fEnum("kind", "Jenis", "aqiqah", "fertilizer").req(),
				fStr("unit", "Satuan", 20).req(),
				{Key: "default_price_amount", Label: "Harga Bawaan", Type: TMoney, Required: true, Min: i64(1), Col: "default_price"},
			},
			Filters: []Filter{{Key: "kind", Col: "kind", Enum: []string{"aqiqah", "fertilizer"}}},
			Usage:   `(SELECT count(*) FROM sales_order_items x WHERE x.farm_id = t.farm_id AND x.service_id = t.id)`,
			hooks:   salesServiceHooks,
		},
		{Key: "warehouses", Group: "product_warehouse", Label: "Storage/Gudang", Table: "warehouses", Scope: "farm", CanCreate: true, CanDelete: true, WritePerm: PermManage,
			CodePrefix: "GDG",
			Fields: []Field{
				fEnum("type", "Jenis", "cold_storage", "chiller", "freezer").req(),
				{Key: "capacity_weight_g", Label: "Kapasitas", Type: TGram, Required: true, Min: i64(1)},
				fStr("location_note", "Catatan Lokasi", 200),
			},
			Filters: []Filter{{Key: "type", Col: "type", Enum: []string{"cold_storage", "chiller", "freezer"}}},
			Usage:   `(SELECT count(*) FROM storage_locations x WHERE x.warehouse_id = t.id)`,
			hooks:   warehouseHooks,
		},
		{Key: "storage-locations", Group: "product_warehouse", Label: "Lokasi Simpan (Rak/Bin)", Table: "storage_locations", Scope: "farm", CanCreate: true, CanDelete: true, WritePerm: PermManage,
			CodeLocked: true, NameScope: "warehouse_id",
			NameExpr: `COALESCE(t.name, t.zone_name || ' ' || t.code)`,
			Fields: []Field{
				fRef("warehouse_id", "Gudang", "warehouses").req(),
				fStr("zone", "Zona", 20).req().sel(`COALESCE(t.zone, t.zone_name)`),
				fStr("rack", "Rak", 20).req().sel(`COALESCE(t.rack, t.code)`),
				fStr("bin", "Bin", 20),
				{Key: "capacity_weight_g", Label: "Kapasitas", Type: TGram, Min: i64(0), NullZero: true},
				fStr("code", "Kode Lokasi", 60).ro(),
			},
			Filters: []Filter{{Key: "warehouse_id", Col: "warehouse_id"}},
			Usage:   sum(cnt("product_stocks", "location_id"), cnt("carcasses", "location_id"), cnt("cold_storage_receipts", "location_id"), cnt("product_movements", "from_location_id", "to_location_id")),
			hooks:   locationHooks,
		},
		{Key: "expense-categories", Group: "finance", Label: "Kategori Biaya", Table: "expense_categories", Scope: "farm", CanCreate: true, CanDelete: true, WritePerm: PermManage,
			CodePrefix: "BYA",
			Fields: []Field{
				fEnum("group", "Kelompok", "purchase", "feed", "medical", "slaughter", "transport", "labor", "operational", "other").req(),
				{Key: "is_system", Label: "Bawaan Sistem", Type: TBoolean, ReadOnly: true, Sel: sysExpenseCat},
			},
			Filters:     []Filter{{Key: "group", Col: "group", Enum: []string{"purchase", "feed", "medical", "slaughter", "transport", "labor", "operational", "other"}}},
			Usage:       cnt("expenses", "category_id"),
			SystemExpr:  sysExpenseCat,
			SystemLocks: []string{"name", "code", "group"},
		},
		{Key: "revenue-categories", Group: "finance", Label: "Kategori Pendapatan", Table: "revenue_categories", Scope: "farm", CanCreate: true, CanDelete: true, WritePerm: PermManage,
			CodePrefix: "PND",
			Fields:     []Field{{Key: "is_system", Label: "Bawaan Sistem", Type: TBoolean, ReadOnly: true}},
			SystemExpr: `t.is_system`, SystemLocks: []string{"name", "code"},
		},
	}
	for _, d := range ds {
		if d.Usage == "" {
			d.Usage = "0"
		}
		if d.CodeLocked {
			// code dihitung server tetapi tampil sebagai field hanya-baca di katalog (blocks); storage-locations sudah mendefinisikannya.
			if _, ok := d.field("code"); !ok {
				d.Fields = append(d.Fields, fStr("code", "Kode", 20).ro())
			}
		}
	}
	return ds
}

func (f Field) sel(expr string) Field { f.Sel = expr; return f }
func (f Field) nullZero() Field       { f.NullZero = true; return f }

// find mengembalikan dataset menurut kunci.
func find(key string) *Dataset {
	for _, d := range catalog {
		if d.Key == key {
			return d
		}
	}
	return nil
}

// Keys mengembalikan kunci dataset terurut (untuk uji).
func Keys() []string {
	out := make([]string, len(catalog))
	for i, d := range catalog {
		out[i] = d.Key
	}
	return out
}
