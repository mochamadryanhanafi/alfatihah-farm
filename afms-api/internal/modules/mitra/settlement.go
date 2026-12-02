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

const settlementSelect = `SELECT s.id::text, s.number, s.status, s.contract_id::text, k.number, s.period_from, s.period_to, s.net_amount, s.paid_amount, coalesce(s.note, ''),
		s.approved_at, coalesce(s.approved_by::text, ''), coalesce(ua.name, ''),
		s.cancelled_at, coalesce(s.cancelled_by::text, ''), coalesce(uc.name, ''), coalesce(s.cancel_reason, ''),
		coalesce(s.created_by::text, ''), coalesce(ur.name, ''), s.created_at, s.version
	FROM partner_settlements s JOIN partner_contracts k ON k.id = s.contract_id
	LEFT JOIN users ua ON ua.id = s.approved_by LEFT JOIN users uc ON uc.id = s.cancelled_by LEFT JOIN users ur ON ur.id = s.created_by `

func scanSettlement(row interface{ Scan(...any) error }) (SettlementView, error) {
	var x SettlementView
	err := row.Scan(&x.ID, &x.Number, &x.Status, &x.ContractID, &x.ContractNumber, &x.PeriodFrom, &x.PeriodTo, &x.Net, &x.Paid, &x.Note,
		&x.ApprovedAt, &x.ApprovedByID, &x.ApprovedByName, &x.CancelledAt, &x.CancelledByID, &x.CancelledByName, &x.CancelReason,
		&x.CreatedByID, &x.CreatedByName, &x.CreatedAt, &x.Version)
	return x, err
}

// fillChildren memuat baris & pembayaran untuk sekumpulan settlement (dua query berkelompok).
func (s *Service) fillChildren(ctx context.Context, items []SettlementView) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]string, len(items))
	idx := map[string]int{}
	for i := range items {
		ids[i] = items[i].ID
		idx[items[i].ID] = i
		items[i].Lines = []SettlementLine{}
		items[i].Payments = []PaymentView{}
	}
	q := s.d.Q(ctx)
	rows, err := q.Query(ctx, `SELECT settlement_id::text, kind, description, amount FROM partner_settlement_lines WHERE settlement_id = ANY($1::uuid[]) ORDER BY settlement_id, seq`, ids)
	if err != nil {
		return err
	}
	for rows.Next() {
		var sid string
		var l SettlementLine
		if err := rows.Scan(&sid, &l.Kind, &l.Description, &l.Amount); err != nil {
			rows.Close()
			return err
		}
		items[idx[sid]].Lines = append(items[idx[sid]].Lines, l)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	rows, err = q.Query(ctx, `SELECT pm.settlement_id::text, pm.id::text, pm.date, pm.amount, pm.method, coalesce(pm.reference_number, ''), coalesce(pm.note, ''),
			coalesce(pm.paid_by::text, ''), coalesce(u.name, '')
		FROM partner_settlement_payments pm LEFT JOIN users u ON u.id = pm.paid_by
		WHERE pm.settlement_id = ANY($1::uuid[]) ORDER BY pm.settlement_id, pm.date, pm.created_at`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var sid string
		var pv PaymentView
		if err := rows.Scan(&sid, &pv.ID, &pv.Date, &pv.Amount, &pv.Method, &pv.ReferenceNumber, &pv.Note, &pv.PaidByID, &pv.PaidByName); err != nil {
			return err
		}
		items[idx[sid]].Payments = append(items[idx[sid]].Payments, pv)
	}
	return rows.Err()
}

