package impor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"unicode/utf8"

	"afms-api/internal/modules/kandang"
	"afms-api/internal/modules/ternak"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

// Aksi massal ternak (docs/endpoints/07 §6.10). Tiap ternak diproses TERPISAH (kegagalan satu ekor tidak membatalkan
// yang lain) di dalam savepoint; efek mengikuti service pemiliknya:
//   - move_pen       → kandang.Service.CreateTransfer (dokumen MUTASI-… per kelompok lokasi asal; aturan kapasitas/karantina)
//   - mark_exited    → ternak.Service.CreateExit per ekor (catatan KELUAR-…)
//   - change_condition, assign_partner → UPDATE langsung kolom `livestock` (tak ada fungsi service; lihat laporan)

// Nilai enum bulk_action.
const (
	ActMovePen         = "move_pen"
	ActAssignPartner   = "assign_partner"
	ActChangeCondition = "change_condition"
	ActMarkExited      = "mark_exited"
)

// Batas.
const MaxBulk = 500

// Permission tambahan per aksi.
const (
	PermTransfer    = "transfer.manage"
	PermPartnerView = "partner.view"
	PermExit        = "exit.manage"
)

// Selection (§5.3).
type Selection struct {
	IDs           []string
	Filter        map[string]any
	HasFilter     bool
	ExpectedCount *int
}

// BulkRequest adalah isi POST /v1/livestock/bulk-actions.
type BulkRequest struct {
	Action    string
	Selection *Selection
	Params    map[string]json.RawMessage
	DryRun    bool
}

// BulkResultRow adalah hasil satu ternak.
type BulkResultRow struct {
	LivestockID string
	Eartag      string
	OK          bool
	Err         *errDTO
}

// BulkDoc adalah dokumen yang dibuat (mutasi).
type BulkDoc struct{ ID, Number string }

// BulkResult adalah respons aksi massal.
type BulkResult struct {
	Action                       string
	DryRun                       bool
	Requested, Succeeded, Failed int
	Documents                    []BulkDoc
	Results                      []BulkResultRow
}

type animal struct {
	ID, Eartag, Status, PenID, BlockID, PartnerID, Condition string
}

var conditionsBulk = map[string]bool{"healthy": true, "weak": true, "nursing": true, "weaned": true, "adapting": true}
var exitCategories = map[string]bool{"grant": true, "farm_transfer": true, "other": true}
var moveReasons = map[string]bool{"separation": true, "capacity": true, "quarantine": true, "other": true}

func forbiddenAction() error {
	e := apperr.Forbidden()
	e.Message = "Anda tidak memiliki izin untuk aksi ini."
	return e
}

func rawString(params map[string]json.RawMessage, key string) (val string, present, null, ok bool) {
	raw, present := params[key]
	if !present {
		return "", false, false, true
	}
	if strings.TrimSpace(string(raw)) == "null" {
		return "", true, true, true
	}
	if err := json.Unmarshal(raw, &val); err != nil {
		return "", true, false, false
	}
	return strings.TrimSpace(val), true, false, true
}

// bulkParams adalah params tervalidasi.
type bulkParams struct {
	ToPenID, ToBlockID, Reason, Note, Date string
	PartnerID                              string // "" = lepas mitra
	Condition                              string
	ExitCategory, Destination              string
}

