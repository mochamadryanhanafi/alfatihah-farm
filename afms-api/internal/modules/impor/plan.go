package impor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"afms-api/internal/modules/masterdata"
	"afms-api/internal/modules/ternak"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/period"
)

// rowPlan = hasil menerjemahkan satu baris berkas menjadi panggilan service domain.
type rowPlan struct {
	data  map[string]any
	errs  []fieldErr
	warns []warn
	// exec menulis lewat service domain (dalam savepoint yang dikelola pemanggil). Pada validasi baris yang sudah punya
	// errs tetap dijalankan lalu di-rollback agar galat service lain ikut dilaporkan; commit tidak pernah menjalankannya.
	exec func(ctx context.Context) ([]warn, error)
}

// runCtx memuat keadaan satu putaran (validasi atau commit): cache rujukan dan deteksi kembar dalam berkas.
type runCtx struct {
	s     *Service
	p     *auth.Principal
	farm  string
	tpl   *Template
	cache map[string]*refHit
	seen  map[string]int
}

type refHit struct {
	id, name string
}

func newRunCtx(s *Service, p *auth.Principal, tpl *Template) *runCtx {
	return &runCtx{s: s, p: p, farm: p.FarmID, tpl: tpl, cache: map[string]*refHit{}, seen: map[string]int{}}
}

func (rc *runCtx) plan(ctx context.Context, rowNum int, raw map[string]string) (rowPlan, error) {
	switch rc.tpl.Resource {
	case ResIntakes:
		return rc.planIntake(ctx, rowNum, raw)
	case ResWeighings:
		return rc.planWeighing(ctx, rowNum, raw)
	default:
		return rc.planMaster(ctx, rowNum, raw)
	}
}

// rowErrs memetakan galat service ke galat baris. Galat server/izin (5xx, 401, 403) = galat keras (dikembalikan).
func rowErrs(err error) ([]fieldErr, error) {
	var ae *apperr.Error
	if !errors.As(err, &ae) {
		return nil, err
	}
	if ae.Status >= 500 || ae.Status == 401 || ae.Status == 403 {
		return nil, err
	}
	if len(ae.Fields) == 0 {
		return []fieldErr{{Code: string(ae.Code), Message: ae.Message}}, nil
	}
	out := make([]fieldErr, 0, len(ae.Fields))
	for _, f := range ae.Fields {
		fe := fieldErr{Field: f.Field, Code: f.Code, Message: f.Message}
		if ae.Code == apperr.CodePeriodClosed {
			fe.Code, fe.Message = string(apperr.CodePeriodClosed), ae.Message
		}
		out = append(out, fe)
	}
	return out, nil
}

// ---- rujukan --------------------------------------------------------------------------------

// lookup mencari baris menurut kode atau nama (tanpa beda huruf) di farm. Hasil di-cache per putaran.
func (rc *runCtx) lookup(ctx context.Context, table string, hasCode bool, scopeCol, scopeID, key string) (*refHit, error) {
	k := strings.ToLower(strings.TrimSpace(key))
	ck := table + "|" + scopeID + "|" + k
	if h, ok := rc.cache[ck]; ok {
		return h, nil
	}
	args := []any{rc.farm, k}
	where := `lower(name) = $2`
	order := ``
	if hasCode {
		where = `(lower(name) = $2 OR lower(code) = $2)`
		order = ` ORDER BY (lower(code) = $2) DESC`
	}
	if scopeCol != "" {
		where += ` AND ` + scopeCol + ` = $3`
		args = append(args, scopeID)
	}
	var h refHit
	err := rc.s.d.Q(ctx).QueryRow(ctx, `SELECT id::text, name FROM `+table+` WHERE farm_id = $1 AND `+where+order+` LIMIT 1`, args...).Scan(&h.id, &h.name)
	if err != nil {
		if isNoRows(err) {
			rc.cache[ck] = nil
			return nil, nil
		}
		return nil, apperr.Internal(err)
	}
	rc.cache[ck] = &h
	return &h, nil
}

