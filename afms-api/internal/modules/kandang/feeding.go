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
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/id"
)

// FeedingLine adalah satu baris pakan (qty satuan dasar).
type FeedingLine struct {
	ID       string
	Item     ItemRef
	Qty      Qty
	AvgPrice int64
	Value    int64
}

// FeedingView adalah catatan pemberian pakan.
type FeedingView struct {
	ID, Number string
	Date       time.Time
	TimeSlot   string
	Pen        PenRef
	Block      *BlockRef
	Officer    UserRef
	Purpose    string
	Notes      string
	Items      []FeedingLine // hanya baris yang belum dihapus
	TotalQty   Qty
	Unit       string
	TotalValue int64
	IsDeleted  bool
	CreatedAt  time.Time
	PeriodOpen bool // hanya detail: tanggal catatan di periode terbuka
}

// FeedingSummary adalah ringkasan daftar (periode + saringan pen/waktu/item).
type FeedingSummary struct {
	TotalQty   Qty
	Unit       string
	ByItem     []ItemQty
	TotalValue int64
}

const selectFeeding = `
	SELECT f.id, f.number, f.date, f.time_slot, p.id, p.name, p.code, b.id, b.name, b.code, u.id, u.display_name,
	       f.purpose, coalesce(f.notes, ''), f.created_at
	FROM feedings f JOIN pens p ON p.id = f.pen_id LEFT JOIN blocks b ON b.id = f.block_id JOIN users u ON u.id = f.officer_id`

func scanFeeding(r scanner) (*FeedingView, error) {
	var f FeedingView
	var bID, bN, bC *string
	if err := r.Scan(&f.ID, &f.Number, &f.Date, &f.TimeSlot, &f.Pen.ID, &f.Pen.Name, &f.Pen.Code, &bID, &bN, &bC,
		&f.Officer.ID, &f.Officer.Name, &f.Purpose, &f.Notes, &f.CreatedAt); err != nil {
		return nil, err
	}
	if bID != nil {
		f.Block = &BlockRef{ID: *bID, Name: *bN, Code: *bC}
	}
	return &f, nil
}

// fillFeedings memuat baris (belum dihapus) dan menghitung total.
func (s *Service) fillFeedings(ctx context.Context, list []FeedingView) error {
	if len(list) == 0 {
		return nil
	}
	idx := map[string]int{}
	ids := make([]string, len(list))
	for i := range list {
		idx[list[i].ID] = i
		ids[i] = list[i].ID
	}
	rows, err := s.q(ctx).Query(ctx, `SELECT fi.feeding_id, fi.id, it.id, it.name, it.unit, (fi.qty * 1000)::bigint, fi.avg_price, fi.value_amount
		FROM feeding_items fi JOIN stock_items it ON it.id = fi.item_id
		WHERE fi.feeding_id = ANY($1) AND fi.deleted_at IS NULL ORDER BY fi.feeding_id, fi.position`, ids)
	if err != nil {
		return internal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var fid string
		var l FeedingLine
		var q int64
		if err := rows.Scan(&fid, &l.ID, &l.Item.ID, &l.Item.Name, &l.Item.Unit, &q, &l.AvgPrice, &l.Value); err != nil {
			return internal(err)
		}
		l.Qty = Qty(q)
		f := &list[idx[fid]]
		f.Items = append(f.Items, l)
		f.TotalQty += l.Qty
		f.TotalValue += l.Value
		if f.Unit == "" {
			f.Unit = l.Item.Unit
		}
	}
	if err := rows.Err(); err != nil {
		return internal(err)
	}
	for i := range list {
		list[i].IsDeleted = len(list[i].Items) == 0
		if list[i].Unit == "" {
			list[i].Unit = "kg"
		}
	}
	return nil
}

var slotOrder = `CASE f.time_slot WHEN 'morning' THEN 1 WHEN 'midday' THEN 2 WHEN 'evening' THEN 3 ELSE 4 END`

