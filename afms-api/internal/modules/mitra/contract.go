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
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

// ---- statistik ternak kontrak -----------------------------------------------------------------------------

// LinkedContractStats menghitung statistik ternak dari keterkaitan eksplisit (partner_contract_livestock).
// Kontrak tanpa baris keterkaitan tidak muncul di peta.
func LinkedContractStats(ctx context.Context, q db.Querier, farmID string, contractIDs []string) (map[string]keuangan.ContractLivestock, error) {
	out := map[string]keuangan.ContractLivestock{}
	var ids []string
	for _, c := range contractIDs {
		if id.Valid(c) {
			ids = append(ids, c)
		}
	}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := q.Query(ctx, `SELECT cl.contract_id::text, count(*), count(*) FILTER (WHERE l.status = 'active')
		FROM partner_contract_livestock cl JOIN livestock l ON l.id = cl.livestock_id AND l.farm_id = cl.farm_id
		WHERE cl.farm_id = $1 AND cl.contract_id = ANY($2::uuid[]) GROUP BY cl.contract_id`, farmID, ids)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var cid string
		var st keuangan.ContractLivestock
		if err := rows.Scan(&cid, &st.Total, &st.Active); err != nil {
			rows.Close()
			return nil, err
		}
		out[cid] = st
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows, err = q.Query(ctx, `SELECT DISTINCT cl.contract_id::text, p.name
		FROM partner_contract_livestock cl JOIN livestock l ON l.id = cl.livestock_id AND l.farm_id = cl.farm_id
		JOIN pens p ON p.id = l.pen_id
		WHERE cl.farm_id = $1 AND cl.contract_id = ANY($2::uuid[]) AND l.status = 'active' ORDER BY 1, 2`, farmID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var cid, name string
		if err := rows.Scan(&cid, &name); err != nil {
			return nil, err
		}
		st := out[cid]
		st.PenNames = append(st.PenNames, name)
		out[cid] = st
	}
	return out, rows.Err()
}

// ---- pembaca kontrak --------------------------------------------------------------------------------------

type contractRow struct {
	ContractView
	explicit bool
	partner  string
}