func (rc *runCtx) closedErr(ctx context.Context, field, iso string) (*fieldErr, error) {
	d, err := parseISO(iso)
	if err != nil {
		return nil, nil
	}
	closed, err := period.IsClosed(ctx, rc.s.d.Q(ctx), rc.farm, d)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if !closed {
		return nil, nil
	}
	return &fieldErr{Field: field, Code: string(apperr.CodePeriodClosed),
		Message: fmt.Sprintf("Periode %s %d sudah ditutup (CLOSED). Data tidak dapat diubah langsung — buat Adjustment untuk koreksi.", bulanID[d.Month()-1], d.Year())}, nil
}

var bulanID = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// ---- Ternak Masuk ---------------------------------------------------------------------------

func (rc *runCtx) planIntake(ctx context.Context, rowNum int, raw map[string]string) (rowPlan, error) {
	var pl rowPlan
	data := map[string]any{}
	var in ternak.IntakeInput
	add := func(f, code, msg string) { pl.errs = append(pl.errs, fieldErr{Field: f, Code: code, Message: msg}) }

	tag := ternak.NormEartag(raw["eartag"])
	in.Eartag = tag
	data["eartag"] = tag
	if tag != "" {
		if first, dup := rc.seen["intake|"+tag]; dup {
			add("eartag", apperr.FieldDuplicate, fmt.Sprintf("Eartag kembar dengan baris %d di berkas ini.", first))
		} else {
			rc.seen["intake|"+tag] = rowNum
		}
	}
	in.Sex = normSex(raw["sex"])
	data["sex"] = in.Sex
	in.Origin = normOrigin(raw["origin"])
	data["origin"] = in.Origin

	if v := raw["entry_date"]; v != "" {
		if iso, ok := parseDateCell(v); ok {
			in.EntryDate = iso
			if fe, err := rc.closedErr(ctx, "entry_date", iso); err != nil {
				return pl, err
			} else if fe != nil {
				pl.errs = append(pl.errs, *fe)
			}
		} else {
			add("entry_date", apperr.FieldInvalid, "Tanggal masuk tidak valid.")
		}
	}
	data["entry_date"] = in.EntryDate

	if v := raw["initial_weight_kg"]; v != "" {
		if g, ok := parseKgToGram(v); ok {
			in.InitialWeightG = &g
			data["initial_weight_g"] = g
		} else {
			add("initial_weight_g", apperr.FieldInvalid, "Bobot awal tidak valid.")
		}
	}

	// kandang → blok
	var penID string
	if v := raw["pen"]; v != "" {
		h, err := rc.lookup(ctx, "pens", true, "", "", v)
		if err != nil {
			return pl, err
		}
		if h == nil {
			add("pen_id", apperr.FieldNotFound, "Kandang tidak ditemukan.")
		} else {
			penID, in.PenID = h.id, h.id
			data["pen"] = h.name
		}
	}
	if v := raw["block"]; v != "" {
		var h *refHit
		if penID != "" {
			var err error
			if h, err = rc.lookup(ctx, "blocks", true, "pen_id", penID, v); err != nil {
				return pl, err
			}
		}
		if h == nil {
			if penID != "" || raw["pen"] == "" {
				add("block_id", apperr.FieldNotFound, "Blok tidak ditemukan di kandang ini.")
			}
		} else {
			in.BlockID = h.id
			data["block"] = v
		}
	}
	if v := raw["breed"]; v != "" {
		h, err := rc.lookup(ctx, "breeds", true, "", "", v)
		if err != nil {
			return pl, err
		}
		if h == nil {
			add("breed_id", apperr.FieldNotFound, "Ras tidak ditemukan.")
		} else {
			in.BreedID = h.id
			data["breed"] = h.name
		}
	}
	if v := raw["birth_date"]; v != "" {
		if iso, ok := parseDateCell(v); ok {
			in.BirthDate = iso
			data["birth_date"] = iso
		} else {
			add("birth_date", apperr.FieldInvalid, "Tanggal lahir tidak valid.")
		}
	}
	in.EartagColor = strings.TrimSpace(raw["eartag_color"])
	if in.EartagColor != "" {
		data["eartag_color"] = in.EartagColor
	}
	if v := raw["supplier"]; v != "" {
		h, err := rc.lookup(ctx, "suppliers", true, "", "", v)
		if err != nil {
			return pl, err
		}
		if h == nil {
			add("supplier_id", apperr.FieldNotFound, "Supplier tidak ditemukan.")
		} else {
			in.SupplierID = h.id
			data["supplier"] = h.name
		}
	}
	if v := raw["partner"]; v != "" {
		h, err := rc.lookup(ctx, "partners", true, "", "", v)
		if err != nil {
			return pl, err
		}
		if h == nil {
			add("partner_id", apperr.FieldNotFound, "Mitra tidak ditemukan.")
		} else {
			in.PartnerID = h.id
			data["partner"] = h.name
		}
	}
	if v := ternak.NormEartag(raw["dam_eartag"]); v != "" {
		var damID string
		err := rc.s.d.Q(ctx).QueryRow(ctx, `SELECT id::text FROM livestock WHERE farm_id = $1 AND eartag = $2`, rc.farm, v).Scan(&damID)
		switch {
		case err == nil:
			in.DamID = damID
			data["dam_eartag"] = v
		case isNoRows(err):
			add("dam_id", apperr.FieldNotFound, "Induk harus ternak betina yang sudah terdaftar.")
		default:
			return pl, apperr.Internal(err)
		}
	}
	// 💰 hanya bila pengimpor berizin finance.view (kolom tak ada di template bagi yang lain)
	if v, ok := raw["purchase_price"]; ok && v != "" && rc.p.Can(PermFinanceView) {
		if n, ok := parseMoney(v); ok {
			in.PurchasePrice = &n
			data["purchase_price_amount"] = n
		} else {
			add("purchase_price_amount", apperr.FieldInvalid, "Harga beli tidak valid.")
		}
	}
	if v := raw["condition"]; v != "" {
		in.Condition = normCondition(v)
		data["condition"] = in.Condition
	}
	in.Notes = strings.TrimSpace(raw["notes"])
	if in.Notes != "" {
		data["notes"] = in.Notes
	}

	pl.data = data
	{
		svc, p := rc.s.ternak, rc.p
		pl.exec = func(ctx context.Context) ([]warn, error) {
			_, err := svc.CreateIntake(ctx, p, in)
			return nil, err
		}
	}
	return pl, nil
}