// ListFeedings — GET /v1/feedings (AFMS-308). Lingkup seluruh farm; catatan yang semua barisnya dihapus tidak tampil.
func (s *Service) ListFeedings(ctx context.Context, p *auth.Principal, lp ListParams) ([]FeedingView, FeedingSummary, httpPage, error) {
	sum := FeedingSummary{Unit: "kg"}
	for _, t := range lp.TimeSlot {
		if !timeSlots[t] {
			return nil, sum, httpPage{}, apperr.BadRequest("Parameter time_slot tidak dikenal.")
		}
	}
	switch lp.Sort {
	case "", "-date":
	default:
		return nil, sum, httpPage{}, apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	var out []FeedingView
	var total int
	var more bool
	err := s.d.InReadTx(ctx, func(ctx context.Context) error {
		q := s.q(ctx)
		b := &qb{}
		b.add("f.farm_id = ?", p.FarmID)
		b.dateRange("f.date", lp.From, lp.To)
		if lp.PenID != "" {
			b.add("f.pen_id = ?", lp.PenID)
		}
		if len(lp.TimeSlot) > 0 {
			b.add("f.time_slot = ANY(?)", lp.TimeSlot)
		}
		if lp.ItemID != "" {
			b.add("EXISTS (SELECT 1 FROM feeding_items x WHERE x.feeding_id = f.id AND x.deleted_at IS NULL AND x.item_id = ?)", lp.ItemID)
		} else {
			b.raw("EXISTS (SELECT 1 FROM feeding_items x WHERE x.feeding_id = f.id AND x.deleted_at IS NULL)")
		}
		if err := q.QueryRow(ctx, `SELECT count(*) FROM feedings f WHERE `+b.where(), b.args...).Scan(&total); err != nil {
			return internal(err)
		}
		args := append(append([]any{}, b.args...), lp.Limit+1, lp.Offset)
		rows, err := q.Query(ctx, selectFeeding+` WHERE `+b.where()+` ORDER BY f.date DESC, `+slotOrder+`, p.code, f.number DESC`+
			fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(b.args)+1, len(b.args)+2), args...)
		if err != nil {
			return internal(err)
		}
		for rows.Next() {
			f, err := scanFeeding(rows)
			if err != nil {
				rows.Close()
				return internal(err)
			}
			out = append(out, *f)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return internal(err)
		}
		if more = len(out) > lp.Limit; more {
			out = out[:lp.Limit]
		}
		if err := s.fillFeedings(ctx, out); err != nil {
			return err
		}
		// Ringkasan: periode + saringan pen/waktu/item.
		sb := &qb{}
		sb.add("f.farm_id = ?", p.FarmID)
		sb.raw("fi.deleted_at IS NULL")
		sb.dateRange("f.date", lp.From, lp.To)
		if lp.PenID != "" {
			sb.add("f.pen_id = ?", lp.PenID)
		}
		if len(lp.TimeSlot) > 0 {
			sb.add("f.time_slot = ANY(?)", lp.TimeSlot)
		}
		if lp.ItemID != "" {
			sb.add("fi.item_id = ?", lp.ItemID)
		}
		srows, err := q.Query(ctx, `SELECT it.id, it.name, it.unit, coalesce(sum(fi.qty), 0) * 1000, coalesce(sum(fi.value_amount), 0)
			FROM feeding_items fi JOIN feedings f ON f.id = fi.feeding_id JOIN stock_items it ON it.id = fi.item_id
			WHERE `+sb.where()+` GROUP BY it.id, it.name, it.unit`, sb.args...)
		if err != nil {
			return internal(err)
		}
		defer srows.Close()
		first := true
		for srows.Next() {
			var iq ItemQty
			var unit string
			var qn, val int64
			if err := srows.Scan(&iq.ItemID, &iq.Name, &unit, &qn, &val); err != nil {
				return internal(err)
			}
			iq.Qty = Qty(qn)
			sum.ByItem = append(sum.ByItem, iq)
			sum.TotalQty += iq.Qty
			sum.TotalValue += val
			if first {
				sum.Unit, first = unit, false
			}
		}
		sortItemQty(sum.ByItem)
		return internal0(srows.Err())
	})
	if err != nil {
		return nil, sum, httpPage{}, err
	}
	return out, sum, pageInfo(total, lp.Offset, lp.Limit, more), nil
}