func (s *Service) loadContract(ctx context.Context, farmID, partnerID, contractID string, lock bool) (*contractRow, error) {
	if !id.Valid(contractID) {
		return nil, apperr.NotFound()
	}
	suffix := ""
	if lock {
		suffix = " FOR UPDATE"
	}
	var c contractRow
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT id::text, number, status, scheme, share_first, share_second, start_date, end_date, coalesce(note, ''), version,
			explicit_livestock, partner_id::text FROM partner_contracts WHERE id = $1 AND farm_id = $2 AND partner_id = $3`+suffix,
		contractID, farmID, partnerID).Scan(&c.ID, &c.Number, &c.Status, &c.Scheme, &c.ShareFirst, &c.ShareSecond, &c.StartDate, &c.EndDate, &c.Note,
		&c.Version, &c.explicit, &c.partner)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internal(err)
	}
	return &c, nil
}

// withStats mengisi statistik ternak: kontrak eksplisit dari keterkaitan; lainnya dari port keuangan (jendela tanggal).
func (s *Service) withStats(ctx context.Context, farmID string, c *contractRow) error {
	var st keuangan.ContractLivestock
	if c.explicit {
		m, err := LinkedContractStats(ctx, s.d.Q(ctx), farmID, []string{c.ID})
		if err != nil {
			return internal(err)
		}
		st = m[c.ID]
	} else {
		m, err := s.fallback.ContractStats(ctx, farmID, []string{c.ID})
		if err != nil {
			return internal(err)
		}
		st = m[c.ID]
	}
	c.LivestockCount, c.ActiveLivestockCount, c.PenNames = st.Total, st.Active, st.PenNames
	if c.PenNames == nil {
		c.PenNames = []string{}
	}
	return nil
}

func (s *Service) contractView(ctx context.Context, farmID, partnerID, contractID string) (*ContractView, error) {
	c, err := s.loadContract(ctx, farmID, partnerID, contractID, false)
	if err != nil {
		return nil, err
	}
	if err := s.withStats(ctx, farmID, c); err != nil {
		return nil, err
	}
	return &c.ContractView, nil
}

// ---- validasi ----------------------------------------------------------------------------------------------

const msgRatio = "Rasio bagi hasil harus berjumlah 100."

func ratioOK(r ShareRatio) bool {
	return r.First != nil && r.Second != nil && *r.First >= 0 && *r.Second >= 0 && *r.First+*r.Second == 100
}

// dayStr = tanggal kalender (YYYY-MM-DD) dari waktu apa pun. Kolom DATE dibaca pgx sebagai tengah malam UTC sedangkan masukan
// klien di-parse sebagai tengah malam Asia/Jakarta; membandingkan instan keduanya salah 7 jam (batas inklusif jadi tertolak),
// jadi rentang tanggal selalu dibandingkan sebagai tanggal kalender.
func dayStr(t time.Time) string { return t.Format("2006-01-02") }

func parseDate(s string) (time.Time, bool) {
	t, err := httpx.ParseDate(strings.TrimSpace(s))
	return t, err == nil
}

// checkLivestock memvalidasi ternak yang akan masuk kontrak (create/add). exclude = kontrak ini (untuk PATCH).
// Galat per butir memakai field "<field>.<n>".
func (s *Service) checkLivestock(ctx context.Context, farmID, partnerID, contractID string, ids []string, field string, v *Validation) (eartags map[string]string, err error) {
	eartags = map[string]string{}
	seen := map[string]bool{}
	var valid []string
	for i, lid := range ids {
		f := fmt.Sprintf("%s.%d", field, i)
		switch {
		case !id.Valid(lid):
			v.Add(f, apperr.FieldNotFound, "Ternak tidak ditemukan.")
		case seen[lid]:
			v.Add(f, apperr.FieldDuplicate, "Ternak dipilih lebih dari satu kali.")
		default:
			seen[lid] = true
			valid = append(valid, lid)
		}
	}
	if len(valid) == 0 {
		return eartags, nil
	}
	type lrow struct {
		eartag, status, partner, contract string
	}
	found := map[string]lrow{}
	rows, err := s.d.Q(ctx).Query(ctx, `SELECT l.id::text, l.eartag, l.status, coalesce(l.partner_id::text, ''),
			coalesce((SELECT cl.contract_id::text FROM partner_contract_livestock cl WHERE cl.livestock_id = l.id AND cl.contract_active LIMIT 1), '')
		FROM livestock l WHERE l.farm_id = $1 AND l.id = ANY($2::uuid[])`, farmID, valid)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var lid string
		var r lrow
		if err := rows.Scan(&lid, &r.eartag, &r.status, &r.partner, &r.contract); err != nil {
			rows.Close()
			return nil, err
		}
		found[lid] = r
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i, lid := range ids {
		if !seen[lid] || !id.Valid(lid) {
			continue
		}
		f := fmt.Sprintf("%s.%d", field, i)
		r, ok := found[lid]
		switch {
		case !ok:
			v.Add(f, apperr.FieldNotFound, "Ternak tidak ditemukan.")
		case r.status != "active" || r.partner != partnerID:
			v.Add(f, apperr.FieldNotAllowed, fmt.Sprintf("Ternak %s bukan milik mitra ini.", r.eartag))
		case r.contract != "" && r.contract == contractID:
			v.Add(f, apperr.FieldDuplicate, fmt.Sprintf("Ternak %s sudah ada di kontrak ini.", r.eartag))
		case r.contract != "":
			v.Add(f, apperr.FieldDuplicate, fmt.Sprintf("Ternak %s sudah ada di kontrak aktif lain.", r.eartag))
		default:
			eartags[lid] = r.eartag
		}
	}
	return eartags, nil
}

func (s *Service) insertLinks(ctx context.Context, farmID, partnerID, contractID string, lids []string) error {
	if len(lids) == 0 {
		return nil
	}
	_, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO partner_contract_livestock (contract_id, livestock_id, farm_id, partner_id)
		SELECT $1, x, $2, $3 FROM unnest($4::uuid[]) AS x`, contractID, farmID, partnerID, lids)
	if err != nil {
		if db.IsUnique(err, "partner_contract_livestock_active_key") {
			return apperr.Duplicate("Ternak sudah ada di kontrak aktif lain.")
		}
		return internal(err)
	}
	return nil
}