func (s *Service) validateBulk(ctx context.Context, p *auth.Principal, req BulkRequest) (*bulkParams, error) {
	var v apperr.Validation
	bp := &bulkParams{}
	switch req.Action {
	case ActMovePen, ActAssignPartner, ActChangeCondition, ActMarkExited:
	default:
		v.Add("action", apperr.FieldInvalid, "Aksi tidak dikenal.")
	}
	// selection
	switch sel := req.Selection; {
	case sel == nil || (len(sel.IDs) == 0 && !sel.HasFilter):
		v.Add("selection", apperr.FieldRequired, "Pilih ternak terlebih dahulu.")
	case len(sel.IDs) > 0 && sel.HasFilter:
		v.Add("selection", apperr.FieldNotAllowed, "Gunakan salah satu: daftar ID atau saringan.")
	case sel.HasFilter && sel.ExpectedCount == nil:
		v.Add("selection.expected_count", apperr.FieldRequired, "Jumlah ternak yang dipilih wajib dikirim bersama saringan.")
	}
	if v.Failed() {
		return nil, v.Err()
	}
	if req.Selection != nil && len(req.Selection.IDs) > MaxBulk {
		return nil, apperr.Unprocessable(apperr.CodeOutOfRange, "Maksimal 500 ternak per aksi.",
			apperr.Field{Field: "selection.ids", Code: apperr.FieldOutOfRange, Message: "Maksimal 500 ternak per aksi."})
	}
	// izin tambahan per aksi
	switch req.Action {
	case ActMovePen:
		if !p.Can(PermTransfer) {
			return nil, forbiddenAction()
		}
	case ActAssignPartner:
		if !p.Can(PermPartnerView) {
			return nil, forbiddenAction()
		}
	case ActMarkExited:
		if !p.Can(PermExit) {
			return nil, forbiddenAction()
		}
	}
	today := httpDate(s.now())
	str := func(key string, max int, tooLong string) (string, bool) {
		val, _, null, ok := rawString(req.Params, key)
		if !ok {
			v.Add("params."+key, apperr.FieldInvalid, "Isian tidak valid.")
			return "", false
		}
		if null {
			return "", true
		}
		if utf8.RuneCountInString(val) > max {
			v.Add("params."+key, apperr.FieldTooLong, tooLong)
			return "", false
		}
		return val, true
	}
	dateOf := func(key, label string) string {
		val, _, _, ok := rawString(req.Params, key)
		if !ok {
			v.Add("params."+key, apperr.FieldInvalid, label+" tidak valid.")
			return today
		}
		if val == "" {
			return today
		}
		if iso, ok := parseDateCell(val); ok {
			if iso > today {
				v.Add("params."+key, apperr.FieldTooLarge, label+" tidak boleh melewati hari ini.")
			}
			return iso
		}
		v.Add("params."+key, apperr.FieldInvalid, label+" tidak valid.")
		return today
	}
	switch req.Action {
	case ActMovePen:
		pen, _, _, ok := rawString(req.Params, "to_pen_id")
		switch {
		case !ok || pen == "":
			v.Add("params.to_pen_id", apperr.FieldRequired, "Kandang tujuan wajib dipilih.")
		case !id.Valid(pen):
			v.Add("params.to_pen_id", apperr.FieldNotFound, "Kandang tidak ditemukan.")
		default:
			var one int
			if err := s.d.Q(ctx).QueryRow(ctx, `SELECT 1 FROM pens WHERE farm_id = $1 AND id = $2`, p.FarmID, pen).Scan(&one); err != nil {
				if !isNoRows(err) {
					return nil, apperr.Internal(err)
				}
				v.Add("params.to_pen_id", apperr.FieldNotFound, "Kandang tidak ditemukan.")
			} else {
				bp.ToPenID = pen
			}
		}
		if blk, present, null, ok := rawString(req.Params, "to_block_id"); present && !null && ok && blk != "" && bp.ToPenID != "" {
			var one int
			if !id.Valid(blk) {
				v.Add("params.to_block_id", apperr.FieldNotFound, "Blok tidak ditemukan di kandang ini.")
			} else if err := s.d.Q(ctx).QueryRow(ctx, `SELECT 1 FROM blocks WHERE farm_id = $1 AND id = $2 AND pen_id = $3`, p.FarmID, blk, bp.ToPenID).Scan(&one); err != nil {
				if !isNoRows(err) {
					return nil, apperr.Internal(err)
				}
				v.Add("params.to_block_id", apperr.FieldNotFound, "Blok tidak ditemukan di kandang ini.")
			} else {
				bp.ToBlockID = blk
			}
		} else if present && !ok {
			v.Add("params.to_block_id", apperr.FieldInvalid, "Blok tidak valid.")
		}
		bp.Reason, _, _, _ = rawString(req.Params, "reason")
		if bp.Reason == "" {
			bp.Reason = "other"
		} else if !moveReasons[bp.Reason] {
			v.Add("params.reason", apperr.FieldInvalid, "Alasan mutasi tidak valid.")
		}
		bp.Note, _ = str("note", 255, "Catatan maksimal 255 karakter.")
		bp.Date = dateOf("date", "Tanggal mutasi")
	case ActAssignPartner:
		val, present, null, ok := rawString(req.Params, "partner_id")
		switch {
		case !present || !ok:
			v.Add("params.partner_id", apperr.FieldRequired, "Mitra wajib dipilih atau dikosongkan.")
		case null || val == "":
			bp.PartnerID = ""
		case !id.Valid(val):
			v.Add("params.partner_id", apperr.FieldNotFound, "Mitra tidak ditemukan.")
		default:
			var one int
			if err := s.d.Q(ctx).QueryRow(ctx, `SELECT 1 FROM partners WHERE farm_id = $1 AND id = $2`, p.FarmID, val).Scan(&one); err != nil {
				if !isNoRows(err) {
					return nil, apperr.Internal(err)
				}
				v.Add("params.partner_id", apperr.FieldNotFound, "Mitra tidak ditemukan.")
			} else {
				bp.PartnerID = val
			}
		}
	case ActChangeCondition:
		val, _, _, _ := rawString(req.Params, "condition")
		switch {
		case val == "":
			v.Add("params.condition", apperr.FieldRequired, "Kondisi wajib dipilih.")
		case val == "sick":
			v.Add("params.condition", apperr.FieldNotAllowed, "Kondisi Sakit dicatat lewat Kesehatan & Treatment.")
		case !conditionsBulk[val]:
			v.Add("params.condition", apperr.FieldInvalid, "Kondisi tidak valid.")
		default:
			bp.Condition = val
		}
	case ActMarkExited:
		val, _, _, _ := rawString(req.Params, "exit_category")
		switch {
		case val == "":
			v.Add("params.exit_category", apperr.FieldRequired, "Kategori keluar wajib dipilih.")
		case !exitCategories[val]:
			v.Add("params.exit_category", apperr.FieldInvalid, "Kategori keluar tidak valid.")
		default:
			bp.ExitCategory = val
		}
		bp.Date = dateOf("exit_date", "Tanggal keluar")
		bp.Destination, _ = str("destination", 120, "Tujuan maksimal 120 karakter.")
		bp.Note, _ = str("note", 500, "Catatan maksimal 500 karakter.")
	}
	if v.Failed() {
		return nil, v.Err()
	}
	return bp, nil
}

