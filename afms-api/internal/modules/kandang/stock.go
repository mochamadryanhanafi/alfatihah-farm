package kandang

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// CategoryRef = {id, name, kind}.
type CategoryRef struct{ ID, Name, Kind string }

// SupplierRef = {id, name}.
type SupplierRef struct{ ID, Name string }

// StockItemView adalah item persediaan.
type StockItemView struct {
	ID, Code, Name  string
	Category        CategoryRef
	Unit            string
	PackageUnit     string
	PackageSize     *Qty
	OnHand, Min     Qty
	Status          string
	In, Out         Qty // pada periode (hanya daftar)
	DefaultSupplier *SupplierRef
	AvgPrice        int64
	LastPrice       *int64
	Version         int
}

// StockValue = nilai stok (qty × harga rata-rata, dibulatkan ke rupiah).
func (i StockItemView) StockValue() int64 { return value(i.OnHand, i.AvgPrice) }

// StockStatus menurut kontrak.
func (i StockItemView) StockStatus() string { return stockStatus(i.OnHand, i.Min) }

// StockSummary adalah ringkasan daftar item (AFMS-301).
type StockSummary struct {
	FeedUsed       Qty
	FeedUnit       string
	FeedUsedByItem []ItemQty
	UsageValue     int64
	StockValue     int64
	BelowMinimum   int
}

// ItemQty = {item_id, name, qty}.
type ItemQty struct {
	ItemID, Name string
	Qty          Qty
}

const selectItem = `
	SELECT i.id, i.code, i.name, c.id, c.name, c.kind, i.unit, coalesce(i.package_unit, ''),
	       (i.package_size_qty * 1000)::bigint, (i.on_hand_qty * 1000)::bigint, (i.min_qty * 1000)::bigint,
	       i.status, i.avg_price, i.last_price, i.version, s.id, s.name
	FROM stock_items i JOIN stock_categories c ON c.id = i.category_id
	LEFT JOIN suppliers s ON s.id = i.default_supplier_id`

func scanItem(r scanner) (*StockItemView, error) {
	var it StockItemView
	var pkg *int64
	var onHand, min int64
	var sID, sName *string
	if err := r.Scan(&it.ID, &it.Code, &it.Name, &it.Category.ID, &it.Category.Name, &it.Category.Kind, &it.Unit, &it.PackageUnit,
		&pkg, &onHand, &min, &it.Status, &it.AvgPrice, &it.LastPrice, &it.Version, &sID, &sName); err != nil {
		return nil, err
	}
	it.OnHand, it.Min = Qty(onHand), Qty(min)
	if pkg != nil {
		q := Qty(*pkg)
		it.PackageSize = &q
	}
	if sID != nil {
		it.DefaultSupplier = &SupplierRef{ID: *sID, Name: *sName}
	}
	return &it, nil
}

// ItemActions = allowed_actions butir stok (izin × status × jenis kategori).
func ItemActions(p *auth.Principal, it *StockItemView) []string {
	a := []string{}
	if p.Can(PermMasterManage) {
		a = append(a, "edit")
	}
	if p.Can(PermFeedManage) {
		a = append(a, "adjust")
		if it.Category.Kind != KindFeed {
			a = append(a, "record_usage")
		}
	}
	if p.Can(PermMasterManage) && it.Status == ItemActive {
		a = append(a, "purchase")
	}
	return a
}