// ---- Kontrak ----------------------------------------------------------------------------------------------

// CreateContract — POST /v1/partners/{id}/contracts.
func (s *Service) CreateContract(ctx context.Context, p *auth.Principal, partnerID string, b ContractBody) (*ContractView, error) {
	pScheme, _, _, err := s.lockPartner(ctx, p.FarmID, partnerID)
	if err != nil {
		return nil, err
	}
	v := &Validation{}
	if b.Scheme.Present() && b.Scheme.Val != pScheme {
		v.Add("scheme", apperr.FieldNotAllowed, "Skema kontrak harus sama dengan skema mitra.")
	}
	if b.Scheme.Set && b.Scheme.Null {
		v.Add("scheme", apperr.FieldNotAllowed, "Skema kontrak harus sama dengan skema mitra.")
	}
	var first, second *int
	switch pScheme {
	case SchemeProfitSharing:
		if !b.ShareRatio.Present() || !ratioOK(b.ShareRatio.Val) {
			v.Add("share_ratio", apperr.FieldInvalid, msgRatio)
		} else {
			first, second = b.ShareRatio.Val.First, b.ShareRatio.Val.Second
		}
	default:
		if b.ShareRatio.Present() {
			v.Add("share_ratio", apperr.FieldNotAllowed, "Skema titip ternak tidak memakai rasio.")
		}
	}
	var start, end time.Time
	okStart, okEnd := false, false
	if !b.StartDate.Present() || strings.TrimSpace(b.StartDate.Val) == "" {
		v.Add("start_date", apperr.FieldRequired, "Tanggal mulai wajib diisi.")
	} else if start, okStart = parseDate(b.StartDate.Val); !okStart {
		v.Add("start_date", apperr.FieldInvalid, "Tanggal mulai tidak valid.")
	}
	if !b.EndDate.Present() || strings.TrimSpace(b.EndDate.Val) == "" {
		v.Add("end_date", apperr.FieldRequired, "Tanggal akhir wajib diisi.")
	} else if end, okEnd = parseDate(b.EndDate.Val); !okEnd {
		v.Add("end_date", apperr.FieldInvalid, "Tanggal akhir tidak valid.")
	}
	if okStart && okEnd && end.Before(start) {
		v.Add("end_date", apperr.FieldInvalid, "Tanggal akhir tidak boleh sebelum tanggal mulai.")
	}
	note := ""
	if b.Note.Present() {
		note = strings.TrimSpace(b.Note.Val)
		if runes(note) > 500 {
			v.Add("note", apperr.FieldTooLong, "Catatan terlalu panjang.")
		}
	}
	if len(b.LivestockIDs) > maxLivestockIDs {
		v.Add("livestock_ids", apperr.FieldTooLarge, "Maksimal 500 ternak per kontrak.")
	}
	var eartags map[string]string
	if len(b.LivestockIDs) <= maxLivestockIDs {
		if eartags, err = s.checkLivestock(ctx, p.FarmID, partnerID, "", b.LivestockIDs, "livestock_ids", v); err != nil {
			return nil, internal(err)
		}
	}
	if v.Failed() {
		return nil, v.Err()
	}

	year := s.today().Year()
	n, err := s.nextDoc(ctx, p.FarmID, "KTR", year, 0, "partner_contracts", "number", fmt.Sprintf("KTR-%d-%%", year))
	if err != nil {
		return nil, internal(err)
	}
	cid := id.New()
	number := fmt.Sprintf("KTR-%d-%04d", year, n)
	if _, err := s.d.Q(ctx).Exec(ctx, `INSERT INTO partner_contracts (id, farm_id, partner_id, number, scheme, share_first, share_second, start_date, end_date, note, explicit_livestock)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, true)`, cid, p.FarmID, partnerID, number, pScheme, first, second, start, end, nilIfEmpty(note)); err != nil {
		return nil, internal(err)
	}
	lids := make([]string, 0, len(eartags))
	for _, lid := range b.LivestockIDs {
		if _, ok := eartags[lid]; ok {
			lids = append(lids, lid)
		}
	}
	if err := s.insertLinks(ctx, p.FarmID, partnerID, cid, lids); err != nil {
		return nil, err
	}
	if err := s.refreshPartnerStatus(ctx, p.FarmID, partnerID); err != nil {
		return nil, err
	}
	if err := s.audit(ctx, "partner_contract.create", "partner_contract", cid, map[string]any{"number": map[string]any{"old": nil, "new": number}, "livestock_count": len(lids)}); err != nil {
		return nil, err
	}
	return s.contractView(ctx, p.FarmID, partnerID, cid)
}

