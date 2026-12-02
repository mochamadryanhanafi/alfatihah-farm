package impor

import (
	"context"
	"sort"
	"strings"
	"unicode"

	"afms-api/internal/modules/masterdata"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
)

// Column adalah satu kolom template (kontrak: key, label, type, required, example, notes).
type Column struct {
	Key      string
	Label    string
	Type     string // string | text | enum | date | decimal | integer | money | boolean | reference | time
	Required bool
	Example  string
	Notes    string
	Money    bool // 💰: hanya untuk pengimpor finance.view

	// khusus master data
	field *masterdata.Field
}

// Template adalah satu jenis impor.
type Template struct {
	Key        string
	Resource   string
	Dataset    string // kosong bila bukan master_data
	Label      string
	WritePerm  string
	MaxRows    int
	Columns    []Column
	Examples   [][]string // dua baris contoh (urutan = Columns)
	Filename   string     // dasar nama berkas unduhan tanpa ekstensi
	datasetRef *masterdata.Dataset
}

// ---- Ternak Masuk ---------------------------------------------------------------------------

func intakeColumns() []Column {
	return []Column{
		{Key: "eartag", Label: "Eartag", Type: "string", Required: true, Example: "DMB-0174", Notes: "Unik per farm, maksimal 30 karakter."},
		{Key: "sex", Label: "Kelamin", Type: "enum", Required: true, Example: "Jantan", Notes: "male/female atau Jantan/Betina."},
		{Key: "origin", Label: "Asal", Type: "enum", Required: true, Example: "Pembelian", Notes: "purchase/born_on_farm/partner_consignment atau Pembelian/Lahir di Farm/Titipan Mitra."},
		{Key: "entry_date", Label: "Tanggal Masuk", Type: "date", Required: true, Example: "2026-11-10", Notes: "YYYY-MM-DD atau DD/MM/YYYY; tidak boleh melewati hari ini."},
		{Key: "initial_weight_kg", Label: "Bobot Awal (kg)", Type: "decimal", Required: true, Example: "38,5", Notes: "Kilogram; koma atau titik sebagai desimal."},
		{Key: "pen", Label: "Kandang", Type: "reference", Required: true, Example: "K1", Notes: "Kode atau nama kandang."},
		{Key: "block", Label: "Blok", Type: "reference", Example: "K1-A1", Notes: "Kode atau nama blok di kandang tersebut."},
		{Key: "breed", Label: "Ras", Type: "reference", Example: "Garut", Notes: "Nama atau kode ras."},
		{Key: "birth_date", Label: "Tanggal Lahir", Type: "date", Example: "2026-03-01"},
		{Key: "eartag_color", Label: "Warna Eartag", Type: "string", Example: "Kuning"},
		{Key: "supplier", Label: "Supplier", Type: "reference", Example: "CV Ternak Makmur", Notes: "Hanya untuk asal Pembelian."},
		{Key: "dam_eartag", Label: "Eartag Induk", Type: "string", Example: "", Notes: "Hanya untuk asal Lahir di Farm; induk harus betina yang sudah terdaftar."},
		{Key: "partner", Label: "Mitra", Type: "reference", Example: "", Notes: "Hanya untuk asal Titipan Mitra."},
		{Key: "purchase_price", Label: "Harga Beli (Rp)", Type: "money", Example: "2500000", Notes: "Hanya untuk asal Pembelian.", Money: true},
		{Key: "condition", Label: "Kondisi", Type: "enum", Example: "healthy", Notes: "healthy/sick/weak/nursing/weaned/adapting atau Sehat/Sakit/Lemah/Menyusui/Disapih/Adaptasi."},
		{Key: "notes", Label: "Catatan", Type: "string", Example: ""},
	}
}

func weighingColumns() []Column {
	return []Column{
		{Key: "eartag", Label: "Eartag", Type: "string", Required: true, Example: "DMB-0174"},
		{Key: "weight_kg", Label: "Bobot (kg)", Type: "decimal", Required: true, Example: "41,2", Notes: "Kilogram; koma atau titik sebagai desimal."},
		{Key: "date", Label: "Tanggal", Type: "date", Example: "2026-11-12", Notes: "Bawaan hari ini; tidak boleh melewati hari ini."},
		{Key: "notes", Label: "Catatan", Type: "string", Example: "Timbang rutin"},
	}
}

// columnsFor menyaring kolom 💰 bagi yang tak berizin finance.view.
func columnsFor(cols []Column, p *auth.Principal) []Column {
	out := make([]Column, 0, len(cols))
	for _, c := range cols {
		if c.Money && !p.Can(PermFinanceView) {
			continue
		}
		out = append(out, c)
	}
	return out
}