// ---- Hasil Timbang --------------------------------------------------------------------------

func (rc *runCtx) planWeighing(ctx context.Context, rowNum int, raw map[string]string) (rowPlan, error) {
	var pl rowPlan
	data := map[string]any{}
	var in ternak.WeighingInput
	add := func(f, code, msg string) { pl.errs = append(pl.errs, fieldErr{Field: f, Code: code, Message: msg}) }

	tag := ternak.NormEartag(raw["eartag"])
	in.Eartag = tag
	data["eartag"] = tag

	if v := raw["weight_kg"]; v != "" {
		if g, ok := parseKgToGram(v); ok {
			in.WeightG = &g
			data["weight_g"] = g
		} else {
			add("weight_g", apperr.FieldInvalid, "Bobot tidak valid.")
		}
	}
	eff := ""
	if v := raw["date"]; v != "" {
		if iso, ok := parseDateCell(v); ok {
			in.Date, eff = iso, iso
		} else {
			add("date", apperr.FieldInvalid, "Tanggal timbang tidak valid.")
		}
	} else {
		eff = httpDate(rc.s.now())
		in.Date = ""
	}
	if eff != "" {
		data["date"] = eff
		if fe, err := rc.closedErr(ctx, "date", eff); err != nil {
			return pl, err
		} else if fe != nil {
			pl.errs = append(pl.errs, *fe)
		}
		if tag != "" {
			k := "weigh|" + tag + "|" + eff
			if first, dup := rc.seen[k]; dup {
				add("eartag", apperr.FieldDuplicate, fmt.Sprintf("Eartag dan tanggal kembar dengan baris %d di berkas ini.", first))
			} else {
				rc.seen[k] = rowNum
			}
		}
	}
	in.Notes = strings.TrimSpace(raw["notes"])
	if in.Notes != "" {
		data["notes"] = in.Notes
	}

	pl.data = data
	{
		svc, p := rc.s.ternak, rc.p
		pl.exec = func(ctx context.Context) ([]warn, error) {
			res, err := svc.CreateWeighing(ctx, p, in)
			if err != nil {
				return nil, err
			}
			var ws []warn
			for _, w := range res.Warnings {
				ws = append(ws, warn{Code: w.Code, Message: w.Message})
			}
			return ws, nil
		}
	}
	return pl, nil
}