// UpdateContract — PATCH /v1/partners/{id}/contracts/{contract_id}.
func (s *Service) UpdateContract(ctx context.Context, p *auth.Principal, partnerID, contractID string, b ContractPatch) (*ContractView, error) {
	v := &Validation{}
	requireVersion(v, b.Version)
	var newEnd time.Time
	if b.EndDate.Set {
		if b.EndDate.Null || strings.TrimSpace(b.EndDate.Val) == "" {
			v.Add("end_date", apperr.FieldRequired, "Tanggal akhir wajib diisi.")
		} else if t, ok := parseDate(b.EndDate.Val); !ok {
			v.Add("end_date", apperr.FieldInvalid, "Tanggal akhir tidak valid.")
		} else {
			newEnd = t
		}
	}
	if b.Note.Present() && runes(strings.TrimSpace(b.Note.Val)) > 500 {
		v.Add("note", apperr.FieldTooLong, "Catatan terlalu panjang.")
	}
	if b.ShareRatio.Set && (b.ShareRatio.Null || !ratioOK(b.ShareRatio.Val)) {
		v.Add("share_ratio", apperr.FieldInvalid, msgRatio)
	}
	if len(b.AddLivestock) > maxLivestockIDs {
		v.Add("add_livestock_ids", apperr.FieldTooLarge, "Maksimal 500 ternak per kontrak.")
	}
	if len(b.DelLivestock) > maxLivestockIDs {
		v.Add("remove_livestock_ids", apperr.FieldTooLarge, "Maksimal 500 ternak per permintaan.")
	}
	if v.Failed() {
		return nil, v.Err()
	}

	if _, _, _, err := s.lockPartner(ctx, p.FarmID, partnerID); err != nil {
		return nil, err
	}
	c, err := s.loadContract(ctx, p.FarmID, partnerID, contractID, true)
	if err != nil {
		return nil, err
	}
	if *b.Version != c.Version {
		return nil, apperr.StaleVersion()
	}
	if c.Status != ContractActive {
		return nil, apperr.StateConflict("Kontrak sudah selesai.")
	}

	sets := []string{}
	args := []any{contractID, p.FarmID, c.Version}
	add := func(col string, val any) {
		args = append(args, val)
		sets = append(sets, fmt.Sprintf("%s = $%d", col, len(args)))
	}
	changed := []string{}
	if b.EndDate.Set {
		if dayStr(newEnd) < dayStr(c.StartDate) {
			v.Add("end_date", apperr.FieldInvalid, "Tanggal akhir tidak boleh sebelum tanggal mulai.")
		} else if dayStr(newEnd) != dayStr(c.EndDate) {
			add("end_date", newEnd)
			changed = append(changed, "end_date")
		}
	}
	if b.Note.Set {
		add("note", nilIfEmpty(strings.TrimSpace(b.Note.Val)))
		changed = append(changed, "note")
	}
	if b.ShareRatio.Present() {
		if c.Scheme != SchemeProfitSharing {
			v.Add("share_ratio", apperr.FieldNotAllowed, "Skema titip ternak tidak memakai rasio.")
		} else if c.ShareFirst == nil || *c.ShareFirst != *b.ShareRatio.Val.First || *c.ShareSecond != *b.ShareRatio.Val.Second {
			var has bool
			if err := s.d.Q(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM partner_settlements WHERE contract_id = $1 AND status <> 'cancelled')`, contractID).Scan(&has); err != nil {
				return nil, internal(err)
			}
			if has {
				return nil, apperr.StateConflict("Rasio tidak dapat diubah: sudah ada settlement.")
			}
			add("share_first", *b.ShareRatio.Val.First)
			add("share_second", *b.ShareRatio.Val.Second)
			changed = append(changed, "share_ratio")
		}
	}

	// Ternak: tambah / lepas.
	overlap := map[string]bool{}
	for _, a := range b.AddLivestock {
		overlap[a] = true
	}
	for i, d := range b.DelLivestock {
		if overlap[d] {
			v.Add(fmt.Sprintf("remove_livestock_ids.%d", i), apperr.FieldNotAllowed, "Ternak tidak boleh ditambah dan dilepas sekaligus.")
		}
	}
	var addIDs, delIDs []string
	if len(b.AddLivestock) > 0 && len(b.AddLivestock) <= maxLivestockIDs {
		eartags, err := s.checkLivestock(ctx, p.FarmID, partnerID, contractID, b.AddLivestock, "add_livestock_ids", v)
		if err != nil {
			return nil, internal(err)
		}
		for _, lid := range b.AddLivestock {
			if _, ok := eartags[lid]; ok {
				addIDs = append(addIDs, lid)
			}
		}
	}
	if len(b.DelLivestock) > 0 && len(b.DelLivestock) <= maxLivestockIDs {
		delIDs, err = s.checkRemovals(ctx, p.FarmID, contractID, b.DelLivestock, v)
		if err != nil {
			return nil, internal(err)
		}
	}
	if v.Failed() {
		return nil, v.Err()
	}
	if len(addIDs) > 0 || len(delIDs) > 0 {
		if !c.explicit {
			add("explicit_livestock", true)
		}
		if len(delIDs) > 0 {
			if _, err := s.d.Q(ctx).Exec(ctx, `DELETE FROM partner_contract_livestock WHERE contract_id = $1 AND livestock_id = ANY($2::uuid[])`, contractID, delIDs); err != nil {
				return nil, internal(err)
			}
		}
		if err := s.insertLinks(ctx, p.FarmID, partnerID, contractID, addIDs); err != nil {
			return nil, err
		}
		changed = append(changed, "livestock")
	}
	if len(sets) > 0 || len(changed) > 0 {
		sets = append(sets, "version = version + 1", "updated_at = now()")
		tag, err := s.d.Q(ctx).Exec(ctx, `UPDATE partner_contracts SET `+strings.Join(sets, ", ")+` WHERE id = $1 AND farm_id = $2 AND version = $3`, args...)
		if err != nil {
			return nil, internal(err)
		}
		if tag.RowsAffected() == 0 {
			return nil, apperr.StaleVersion()
		}
		if err := s.audit(ctx, "partner_contract.update", "partner_contract", contractID,
			map[string]any{"fields": changed, "added_livestock": addIDs, "removed_livestock": delIDs}); err != nil {
			return nil, err
		}
	}
	return s.contractView(ctx, p.FarmID, partnerID, contractID)
}

// checkRemovals memastikan ternak yang dilepas ada di kontrak dan belum masuk settlement approved/paid.
func (s *Service) checkRemovals(ctx context.Context, farmID, contractID string, ids []string, v *Validation) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	var valid []string
	for i, lid := range ids {
		f := fmt.Sprintf("remove_livestock_ids.%d", i)
		switch {
		case !id.Valid(lid):
			v.Add(f, apperr.FieldNotFound, "Ternak tidak ditemukan.")
		case seen[lid]:
			v.Add(f, apperr.FieldDuplicate, "Ternak dipilih lebih dari satu kali.")
		default:
			seen[lid] = true
			valid = append(valid, lid)
		}
	}
	if len(valid) == 0 {
		return nil, nil
	}
	type info struct {
		eartag    string
		inContr   bool
		inSettled bool
	}
	got := map[string]*info{}
	rows, err := s.d.Q(ctx).Query(ctx, `SELECT l.id::text, l.eartag,
			EXISTS (SELECT 1 FROM partner_contract_livestock cl WHERE cl.contract_id = $2 AND cl.livestock_id = l.id),
			EXISTS (SELECT 1 FROM partner_settlement_livestock sl JOIN partner_settlements st ON st.id = sl.settlement_id
				WHERE sl.livestock_id = l.id AND st.contract_id = $2 AND st.status IN ('approved', 'paid'))
		FROM livestock l WHERE l.farm_id = $1 AND l.id = ANY($3::uuid[])`, farmID, contractID, valid)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var lid string
		var in info
		if err := rows.Scan(&lid, &in.eartag, &in.inContr, &in.inSettled); err != nil {
			rows.Close()
			return nil, err
		}
		got[lid] = &in
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i, lid := range ids {
		if !seen[lid] || !id.Valid(lid) {
			continue
		}
		f := fmt.Sprintf("remove_livestock_ids.%d", i)
		in := got[lid]
		switch {
		case in == nil:
			v.Add(f, apperr.FieldNotFound, "Ternak tidak ditemukan.")
		case !in.inContr:
			v.Add(f, apperr.FieldNotFound, fmt.Sprintf("Ternak %s tidak ada di kontrak ini.", in.eartag))
		case in.inSettled:
			v.Add(f, apperr.FieldNotAllowed, fmt.Sprintf("Ternak %s sudah masuk settlement.", in.eartag))
		default:
			out = append(out, lid)
		}
	}
	return out, nil
}

// CompleteContract — POST /v1/partners/{id}/contracts/{contract_id}/complete.
func (s *Service) CompleteContract(ctx context.Context, p *auth.Principal, partnerID, contractID string, b CompleteBody) (*ContractView, error) {
	v := &Validation{}
	requireVersion(v, b.Version)
	if b.Note.Present() && runes(strings.TrimSpace(b.Note.Val)) > 500 {
		v.Add("note", apperr.FieldTooLong, "Catatan terlalu panjang.")
	}
	if v.Failed() {
		return nil, v.Err()
	}
	if _, _, _, err := s.lockPartner(ctx, p.FarmID, partnerID); err != nil {
		return nil, err
	}
	c, err := s.loadContract(ctx, p.FarmID, partnerID, contractID, true)
	if err != nil {
		return nil, err
	}
	if *b.Version != c.Version {
		return nil, apperr.StaleVersion()
	}
	if c.Status != ContractActive {
		return nil, apperr.StateConflict("Kontrak sudah selesai.")
	}
	var running bool
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM partner_settlements WHERE contract_id = $1 AND status IN ('draft', 'approved'))`, contractID).Scan(&running); err != nil {
		return nil, internal(err)
	}
	if running {
		return nil, apperr.StateConflict("Selesaikan atau batalkan settlement yang berjalan lebih dulu.")
	}
	note := c.Note
	if b.Note.Set {
		note = strings.TrimSpace(b.Note.Val)
	}
	tag, err := s.d.Q(ctx).Exec(ctx, `UPDATE partner_contracts SET status = 'completed', completed_at = now(), note = $4, version = version + 1, updated_at = now()
		WHERE id = $1 AND farm_id = $2 AND version = $3`, contractID, p.FarmID, c.Version, nilIfEmpty(note))
	if err != nil {
		return nil, internal(err)
	}
	if tag.RowsAffected() == 0 {
		return nil, apperr.StaleVersion()
	}
	if _, err := s.d.Q(ctx).Exec(ctx, `UPDATE partner_contract_livestock SET contract_active = false WHERE contract_id = $1`, contractID); err != nil {
		return nil, internal(err)
	}
	if err := s.refreshPartnerStatus(ctx, p.FarmID, partnerID); err != nil {
		return nil, err
	}
	if err := s.audit(ctx, "partner_contract.complete", "partner_contract", contractID, map[string]any{"status": map[string]any{"old": ContractActive, "new": ContractCompleted}}); err != nil {
		return nil, err
	}
	return s.contractView(ctx, p.FarmID, partnerID, contractID)
}