func (s *Service) settlementView(ctx context.Context, farmID, partnerID, settlementID string) (*SettlementView, error) {
	if !id.Valid(settlementID) {
		return nil, apperr.NotFound()
	}
	x, err := scanSettlement(s.d.Q(ctx).QueryRow(ctx, settlementSelect+`WHERE s.id = $1 AND s.farm_id = $2 AND s.partner_id = $3`, settlementID, farmID, partnerID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internal(err)
	}
	items := []SettlementView{x}
	if err := s.fillChildren(ctx, items); err != nil {
		return nil, internal(err)
	}
	return &items[0], nil
}

// ListSettlements — GET /v1/partners/{id}/settlements (settlement.view di router + finance.view di sini).
// Mengembalikan daftar (limit+1 bila f.Limit meminta), total, dan outstanding_amount seluruh settlement mitra.
func (s *Service) ListSettlements(ctx context.Context, p *auth.Principal, partnerID string, f SettlementFilter) ([]SettlementView, int, int64, error) {
	if err := requireFinance(p); err != nil {
		return nil, 0, 0, err
	}
	if err := s.partnerExists(ctx, p.FarmID, partnerID); err != nil {
		return nil, 0, 0, err
	}
	switch f.Status {
	case "", SettlementDraft, SettlementApproved, SettlementPaid, SettlementCancelled:
	default:
		return nil, 0, 0, apperr.BadRequest("Parameter status tidak dikenal.")
	}
	if f.ContractID != "" && !id.Valid(f.ContractID) {
		return nil, 0, 0, apperr.BadRequest("Parameter contract_id tidak valid.")
	}
	var curAt time.Time
	if f.After.ID != "" {
		t, err := time.Parse(time.RFC3339Nano, f.After.At)
		if err != nil || !id.Valid(f.After.ID) {
			return nil, 0, 0, apperr.BadRequest("Parameter cursor tidak valid.")
		}
		curAt = t
	}
	q := s.d.Q(ctx)
	where := ` WHERE s.farm_id = $1 AND s.partner_id = $2`
	args := []any{p.FarmID, partnerID}
	if f.Status != "" {
		args = append(args, f.Status)
		where += fmt.Sprintf(` AND s.status = $%d`, len(args))
	}
	if f.ContractID != "" {
		args = append(args, f.ContractID)
		where += fmt.Sprintf(` AND s.contract_id = $%d`, len(args))
	}
	var total int
	if err := q.QueryRow(ctx, `SELECT count(*) FROM partner_settlements s`+where, args...).Scan(&total); err != nil {
		return nil, 0, 0, internal(err)
	}
	var outstanding int64
	if err := q.QueryRow(ctx, `SELECT coalesce(sum(greatest(net_amount, 0) - paid_amount), 0)::bigint FROM partner_settlements
		WHERE farm_id = $1 AND partner_id = $2 AND status IN ('approved', 'paid')`, p.FarmID, partnerID).Scan(&outstanding); err != nil {
		return nil, 0, 0, internal(err)
	}
	if f.After.ID != "" {
		args = append(args, curAt, f.After.ID)
		where += fmt.Sprintf(` AND (s.created_at, s.id) < ($%d::timestamptz, $%d::uuid)`, len(args)-1, len(args))
	}
	args = append(args, f.Limit)
	rows, err := q.Query(ctx, settlementSelect+where+fmt.Sprintf(` ORDER BY s.created_at DESC, s.id DESC LIMIT $%d`, len(args)), args...)
	if err != nil {
		return nil, 0, 0, internal(err)
	}
	var out []SettlementView
	for rows.Next() {
		x, err := scanSettlement(rows)
		if err != nil {
			rows.Close()
			return nil, 0, 0, internal(err)
		}
		out = append(out, x)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, 0, 0, internal(err)
	}
	if err := s.fillChildren(ctx, out); err != nil {
		return nil, 0, 0, internal(err)
	}
	return out, total, outstanding, nil
}

// ---- perhitungan ------------------------------------------------------------------------------------------

type settlementPlan struct {
	contract   *contractRow
	from, to   time.Time
	lines      []SettlementLine
	net        int64
	warnings   []Warning
	livestock  []string // ternak yang tercakup (snapshot)
	claimIDs   []string
	note       string
	manualOnly bool
}

// livestockSet mengembalikan ternak yang tercakup kontrak: keterkaitan eksplisit; untuk kontrak lama (non-eksplisit)
// ternak mitra yang tanggal masuknya di jendela [start_date, end_date] (perilaku yang sama dengan adaptor ternak).
func (s *Service) livestockSet(ctx context.Context, farmID, partnerID string, c *contractRow) ([]string, error) {
	var rows interface {
		Next() bool
		Scan(...any) error
		Close()
		Err() error
	}
	var err error
	if c.explicit {
		rows, err = s.d.Q(ctx).Query(ctx, `SELECT livestock_id::text FROM partner_contract_livestock WHERE contract_id = $1 ORDER BY 1`, c.ID)
	} else {
		rows, err = s.d.Q(ctx).Query(ctx, `SELECT id::text FROM livestock WHERE farm_id = $1 AND partner_id = $2 AND entry_date BETWEEN $3 AND $4 ORDER BY 1`,
			farmID, partnerID, c.StartDate, c.EndDate)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var lid string
		if err := rows.Scan(&lid); err != nil {
			return nil, err
		}
		out = append(out, lid)
	}
	return out, rows.Err()
}

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// plan memvalidasi badan dan menyusun baris settlement. Rumus (⚠ WA-22: belum ada di spesifikasi — default dokumen ini):
//   - profit_share (skema bagi hasil): bagian MITRA = share_ratio.second % dari Σ subtotal item invoice (tidak batal,
//     tanggal invoice di periode) untuk ternak yang tercakup kontrak. (⚠ WA-14: pihak pertama/kedua tidak dinyatakan;
//     diasumsikan first = farm, second = mitra.) Skema titip: tarif titip belum ada di pengaturan → tanpa baris + peringatan.
//   - cost_deduction: potongan (negatif) per kategori dari biaya posted non-"purchase" bertanggal di periode yang
//     beralokasi ke mitra (partner_id) atau ke ternak kontrak.
//   - claim: klaim approved yang belum dipakai settlement lain (kontrak sama atau tanpa kontrak), tanpa batas tanggal (belum diselesaikan).
//   - manual: dari klien.
func (s *Service) plan(ctx context.Context, p *auth.Principal, partnerID string, b SettlementBody) (*settlementPlan, error) {
	v := &Validation{}
	pl := &settlementPlan{}
	var from, to time.Time
	okFrom, okTo := false, false
	if strings.TrimSpace(b.PeriodFrom) == "" {
		v.Add("period_from", apperr.FieldRequired, "Periode settlement tidak valid.")
	} else if from, okFrom = parseDate(b.PeriodFrom); !okFrom {
		v.Add("period_from", apperr.FieldInvalid, "Periode settlement tidak valid.")
	}
	if strings.TrimSpace(b.PeriodTo) == "" {
		v.Add("period_to", apperr.FieldRequired, "Periode settlement tidak valid.")
	} else if to, okTo = parseDate(b.PeriodTo); !okTo {
		v.Add("period_to", apperr.FieldInvalid, "Periode settlement tidak valid.")
	}
	if okFrom && okTo && to.Before(from) {
		v.Add("period_to", apperr.FieldInvalid, "Periode settlement tidak valid.")
	}
	if okTo && to.After(s.today()) {
		v.Add("period_to", apperr.FieldOutOfRange, "Periode settlement tidak valid.")
	}
	note := ""
	if b.Note != nil {
		note = strings.TrimSpace(*b.Note)
		if runes(note) > 300 {
			v.Add("note", apperr.FieldTooLong, "Catatan maksimal 300 karakter.")
		}
	}
	if len(b.ManualLines) > maxManualLines {
		v.Add("manual_lines", apperr.FieldTooLarge, "Terlalu banyak baris manual (maksimal 100).")
	}
	var manual []SettlementLine
	for i, ml := range b.ManualLines {
		d := strings.TrimSpace(ml.Description)
		if d == "" || runes(d) > 150 {
			v.Add(fmt.Sprintf("manual_lines.%d.description", i), apperr.FieldInvalid, "Keterangan baris wajib diisi (1–150 karakter).")
		}
		if ml.Amount == nil || *ml.Amount == 0 || *ml.Amount > maxMoney || *ml.Amount < -maxMoney {
			v.Add(fmt.Sprintf("manual_lines.%d.amount", i), apperr.FieldInvalid, "Nominal baris wajib diisi dan tidak boleh 0.")
		} else if d != "" {
			manual = append(manual, SettlementLine{Kind: LineManual, Description: d, Amount: *ml.Amount})
		}
	}
	if strings.TrimSpace(b.ContractID) == "" {
		v.Add("contract_id", apperr.FieldRequired, "Kontrak wajib dipilih.")
	}
	var c *contractRow
	if strings.TrimSpace(b.ContractID) != "" {
		var err error
		c, err = s.loadContract(ctx, p.FarmID, partnerID, strings.TrimSpace(b.ContractID), false)
		if err != nil {
			if ae := apperr.From(err); ae.Status == 404 {
				v.Add("contract_id", apperr.FieldNotFound, "Kontrak tidak ditemukan.")
				c = nil
			} else {
				return nil, err
			}
		}
	}
	if c != nil && okFrom && okTo {
		if dayStr(from) < dayStr(c.StartDate) || dayStr(to) > dayStr(c.EndDate) {
			v.Add("period_from", apperr.FieldOutOfRange, "Periode settlement tidak valid.")
		}
	}
	if v.Failed() {
		return nil, v.Err()
	}
	pl.contract, pl.from, pl.to, pl.note = c, from, to, note

	// Tumpang tindih dengan settlement lain (bukan cancelled) pada kontrak yang sama.
	var overlap string
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT number FROM partner_settlements WHERE contract_id = $1 AND status <> 'cancelled' AND period_from <= $3 AND period_to >= $2 ORDER BY period_from LIMIT 1`,
		c.ID, from, to).Scan(&overlap)
	if err == nil {
		return nil, apperr.Duplicate(fmt.Sprintf("Periode tumpang tindih dengan settlement %s.", overlap))
	}
	if !db.IsNoRows(err) {
		return nil, internal(err)
	}

	lids, err := s.livestockSet(ctx, p.FarmID, partnerID, c)
	if err != nil {
		return nil, internal(err)
	}
	pl.livestock = lids
	q := s.d.Q(ctx)

	// profit_share
	switch {
	case c.Scheme == SchemeProfitSharing && c.ShareSecond != nil:
		if len(lids) == 0 {
			pl.warnings = append(pl.warnings, Warning{"no_livestock", "Kontrak belum memiliki ternak; bagi hasil tidak dihitung."})
		} else {
			var revenue int64
			if err := q.QueryRow(ctx, `SELECT coalesce(sum(ii.subtotal_amount), 0)::bigint FROM invoice_items ii JOIN invoices i ON i.id = ii.invoice_id
				WHERE ii.farm_id = $1 AND ii.livestock_id = ANY($2::uuid[]) AND i.status <> 'cancelled' AND i.invoice_date BETWEEN $3 AND $4`,
				p.FarmID, lids, from, to).Scan(&revenue); err != nil {
				return nil, internal(err)
			}
			if share := revenue * int64(*c.ShareSecond) / 100; share > 0 {
				pl.lines = append(pl.lines, SettlementLine{Kind: LineProfitShare,
					Description: fmt.Sprintf("Bagi hasil %d%% dari penjualan ternak kontrak", *c.ShareSecond), Amount: share})
			}
		}
	case c.Scheme == SchemeCustody:
		pl.warnings = append(pl.warnings, Warning{"custody_rate_missing", "Tarif titip ternak belum ditetapkan; tambahkan baris manual bila ada."})
	}

	// cost_deduction
	rows, err := q.Query(ctx, `SELECT c.name, sum(e.amount)::bigint FROM expenses e JOIN expense_categories c ON c.id = e.category_id
		WHERE e.farm_id = $1 AND e.status = 'posted' AND c."group" <> 'purchase' AND e.date BETWEEN $3 AND $4
			AND (e.partner_id = $2 OR e.livestock_id = ANY($5::uuid[]))
		GROUP BY c.name ORDER BY c.name`, p.FarmID, partnerID, from, to, lids)
	if err != nil {
		return nil, internal(err)
	}
	for rows.Next() {
		var name string
		var sum int64
		if err := rows.Scan(&name, &sum); err != nil {
			rows.Close()
			return nil, internal(err)
		}
		if sum != 0 {
			pl.lines = append(pl.lines, SettlementLine{Kind: LineCostDeduction, Description: clip("Potongan biaya "+name, 150), Amount: -sum})
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, internal(err)
	}

	// claim
	rows, err = q.Query(ctx, `SELECT id::text, number, description, direction, amount FROM partner_claims
		WHERE farm_id = $1 AND partner_id = $2 AND status = 'approved' AND settlement_id IS NULL AND (contract_id IS NULL OR contract_id = $3)
		ORDER BY date, number`, p.FarmID, partnerID, c.ID)
	if err != nil {
		return nil, internal(err)
	}
	for rows.Next() {
		var cid, number, desc, dir string
		var amt int64
		if err := rows.Scan(&cid, &number, &desc, &dir, &amt); err != nil {
			rows.Close()
			return nil, internal(err)
		}
		if dir == DirDecrease {
			amt = -amt
		}
		pl.lines = append(pl.lines, SettlementLine{Kind: LineClaim, Description: clip("Klaim "+number+": "+desc, 150), Amount: amt, ClaimID: cid})
		pl.claimIDs = append(pl.claimIDs, cid)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, internal(err)
	}

	pl.lines = append(pl.lines, manual...)
	for _, l := range pl.lines {
		pl.net += l.Amount
	}
	return pl, nil
}

// PreviewSettlement — POST /v1/partners/{id}/settlements/preview (tanpa efek tulis).
func (s *Service) PreviewSettlement(ctx context.Context, p *auth.Principal, partnerID string, b SettlementBody) (*Preview, error) {
	if err := requireFinance(p); err != nil {
		return nil, err
	}
	if err := s.partnerExists(ctx, p.FarmID, partnerID); err != nil {
		return nil, err
	}
	pl, err := s.plan(ctx, p, partnerID, b)
	if err != nil {
		return nil, err
	}
	return &Preview{Lines: pl.lines, Net: pl.net, Warnings: pl.warnings}, nil
}

// CreateSettlement — POST /v1/partners/{id}/settlements. Status draft; klaim yang terpakai ditandai.
func (s *Service) CreateSettlement(ctx context.Context, p *auth.Principal, partnerID string, b SettlementBody) (*SettlementView, error) {
	if err := requireFinance(p); err != nil {
		return nil, err
	}
	if _, _, _, err := s.lockPartner(ctx, p.FarmID, partnerID); err != nil {
		return nil, err
	}
	pl, err := s.plan(ctx, p, partnerID, b)
	if err != nil {
		return nil, err
	}
	if len(pl.lines) == 0 {
		v := &Validation{}
		v.Add("manual_lines", apperr.FieldRequired, "Tidak ada komponen settlement pada periode ini. Tambahkan baris manual.")
		return nil, v.Err()
	}
	today := s.today()
	n, err := s.nextDoc(ctx, p.FarmID, "STL", today.Year(), int(today.Month()), "partner_settlements", "number", fmt.Sprintf("STL-%d-%02d-%%", today.Year(), int(today.Month())))
	if err != nil {
		return nil, internal(err)
	}
	sid := id.New()
	number := fmt.Sprintf("STL-%d-%02d-%04d", today.Year(), int(today.Month()), n)
	q := s.d.Q(ctx)
	if _, err := q.Exec(ctx, `INSERT INTO partner_settlements (id, farm_id, partner_id, contract_id, number, period_from, period_to, net_amount, note, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`, sid, p.FarmID, partnerID, pl.contract.ID, number, pl.from, pl.to, pl.net, nilIfEmpty(pl.note), p.UserID); err != nil {
		return nil, internal(err)
	}
	for i, l := range pl.lines {
		if _, err := q.Exec(ctx, `INSERT INTO partner_settlement_lines (id, farm_id, settlement_id, seq, kind, description, amount) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			id.New(), p.FarmID, sid, i+1, l.Kind, l.Description, l.Amount); err != nil {
			return nil, internal(err)
		}
	}
	if len(pl.claimIDs) > 0 {
		if _, err := q.Exec(ctx, `UPDATE partner_claims SET settlement_id = $1, updated_at = now() WHERE id = ANY($2::uuid[]) AND farm_id = $3`, sid, pl.claimIDs, p.FarmID); err != nil {
			return nil, internal(err)
		}
	}
	if len(pl.livestock) > 0 {
		if _, err := q.Exec(ctx, `INSERT INTO partner_settlement_livestock (settlement_id, livestock_id) SELECT $1, x FROM unnest($2::uuid[]) AS x`, sid, pl.livestock); err != nil {
			return nil, internal(err)
		}
	}
	if err := s.audit(ctx, "partner_settlement.create", "partner_settlement", sid, map[string]any{"number": map[string]any{"old": nil, "new": number}, "lines": len(pl.lines)}); err != nil {
		return nil, err
	}
	return s.settlementView(ctx, p.FarmID, partnerID, sid)
}