// ---- seleksi --------------------------------------------------------------------------------

var filterKeys = map[string]bool{"status": true, "q": true, "pen_id": true, "block_id": true, "sex": true, "breed_id": true,
	"supplier_id": true, "condition": true, "is_quarantined": true}

func filterStrings(v any) []string {
	switch x := v.(type) {
	case string:
		var out []string
		for _, p := range strings.Split(x, ",") {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
		return out
	case []any:
		var out []string
		for _, e := range x {
			if str, ok := e.(string); ok && strings.TrimSpace(str) != "" {
				out = append(out, strings.TrimSpace(str))
			}
		}
		return out
	}
	return nil
}

func likeEsc(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// resolveSelection mengembalikan id terpilih (urutan eartag untuk saringan; urutan permintaan untuk ids).
func (s *Service) resolveSelection(ctx context.Context, p *auth.Principal, sel *Selection) ([]string, error) {
	if !sel.HasFilter {
		seen := map[string]bool{}
		var ids []string
		for _, x := range sel.IDs {
			if !seen[x] {
				seen[x] = true
				ids = append(ids, x)
			}
		}
		return ids, nil
	}
	for k := range sel.Filter {
		if !filterKeys[k] {
			return nil, apperr.BadRequest("Parameter filter " + k + " tidak dikenal.")
		}
	}
	args := []any{p.FarmID}
	where := []string{"l.farm_id = $1"}
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, strings.ReplaceAll(cond, "$#", fmt.Sprintf("$%d", len(args))))
	}
	statuses := filterStrings(sel.Filter["status"])
	if len(statuses) == 0 {
		statuses = []string{"active"}
	}
	add("l.status = ANY($#)", statuses)
	if q := strings.TrimSpace(fmt.Sprint(orEmpty(sel.Filter["q"]))); q != "" {
		add(`l.eartag ILIKE $# ESCAPE '\'`, "%"+likeEsc(q)+"%")
	}
	for _, k := range []string{"pen_id", "block_id", "breed_id", "supplier_id"} {
		if v, ok := sel.Filter[k]; ok && v != nil {
			sv := strings.TrimSpace(fmt.Sprint(v))
			if !id.Valid(sv) {
				return nil, apperr.BadRequest("Parameter filter " + k + " tidak valid.")
			}
			add("l."+k+" = $#::uuid", sv)
		}
	}
	if v, ok := sel.Filter["sex"]; ok && v != nil {
		sv := strings.TrimSpace(fmt.Sprint(v))
		if sv != "male" && sv != "female" {
			return nil, apperr.BadRequest("Parameter filter sex tidak valid.")
		}
		add("l.sex = $#", sv)
	}
	if cs := filterStrings(sel.Filter["condition"]); len(cs) > 0 {
		add("l.condition = ANY($#)", cs)
	}
	if v, ok := sel.Filter["is_quarantined"]; ok && v != nil {
		switch x := v.(type) {
		case bool:
			add("l.is_quarantined = $#", x)
		case string:
			add("l.is_quarantined = $#", x == "true" || x == "1")
		default:
			return nil, apperr.BadRequest("Parameter filter is_quarantined tidak valid.")
		}
	}
	cond := strings.Join(where, " AND ")
	var total int
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM livestock l WHERE `+cond, args...).Scan(&total); err != nil {
		return nil, apperr.Internal(err)
	}
	if sel.ExpectedCount == nil || total != *sel.ExpectedCount {
		return nil, apperr.Unprocessable(apperr.Code("selection_changed"), "Jumlah ternak berubah sejak dipilih. Muat ulang lalu pilih lagi.")
	}
	if total == 0 {
		return nil, apperr.Unprocessable(apperr.CodeValidationFailed, "Pilih ternak terlebih dahulu.",
			apperr.Field{Field: "selection", Code: apperr.FieldRequired, Message: "Pilih ternak terlebih dahulu."})
	}
	if total > MaxBulk {
		return nil, apperr.Unprocessable(apperr.CodeOutOfRange, "Maksimal 500 ternak per aksi.",
			apperr.Field{Field: "selection.filter", Code: apperr.FieldOutOfRange, Message: "Maksimal 500 ternak per aksi."})
	}
	rows, err := s.d.Q(ctx).Query(ctx, `SELECT l.id::text FROM livestock l WHERE `+cond+` ORDER BY l.eartag`, args...)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var x string
		if err := rows.Scan(&x); err != nil {
			return nil, apperr.Internal(err)
		}
		ids = append(ids, x)
	}
	return ids, rows.Err()
}

func orEmpty(v any) any {
	if v == nil {
		return ""
	}
	return v
}

// ---- eksekusi -------------------------------------------------------------------------------

func errOf(err error) (*errDTO, error) {
	var ae *apperr.Error
	if !errors.As(err, &ae) {
		return nil, err
	}
	if ae.Status >= 500 || ae.Status == 401 || ae.Status == 403 {
		return nil, err
	}
	msg := ae.Message
	if len(ae.Fields) > 0 && ae.Code != apperr.CodePeriodClosed {
		msg = ae.Fields[0].Message
	}
	return &errDTO{Code: string(ae.Code), Message: msg}, nil
}

// BulkAction — POST /v1/livestock/bulk-actions (🔁).
func (s *Service) BulkAction(ctx context.Context, p *auth.Principal, req BulkRequest) (*BulkResult, error) {
	bp, err := s.validateBulk(ctx, p, req)
	if err != nil {
		return nil, err
	}
	ids, err := s.resolveSelection(ctx, p, req.Selection)
	if err != nil {
		return nil, err
	}
	// Muat & kunci ternak (urut eartag); id tak ditemukan = gagal per ternak.
	valid := make([]string, 0, len(ids))
	for _, x := range ids {
		if id.Valid(x) {
			valid = append(valid, x)
		}
	}
	rows, err := s.d.Q(ctx).Query(ctx, `SELECT id::text, eartag, status, pen_id::text, coalesce(block_id::text, ''), coalesce(partner_id::text, ''), condition
		FROM livestock WHERE farm_id = $1 AND id = ANY($2::uuid[]) ORDER BY eartag FOR UPDATE`, p.FarmID, valid)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	var animals []animal
	found := map[string]bool{}
	for rows.Next() {
		var a animal
		if err := rows.Scan(&a.ID, &a.Eartag, &a.Status, &a.PenID, &a.BlockID, &a.PartnerID, &a.Condition); err != nil {
			rows.Close()
			return nil, apperr.Internal(err)
		}
		animals = append(animals, a)
		found[a.ID] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal(err)
	}

	res := &BulkResult{Action: req.Action, DryRun: req.DryRun, Requested: len(ids), Documents: []BulkDoc{}, Results: []BulkResultRow{}}
	status := map[string]*BulkResultRow{}
	order := []string{}
	for _, a := range animals {
		status[a.ID] = &BulkResultRow{LivestockID: a.ID, Eartag: a.Eartag, OK: true}
		order = append(order, a.ID)
	}
	for _, x := range ids {
		if !found[x] {
			status[x] = &BulkResultRow{LivestockID: x, Err: &errDTO{Code: string(apperr.CodeNotFound), Message: "Ternak tidak ditemukan."}}
			order = append(order, x)
		}
	}
	fail := func(a animal, e *errDTO) {
		r := status[a.ID]
		r.OK, r.Err = false, e
	}

	if req.DryRun {
		if err := s.sp(ctx, "", "imp_bulk_dry"); err != nil {
			return nil, err
		}
	}
	var docs []BulkDoc
	switch req.Action {
	case ActMovePen:
		docs, err = s.bulkMove(ctx, p, bp, animals, fail)
	case ActMarkExited:
		err = s.bulkExit(ctx, p, bp, animals, fail)
	case ActChangeCondition:
		err = s.bulkCondition(ctx, p, bp, animals, fail)
	case ActAssignPartner:
		err = s.bulkPartner(ctx, p, bp, animals, fail)
	}
	if err != nil {
		return nil, err
	}
	if req.DryRun {
		if err := s.rollbackTo(ctx, "imp_bulk_dry"); err != nil {
			return nil, err
		}
		docs = nil
	}
	if docs != nil {
		res.Documents = docs
	}
	for _, x := range order {
		r := status[x]
		res.Results = append(res.Results, *r)
		if r.OK {
			res.Succeeded++
		} else {
			res.Failed++
		}
	}
	if !req.DryRun {
		if err := audit.Write(ctx, s.d.Q(ctx), audit.Entry{Action: "livestock.update", EntityType: "livestock_bulk",
			Changes: map[string]any{"action": req.Action, "requested": res.Requested, "succeeded": res.Succeeded, "failed": res.Failed}}); err != nil {
			return nil, apperr.Internal(err)
		}
	}
	return res, nil
}

func notActive(a animal) *errDTO {
	if a.Status != "active" {
		return &errDTO{Code: string(apperr.CodeValidationFailed), Message: "Ternak sudah keluar dari farm."}
	}
	return nil
}

// bulkExit: mark_exited — satu CreateExit per ekor, masing-masing di savepoint.
func (s *Service) bulkExit(ctx context.Context, p *auth.Principal, bp *bulkParams, animals []animal, fail func(animal, *errDTO)) error {
	for _, a := range animals {
		if e := notActive(a); e != nil {
			fail(a, e)
			continue
		}
		if err := s.sp(ctx, "", "imp_bulk_row"); err != nil {
			return err
		}
		_, err := s.ternak.CreateExit(ctx, p, ternak.ExitInput{LivestockID: a.ID, Category: bp.ExitCategory, ExitDate: bp.Date, Destination: bp.Destination, Notes: bp.Note})
		if err != nil {
			if rerr := s.rollbackTo(ctx, "imp_bulk_row"); rerr != nil {
				return rerr
			}
			e, hard := errOf(err)
			if hard != nil {
				return hard
			}
			fail(a, e)
			continue
		}
		if err := s.sp(ctx, "RELEASE", "imp_bulk_row"); err != nil {
			return err
		}
	}
	return nil
}

// bulkCondition: change_condition — UPDATE kolom kondisi (riwayat kesehatan tak disentuh; `sick` tak boleh dari/ke).
func (s *Service) bulkCondition(ctx context.Context, p *auth.Principal, bp *bulkParams, animals []animal, fail func(animal, *errDTO)) error {
	q := s.d.Q(ctx)
	for _, a := range animals {
		if e := notActive(a); e != nil {
			fail(a, e)
			continue
		}
		if a.Condition == "sick" {
			fail(a, &errDTO{Code: string(apperr.CodeValidationFailed), Message: "Ternak sedang sakit. Tandai sembuh lewat Kesehatan & Treatment."})
			continue
		}
		if a.Condition == bp.Condition {
			continue
		}
		if _, err := q.Exec(ctx, `UPDATE livestock SET condition = $3, version = version + 1, updated_at = now()
			WHERE farm_id = $1 AND id = $2 AND status = 'active'`, p.FarmID, a.ID, bp.Condition); err != nil {
			return apperr.Internal(err)
		}
		if err := audit.Write(ctx, q, audit.Entry{Action: "livestock.update", EntityType: "livestock", EntityID: a.ID,
			Changes: map[string]any{"condition": map[string]any{"old": a.Condition, "new": bp.Condition}, "via": "bulk"}}); err != nil {
			return apperr.Internal(err)
		}
	}
	return nil
}

// bulkPartner: assign_partner — mengisi/mengosongkan mitra ternak aktif.
// TODO(kontrak): "null ditolak bila ternak terikat kontrak mitra aktif" — belum ada tabel keterikatan ternak↔kontrak
// (dibuat agen mitra); setelah ada, periksa di sini dan jawab "Ternak terikat kontrak mitra aktif.".
func (s *Service) bulkPartner(ctx context.Context, p *auth.Principal, bp *bulkParams, animals []animal, fail func(animal, *errDTO)) error {
	q := s.d.Q(ctx)
	for _, a := range animals {
		if e := notActive(a); e != nil {
			fail(a, e)
			continue
		}
		if a.PartnerID == bp.PartnerID {
			continue
		}
		if _, err := q.Exec(ctx, `UPDATE livestock SET partner_id = NULLIF($3, '')::uuid, version = version + 1, updated_at = now()
			WHERE farm_id = $1 AND id = $2 AND status = 'active'`, p.FarmID, a.ID, bp.PartnerID); err != nil {
			return apperr.Internal(err)
		}
		if err := audit.Write(ctx, q, audit.Entry{Action: "livestock.update", EntityType: "livestock", EntityID: a.ID,
			Changes: map[string]any{"partner_id": map[string]any{"old": nilIfEmpty(a.PartnerID), "new": nilIfEmpty(bp.PartnerID)}, "via": "bulk"}}); err != nil {
			return apperr.Internal(err)
		}
	}
	return nil
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// ---- move_pen -------------------------------------------------------------------------------

// pickBlock memilih blok tujuan bila to_block_id tak dikirim: blok aktif pertama (urut nama) di kandang tujuan
// dengan sisa kapasitas >= need; blok karantina hanya untuk alasan karantina, selain itu blok non-karantina.
func (s *Service) pickBlock(ctx context.Context, p *auth.Principal, penID string, quarantine bool, need int) (string, error) {
	rows, err := s.d.Q(ctx).Query(ctx, `SELECT b.id::text, b.capacity - (SELECT count(*) FROM livestock l WHERE l.block_id = b.id AND l.status = 'active')
		FROM blocks b WHERE b.farm_id = $1 AND b.pen_id = $2 AND b.is_active AND b.is_quarantine = $3 ORDER BY b.name`, p.FarmID, penID, quarantine)
	if err != nil {
		return "", apperr.Internal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var bid string
		var free int
		if err := rows.Scan(&bid, &free); err != nil {
			return "", apperr.Internal(err)
		}
		if free >= need {
			return bid, nil
		}
	}
	return "", rows.Err()
}

// bulkMove: satu dokumen mutasi per kelompok lokasi asal (maks. 200 ekor/dokumen). Bila sebuah kelompok ditolak,
// tiap ekor dicoba sendiri-sendiri agar kegagalan satu ekor tidak membatalkan yang lain.
func (s *Service) bulkMove(ctx context.Context, p *auth.Principal, bp *bulkParams, animals []animal, fail func(animal, *errDTO)) ([]BulkDoc, error) {
	type key struct{ pen, block string }
	groups := map[key][]animal{}
	var keys []key
	for _, a := range animals {
		if e := notActive(a); e != nil {
			fail(a, e)
			continue
		}
		if a.PenID == bp.ToPenID && (bp.ToBlockID == "" || a.BlockID == bp.ToBlockID) {
			fail(a, &errDTO{Code: string(apperr.CodeValidationFailed), Message: "Ternak sudah berada di lokasi tujuan."})
			continue
		}
		k := key{a.PenID, a.BlockID}
		if _, ok := groups[k]; !ok {
			keys = append(keys, k)
		}
		groups[k] = append(groups[k], a)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].pen != keys[j].pen {
			return keys[i].pen < keys[j].pen
		}
		return keys[i].block < keys[j].block
	})
	quarantine := bp.Reason == kandang.ReasonQuarantine
	docs := []BulkDoc{}
	transfer := func(as []animal) (*BulkDoc, error) {
		dest := bp.ToBlockID
		if dest == "" {
			var err error
			if dest, err = s.pickBlock(ctx, p, bp.ToPenID, quarantine, len(as)); err != nil {
				return nil, err
			}
			if dest == "" {
				return nil, apperr.Unprocessable(apperr.CodeValidationFailed, "Mutasi tidak dapat diproses.",
					apperr.Field{Field: "dest_block_id", Code: apperr.FieldNotFound, Message: "Tidak ada blok tujuan dengan sisa kapasitas yang cukup."})
			}
		}
		ids := make([]string, len(as))
		for i, a := range as {
			ids[i] = a.ID
		}
		in := kandang.TransferInput{Type: kandang.TypeAnimal, Date: bp.Date, DestPenID: bp.ToPenID, DestBlockID: dest, LivestockIDs: ids,
			Reason: bp.Reason, Notes: bp.Note}
		switch bp.Reason {
		case kandang.ReasonQuarantine:
			in.QuarantineReason = kandang.QuarantineSick
		case kandang.ReasonOther:
			in.ReasonNote = bp.Note
			if in.ReasonNote == "" {
				in.ReasonNote = "Aksi massal"
			}
			if utf8.RuneCountInString(in.ReasonNote) > 120 {
				in.ReasonNote = string([]rune(in.ReasonNote)[:120])
			}
		}
		if err := s.sp(ctx, "", "imp_bulk_row"); err != nil {
			return nil, err
		}
		tv, err := s.kandang.CreateTransfer(ctx, p, in)
		if err != nil {
			if rerr := s.rollbackTo(ctx, "imp_bulk_row"); rerr != nil {
				return nil, rerr
			}
			return nil, err
		}
		if err := s.sp(ctx, "RELEASE", "imp_bulk_row"); err != nil {
			return nil, err
		}
		return &BulkDoc{ID: tv.ID, Number: tv.Number}, nil
	}
	for _, k := range keys {
		g := groups[k]
		for start := 0; start < len(g); start += 200 {
			end := start + 200
			if end > len(g) {
				end = len(g)
			}
			chunk := g[start:end]
			doc, err := transfer(chunk)
			if err == nil {
				docs = append(docs, *doc)
				continue
			}
			e, hard := errOf(err)
			if hard != nil {
				return nil, hard
			}
			if len(chunk) == 1 {
				fail(chunk[0], e)
				continue
			}
			for _, a := range chunk { // kelompok ditolak: coba per ekor
				doc, err := transfer([]animal{a})
				if err != nil {
					e, hard := errOf(err)
					if hard != nil {
						return nil, hard
					}
					fail(a, e)
					continue
				}
				docs = append(docs, *doc)
			}
		}
	}
	return docs, nil
}

// ---- HTTP -----------------------------------------------------------------------------------

type selectionReq struct {
	IDs           []string       `json:"ids"`
	Filter        map[string]any `json:"filter"`
	ExpectedCount *int           `json:"expected_count"`
}

type bulkReq struct {
	Action    string                     `json:"action"`
	Selection *selectionReq              `json:"selection"`
	Params    map[string]json.RawMessage `json:"params"`
	DryRun    bool                       `json:"dry_run"`
}

type bulkResultDTO struct {
	LivestockID string  `json:"livestock_id"`
	Eartag      *string `json:"eartag"`
	Status      string  `json:"status"`
	Error       *errDTO `json:"error"`
}

type docDTO struct {
	ID     string `json:"id"`
	Number string `json:"number"`
}

type bulkDTO struct {
	Action    string          `json:"action"`
	DryRun    bool            `json:"dry_run"`
	Requested int             `json:"requested"`
	Succeeded int             `json:"succeeded"`
	Failed    int             `json:"failed"`
	Documents []docDTO        `json:"documents"`
	Results   []bulkResultDTO `json:"results"`
}

// BulkAction — POST /v1/livestock/bulk-actions.
func (h *Handler) BulkAction(w http.ResponseWriter, r *http.Request) error {
	var req bulkReq
	if err := httpx.Decode(r, &req); err != nil {
		return err
	}
	in := BulkRequest{Action: req.Action, Params: req.Params, DryRun: req.DryRun}
	if in.Params == nil {
		in.Params = map[string]json.RawMessage{}
	}
	if sel := req.Selection; sel != nil {
		in.Selection = &Selection{IDs: sel.IDs, Filter: sel.Filter, HasFilter: sel.Filter != nil, ExpectedCount: sel.ExpectedCount}
	}
	res, err := h.svc.BulkAction(r.Context(), principal(r), in)
	if err != nil {
		return err
	}
	out := bulkDTO{Action: res.Action, DryRun: res.DryRun, Requested: res.Requested, Succeeded: res.Succeeded, Failed: res.Failed,
		Documents: make([]docDTO, len(res.Documents)), Results: make([]bulkResultDTO, len(res.Results))}
	for i, d := range res.Documents {
		out.Documents[i] = docDTO{ID: d.ID, Number: d.Number}
	}
	for i, rr := range res.Results {
		row := bulkResultDTO{LivestockID: rr.LivestockID, Eartag: strPtr(rr.Eartag), Status: "ok", Error: rr.Err}
		if !rr.OK {
			row.Status = "failed"
		}
		out.Results[i] = row
	}
	return httpx.JSON(w, http.StatusOK, out)
}
