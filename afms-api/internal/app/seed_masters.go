package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"afms-api/internal/modules/masterdata"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/rbac"
)

// SeedMasters — `api seed-masters [--commit]`: isi awal master data farm nyata agar tim bisa mulai input harian.
//
// Aturan:
//   - Hanya MENAMBAH butir yang namanya belum ada (tanpa peka huruf); tidak pernah mengubah/menghapus butir yang sudah ada.
//   - Daftar awal = daftar bawaan prototipe/produk (sama dengan data dev), lewat masterdata.Service.Create
//     (kode otomatis, validasi, audit), kecuali Shift Kerja (dataset tanpa "tambah") yang ditulis langsung.
//   - Penyebab Kematian diambil dari penyebab yang SUDAH tercatat di farm ini (data farm sendiri).
//   - Yang tidak boleh dikarang TIDAK diisi: harga Jenis Hewan, nama & kapasitas Gudang, nama Obat & Vaksin.
//   - Produk diisi NONAKTIF (masa simpan & harga belum ada) — tim melengkapi lalu mengaktifkan.
//   - Satu transaksi; pratinjau = jalankan lalu rollback (angka pratinjau = angka commit).
type SeedMastersReport struct {
	Committed bool
	Sections  []SeedMastersSection
	NotSeeded []SeedMastersSkip
}

// SeedMastersSection — hasil satu dataset.
type SeedMastersSection struct {
	Label    string
	Existing int      // butir yang sudah ada sebelum pengisian
	Added    []string // nama yang ditambahkan
	Note     string
}

// SeedMastersSkip — dataset yang sengaja tidak diisi.
type SeedMastersSkip struct {
	Label    string
	Existing int
	Reason   string
}

var errSeedMastersDryRun = errors.New("pratinjau seed-masters: rollback")

type seedMasterItem struct {
	name   string
	fields map[string]any
}

func smItems(names ...string) []seedMasterItem {
	out := make([]seedMasterItem, len(names))
	for i, n := range names {
		out[i] = seedMasterItem{name: n}
	}
	return out
}

// Daftar awal (prototipe `_shared.json` / data dev). Jangan menambah butir di sini tanpa persetujuan produk.
var (
	seedTreatmentTypes = []string{"Pengobatan", "Pemeriksaan", "Health Clearance", "Obat Cacing", "Potong Kuku", "Vitamin", "Vaksinasi"}
	seedDiseases       = []string{"Nafsu makan turun", "Diare", "Kembung", "Batuk", "Pincang", "Demam", "Mata berair"}
	seedStockCats      = []seedMasterItem{
		{"Pakan", map[string]any{"kind": "feed"}}, {"Obat", map[string]any{"kind": "medicine"}}, {"Vitamin", map[string]any{"kind": "vitamin"}},
		{"Suplemen / Mineral", map[string]any{"kind": "supplement"}}, {"Lainnya", map[string]any{"kind": "other"}},
	}
	seedExpenseCats = []seedMasterItem{
		{"Pembelian Ternak", map[string]any{"group": "purchase"}}, {"Pakan", map[string]any{"group": "feed"}},
		{"Obat-obatan", map[string]any{"group": "medical"}}, {"Vaksin", map[string]any{"group": "medical"}},
		{"Jasa Pemotongan", map[string]any{"group": "slaughter"}}, {"Packaging", map[string]any{"group": "slaughter"}},
		{"Transportasi", map[string]any{"group": "transport"}}, {"Gaji ABK / Karyawan", map[string]any{"group": "labor"}},
		{"Listrik & Air", map[string]any{"group": "operational"}}, {"Maintenance", map[string]any{"group": "operational"}},
		{"Biaya Lain-lain", map[string]any{"group": "other"}},
	}
	seedRevenueCats = []string{"Penjualan Ternak Hidup", "Penjualan Karkas", "Penjualan Potongan Daging", "Jasa"}
	// Produk: satuan prototipe (ekor/set/pack) dipetakan ke "pcs" seperti aturan katalog; kategori & karkas bawaan dari prototipe.
	seedProducts = []struct {
		name, category string
		carcass        bool
	}{
		{"Karkas Domba", "Karkas", true}, {"Daging Domba Potong", "Daging", false}, {"Kepala Domba", "By-product", false},
		{"Kaki Domba", "By-product", false}, {"Jeroan", "By-product", false}, {"Kulit", "By-product", false},
	}
	seedShifts = []struct{ name, key, start, end string }{
		{"Pagi", "morning", "06:00", "14:00"}, {"Siang", "afternoon", "14:00", "22:00"}, {"Malam", "night", "22:00", "06:00"},
	}
)