// lockSettlement mengunci baris settlement milik mitra (setelah mitra dikunci) dan memeriksa versi.
type settlementState struct {
	number, status, contractID string
	net, paid                  int64
	version                    int
}

func (s *Service) lockSettlement(ctx context.Context, farmID, partnerID, settlementID string, version int) (*settlementState, error) {
	if !id.Valid(settlementID) {
		return nil, apperr.NotFound()
	}
	var st settlementState
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT number, status, contract_id::text, net_amount, paid_amount, version FROM partner_settlements
		WHERE id = $1 AND farm_id = $2 AND partner_id = $3 FOR UPDATE`, settlementID, farmID, partnerID).
		Scan(&st.number, &st.status, &st.contractID, &st.net, &st.paid, &st.version)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internal(err)
	}
	if version != st.version {
		return nil, apperr.StaleVersion()
	}
	return &st, nil
}

func (s *Service) postLedger(ctx context.Context, farmID, partnerID string, date time.Time, desc, dir string, amount int64, ref string) error {
	if _, err := keuangan.PostLedger(ctx, s.d.Q(ctx), keuangan.LedgerInput{FarmID: farmID, PartnerID: partnerID, Date: date, Description: desc,
		Direction: dir, Amount: amount, SourceRef: ref}); err != nil {
		return internal(err)
	}
	return nil
}

// ApproveSettlement — POST …/{settlement_id}/approve. draft → approved; satu entri ledger sebesar |net|.
// Bila tidak ada sisa untuk dibayar (net ≤ 0) status langsung `paid` (keputusan: menghindari settlement
// approved abadi yang memblokir penyelesaian kontrak — dilaporkan sebagai butir terbuka).
func (s *Service) ApproveSettlement(ctx context.Context, p *auth.Principal, partnerID, settlementID string, b ActionBody) (*SettlementView, error) {
	if err := requireFinance(p); err != nil {
		return nil, err
	}
	v := &Validation{}
	requireVersion(v, b.Version)
	if v.Failed() {
		return nil, v.Err()
	}
	if _, _, _, err := s.lockPartner(ctx, p.FarmID, partnerID); err != nil {
		return nil, err
	}
	st, err := s.lockSettlement(ctx, p.FarmID, partnerID, settlementID, *b.Version)
	if err != nil {
		return nil, err
	}
	if st.status != SettlementDraft {
		return nil, apperr.StateConflict(msgSettlementState)
	}
	today := s.today()
	if err := s.periodClosed(ctx, p.FarmID, today, ""); err != nil {
		return nil, err
	}
	delta, err := s.ledgerDelta(ctx, settlementID, st.net)
	if err != nil {
		return nil, err
	}
	switch {
	case delta > 0:
		err = s.postLedger(ctx, p.FarmID, partnerID, today, "Settlement "+st.number, DirIncrease, delta, "settlement-approve-"+settlementID)
	case delta < 0:
		err = s.postLedger(ctx, p.FarmID, partnerID, today, "Settlement "+st.number, DirDecrease, -delta, "settlement-approve-"+settlementID)
	}
	if err != nil {
		return nil, err
	}
	newStatus := SettlementApproved
	if st.net <= 0 {
		newStatus = SettlementPaid
	}
	tag, err := s.d.Q(ctx).Exec(ctx, `UPDATE partner_settlements SET status = $4, approved_at = now(), approved_by = $5, version = version + 1, updated_at = now()
		WHERE id = $1 AND farm_id = $2 AND version = $3`, settlementID, p.FarmID, st.version, newStatus, p.UserID)
	if err != nil {
		return nil, internal(err)
	}
	if tag.RowsAffected() == 0 {
		return nil, apperr.StaleVersion()
	}
	if err := s.refreshPartnerStatus(ctx, p.FarmID, partnerID); err != nil {
		return nil, err
	}
	if err := s.audit(ctx, "partner_settlement.approve", "partner_settlement", settlementID, map[string]any{"status": map[string]any{"old": SettlementDraft, "new": newStatus}}); err != nil {
		return nil, err
	}
	return s.settlementView(ctx, p.FarmID, partnerID, settlementID)
}

// PaySettlement — POST …/{settlement_id}/pay. Pembayaran sebagian diperbolehkan.
func (s *Service) PaySettlement(ctx context.Context, p *auth.Principal, partnerID, settlementID string, b PayBody) (*SettlementView, error) {
	if err := requireFinance(p); err != nil {
		return nil, err
	}
	v := &Validation{}
	requireVersion(v, b.Version)
	today := s.today()
	date := today
	if b.PaymentDate != nil && strings.TrimSpace(*b.PaymentDate) != "" {
		if t, ok := parseDate(*b.PaymentDate); !ok {
			v.Add("payment_date", apperr.FieldInvalid, "Tanggal pembayaran tidak valid.")
		} else if t.After(today) {
			v.Add("payment_date", apperr.FieldOutOfRange, "Tanggal pembayaran tidak boleh melewati hari ini.")
		} else {
			date = t
		}
	}
	if b.Amount == nil || *b.Amount <= 0 {
		v.Add("amount", apperr.FieldRequired, "Nominal wajib diisi dan lebih dari 0.")
	}
	if b.Method != MethodTransfer && b.Method != MethodCash {
		v.Add("method", apperr.FieldRequired, "Metode pembayaran wajib dipilih.")
	}
	ref, note := "", ""
	if b.ReferenceNumber != nil {
		if ref = strings.TrimSpace(*b.ReferenceNumber); runes(ref) > 60 {
			v.Add("reference_number", apperr.FieldTooLong, "Nomor referensi maksimal 60 karakter.")
		}
	}
	if b.Note != nil {
		if note = strings.TrimSpace(*b.Note); runes(note) > 255 {
			v.Add("note", apperr.FieldTooLong, "Catatan maksimal 255 karakter.")
		}
	}
	if v.Failed() {
		return nil, v.Err()
	}
	if _, _, _, err := s.lockPartner(ctx, p.FarmID, partnerID); err != nil {
		return nil, err
	}
	st, err := s.lockSettlement(ctx, p.FarmID, partnerID, settlementID, *b.Version)
	if err != nil {
		return nil, err
	}
	if st.status != SettlementApproved {
		return nil, apperr.StateConflict(msgSettlementState)
	}
	outstanding := st.net - st.paid
	if st.net < 0 {
		outstanding = -st.paid
	}
	if *b.Amount > outstanding {
		v.Add("amount", apperr.FieldTooLarge, "Nominal melebihi sisa settlement.")
		return nil, v.Err()
	}
	if err := s.periodClosed(ctx, p.FarmID, date, "payment_date"); err != nil {
		return nil, err
	}
	pid := id.New()
	if _, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO partner_settlement_payments (id, farm_id, settlement_id, date, amount, method, reference_number, note, paid_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`, pid, p.FarmID, settlementID, date, *b.Amount, b.Method, nilIfEmpty(ref), nilIfEmpty(note), p.UserID); err != nil {
		return nil, internal(err)
	}
	if err := s.postLedger(ctx, p.FarmID, partnerID, date, "Pembayaran settlement "+st.number, DirDecrease, *b.Amount, "settlement-pay-"+pid); err != nil {
		return nil, err
	}
	newStatus := SettlementApproved
	if outstanding-*b.Amount == 0 {
		newStatus = SettlementPaid
	}
	tag, err := s.d.Q(ctx).Exec(ctx, `UPDATE partner_settlements SET paid_amount = paid_amount + $4, status = $5, version = version + 1, updated_at = now()
		WHERE id = $1 AND farm_id = $2 AND version = $3`, settlementID, p.FarmID, st.version, *b.Amount, newStatus)
	if err != nil {
		return nil, internal(err)
	}
	if tag.RowsAffected() == 0 {
		return nil, apperr.StaleVersion()
	}
	if err := s.refreshPartnerStatus(ctx, p.FarmID, partnerID); err != nil {
		return nil, err
	}
	if err := s.audit(ctx, "partner_settlement.pay", "partner_settlement", settlementID, map[string]any{"status": map[string]any{"old": SettlementApproved, "new": newStatus}, "payment_id": pid}); err != nil {
		return nil, err
	}
	return s.settlementView(ctx, p.FarmID, partnerID, settlementID)
}