func (s *Service) getItem(ctx context.Context, farmID, itemID string) (*StockItemView, error) {
	if !validID(itemID) {
		return nil, apperr.NotFound()
	}
	it, err := scanItem(s.q(ctx).QueryRow(ctx, selectItem+` WHERE i.farm_id = $1 AND i.id = $2`, farmID, itemID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internal(err)
	}
	return it, nil
}

// GetItem — GET /v1/stock-items/{id}.
func (s *Service) GetItem(ctx context.Context, p *auth.Principal, itemID string) (*StockItemView, error) {
	return s.getItem(ctx, p.FarmID, itemID)
}

// ListItems — GET /v1/stock-items (AFMS-301). Ringkasan ikut periode saja.
func (s *Service) ListItems(ctx context.Context, p *auth.Principal, lp ListParams) ([]StockItemView, StockSummary, httpPage, error) {
	var sum StockSummary
	for _, st := range lp.Status {
		if st != ItemActive && st != ItemInactive {
			return nil, sum, httpPage{}, apperr.BadRequest("Parameter status tidak dikenal.")
		}
	}
	var order string
	switch lp.Sort {
	case "":
		order = "c.sort_order, c.name, i.name, i.id"
	case "name":
		order = "i.name, i.id"
	case "-name":
		order = "i.name DESC, i.id"
	default:
		return nil, sum, httpPage{}, apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	var out []StockItemView
	var total int
	var more bool
	err := s.d.InReadTx(ctx, func(ctx context.Context) error {
		q := s.q(ctx)
		b := &qb{}
		b.add("i.farm_id = ?", p.FarmID)
		if len(lp.Status) > 0 {
			b.add("i.status = ANY(?)", lp.Status)
		}
		if lp.Q != "" {
			b.add("i.name ILIKE ?", like(lp.Q))
		}
		if lp.CategoryID != "" {
			b.add("i.category_id = ?", lp.CategoryID)
		}
		if lp.BelowMin {
			b.raw("(i.on_hand_qty <= 0 OR i.on_hand_qty < i.min_qty)")
		}
		if err := q.QueryRow(ctx, `SELECT count(*) FROM stock_items i WHERE `+b.where(), b.args...).Scan(&total); err != nil {
			return internal(err)
		}
		args := append(append([]any{}, b.args...), lp.Limit+1, lp.Offset)
		rows, err := q.Query(ctx, selectItem+` WHERE `+b.where()+` ORDER BY `+order+
			fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(b.args)+1, len(b.args)+2), args...)
		if err != nil {
			return internal(err)
		}
		for rows.Next() {
			it, err := scanItem(rows)
			if err != nil {
				rows.Close()
				return internal(err)
			}
			out = append(out, *it)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return internal(err)
		}
		if more = len(out) > lp.Limit; more {
			out = out[:lp.Limit]
		}

		// Masuk/terpakai pada periode untuk butir yang tampil.
		if len(out) > 0 {
			ids := make([]string, len(out))
			for i := range out {
				ids[i] = out[i].ID
			}
			mb := &qb{}
			mb.add("m.farm_id = ?", p.FarmID)
			mb.add("m.item_id = ANY(?)", ids)
			mb.raw("m.deleted_at IS NULL")
			mb.dateRange("m.date", lp.From, lp.To)
			mrows, err := q.Query(ctx, `SELECT m.item_id, coalesce(sum(m.qty) FILTER (WHERE m.qty > 0), 0) * 1000, coalesce(-sum(m.qty) FILTER (WHERE m.qty < 0), 0) * 1000
				FROM stock_movements m WHERE `+mb.where()+` GROUP BY m.item_id`, mb.args...)
			if err != nil {
				return internal(err)
			}
			io := map[string][2]int64{}
			for mrows.Next() {
				var iid string
				var in, outq int64
				if err := mrows.Scan(&iid, &in, &outq); err != nil {
					mrows.Close()
					return internal(err)
				}
				io[iid] = [2]int64{in, outq}
			}
			mrows.Close()
			if err := mrows.Err(); err != nil {
				return internal(err)
			}
			for i := range out {
				out[i].In, out[i].Out = Qty(io[out[i].ID][0]), Qty(io[out[i].ID][1])
			}
		}

		// Ringkasan (periode saja).
		sb := &qb{}
		sb.add("m.farm_id = ?", p.FarmID)
		sb.raw("m.deleted_at IS NULL AND m.type = 'usage'")
		sb.dateRange("m.date", lp.From, lp.To)
		urows, err := q.Query(ctx, `SELECT it.id, it.name, it.unit, c.kind, coalesce(-sum(m.qty), 0) * 1000, coalesce(sum(m.value_amount), 0)
			FROM stock_movements m JOIN stock_items it ON it.id = m.item_id JOIN stock_categories c ON c.id = it.category_id
			WHERE `+sb.where()+` GROUP BY it.id, it.name, it.unit, c.kind`, sb.args...)
		if err != nil {
			return internal(err)
		}
		defer urows.Close()
		for urows.Next() {
			var iid, name, unit, kind string
			var qty, val int64
			if err := urows.Scan(&iid, &name, &unit, &kind, &qty, &val); err != nil {
				return internal(err)
			}
			sum.UsageValue += val
			if kind == KindFeed {
				sum.FeedUsed += Qty(qty)
				sum.FeedUsedByItem = append(sum.FeedUsedByItem, ItemQty{ItemID: iid, Name: name, Qty: Qty(qty)})
				if sum.FeedUnit == "" {
					sum.FeedUnit = unit
				}
			}
		}
		if err := urows.Err(); err != nil {
			return internal(err)
		}
		sortItemQty(sum.FeedUsedByItem)
		if sum.FeedUnit == "" {
			sum.FeedUnit = "kg"
		}
		return internal0(q.QueryRow(ctx, `SELECT coalesce(sum(round(on_hand_qty * avg_price)), 0)::bigint,
			count(*) FILTER (WHERE status = 'active' AND (on_hand_qty <= 0 OR on_hand_qty < min_qty))
			FROM stock_items WHERE farm_id = $1`, p.FarmID).Scan(&sum.StockValue, &sum.BelowMinimum))
	})
	if err != nil {
		return nil, sum, httpPage{}, err
	}
	return out, sum, pageInfo(total, lp.Offset, lp.Limit, more), nil
}

func sortItemQty(l []ItemQty) {
	for i := 1; i < len(l); i++ {
		for j := i; j > 0 && (l[j].Qty > l[j-1].Qty || (l[j].Qty == l[j-1].Qty && l[j].Name < l[j-1].Name)); j-- {
			l[j], l[j-1] = l[j-1], l[j]
		}
	}
}

// Opt membedakan "tidak dikirim" (Set=false), null (Set=true, Null=true), dan nilai.
type Opt[T any] struct {
	Set, Null bool
	Value     T
}

// ItemInput adalah isian Item Baru / Ubah Item. Version hanya untuk PATCH.
type ItemInput struct {
	Name, CategoryID, Unit, PackageUnit, PackageSizeQty Opt[string]
	DefaultSupplierID, MinQty, Status                   Opt[string]
	LastPrice                                           Opt[int64]
	Version                                             *int
}

type itemFields struct {
	Name, CategoryID, Unit, PackageUnit string
	PackageSize                         Qty
	SupplierID                          string
	Min                                 Qty
	Status                              string
}

func strOf(o Opt[string], cur string) string {
	if !o.Set {
		return cur
	}
	if o.Null {
		return ""
	}
	return strings.TrimSpace(o.Value)
}

// validateItem memvalidasi keadaan akhir item. Mengembalikan galat field (422) atau nil.
func (s *Service) validateItem(in ItemInput, cur itemFields, patch bool) (itemFields, *apperr.Validation) {
	var v apperr.Validation
	f := cur
	f.Name = strOf(in.Name, cur.Name)
	f.CategoryID = strOf(in.CategoryID, cur.CategoryID)
	f.Unit = strings.ToLower(strOf(in.Unit, cur.Unit))
	f.PackageUnit = strings.ToLower(strOf(in.PackageUnit, cur.PackageUnit))
	f.SupplierID = strOf(in.DefaultSupplierID, cur.SupplierID)
	f.Status = strOf(in.Status, cur.Status)
	switch {
	case f.Name == "":
		v.Add("name", apperr.FieldRequired, "Nama item wajib diisi.")
	case utf8.RuneCountInString(f.Name) > 80:
		v.Add("name", apperr.FieldTooLong, "Nama item maksimal 80 karakter.")
	}
	if f.CategoryID == "" {
		v.Add("category_id", apperr.FieldRequired, "Kategori wajib dipilih.")
	}
	switch {
	case f.Unit == "":
		v.Add("unit", apperr.FieldRequired, "Satuan wajib diisi.")
	case utf8.RuneCountInString(f.Unit) > 10:
		v.Add("unit", apperr.FieldTooLong, "Satuan maksimal 10 karakter.")
	}
	if f.PackageUnit != "" {
		switch {
		case utf8.RuneCountInString(f.PackageUnit) > 10:
			v.Add("package_unit", apperr.FieldTooLong, "Kemasan maksimal 10 karakter.")
		case f.PackageUnit == f.Unit:
			v.Add("package_unit", apperr.FieldInvalid, "Kemasan tidak boleh sama dengan satuan.")
		}
		size := cur.PackageSize
		if in.PackageSizeQty.Set {
			size = 0
			if !in.PackageSizeQty.Null {
				if q, ok := ParseQty(in.PackageSizeQty.Value); ok {
					size = q
				}
			}
		}
		if size <= 0 {
			v.Add("package_size_qty", apperr.FieldRequired, "Isi per kemasan wajib diisi bila satuan kemasan diisi.")
		}
		f.PackageSize = size
	} else {
		f.PackageSize = 0
	}
	if in.MinQty.Set {
		f.Min = 0
		if !in.MinQty.Null && strings.TrimSpace(in.MinQty.Value) != "" {
			q, ok := ParseQty(in.MinQty.Value)
			if !ok {
				v.Add("min_qty", apperr.FieldInvalid, "Stok minimum tidak boleh kurang dari 0.")
			}
			f.Min = q
		}
	}
	if f.Status != ItemActive && f.Status != ItemInactive {
		v.Add("status", apperr.FieldRequired, "Status wajib dipilih.")
	}
	if !patch && in.LastPrice.Set && !in.LastPrice.Null && in.LastPrice.Value < 0 {
		v.Add("last_price", apperr.FieldTooSmall, "Harga terakhir tidak boleh kurang dari 0.")
	}
	return f, &v
}

func (s *Service) checkItemRefs(ctx context.Context, farmID string, f itemFields) error {
	var cnt int
	if err := s.q(ctx).QueryRow(ctx, `SELECT count(*) FROM stock_categories WHERE farm_id = $1 AND id = $2 AND is_active`, farmID, nilIfInvalid(f.CategoryID)).Scan(&cnt); err != nil {
		return internal(err)
	}
	if cnt == 0 {
		return refNotFound("", "category_id", "Kategori wajib dipilih.")
	}
	if f.SupplierID != "" {
		if err := s.q(ctx).QueryRow(ctx, `SELECT count(*) FROM suppliers WHERE farm_id = $1 AND id = $2`, farmID, nilIfInvalid(f.SupplierID)).Scan(&cnt); err != nil {
			return internal(err)
		}
		if cnt == 0 {
			return refNotFound("", "default_supplier_id", "Supplier tidak ditemukan.")
		}
	}
	return nil
}

// nilIfInvalid mengembalikan nil untuk string yang bukan UUID (query tidak cocok, bukan galat SQL).
func nilIfInvalid(x string) any {
	if !validID(x) {
		return nil
	}
	return x
}

func duplicateName() *apperr.Error {
	e := apperr.Duplicate("Nama item sudah dipakai.")
	e.Fields = []apperr.Field{{Field: "name", Code: apperr.FieldDuplicate, Message: "Nama item sudah dipakai."}}
	return e
}

// CreateItem — POST /v1/stock-items (AFMS-305). Tidak menambah stok dan tidak membuat pergerakan.
func (s *Service) CreateItem(ctx context.Context, p *auth.Principal, in ItemInput) (*StockItemView, error) {
	f, v := s.validateItem(in, itemFields{}, false)
	if err := v.Err(); err != nil {
		return nil, err
	}
	if err := s.checkItemRefs(ctx, p.FarmID, f); err != nil {
		return nil, err
	}
	q := s.q(ctx)
	// Penomoran PKN-NNN per farm diserialkan dengan kunci advisory transaksi.
	if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, "stock-item:"+p.FarmID); err != nil {
		return nil, internal(err)
	}
	var dup bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM stock_items WHERE farm_id = $1 AND lower(name) = lower($2))`, p.FarmID, f.Name).Scan(&dup); err != nil {
		return nil, internal(err)
	}
	if dup {
		return nil, duplicateName()
	}
	var next int
	if err := q.QueryRow(ctx, `SELECT coalesce(max(substring(code from 5)::int), 0) + 1 FROM stock_items WHERE farm_id = $1 AND code ~ '^PKN-[0-9]+$'`, p.FarmID).Scan(&next); err != nil {
		return nil, internal(err)
	}
	iid := id.New()
	var last any
	if in.LastPrice.Set && !in.LastPrice.Null {
		last = in.LastPrice.Value
	}
	var pkgSize any
	if f.PackageUnit != "" {
		pkgSize = int64(f.PackageSize)
	}
	if _, err := q.Exec(ctx, `INSERT INTO stock_items (id, farm_id, code, name, category_id, unit, package_unit, package_size_qty, default_supplier_id,
			min_qty, last_price, initial_last_price, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, `+qtyArg("$8")+`, $9, `+qtyArg("$10")+`, $11, $11, $12)`,
		iid, p.FarmID, fmt.Sprintf("PKN-%03d", next), f.Name, f.CategoryID, f.Unit, nilStr(f.PackageUnit), pkgSize, nilStr(f.SupplierID),
		int64(f.Min), last, f.Status); err != nil {
		if db.IsUnique(err, "") {
			return nil, duplicateName()
		}
		return nil, internal(err)
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "stock_item.create", EntityType: "stock_item", EntityID: iid,
		Changes: map[string]any{"name": f.Name}}); err != nil {
		return nil, internal(err)
	}
	return s.getItem(ctx, p.FarmID, iid)
}

// UpdateItem — PATCH /v1/stock-items/{id} (AFMS-305 Ubah Item).
func (s *Service) UpdateItem(ctx context.Context, p *auth.Principal, itemID string, in ItemInput) (*StockItemView, error) {
	if !validID(itemID) {
		return nil, apperr.NotFound()
	}
	var cur *StockItemView
	var err error
	// Kunci baris item agar dua PATCH bersamaan tidak saling menimpa.
	if _, err = s.lockItem(ctx, p.FarmID, itemID); err != nil {
		return nil, err
	}
	if cur, err = s.getItem(ctx, p.FarmID, itemID); err != nil {
		return nil, err
	}
	if in.Version == nil || *in.Version != cur.Version {
		return nil, apperr.StaleVersion()
	}
	base := itemFields{Name: cur.Name, CategoryID: cur.Category.ID, Unit: cur.Unit, PackageUnit: cur.PackageUnit, Status: cur.Status, Min: cur.Min}
	if cur.PackageSize != nil {
		base.PackageSize = *cur.PackageSize
	}
	if cur.DefaultSupplier != nil {
		base.SupplierID = cur.DefaultSupplier.ID
	}
	f, v := s.validateItem(in, base, true)
	if f.Unit != cur.Unit && !v.Failed() {
		var n int
		if err := s.q(ctx).QueryRow(ctx, `SELECT count(*) FROM stock_movements WHERE item_id = $1`, itemID).Scan(&n); err != nil {
			return nil, internal(err)
		}
		if n > 0 {
			v.Add("unit", apperr.FieldNotAllowed, "Satuan tidak dapat diubah karena item sudah punya transaksi.")
		}
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	if err := s.checkItemRefs(ctx, p.FarmID, f); err != nil {
		return nil, err
	}
	q := s.q(ctx)
	if f.Name != cur.Name {
		var dup bool
		if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM stock_items WHERE farm_id = $1 AND lower(name) = lower($2) AND id <> $3)`, p.FarmID, f.Name, itemID).Scan(&dup); err != nil {
			return nil, internal(err)
		}
		if dup {
			return nil, duplicateName()
		}
	}
	var pkgSize any
	if f.PackageUnit != "" {
		pkgSize = int64(f.PackageSize)
	}
	tag, err := q.Exec(ctx, `UPDATE stock_items SET name = $3, category_id = $4, unit = $5, package_unit = $6, package_size_qty = `+qtyArg("$7")+`,
			default_supplier_id = $8, min_qty = `+qtyArg("$9")+`, status = $10, version = version + 1, updated_at = now()
		WHERE farm_id = $1 AND id = $2 AND version = $11`,
		p.FarmID, itemID, f.Name, f.CategoryID, f.Unit, nilStr(f.PackageUnit), pkgSize, nilStr(f.SupplierID), int64(f.Min), f.Status, cur.Version)
	if err != nil {
		if db.IsUnique(err, "") {
			return nil, duplicateName()
		}
		return nil, internal(err)
	}
	if tag.RowsAffected() == 0 {
		return nil, apperr.StaleVersion()
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "stock_item.update", EntityType: "stock_item", EntityID: itemID}); err != nil {
		return nil, internal(err)
	}
	return s.getItem(ctx, p.FarmID, itemID)
}

