package mitra

import (
	"context"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/modules/keuangan"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

const claimSelect = `SELECT c.id::text, c.number, c.kind, c.status, c.direction, c.amount, c.date, c.description,
		coalesce(c.livestock_id::text, ''), coalesce(l.eartag, ''), coalesce(c.contract_id::text, ''), coalesce(k.number, ''),
		coalesce(c.decided_by::text, ''), coalesce(u.name, ''), c.decided_at, coalesce(c.decision_note, ''), c.version
	FROM partner_claims c
	LEFT JOIN livestock l ON l.id = c.livestock_id
	LEFT JOIN partner_contracts k ON k.id = c.contract_id
	LEFT JOIN users u ON u.id = c.decided_by `

func scanClaim(row interface{ Scan(...any) error }) (ClaimView, error) {
	var c ClaimView
	err := row.Scan(&c.ID, &c.Number, &c.Kind, &c.Status, &c.Direction, &c.Amount, &c.Date, &c.Description, &c.LivestockID, &c.Eartag,
		&c.ContractID, &c.ContractNumber, &c.DecidedByID, &c.DecidedByName, &c.DecidedAt, &c.DecisionNote, &c.Version)
	return c, err
}

func (s *Service) claimView(ctx context.Context, farmID, partnerID, claimID string) (*ClaimView, error) {
	if !id.Valid(claimID) {
		return nil, apperr.NotFound()
	}
	c, err := scanClaim(s.d.Q(ctx).QueryRow(ctx, claimSelect+`WHERE c.id = $1 AND c.farm_id = $2 AND c.partner_id = $3`, claimID, farmID, partnerID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internal(err)
	}
	return &c, nil
}

// ListClaims — GET /v1/partners/{id}/claims. Jumlah uang dihilangkan di handler bagi yang tanpa finance.view.
func (s *Service) ListClaims(ctx context.Context, p *auth.Principal, partnerID string, f ClaimFilter) ([]ClaimView, int, ClaimSummary, error) {
	var sum ClaimSummary
	if err := s.partnerExists(ctx, p.FarmID, partnerID); err != nil {
		return nil, 0, sum, err
	}
	if f.Status != "" && f.Status != ClaimOpen && f.Status != ClaimApproved && f.Status != ClaimRejected {
		return nil, 0, sum, apperr.BadRequest("Parameter status tidak dikenal.")
	}
	if f.Kind != "" && f.Kind != ClaimMortality && f.Kind != ClaimCost && f.Kind != ClaimOther {
		return nil, 0, sum, apperr.BadRequest("Parameter kind tidak dikenal.")
	}
	if f.After.ID != "" && (!id.Valid(f.After.ID) || !validDay(f.After.Date)) {
		return nil, 0, sum, apperr.BadRequest("Parameter cursor tidak valid.")
	}
	q := s.d.Q(ctx)
	where := ` WHERE c.farm_id = $1 AND c.partner_id = $2`
	args := []any{p.FarmID, partnerID}
	if f.Status != "" {
		args = append(args, f.Status)
		where += fmt.Sprintf(` AND c.status = $%d`, len(args))
	}
	if f.Kind != "" {
		args = append(args, f.Kind)
		where += fmt.Sprintf(` AND c.kind = $%d`, len(args))
	}
	var total int
	if err := q.QueryRow(ctx, `SELECT count(*) FROM partner_claims c`+where, args...).Scan(&total); err != nil {
		return nil, 0, sum, internal(err)
	}
	if err := q.QueryRow(ctx, `SELECT count(*), coalesce(sum(amount), 0)::bigint FROM partner_claims WHERE farm_id = $1 AND partner_id = $2 AND status = 'open'`,
		p.FarmID, partnerID).Scan(&sum.OpenCount, &sum.OpenAmount); err != nil {
		return nil, 0, sum, internal(err)
	}
	if f.After.ID != "" {
		args = append(args, f.After.Date, f.After.ID)
		where += fmt.Sprintf(` AND (c.date, c.id) < ($%d::date, $%d::uuid)`, len(args)-1, len(args))
	}
	args = append(args, f.Limit)
	rows, err := q.Query(ctx, claimSelect+where+fmt.Sprintf(` ORDER BY c.date DESC, c.id DESC LIMIT $%d`, len(args)), args...)
	if err != nil {
		return nil, 0, sum, internal(err)
	}
	defer rows.Close()
	var out []ClaimView
	for rows.Next() {
		c, err := scanClaim(rows)
		if err != nil {
			return nil, 0, sum, internal(err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, sum, internal(err)
	}
	return out, total, sum, nil
}

func validDay(s string) bool {
	_, ok := parseDate(s)
	return ok
}

// claimInput adalah hasil validasi badan klaim (nilai yang ditulis).
type claimInput struct {
	kind, direction, description string
	amount                       int64
	date                         time.Time
	livestockID, contractID      *string // nil = tidak diubah; pointer ke "" = kosongkan
}

func (s *Service) validateClaim(ctx context.Context, farmID, partnerID string, b ClaimBody, create bool, v *Validation) (claimInput, error) {
	var in claimInput
	today := s.today()
	if b.Kind.Set || create {
		if !b.Kind.Present() || (b.Kind.Val != ClaimMortality && b.Kind.Val != ClaimCost && b.Kind.Val != ClaimOther) {
			v.Add("kind", apperr.FieldRequired, "Jenis klaim wajib dipilih.")
		} else {
			in.kind = b.Kind.Val
		}
	}
	if b.Direction.Set || create {
		if !b.Direction.Present() || (b.Direction.Val != DirIncrease && b.Direction.Val != DirDecrease) {
			v.Add("direction", apperr.FieldRequired, "Arah klaim wajib dipilih.")
		} else {
			in.direction = b.Direction.Val
		}
	}
	if b.Amount.Set || create {
		switch {
		case !b.Amount.Present() || b.Amount.Val <= 0:
			v.Add("amount", apperr.FieldRequired, "Nominal wajib diisi dan lebih dari 0.")
		case b.Amount.Val > maxMoney:
			v.Add("amount", apperr.FieldTooLarge, "Nominal terlalu besar.")
		default:
			in.amount = b.Amount.Val
		}
	}
	if b.Date.Set {
		if !b.Date.Present() || strings.TrimSpace(b.Date.Val) == "" {
			v.Add("date", apperr.FieldRequired, "Tanggal wajib diisi.")
		} else if t, ok := parseDate(b.Date.Val); !ok {
			v.Add("date", apperr.FieldInvalid, "Tanggal tidak valid.")
		} else if t.After(today) {
			v.Add("date", apperr.FieldOutOfRange, "Tanggal tidak boleh melewati hari ini.")
		} else {
			in.date = t
		}
	} else if create {
		in.date = today
	}
	if b.Description.Set || create {
		d := strings.TrimSpace(b.Description.Val)
		switch {
		case !b.Description.Present() || d == "":
			v.Add("description", apperr.FieldRequired, "Keterangan wajib diisi.")
		case runes(d) > 300:
			v.Add("description", apperr.FieldTooLong, "Keterangan maksimal 300 karakter.")
		default:
			in.description = d
		}
	}
	q := s.d.Q(ctx)
	if b.LivestockID.Set {
		empty := ""
		in.livestockID = &empty
		if b.LivestockID.Present() && strings.TrimSpace(b.LivestockID.Val) != "" {
			lid := strings.TrimSpace(b.LivestockID.Val)
			var ok bool
			if id.Valid(lid) {
				if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM livestock WHERE id = $1 AND farm_id = $2 AND partner_id = $3)`, lid, farmID, partnerID).Scan(&ok); err != nil {
					return in, err
				}
			}
			if !ok {
				v.Add("livestock_id", apperr.FieldNotAllowed, "Ternak bukan milik mitra ini.")
			} else {
				in.livestockID = &lid
			}
		}
	}
	if b.ContractID.Set {
		empty := ""
		in.contractID = &empty
		if b.ContractID.Present() && strings.TrimSpace(b.ContractID.Val) != "" {
			cid := strings.TrimSpace(b.ContractID.Val)
			var ok bool
			if id.Valid(cid) {
				if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM partner_contracts WHERE id = $1 AND farm_id = $2 AND partner_id = $3)`, cid, farmID, partnerID).Scan(&ok); err != nil {
					return in, err
				}
			}
			if !ok {
				v.Add("contract_id", apperr.FieldNotFound, "Kontrak tidak ditemukan.")
			} else {
				in.contractID = &cid
			}
		}
	}
	return in, nil
}

func ptrOrNil(p *string) any {
	if p == nil || *p == "" {
		return nil
	}
	return *p
}

// CreateClaim — POST /v1/partners/{id}/claims (partner.manage di router + finance.view di sini).
func (s *Service) CreateClaim(ctx context.Context, p *auth.Principal, partnerID string, b ClaimBody) (*ClaimView, error) {
	if err := requireFinance(p); err != nil {
		return nil, err
	}
	if _, _, _, err := s.lockPartner(ctx, p.FarmID, partnerID); err != nil {
		return nil, err
	}
	v := &Validation{}
	if b.Version != nil {
		v.Add("version", apperr.FieldNotAllowed, "Field version hanya untuk perubahan.")
	}
	in, err := s.validateClaim(ctx, p.FarmID, partnerID, b, true, v)
	if err != nil {
		return nil, internal(err)
	}
	if v.Failed() {
		return nil, v.Err()
	}
	year := s.today().Year()
	n, err := s.nextDoc(ctx, p.FarmID, "KLM", year, 0, "partner_claims", "number", fmt.Sprintf("KLM-%d-%%", year))
	if err != nil {
		return nil, internal(err)
	}
	cid := id.New()
	number := fmt.Sprintf("KLM-%d-%04d", year, n)
	if _, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO partner_claims (id, farm_id, partner_id, number, kind, direction, amount, date, description, livestock_id, contract_id, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		cid, p.FarmID, partnerID, number, in.kind, in.direction, in.amount, in.date, in.description, ptrOrNil(in.livestockID), ptrOrNil(in.contractID), p.UserID); err != nil {
		return nil, internal(err)
	}
	if err := s.audit(ctx, "partner_claim.create", "partner_claim", cid, map[string]any{"number": map[string]any{"old": nil, "new": number}, "kind": in.kind}); err != nil {
		return nil, err
	}
	return s.claimView(ctx, p.FarmID, partnerID, cid)
}

// UpdateClaim — PATCH /v1/partners/{id}/claims/{claim_id}. Mengubah nominal/arah menuntut finance.view.
func (s *Service) UpdateClaim(ctx context.Context, p *auth.Principal, partnerID, claimID string, b ClaimBody) (*ClaimView, error) {
	if (b.Amount.Set || b.Direction.Set) && !p.Can(PermFinanceView) {
		return nil, apperr.Forbidden()
	}
	v := &Validation{}
	requireVersion(v, b.Version)
	if v.Failed() {
		return nil, v.Err()
	}
	if _, _, _, err := s.lockPartner(ctx, p.FarmID, partnerID); err != nil {
		return nil, err
	}
	if !id.Valid(claimID) {
		return nil, apperr.NotFound()
	}
	var status string
	var version int
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT status, version FROM partner_claims WHERE id = $1 AND farm_id = $2 AND partner_id = $3 FOR UPDATE`,
		claimID, p.FarmID, partnerID).Scan(&status, &version); err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internal(err)
	}
	if *b.Version != version {
		return nil, apperr.StaleVersion()
	}
	if status != ClaimOpen {
		return nil, apperr.StateConflict("Klaim sudah diputuskan.")
	}
	in, err := s.validateClaim(ctx, p.FarmID, partnerID, b, false, v)
	if err != nil {
		return nil, internal(err)
	}
	if v.Failed() {
		return nil, v.Err()
	}
	sets := []string{}
	args := []any{claimID, p.FarmID, version}
	add := func(col string, val any) {
		args = append(args, val)
		sets = append(sets, fmt.Sprintf("%s = $%d", col, len(args)))
	}
	changed := []string{}
	if b.Kind.Set {
		add("kind", in.kind)
		changed = append(changed, "kind")
	}
	if b.Direction.Set {
		add("direction", in.direction)
		changed = append(changed, "direction")
	}
	if b.Amount.Set {
		add("amount", in.amount)
		changed = append(changed, "amount")
	}
	if b.Date.Set {
		add("date", in.date)
		changed = append(changed, "date")
	}
	if b.Description.Set {
		add("description", in.description)
		changed = append(changed, "description")
	}
	if b.LivestockID.Set {
		add("livestock_id", ptrOrNil(in.livestockID))
		changed = append(changed, "livestock_id")
	}
	if b.ContractID.Set {
		add("contract_id", ptrOrNil(in.contractID))
		changed = append(changed, "contract_id")
	}
	if len(sets) > 0 {
		sets = append(sets, "version = version + 1", "updated_at = now()")
		tag, err := s.d.Q(ctx).Exec(ctx, `UPDATE partner_claims SET `+strings.Join(sets, ", ")+` WHERE id = $1 AND farm_id = $2 AND version = $3`, args...)
		if err != nil {
			return nil, internal(err)
		}
		if tag.RowsAffected() == 0 {
			return nil, apperr.StaleVersion()
		}
		if err := s.audit(ctx, "partner_claim.update", "partner_claim", claimID, map[string]any{"fields": changed}); err != nil {
			return nil, err
		}
	}
	return s.claimView(ctx, p.FarmID, partnerID, claimID)
}

// ResolveClaim — POST /v1/partners/{id}/claims/{claim_id}/resolve (settlement.manage di router + finance.view di sini).
func (s *Service) ResolveClaim(ctx context.Context, p *auth.Principal, partnerID, claimID string, b ResolveBody) (*ClaimView, error) {
	if err := requireFinance(p); err != nil {
		return nil, err
	}
	v := &Validation{}
	requireVersion(v, b.Version)
	if b.Decision != DecisionApprove && b.Decision != DecisionReject {
		v.Add("decision", apperr.FieldRequired, "Keputusan wajib dipilih.")
	}
	note := ""
	if b.Note != nil {
		note = strings.TrimSpace(*b.Note)
	}
	switch {
	case b.Decision == DecisionReject && runes(note) < 5:
		v.Add("note", apperr.FieldRequired, "Catatan penolakan wajib diisi (minimal 5 karakter).")
	case runes(note) > 500:
		v.Add("note", apperr.FieldTooLong, "Catatan maksimal 500 karakter.")
	}
	if v.Failed() {
		return nil, v.Err()
	}
	if _, _, _, err := s.lockPartner(ctx, p.FarmID, partnerID); err != nil {
		return nil, err
	}
	if !id.Valid(claimID) {
		return nil, apperr.NotFound()
	}
	var status, number, direction string
	var amount int64
	var version int
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT status, number, direction, amount, version FROM partner_claims WHERE id = $1 AND farm_id = $2 AND partner_id = $3 FOR UPDATE`,
		claimID, p.FarmID, partnerID).Scan(&status, &number, &direction, &amount, &version); err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internal(err)
	}
	if *b.Version != version {
		return nil, apperr.StaleVersion()
	}
	if status != ClaimOpen {
		return nil, apperr.StateConflict("Klaim sudah diputuskan.")
	}
	today := s.today()
	newStatus := ClaimRejected
	if b.Decision == DecisionApprove {
		newStatus = ClaimApproved
		if err := s.periodClosed(ctx, p.FarmID, today, ""); err != nil {
			return nil, err
		}
		if _, err := keuangan.PostLedger(ctx, s.d.Q(ctx), keuangan.LedgerInput{FarmID: p.FarmID, PartnerID: partnerID, Date: today,
			Description: "Klaim " + number, Direction: direction, Amount: amount, SourceRef: "claim-" + claimID}); err != nil {
			return nil, internal(err)
		}
	}
	tag, err := s.d.Q(ctx).Exec(ctx, `UPDATE partner_claims SET status = $4, decided_by = $5, decided_at = now(), decision_note = $6, version = version + 1, updated_at = now()
		WHERE id = $1 AND farm_id = $2 AND version = $3`, claimID, p.FarmID, version, newStatus, p.UserID, nilIfEmpty(note))
	if err != nil {
		return nil, internal(err)
	}
	if tag.RowsAffected() == 0 {
		return nil, apperr.StaleVersion()
	}
	if b.Decision == DecisionApprove {
		if err := s.refreshPartnerStatus(ctx, p.FarmID, partnerID); err != nil {
			return nil, err
		}
	}
	verb := "partner_claim.approve"
	if b.Decision == DecisionReject {
		verb = "partner_claim.reject"
	}
	if err := s.audit(ctx, verb, "partner_claim", claimID, map[string]any{"status": map[string]any{"old": ClaimOpen, "new": newStatus}}); err != nil {
		return nil, err
	}
	return s.claimView(ctx, p.FarmID, partnerID, claimID)
}