// CancelSettlement — POST …/{settlement_id}/cancel (pola §5.1: reason 5–500 + version).
func (s *Service) CancelSettlement(ctx context.Context, p *auth.Principal, partnerID, settlementID string, b CancelBody) (*SettlementView, error) {
	if err := requireFinance(p); err != nil {
		return nil, err
	}
	v := &Validation{}
	requireVersion(v, b.Version)
	reason := strings.TrimSpace(b.Reason)
	switch n := runes(reason); {
	case n == 0:
		v.Add("reason", apperr.FieldRequired, "Alasan wajib diisi (minimal 5 karakter).")
	case n < 5:
		v.Add("reason", apperr.FieldTooSmall, "Alasan wajib diisi (minimal 5 karakter).")
	case n > 500:
		v.Add("reason", apperr.FieldTooLong, "Alasan maksimal 500 karakter.")
	}
	if v.Failed() {
		return nil, v.Err()
	}
	if _, _, _, err := s.lockPartner(ctx, p.FarmID, partnerID); err != nil {
		return nil, err
	}
	st, err := s.lockSettlement(ctx, p.FarmID, partnerID, settlementID, *b.Version)
	if err != nil {
		return nil, err
	}
	switch {
	case st.status != SettlementDraft && st.status != SettlementApproved && st.status != SettlementPaid:
		return nil, apperr.StateConflict(msgSettlementState)
	case st.paid > 0:
		return nil, apperr.StateConflict("Settlement sudah dibayar sebagian. Tidak dapat dibatalkan.")
	case st.status == SettlementPaid:
		return nil, apperr.StateConflict(msgSettlementState)
	}
	delta, err := s.ledgerDelta(ctx, settlementID, st.net)
	if err != nil {
		return nil, err
	}
	if st.status == SettlementApproved && delta != 0 {
		today := s.today()
		if err := s.periodClosed(ctx, p.FarmID, today, ""); err != nil {
			return nil, err
		}
		dir, amt := DirDecrease, delta
		if delta < 0 {
			dir, amt = DirIncrease, -delta
		}
		if err := s.postLedger(ctx, p.FarmID, partnerID, today, "Pembatalan settlement "+st.number, dir, amt, "settlement-cancel-"+settlementID); err != nil {
			return nil, err
		}
	}
	if _, err := s.d.Q(ctx).Exec(ctx, `UPDATE partner_claims SET settlement_id = NULL, updated_at = now() WHERE settlement_id = $1 AND farm_id = $2`, settlementID, p.FarmID); err != nil {
		return nil, internal(err)
	}
	tag, err := s.d.Q(ctx).Exec(ctx, `UPDATE partner_settlements SET status = 'cancelled', cancelled_at = now(), cancelled_by = $4, cancel_reason = $5, version = version + 1, updated_at = now()
		WHERE id = $1 AND farm_id = $2 AND version = $3`, settlementID, p.FarmID, st.version, p.UserID, reason)
	if err != nil {
		return nil, internal(err)
	}
	if tag.RowsAffected() == 0 {
		return nil, apperr.StaleVersion()
	}
	if err := s.refreshPartnerStatus(ctx, p.FarmID, partnerID); err != nil {
		return nil, err
	}
	if err := s.audit(ctx, "partner_settlement.cancel", "partner_settlement", settlementID, map[string]any{"status": map[string]any{"old": st.status, "new": SettlementCancelled}, "reason": reason}); err != nil {
		return nil, err
	}
	return s.settlementView(ctx, p.FarmID, partnerID, settlementID)
}

// ledgerDelta adalah selisih ledger yang dicatat saat settlement disetujui: net dikurangi baris `claim`.
// Klaim sudah masuk ledger saat diputuskan (ResolveClaim), jadi memasukkannya lagi akan menggandakan kewajiban
// (deviasi sengaja dari kalimat 07 §6.14.4 "nominal = |net|"; dilaporkan sebagai butir terbuka WA-23).
func (s *Service) ledgerDelta(ctx context.Context, settlementID string, net int64) (int64, error) {
	var claims int64
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT coalesce(sum(amount) FILTER (WHERE kind = 'claim'), 0)::bigint FROM partner_settlement_lines WHERE settlement_id = $1`,
		settlementID).Scan(&claims); err != nil {
		return 0, internal(err)
	}
	return net - claims, nil
}