// --- Kartu Stok ----------------------------------------------------------------------

// DailyRow adalah satu baris tab Per Hari.
type DailyRow struct {
	Date                      time.Time
	Opening, In, Out, Closing Qty
}

// DailySummary = jumlah masuk/terpakai pada seluruh rentang.
type DailySummary struct {
	Unit    string
	In, Out Qty
}

// ListDaily — GET /v1/stock-items/{id}/daily. Satu baris per tanggal sampai hari ini, terbaru di atas.
func (s *Service) ListDaily(ctx context.Context, p *auth.Principal, itemID string, lp ListParams) ([]DailyRow, DailySummary, httpPage, error) {
	it, err := s.getItem(ctx, p.FarmID, itemID)
	if err != nil {
		return nil, DailySummary{}, httpPage{}, err
	}
	sum := DailySummary{Unit: it.Unit}
	today := s.today()
	from, to := lp.From, lp.To
	q := s.q(ctx)
	if from.IsZero() {
		var first *time.Time
		if err := q.QueryRow(ctx, `SELECT min(date) FROM stock_movements WHERE farm_id = $1 AND item_id = $2 AND deleted_at IS NULL`, p.FarmID, itemID).Scan(&first); err != nil {
			return nil, sum, httpPage{}, internal(err)
		}
		from = today
		if first != nil {
			from = dateOnly(*first)
		}
	}
	if to.IsZero() || to.After(today) {
		to = today
	}
	if from.After(to) {
		return nil, sum, pageInfo(0, 0, lp.Limit, false), nil
	}
	total := int(to.Sub(from).Hours()/24+0.5) + 1
	rows, err := q.Query(ctx, `
		WITH days AS (SELECT gs::date AS date FROM generate_series($3::date, $4::date, interval '1 day') gs)
		SELECT d.date,
		  (coalesce((SELECT sum(qty) FROM stock_movements m WHERE m.farm_id = $1 AND m.item_id = $2 AND m.deleted_at IS NULL AND m.date < d.date), 0) * 1000)::bigint,
		  (coalesce((SELECT sum(qty) FROM stock_movements m WHERE m.farm_id = $1 AND m.item_id = $2 AND m.deleted_at IS NULL AND m.date = d.date AND m.qty > 0), 0) * 1000)::bigint,
		  (coalesce((SELECT -sum(qty) FROM stock_movements m WHERE m.farm_id = $1 AND m.item_id = $2 AND m.deleted_at IS NULL AND m.date = d.date AND m.qty < 0), 0) * 1000)::bigint
		FROM days d ORDER BY d.date DESC LIMIT $5 OFFSET $6`, p.FarmID, itemID, from, to, lp.Limit+1, lp.Offset)
	if err != nil {
		return nil, sum, httpPage{}, internal(err)
	}
	var out []DailyRow
	for rows.Next() {
		var r DailyRow
		var o, i, u int64
		if err := rows.Scan(&r.Date, &o, &i, &u); err != nil {
			rows.Close()
			return nil, sum, httpPage{}, internal(err)
		}
		r.Opening, r.In, r.Out = Qty(o), Qty(i), Qty(u)
		r.Closing = r.Opening + r.In - r.Out
		out = append(out, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, sum, httpPage{}, internal(err)
	}
	more := len(out) > lp.Limit
	if more {
		out = out[:lp.Limit]
	}
	var in, outq int64
	if err := q.QueryRow(ctx, `SELECT coalesce(sum(qty) FILTER (WHERE qty > 0), 0) * 1000, coalesce(-sum(qty) FILTER (WHERE qty < 0), 0) * 1000
		FROM stock_movements WHERE farm_id = $1 AND item_id = $2 AND deleted_at IS NULL AND date >= $3 AND date <= $4`, p.FarmID, itemID, from, to).Scan(&in, &outq); err != nil {
		return nil, sum, httpPage{}, internal(err)
	}
	sum.In, sum.Out = Qty(in), Qty(outq)
	return out, sum, pageInfo(total, lp.Offset, lp.Limit, more), nil
}

// MovementView adalah satu transaksi pada Kartu Stok.
type MovementView struct {
	ID, Type, SourceType, SourceID string
	SourceNumber                   string
	Date                           time.Time
	Qty                            Qty
	Unit                           string
	Pen                            *PenRef
	TimeSlot                       string
	PackageQty                     *Qty
	PackageUnit                    string
	SupplierName, InvoiceNo        string
	Before, After                  *Qty
	Note, ActorName                string
	Value                          int64
}

// MovementActions = allowed_actions baris transaksi: hapus butuh master.manage (pembelian) atau feed.manage.
func MovementActions(p *auth.Principal, m *MovementView) []string {
	if m.SourceType == SrcPurchase {
		if p.Can(PermMasterManage) {
			return []string{"delete"}
		}
		return []string{}
	}
	if p.Can(PermFeedManage) {
		return []string{"delete"}
	}
	return []string{}
}

// ListMovements — GET /v1/stock-items/{id}/movements (tab Transaksi). Yang sudah dihapus tidak ditampilkan.
func (s *Service) ListMovements(ctx context.Context, p *auth.Principal, itemID string, lp ListParams) ([]MovementView, httpPage, error) {
	it, err := s.getItem(ctx, p.FarmID, itemID)
	if err != nil {
		return nil, httpPage{}, err
	}
	for _, t := range lp.Type {
		if !moveTypes[t] {
			return nil, httpPage{}, apperr.BadRequest("Parameter type tidak dikenal.")
		}
	}
	switch lp.Sort {
	case "", "-date":
	default:
		return nil, httpPage{}, apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	b := &qb{}
	b.add("m.farm_id = ?", p.FarmID)
	b.add("m.item_id = ?", itemID)
	b.raw("m.deleted_at IS NULL")
	b.dateRange("m.date", lp.From, lp.To)
	if len(lp.Type) > 0 {
		b.add("m.type = ANY(?)", lp.Type)
	}
	var total int
	q := s.q(ctx)
	if err := q.QueryRow(ctx, `SELECT count(*) FROM stock_movements m WHERE `+b.where(), b.args...).Scan(&total); err != nil {
		return nil, httpPage{}, internal(err)
	}
	args := append(append([]any{}, b.args...), lp.Limit+1, lp.Offset)
	rows, err := q.Query(ctx, `
		SELECT m.id, m.type, m.source_type, m.source_id, coalesce(f.number, ''), m.date, (m.qty * 1000)::bigint,
		       pn.id, pn.name, pn.code, coalesce(m.time_slot, ''), (m.package_qty * 1000)::bigint, coalesce(m.package_unit, ''),
		       coalesce(sp.name, ''), coalesce(m.invoice_no, ''), (m.before_qty * 1000)::bigint, (m.after_qty * 1000)::bigint,
		       coalesce(m.note, ''), coalesce(u.display_name, ''), m.value_amount
		FROM stock_movements m
		LEFT JOIN feedings f ON m.source_type = 'feeding' AND f.id = m.source_id
		LEFT JOIN pens pn ON pn.id = m.pen_id LEFT JOIN suppliers sp ON sp.id = m.supplier_id LEFT JOIN users u ON u.id = m.actor_id
		WHERE `+b.where()+fmt.Sprintf(` ORDER BY m.date DESC, m.created_at DESC, m.id DESC LIMIT $%d OFFSET $%d`, len(b.args)+1, len(b.args)+2), args...)
	if err != nil {
		return nil, httpPage{}, internal(err)
	}
	defer rows.Close()
	var out []MovementView
	for rows.Next() {
		var m MovementView
		var qty int64
		var pq, bq, aq *int64
		var pid, pname, pcode *string
		if err := rows.Scan(&m.ID, &m.Type, &m.SourceType, &m.SourceID, &m.SourceNumber, &m.Date, &qty, &pid, &pname, &pcode, &m.TimeSlot, &pq,
			&m.PackageUnit, &m.SupplierName, &m.InvoiceNo, &bq, &aq, &m.Note, &m.ActorName, &m.Value); err != nil {
			return nil, httpPage{}, internal(err)
		}
		m.Qty, m.Unit = Qty(qty), it.Unit
		if pid != nil {
			m.Pen = &PenRef{ID: *pid, Name: *pname, Code: *pcode}
		}
		m.PackageQty, m.Before, m.After = optQty(pq), optQty(bq), optQty(aq)
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, httpPage{}, internal(err)
	}
	more := len(out) > lp.Limit
	if more {
		out = out[:lp.Limit]
	}
	return out, pageInfo(total, lp.Offset, lp.Limit, more), nil
}

func optQty(v *int64) *Qty {
	if v == nil {
		return nil
	}
	q := Qty(*v)
	return &q
}