// GetFeeding — GET /v1/feedings/{id} (AFMS-310). Catatan yang semua barisnya dihapus tetap terbaca (is_deleted).
func (s *Service) GetFeeding(ctx context.Context, p *auth.Principal, feedingID string) (*FeedingView, error) {
	if !validID(feedingID) {
		return nil, apperr.NotFound()
	}
	f, err := scanFeeding(s.q(ctx).QueryRow(ctx, selectFeeding+` WHERE f.farm_id = $1 AND f.id = $2`, p.FarmID, feedingID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internal(err)
	}
	list := []FeedingView{*f}
	if err := s.fillFeedings(ctx, list); err != nil {
		return nil, err
	}
	list[0].PeriodOpen = s.periodOpen(ctx, p.FarmID, list[0].Date)
	return &list[0], nil
}

// FeedingFormItem adalah item pakan aktif pada form.
type FeedingFormItem struct {
	ItemID, Name, Unit string
	OnHand             Qty
	PackageUnit        string
	PackageSize        *Qty
}

// FeedingForm adalah data awal AFMS-309.
type FeedingForm struct {
	DefaultTimeSlot string
	DefaultDate     time.Time
	Officer         UserRef
	DefaultPen      *PenRef
	DefaultPurpose  string
	Items           []FeedingFormItem
}

// timeSlotAt menentukan waktu pemberian bawaan dari jam Asia/Jakarta (kontrak §5.6.2).
func timeSlotAt(t time.Time) string {
	switch h := t.Hour(); {
	case h >= 4 && h < 11:
		return "morning"
	case h >= 11 && h < 15:
		return "midday"
	case h >= 15 && h < 19:
		return "evening"
	default:
		return "night"
	}
}

// GetFeedingForm — GET /v1/feedings/form.
func (s *Service) GetFeedingForm(ctx context.Context, p *auth.Principal) (*FeedingForm, error) {
	now := s.now().In(jakarta())
	f := &FeedingForm{DefaultTimeSlot: timeSlotAt(now), DefaultDate: dateOnly(now), Officer: UserRef{ID: p.UserID, Name: p.Name}, DefaultPurpose: "Pakan harian"}
	if n, err := s.userNames(ctx, p.UserID); err == nil && n[p.UserID] != "" {
		f.Officer.Name = n[p.UserID]
	}
	penID, err := s.pl.DefaultPen(ctx, p.FarmID, p.UserID)
	if err != nil {
		return nil, internal(err)
	}
	if penID != "" {
		if f.DefaultPen, err = s.penRef(ctx, p.FarmID, penID); err != nil {
			return nil, err
		}
	}
	rows, err := s.q(ctx).Query(ctx, `SELECT i.id, i.name, i.unit, (i.on_hand_qty * 1000)::bigint, coalesce(i.package_unit, ''), (i.package_size_qty * 1000)::bigint
		FROM stock_items i JOIN stock_categories c ON c.id = i.category_id
		WHERE i.farm_id = $1 AND i.status = 'active' AND c.kind = 'feed' ORDER BY i.name`, p.FarmID)
	if err != nil {
		return nil, internal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var it FeedingFormItem
		var oh int64
		var pk *int64
		if err := rows.Scan(&it.ItemID, &it.Name, &it.Unit, &oh, &it.PackageUnit, &pk); err != nil {
			return nil, internal(err)
		}
		it.OnHand, it.PackageSize = Qty(oh), optQty(pk)
		f.Items = append(f.Items, it)
	}
	return f, internal0(rows.Err())
}

// FeedingLineInput adalah satu baris isian pakan.
type FeedingLineInput struct{ ItemID, Qty, InputUnit string }

// FeedingInput adalah isian Catat Pemberian Pakan.
type FeedingInput struct {
	TimeSlot, Date, PenID, BlockID, Purpose, Notes string
	Items                                          []FeedingLineInput
}

// CreateFeeding — POST /v1/feedings (AFMS-309). Satu transaksi; seluruh permintaan ditolak bila ada stok kurang.
func (s *Service) CreateFeeding(ctx context.Context, p *auth.Principal, in FeedingInput) (*FeedingView, error) {
	farm := p.FarmID
	var v apperr.Validation
	if !timeSlots[in.TimeSlot] {
		v.Add("time_slot", apperr.FieldRequired, "Waktu pemberian wajib dipilih.")
	}
	date, derr := parseDate(in.Date)
	switch {
	case in.Date == "" || derr != nil:
		v.Add("date", apperr.FieldRequired, "Tanggal wajib diisi.")
	case date.After(s.today()):
		v.Add("date", apperr.FieldInvalid, "Tanggal tidak boleh melewati hari ini.")
	}
	if in.PenID == "" {
		v.Add("pen_id", apperr.FieldRequired, "Kandang wajib dipilih.")
	}
	purpose := strings.TrimSpace(in.Purpose)
	switch {
	case purpose == "":
		v.Add("purpose", apperr.FieldRequired, "Tujuan wajib diisi.")
	case utf8.RuneCountInString(purpose) > 80:
		v.Add("purpose", apperr.FieldTooLong, "Tujuan maksimal 80 karakter.")
	}
	notes := strings.TrimSpace(in.Notes)
	if utf8.RuneCountInString(notes) > 200 {
		v.Add("notes", apperr.FieldTooLong, "Catatan maksimal 200 karakter.")
	}
	type line struct {
		itemID string
		qty    Qty
		pkg    bool
	}
	lines := make([]line, len(in.Items))
	if len(in.Items) == 0 {
		v.Add("items", apperr.FieldRequired, "Isi jumlah minimal satu jenis pakan.")
	}
	seen := map[string]bool{}
	for i, li := range in.Items {
		f := func(n string) string { return fmt.Sprintf("items.%d.%s", i, n) }
		if li.ItemID == "" {
			v.Add(f("item_id"), apperr.FieldRequired, "Item wajib dipilih.")
		} else if seen[li.ItemID] {
			v.Add(f("item_id"), apperr.FieldDuplicate, "Item dipilih lebih dari sekali.")
		}
		seen[li.ItemID] = true
		q, ok := ParseQty(li.Qty)
		if !ok || q <= 0 {
			v.Add(f("qty"), apperr.FieldRequired, "Jumlah harus lebih dari 0.")
		}
		switch li.InputUnit {
		case "", InputBase:
		case InputPackage:
			lines[i].pkg = true
		default:
			v.Add(f("input_unit"), apperr.FieldInvalid, "Satuan input tidak dikenal.")
		}
		lines[i].itemID, lines[i].qty = li.ItemID, q
	}
	if err := v.Err(); err != nil {
		return nil, err
	}

	pen, err := s.penRef(ctx, farm, in.PenID)
	if err != nil {
		return nil, err
	}
	if pen == nil {
		return nil, refNotFound("", "pen_id", "Kandang wajib dipilih.")
	}
	if in.BlockID != "" {
		blk, err := s.blockByID(ctx, farm, in.BlockID, false)
		if err != nil {
			return nil, err
		}
		if blk == nil || blk.Pen.ID != pen.ID {
			return nil, fieldErr(apperr.CodeValidationFailed, "Ada isian yang belum benar.", "block_id", apperr.FieldInvalid, "Blok tidak ada di kandang ini.")
		}
	}
	if err := s.checkPeriod(ctx, farm, date, "date"); err != nil {
		return nil, err
	}

	ids := make([]string, 0, len(lines))
	for _, l := range lines {
		if validID(l.itemID) {
			ids = append(ids, l.itemID)
		}
	}
	locked, err := s.lockItems(ctx, farm, ids)
	if err != nil {
		return nil, err
	}
	var iv apperr.Validation
	var missing []apperr.Field
	for i, l := range lines {
		it := locked[l.itemID]
		switch {
		case it == nil:
			missing = append(missing, apperr.Field{Field: fmt.Sprintf("items.%d.item_id", i), Code: apperr.FieldNotFound, Message: "Item tidak ditemukan."})
		case it.Kind != KindFeed:
			iv.Add(fmt.Sprintf("items.%d.item_id", i), apperr.FieldNotAllowed, "Item ini bukan pakan.")
		case l.pkg && (it.PackageUnit == "" || it.PackageSize <= 0):
			iv.Add(fmt.Sprintf("items.%d.input_unit", i), apperr.FieldNotAllowed, "Item ini tidak punya satuan kemasan.")
		}
	}
	if len(missing) > 0 {
		return nil, apperr.Unprocessable(apperr.CodeReferenceNotFound, "Ada isian yang belum benar.", missing...)
	}
	if err := iv.Err(); err != nil {
		return nil, err
	}
	for _, l := range lines {
		if locked[l.itemID].Status != ItemActive {
			return nil, apperr.StateConflict("Item sudah nonaktif.")
		}
	}
	base := make([]Qty, len(lines))
	var short []apperr.Field
	for i, l := range lines {
		it := locked[l.itemID]
		base[i] = l.qty
		if l.pkg {
			b, ok := mulDivRound(int64(l.qty), int64(it.PackageSize), 1000)
			if !ok || Qty(b) > maxQty {
				return nil, fieldErr(apperr.CodeValidationFailed, "Ada isian yang belum benar.", fmt.Sprintf("items.%d.qty", i), apperr.FieldTooLarge, "Jumlah terlalu besar.")
			}
			base[i] = Qty(b)
		}
		if base[i] > it.OnHand {
			short = append(short, apperr.Field{Field: fmt.Sprintf("items.%d.qty", i), Code: apperr.FieldTooLarge,
				Message: fmt.Sprintf("Stok %s tidak cukup: tersedia %s %s.", it.Name, it.OnHand, it.Unit)})
		}
	}
	if len(short) > 0 {
		return nil, apperr.Unprocessable(apperr.CodeInsufficientStock, "Ada jumlah yang melebihi stok.", short...)
	}

	fid := id.New()
	number, err := docseq.Next(ctx, s.q(ctx), farm, "PAKAN", date)
	if err != nil {
		return nil, internal(err)
	}
	q := s.q(ctx)
	if _, err := q.Exec(ctx, `INSERT INTO feedings (id, farm_id, number, date, time_slot, pen_id, block_id, officer_id, purpose, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		fid, farm, number, date, in.TimeSlot, pen.ID, nilStr(in.BlockID), p.UserID, purpose, nilStr(notes)); err != nil {
		return nil, internal(err)
	}
	for i, l := range lines {
		it := locked[l.itemID]
		mid := id.New()
		val := value(base[i], it.Avg)
		// Nilai pemakaian dibekukan sebagai alokasi biaya pakan ke kandang (bukan Pengeluaran kas baru, kontrak A6).
		if err := s.insertMovement(ctx, movementInsert{ID: mid, FarmID: farm, ItemID: it.ID, Type: MoveTypeUsage, SourceType: SrcFeeding, SourceID: fid,
			Date: date, Qty: -base[i], Value: val, PenID: pen.ID, TimeSlot: in.TimeSlot, ActorID: p.UserID}); err != nil {
			return nil, err
		}
		if _, err := q.Exec(ctx, `INSERT INTO feeding_items (id, feeding_id, farm_id, item_id, position, qty, avg_price, value_amount, movement_id)
			VALUES ($1, $2, $3, $4, $5, `+qtyArg("$6")+`, $7, $8, $9)`, id.New(), fid, farm, it.ID, i, int64(base[i]), it.Avg, val, mid); err != nil {
			return nil, internal(err)
		}
		it.OnHand -= base[i]
		if _, err := s.setStock(ctx, it.ID, it.OnHand); err != nil {
			return nil, err
		}
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "feeding.create", EntityType: "feeding", EntityID: fid,
		Changes: map[string]any{"number": number, "lines": len(lines)}}); err != nil {
		return nil, internal(err)
	}
	return s.GetFeeding(ctx, p, fid)
}

// RemoveFeedingItem — POST /v1/feedings/{id}/remove-item (Sheet Hapus catatan).
func (s *Service) RemoveFeedingItem(ctx context.Context, p *auth.Principal, feedingID, feedingItemID, reason string) (*FeedingView, error) {
	var v apperr.Validation
	reason = strings.TrimSpace(reason)
	if feedingItemID == "" {
		v.Add("feeding_item_id", apperr.FieldRequired, "Baris pakan tidak ditemukan.")
	}
	switch {
	case reason == "":
		v.Add("reason", apperr.FieldRequired, "Alasan wajib diisi.")
	case utf8.RuneCountInString(reason) > 200:
		v.Add("reason", apperr.FieldTooLong, "Alasan maksimal 200 karakter.")
	}
	if !validID(feedingID) {
		return nil, apperr.NotFound()
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	return s.removeFeedingLine(ctx, p, feedingID, feedingItemID, reason)
}

// removeFeedingLine mengembalikan stok satu baris pakan dan menandainya dihapus (dipakai juga delete-movement).
func (s *Service) removeFeedingLine(ctx context.Context, p *auth.Principal, feedingID, feedingItemID, reason string) (*FeedingView, error) {
	farm := p.FarmID
	q := s.q(ctx)
	var date time.Time
	if err := q.QueryRow(ctx, `SELECT date FROM feedings WHERE farm_id = $1 AND id = $2`, farm, feedingID).Scan(&date); err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internal(err)
	}
	notFound := refNotFound("", "feeding_item_id", "Baris pakan tidak ditemukan.")
	if !validID(feedingItemID) {
		return nil, notFound
	}
	var itemID, movementID string
	var qn int64
	var deleted bool
	err := q.QueryRow(ctx, `SELECT item_id, (qty * 1000)::bigint, coalesce(movement_id::text, ''), deleted_at IS NOT NULL FROM feeding_items
		WHERE id = $1 AND feeding_id = $2 FOR UPDATE`, feedingItemID, feedingID).Scan(&itemID, &qn, &movementID, &deleted)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, notFound
		}
		return nil, internal(err)
	}
	if deleted {
		return nil, apperr.StateConflict("Catatan ini sudah dihapus.")
	}
	if err := s.checkPeriod(ctx, farm, date, "feeding_item_id"); err != nil {
		return nil, err
	}
	it, err := s.lockItem(ctx, farm, itemID)
	if err != nil {
		return nil, err
	}
	if _, err := q.Exec(ctx, `UPDATE feeding_items SET deleted_at = now(), deleted_by = $2, deleted_reason = $3 WHERE id = $1`, feedingItemID, p.UserID, reason); err != nil {
		return nil, internal(err)
	}
	if movementID != "" {
		if _, err := s.markMovementDeleted(ctx, movementID, p.UserID, reason); err != nil {
			return nil, err
		}
	}
	if _, err := s.setStock(ctx, it.ID, it.OnHand+Qty(qn)); err != nil {
		return nil, err
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "feeding.remove_item", EntityType: "feeding", EntityID: feedingID,
		Changes: map[string]any{"feeding_item_id": feedingItemID, "reason": reason}}); err != nil {
		return nil, internal(err)
	}
	return s.GetFeeding(ctx, p, feedingID)
}