func exampleRows(cols []Column, second map[string]string) [][]string {
	r1 := make([]string, len(cols))
	r2 := make([]string, len(cols))
	for i, c := range cols {
		r1[i] = c.Example
		r2[i] = c.Example
		if v, ok := second[c.Key]; ok {
			r2[i] = v
		}
	}
	return [][]string{r1, r2}
}

func intakeTemplate(p *auth.Principal) Template {
	cols := columnsFor(intakeColumns(), p)
	return Template{Key: "livestock-intakes", Resource: ResIntakes, Label: "Ternak Masuk", WritePerm: PermLivestock, MaxRows: MaxRows,
		Columns: cols, Filename: "template-ternak-masuk",
		Examples: exampleRows(cols, map[string]string{"eartag": "DMB-0175", "sex": "Betina", "initial_weight_kg": "36,0", "block": "K1-A2", "eartag_color": "Hijau", "birth_date": "2026-02-14"})}
}

func weighingTemplate() Template {
	cols := weighingColumns()
	return Template{Key: "weighings", Resource: ResWeighings, Label: "Hasil Timbang", WritePerm: PermWeighing, MaxRows: MaxRows,
		Columns: cols, Filename: "template-hasil-timbang",
		Examples: exampleRows(cols, map[string]string{"eartag": "DMB-0175", "weight_kg": "36,8", "notes": ""})}
}

// ---- Master Data ----------------------------------------------------------------------------

// importableDataset: dataset yang boleh diimpor (can_create, bukan farms) dan boleh ditulis pemanggil.
func importableDataset(ds *masterdata.Dataset, p *auth.Principal) bool {
	return ds.CanCreate && ds.Key != "farms" && p.Can(ds.WritePerm)
}

// gramKey memetakan kunci field gram (min_weight_g) ke kunci kolom kilogram (min_weight_kg).
func gramKey(k string) string { return strings.TrimSuffix(k, "_g") + "_kg" }

func masterColumns(ds *masterdata.Dataset) []Column {
	var cols []Column
	if !ds.CodeLocked {
		cols = append(cols, Column{Key: "code", Label: "Kode", Type: "string", Notes: "Kosong = dibuat otomatis oleh server."})
	}
	cols = append(cols,
		Column{Key: "name", Label: "Nama", Type: "string", Required: true, Example: "Contoh " + ds.Label},
		Column{Key: "is_active", Label: "Aktif", Type: "boolean", Example: "ya", Notes: "ya/tidak; bawaan ya."},
	)
	for i := range ds.Fields {
		f := ds.Fields[i]
		if f.ReadOnly {
			continue
		}
		c := Column{Key: f.Key, Label: f.Label, Required: f.Required, field: &ds.Fields[i]}
		switch f.Type {
		case masterdata.TString:
			c.Type = "string"
		case masterdata.TText:
			c.Type = "text"
		case masterdata.TInteger:
			c.Type, c.Example = "integer", "1"
		case masterdata.TBoolean:
			c.Type, c.Example = "boolean", "ya"
		case masterdata.TEnum:
			c.Type = "enum"
			if len(f.Enum) > 0 {
				c.Example = f.Enum[0]
				c.Notes = "Salah satu: " + strings.Join(f.Enum, ", ") + "."
			}
		case masterdata.TRef:
			c.Type, c.Notes = "reference", "Kode atau nama "+f.Ref+"."
		case masterdata.TTime:
			c.Type, c.Example = "time", "08:00"
		case masterdata.TGram:
			c.Key, c.Label, c.Type, c.Example = gramKey(f.Key), f.Label+" (kg)", "decimal", "1"
			c.Notes = "Kilogram; dikonversi ke gram."
		case masterdata.TMoney:
			c.Type, c.Example, c.Money = "money", "1000", true
			c.Notes = "Rupiah."
		default:
			c.Type = "string"
		}
		cols = append(cols, c)
	}
	return cols
}

func masterTemplate(ds *masterdata.Dataset) Template {
	cols := masterColumns(ds)
	ex := exampleRows(cols, nil)
	for i, c := range cols {
		if c.Key == "name" {
			ex[1][i] = "Contoh " + ds.Label + " 2"
		}
	}
	return Template{Key: "master-data-" + ds.Key, Resource: ResMaster, Dataset: ds.Key, Label: ds.Label, WritePerm: ds.WritePerm, MaxRows: MaxRows,
		Columns: cols, Examples: ex, Filename: "template-master-data-" + ds.Key, datasetRef: ds}
}

// ---- katalog --------------------------------------------------------------------------------