// SeedMasters menjalankan pengisian awal untuk farmID; actorEmail = akun aktif farm itu (dicatat di audit).
func SeedMasters(ctx context.Context, d *db.DB, farmID, actorEmail string, commit bool) (*SeedMastersReport, error) {
	rep := &SeedMastersReport{}
	svc := masterdata.NewService(d)
	err := d.InTx(ctx, func(ctx context.Context) error {
		q := d.Q(ctx)
		var actorID, actorName string
		if err := q.QueryRow(ctx, `SELECT u.id::text, u.display_name FROM users u JOIN farm_members fm ON fm.user_id = u.id AND fm.farm_id = $1 AND fm.is_active
			WHERE lower(u.email) = lower($2) AND u.is_active`, farmID, actorEmail).Scan(&actorID, &actorName); err != nil {
			if db.IsNoRows(err) {
				return fmt.Errorf("akun %q tidak ditemukan atau bukan anggota aktif farm ini", actorEmail)
			}
			return err
		}
		p := &auth.Principal{UserID: actorID, Name: actorName, FarmID: farmID, Permissions: rbac.NewSet("*")}
		ctx = auth.WithPrincipal(ctx, p) // audit mencatat pelaku & farm dari konteks

		existing := func(table string) (map[string]bool, error) {
			rows, err := q.Query(ctx, `SELECT lower(btrim(name)) FROM `+table+` WHERE farm_id = $1`, farmID)
			if err != nil {
				return nil, err
			}
			defer rows.Close()
			m := map[string]bool{}
			for rows.Next() {
				var n string
				if err := rows.Scan(&n); err != nil {
					return nil, err
				}
				m[n] = true
			}
			return m, rows.Err()
		}
		// viaService menambah butir yang belum ada lewat Service.Create; after (opsional) dijalankan per butir baru.
		viaService := func(label, key, table string, items []seedMasterItem, active bool, note string, after func(rowID string, it seedMasterItem) error) error {
			have, err := existing(table)
			if err != nil {
				return err
			}
			sec := SeedMastersSection{Label: label, Existing: len(have), Note: note}
			for _, it := range items {
				if have[strings.ToLower(it.name)] {
					continue
				}
				body := map[string]json.RawMessage{}
				put := func(k string, v any) {
					b, _ := json.Marshal(v)
					body[k] = b
				}
				put("name", it.name)
				if !active {
					put("is_active", false)
				}
				for k, v := range it.fields {
					put(k, v)
				}
				rec, _, err := svc.Create(ctx, p, key, body)
				if err != nil {
					return fmt.Errorf("%s %q: %w", label, it.name, err)
				}
				if after != nil {
					rid, _ := rec["id"].(string)
					if err := after(rid, it); err != nil {
						return fmt.Errorf("%s %q: %w", label, it.name, err)
					}
				}
				have[strings.ToLower(it.name)] = true
				sec.Added = append(sec.Added, it.name)
			}
			rep.Sections = append(rep.Sections, sec)
			return nil
		}

		// --- kesehatan ---
		tt := make([]seedMasterItem, len(seedTreatmentTypes))
		for i, n := range seedTreatmentTypes {
			tt[i] = seedMasterItem{n, map[string]any{"sort_order": i + 1}}
		}
		if err := viaService("Jenis Kegiatan Kesehatan", "treatment-types", "treatment_types", tt, true, "", nil); err != nil {
			return err
		}
		if err := viaService("Master Penyakit", "diseases", "health_complaints", smItems(seedDiseases...), true, "", nil); err != nil {
			return err
		}
		causes, long, err := seedMortalityCauses(ctx, q, farmID)
		if err != nil {
			return err
		}
		note := "dari penyebab yang sudah tercatat di Data Kematian farm ini"
		if len(long) > 0 {
			note += fmt.Sprintf("; %d penyebab > 100 karakter dilewati", len(long))
		}
		if err := viaService("Penyebab Kematian", "mortality-causes", "mortality_causes", smItems(causes...), true, note, nil); err != nil {
			return err
		}

		// --- operasional ---
		if err := viaService("Kategori Persediaan", "stock-categories", "stock_categories", seedStockCats, true, "", nil); err != nil {
			return err
		}
		if err := seedMasterShifts(ctx, q, farmID, rep); err != nil {
			return err
		}

		// --- keuangan ---
		if err := viaService("Kategori Biaya", "expense-categories", "expense_categories", seedExpenseCats, true, "", nil); err != nil {
			return err
		}
		if err := viaService("Kategori Pendapatan", "revenue-categories", "revenue_categories", smItems(seedRevenueCats...), true, "", nil); err != nil {
			return err
		}

		// --- produk (nonaktif) ---
		prods := make([]seedMasterItem, len(seedProducts))
		for i, sp := range seedProducts {
			prods[i] = seedMasterItem{sp.name, map[string]any{"unit": "pcs"}}
		}
		setProduct := func(rowID string, it seedMasterItem) error {
			for _, sp := range seedProducts {
				if sp.name == it.name {
					_, err := q.Exec(ctx, `UPDATE product_types SET category_name = $3, is_default_carcass_product = $4 WHERE farm_id = $1 AND id = $2`,
						farmID, rowID, sp.category, sp.carcass && !hasDefaultCarcass(ctx, q, farmID))
					return err
				}
			}
			return nil
		}
		if err := viaService("Produk", "products", "product_types", prods, false, "dibuat NONAKTIF: lengkapi Satuan, Masa Simpan & Harga lalu aktifkan", setProduct); err != nil {
			return err
		}

		// --- sengaja tidak diisi ---
		for _, s := range []struct{ label, table, reason string }{
			{"Jenis Hewan & Harga", "animal_types", "harga bawaan wajib dan tidak boleh dikarang — isi oleh Finance/Manajemen"},
			{"Jasa Aqiqah & Pupuk", "sales_services", "satuan & harga bawaan wajib dan tidak boleh dikarang — isi oleh Finance/Manajemen"},
			{"Storage/Gudang", "warehouses", "nama fasilitas & kapasitas fisik hanya diketahui tim lapangan"},
			{"Master Obat", "medicines", "belum ada daftar obat resmi farm — isi dari stok/apotek farm"},
			{"Master Vaksin", "vaccines", "belum ada daftar vaksin resmi farm — isi dari program vaksinasi farm"},
		} {
			var n int
			if err := q.QueryRow(ctx, `SELECT count(*) FROM `+s.table+` WHERE farm_id = $1`, farmID).Scan(&n); err != nil {
				return err
			}
			rep.NotSeeded = append(rep.NotSeeded, SeedMastersSkip{Label: s.label, Existing: n, Reason: s.reason})
		}
		if !commit {
			return errSeedMastersDryRun
		}
		return nil
	})
	if errors.Is(err, errSeedMastersDryRun) {
		return rep, nil
	}
	if err != nil {
		return nil, err
	}
	rep.Committed = true
	return rep, nil
}