// ---- Master Data ----------------------------------------------------------------------------

// masterRefTable memetakan kunci rujukan dataset ke tabel (sama dengan masterdata.refTable).
var masterRefTable = map[string]string{
	"pens": "pens", "blocks": "blocks", "task-categories": "task_categories", "stock-items": "stock_items", "warehouses": "warehouses",
}

func (rc *runCtx) planMaster(ctx context.Context, rowNum int, raw map[string]string) (rowPlan, error) {
	var pl rowPlan
	ds := rc.tpl.datasetRef
	data := map[string]any{}
	body := map[string]json.RawMessage{}
	set := func(k string, v any) {
		b, _ := json.Marshal(v)
		body[k] = b
	}
	add := func(f, code, msg string) { pl.errs = append(pl.errs, fieldErr{Field: f, Code: code, Message: msg}) }

	if v := strings.TrimSpace(raw["code"]); v != "" && !ds.CodeLocked {
		set("code", v)
		data["code"] = strings.ToUpper(v)
		if first, dup := rc.seen["code|"+strings.ToUpper(v)]; dup {
			add("code", apperr.FieldDuplicate, fmt.Sprintf("Kode kembar dengan baris %d di berkas ini.", first))
		} else {
			rc.seen["code|"+strings.ToUpper(v)] = rowNum
		}
	}
	if v := strings.TrimSpace(raw["name"]); v != "" {
		set("name", v)
		data["name"] = v
	}
	if v := strings.TrimSpace(raw["is_active"]); v != "" {
		if b, ok := parseBool(v); ok {
			set("is_active", b)
			data["is_active"] = b
		} else {
			add("is_active", apperr.FieldInvalid, "Status tidak valid.")
		}
	}
	for _, c := range rc.tpl.Columns {
		f := c.field
		if f == nil {
			continue
		}
		v := strings.TrimSpace(raw[c.Key])
		if v == "" {
			continue
		}
		switch f.Type {
		case masterdata.TInteger:
			if n, ok := parseInt(v); ok {
				set(f.Key, n)
				data[f.Key] = n
			} else {
				add(f.Key, apperr.FieldInvalid, f.Label+" tidak valid.")
			}
		case masterdata.TBoolean:
			if b, ok := parseBool(v); ok {
				set(f.Key, b)
				data[f.Key] = b
			} else {
				add(f.Key, apperr.FieldInvalid, f.Label+" tidak valid.")
			}
		case masterdata.TEnum:
			ev := strings.ToLower(v)
			set(f.Key, ev)
			data[f.Key] = ev
		case masterdata.TRef:
			table, ok := masterRefTable[f.Ref]
			if !ok {
				add(f.Key, apperr.FieldInvalid, f.Label+" tidak dapat diimpor.")
				break
			}
			h, err := rc.lookup(ctx, table, true, "", "", v)
			if err != nil {
				return pl, err
			}
			if h == nil {
				add(f.Key, apperr.FieldNotFound, f.Label+" tidak ditemukan.")
			} else {
				set(f.Key, h.id)
				data[f.Key] = h.name
			}
		case masterdata.TTime:
			if t, ok := parseTimeCell(v); ok {
				set(f.Key, t)
				data[f.Key] = t
			} else {
				add(f.Key, apperr.FieldInvalid, f.Label+" tidak valid. Gunakan format JJ:MM.")
			}
		case masterdata.TGram:
			if g, ok := parseKgToGramAllowZero(v); ok {
				set(f.Key, g)
				data[f.Key] = g
			} else {
				add(f.Key, apperr.FieldInvalid, f.Label+" tidak valid.")
			}
		case masterdata.TMoney:
			if n, ok := parseMoney(v); ok {
				set(f.Key, n)
				data[f.Key] = n
			} else {
				add(f.Key, apperr.FieldInvalid, f.Label+" tidak valid.")
			}
		default:
			set(f.Key, v)
			data[f.Key] = v
		}
	}
	pl.data = data
	{
		svc, p, key := rc.s.master, rc.p, ds.Key
		pl.exec = func(ctx context.Context) ([]warn, error) {
			_, _, err := svc.Create(ctx, p, key, body)
			return nil, err
		}
	}
	return pl, nil
}