// templates mengembalikan template yang boleh diimpor pemanggil (izin tulis domainnya), berurutan.
func (s *Service) templates(ctx context.Context, p *auth.Principal) ([]Template, error) {
	var out []Template
	if p.Can(PermLivestock) {
		out = append(out, intakeTemplate(p))
	}
	if p.Can(PermWeighing) {
		out = append(out, weighingTemplate())
	}
	if p.Can(PermMaster) {
		infos, err := s.master.ListDatasets(ctx, p)
		if err != nil {
			return nil, err
		}
		var ms []Template
		for _, di := range infos {
			if importableDataset(di.DS, p) {
				ms = append(ms, masterTemplate(di.DS))
			}
		}
		sort.SliceStable(ms, func(i, j int) bool { return ms[i].Key < ms[j].Key })
		out = append(out, ms...)
	}
	return out, nil
}

// template mencari satu template menurut kunci; nil bila tak dikenal atau tak boleh diimpor pemanggil.
func (s *Service) template(ctx context.Context, p *auth.Principal, key string) (*Template, error) {
	switch {
	case key == "livestock-intakes":
		if p.Can(PermLivestock) {
			t := intakeTemplate(p)
			return &t, nil
		}
	case key == "weighings":
		if p.Can(PermWeighing) {
			t := weighingTemplate()
			return &t, nil
		}
	case strings.HasPrefix(key, "master-data-") && p.Can(PermMaster):
		ds := strings.TrimPrefix(key, "master-data-")
		infos, err := s.master.ListDatasets(ctx, p)
		if err != nil {
			return nil, err
		}
		for _, di := range infos {
			if di.DS.Key == ds && importableDataset(di.DS, p) {
				t := masterTemplate(di.DS)
				return &t, nil
			}
		}
	}
	return nil, nil
}

// templateFor memilih template untuk sebuah impor (resource + dataset); galat validasi bila tak boleh.
func (s *Service) templateFor(ctx context.Context, p *auth.Principal, resource, dataset string, v *apperr.Validation) (*Template, error) {
	switch resource {
	case ResIntakes:
		if !p.Can(PermLivestock) {
			return nil, apperr.Forbidden()
		}
		t := intakeTemplate(p)
		return &t, nil
	case ResWeighings:
		if !p.Can(PermWeighing) {
			return nil, apperr.Forbidden()
		}
		t := weighingTemplate()
		return &t, nil
	case ResMaster:
		if !p.Can(PermMaster) {
			return nil, apperr.Forbidden()
		}
		if dataset == "" {
			v.Add("dataset", apperr.FieldRequired, "Dataset tidak dapat diimpor.")
			return nil, nil
		}
		infos, err := s.master.ListDatasets(ctx, p)
		if err != nil {
			return nil, err
		}
		for _, di := range infos {
			if di.DS.Key == dataset {
				if !importableDataset(di.DS, p) {
					if !p.Can(di.DS.WritePerm) {
						return nil, apperr.Forbidden()
					}
					break
				}
				t := masterTemplate(di.DS)
				return &t, nil
			}
		}
		v.Add("dataset", apperr.FieldInvalid, "Dataset tidak dapat diimpor.")
		return nil, nil
	}
	v.Add("resource", apperr.FieldInvalid, "Jenis impor tidak dikenal.")
	return nil, nil
}

// ---- pencocokan header ----------------------------------------------------------------------

// normHeader menormalkan judul kolom: huruf kecil, hanya huruf/angka ("Bobot Awal (kg)" → "bobotawalkg").
func normHeader(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// headerNames: semua bentuk judul yang diterima untuk sebuah kolom (kunci, label, label tanpa kurung).
func headerNames(c Column) []string {
	names := []string{normHeader(c.Key), normHeader(c.Label)}
	if i := strings.Index(c.Label, "("); i > 0 {
		names = append(names, normHeader(c.Label[:i]))
	}
	return names
}

// mapHeader memetakan indeks kolom berkas → Column. Mengembalikan juga kolom wajib yang tak ditemukan.
func mapHeader(header []string, cols []Column) (map[int]Column, []Column) {
	byName := map[string]Column{}
	for _, c := range cols {
		for _, n := range headerNames(c) {
			if n != "" {
				if _, dup := byName[n]; !dup {
					byName[n] = c
				}
			}
		}
	}
	idx := map[int]Column{}
	seen := map[string]bool{}
	for i, h := range header {
		c, ok := byName[normHeader(h)]
		if !ok || seen[c.Key] {
			continue
		}
		seen[c.Key] = true
		idx[i] = c
	}
	var missing []Column
	for _, c := range cols {
		if c.Required && !seen[c.Key] {
			missing = append(missing, c)
		}
	}
	return idx, missing
}