// seedMortalityCauses — penyebab unik (tanpa peka huruf, dirapikan spasinya) dari Data Kematian farm ini.
func seedMortalityCauses(ctx context.Context, q db.Querier, farmID string) (names, tooLong []string, err error) {
	rows, err := q.Query(ctx, `SELECT min(btrim(cause)) FROM mortalities WHERE farm_id = $1 AND btrim(cause) <> ''
		GROUP BY lower(btrim(cause)) ORDER BY 1`, farmID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, nil, err
		}
		c = strings.Join(strings.Fields(c), " ")
		if utf8.RuneCountInString(c) > 100 {
			tooLong = append(tooLong, c)
			continue
		}
		names = append(names, c)
	}
	return names, tooLong, rows.Err()
}

func hasDefaultCarcass(ctx context.Context, q db.Querier, farmID string) bool {
	var ok bool
	_ = q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM product_types WHERE farm_id = $1 AND is_default_carcass_product)`, farmID).Scan(&ok)
	return ok
}

// seedMasterShifts — dataset Shift Kerja tidak punya "tambah" (kunci shift dipakai Tim Kandang), jadi ditulis langsung:
// hanya kunci shift yang belum ada; kode SHF-nnn melanjutkan nomor terakhir.
func seedMasterShifts(ctx context.Context, q db.Querier, farmID string, rep *SeedMastersReport) error {
	sec := SeedMastersSection{Label: "Shift Kerja"}
	if err := q.QueryRow(ctx, `SELECT count(*) FROM shifts WHERE farm_id = $1`, farmID).Scan(&sec.Existing); err != nil {
		return err
	}
	var next int
	if err := q.QueryRow(ctx, `SELECT COALESCE(max(substring(code from '^SHF-?([0-9]+)$')::int), 0) + 1 FROM shifts WHERE farm_id = $1`, farmID).Scan(&next); err != nil {
		return err
	}
	for i, s := range seedShifts {
		var taken bool
		if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM shifts WHERE farm_id = $1 AND (shift_key = $2 OR lower(name) = lower($3)))`,
			farmID, s.key, s.name).Scan(&taken); err != nil {
			return err
		}
		if taken {
			continue
		}
		if _, err := q.Exec(ctx, `INSERT INTO shifts (id, farm_id, code, name, shift_key, start_time, end_time, sort_order)
			VALUES ($1, $2, $3, $4, $5, $6::time, $7::time, $8)`, id.New(), farmID, fmt.Sprintf("SHF-%03d", next), s.name, s.key, s.start, s.end, i+1); err != nil {
			return err
		}
		next++
		sec.Added = append(sec.Added, fmt.Sprintf("%s %s–%s", s.name, s.start, s.end))
	}
	rep.Sections = append(rep.Sections, sec)
	return nil
}
