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

// QuarantineItem adalah ternak yang memulai/mengakhiri karantina karena mutasi.
type QuarantineItem struct {
	LivestockID, Eartag string
	Days                *int // hanya efek "ended"
}

// TransferItemView adalah satu ternak dalam mutasi.
type TransferItemView struct {
	LivestockID, Eartag string
	CurrentBlock        *BlockRef // lokasi SAAT INI
	WeightG             *int64
	HealthStatus        string
	Result              string
}

// TransferView adalah mutasi (butir daftar maupun detail).
type TransferView struct {
	ID, Number, Type, Status string
	Date                     time.Time
	SourcePen                PenRef
	SourceBlock              *BlockRef
	DestPen                  PenRef
	DestBlock                *BlockRef
	LivestockCount           int
	Reason                   string
	QuarantineReason         string
	ReasonNote, Notes        string
	PIC                      UserRef
	QuarantineEffect         string
	QuarantineCount          int
	CreatedBy                UserRef
	CreatedAt                time.Time
	QuarantineItems          []QuarantineItem
	Items                    []TransferItemView
	ReceivedAt               *time.Time // penerimaan (mutasi lama berstatus sent → received); diisi GetTransfer
}

// TransferSummary adalah ringkasan bulan berjalan (tidak ikut saringan).
type TransferSummary struct {
	TransferCount       int
	CountByType         map[string]int
	LivestockMovedCount int
}

const selectTransfer = `
	SELECT t.id, t.number, t.type, t.status, t.date,
	       sp.id, sp.name, sp.code, sb.id, sb.name, sb.code,
	       dp.id, dp.name, dp.code, dbl.id, dbl.name, dbl.code,
	       t.livestock_count, t.reason, coalesce(t.quarantine_reason, ''), coalesce(t.reason_note, ''), coalesce(t.notes, ''),
	       pu.id, pu.display_name, t.quarantine_effect, t.quarantine_count, cu.id, cu.display_name, t.created_at
	FROM transfers t
	JOIN pens sp ON sp.id = t.source_pen_id LEFT JOIN blocks sb ON sb.id = t.source_block_id
	JOIN pens dp ON dp.id = t.dest_pen_id LEFT JOIN blocks dbl ON dbl.id = t.dest_block_id
	JOIN users pu ON pu.id = t.pic_id JOIN users cu ON cu.id = t.created_by`

type scanner interface{ Scan(...any) error }

func scanTransfer(r scanner) (*TransferView, error) {
	var (
		t              TransferView
		sbID, sbN, sbC *string
		dbID, dbN, dbC *string
	)
	if err := r.Scan(&t.ID, &t.Number, &t.Type, &t.Status, &t.Date,
		&t.SourcePen.ID, &t.SourcePen.Name, &t.SourcePen.Code, &sbID, &sbN, &sbC,
		&t.DestPen.ID, &t.DestPen.Name, &t.DestPen.Code, &dbID, &dbN, &dbC,
		&t.LivestockCount, &t.Reason, &t.QuarantineReason, &t.ReasonNote, &t.Notes,
		&t.PIC.ID, &t.PIC.Name, &t.QuarantineEffect, &t.QuarantineCount, &t.CreatedBy.ID, &t.CreatedBy.Name, &t.CreatedAt); err != nil {
		return nil, err
	}
	if sbID != nil {
		t.SourceBlock = &BlockRef{ID: *sbID, Name: *sbN, Code: *sbC}
	}
	if dbID != nil {
		t.DestBlock = &BlockRef{ID: *dbID, Name: *dbN, Code: *dbC}
	}
	return &t, nil
}

// ListTransfers — GET /v1/transfers (AFMS-204). Ringkasan = bulan berjalan, tidak ikut saringan.
func (s *Service) ListTransfers(ctx context.Context, p *auth.Principal, lp ListParams) ([]TransferView, TransferSummary, httpPage, error) {
	sum := TransferSummary{CountByType: map[string]int{TypePen: 0, TypeBlock: 0, TypeAnimal: 0}}
	for _, t := range lp.Type {
		if !transferTypes[t] {
			return nil, sum, httpPage{}, apperr.BadRequest("Parameter type tidak dikenal.")
		}
	}
	for _, st := range lp.Status {
		if st != StatusRecorded && st != StatusSent && st != "received" && st != "completed" {
			return nil, sum, httpPage{}, apperr.BadRequest("Parameter status tidak dikenal.")
		}
	}
	var order string
	switch lp.Sort {
	case "", "-date":
		order = "t.date DESC, t.created_at DESC, t.id DESC"
	case "date":
		order = "t.date ASC, t.created_at ASC, t.id ASC"
	default:
		return nil, sum, httpPage{}, apperr.BadRequest("Parameter sort tidak dikenal.")
	}
	var out []TransferView
	var moreOut bool
	var totalOut int
	err := s.d.InReadTx(ctx, func(ctx context.Context) error {
		q := s.q(ctx)
		b := &qb{}
		b.add("t.farm_id = ?", p.FarmID)
		b.dateRange("t.date", lp.From, lp.To)
		if len(lp.Type) > 0 {
			b.add("t.type = ANY(?)", lp.Type)
		}
		if len(lp.Status) > 0 {
			b.add("t.status = ANY(?)", lp.Status)
		}
		if lp.PenID != "" {
			ph := b.ref(lp.PenID)
			b.raw("(t.source_pen_id = " + ph + " OR t.dest_pen_id = " + ph + ")")
		}
		if lp.BlockID != "" {
			bh := b.ref(lp.BlockID)
			b.raw("(t.source_block_id = " + bh + " OR t.dest_block_id = " + bh + ")")
		}
		var total int
		if err := q.QueryRow(ctx, `SELECT count(*) FROM transfers t WHERE `+b.where(), b.args...).Scan(&total); err != nil {
			return internal(err)
		}
		args := append(append([]any{}, b.args...), lp.Limit+1, lp.Offset)
		rows, err := q.Query(ctx, selectTransfer+` WHERE `+b.where()+` ORDER BY `+order+
			fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(b.args)+1, len(b.args)+2), args...)
		if err != nil {
			return internal(err)
		}
		defer rows.Close()
		for rows.Next() {
			t, err := scanTransfer(rows)
			if err != nil {
				return internal(err)
			}
			out = append(out, *t)
		}
		if err := rows.Err(); err != nil {
			return internal(err)
		}
		hasMore := len(out) > lp.Limit
		if hasMore {
			out = out[:lp.Limit]
		}
		moreOut, totalOut = hasMore, total

		// Ringkasan bulan berjalan.
		today := s.today()
		first := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location())
		srows, err := q.Query(ctx, `SELECT type, count(*), coalesce(sum(livestock_count), 0) FROM transfers
			WHERE farm_id = $1 AND date >= $2 AND date <= $3 GROUP BY type`, p.FarmID, first, first.AddDate(0, 1, -1))
		if err != nil {
			return internal(err)
		}
		defer srows.Close()
		for srows.Next() {
			var typ string
			var n, moved int
			if err := srows.Scan(&typ, &n, &moved); err != nil {
				return internal(err)
			}
			sum.CountByType[typ] = n
			sum.TransferCount += n
			sum.LivestockMovedCount += moved
		}
		return internal0(srows.Err())
	})
	if err != nil {
		return nil, sum, httpPage{}, err
	}
	return out, sum, pageInfo(totalOut, lp.Offset, lp.Limit, moreOut), nil
}

// GetTransfer — GET /v1/transfers/{id} (AFMS-206).
func (s *Service) GetTransfer(ctx context.Context, p *auth.Principal, transferID string) (*TransferView, error) {
	if !validID(transferID) {
		return nil, apperr.NotFound()
	}
	t, err := scanTransfer(s.q(ctx).QueryRow(ctx, selectTransfer+` WHERE t.farm_id = $1 AND t.id = $2`, p.FarmID, transferID))
	if err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internal(err)
	}
	if err := s.q(ctx).QueryRow(ctx, `SELECT received_at FROM transfers WHERE id = $1`, transferID).Scan(&t.ReceivedAt); err != nil {
		return nil, internal(err)
	}
	rows, err := s.q(ctx).Query(ctx, `SELECT livestock_id, eartag, weight_g, health_status, result, quarantine_changed, quarantine_days
		FROM transfer_items WHERE transfer_id = $1 ORDER BY eartag`, transferID)
	if err != nil {
		return nil, internal(err)
	}
	var ids []string
	for rows.Next() {
		var it TransferItemView
		var changed bool
		var days *int
		if err := rows.Scan(&it.LivestockID, &it.Eartag, &it.WeightG, &it.HealthStatus, &it.Result, &changed, &days); err != nil {
			rows.Close()
			return nil, internal(err)
		}
		t.Items = append(t.Items, it)
		ids = append(ids, it.LivestockID)
		if changed {
			qi := QuarantineItem{LivestockID: it.LivestockID, Eartag: it.Eartag}
			if t.QuarantineEffect == EffectEnded {
				qi.Days = days
			}
			t.QuarantineItems = append(t.QuarantineItems, qi)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, internal(err)
	}
	// Lokasi ternak saat ini (bukan saat mutasi).
	animals, err := s.ls.Locate(ctx, p.FarmID, ids, false)
	if err != nil {
		return nil, internal(err)
	}
	cur := map[string]string{}
	var bids []string
	for _, a := range animals {
		cur[a.ID] = a.BlockID
		bids = append(bids, a.BlockID)
	}
	bm, err := s.blockRefs(ctx, p.FarmID, bids...)
	if err != nil {
		return nil, err
	}
	for i := range t.Items {
		if b, ok := bm[cur[t.Items[i].LivestockID]]; ok {
			bb := b
			t.Items[i].CurrentBlock = &bb
		}
	}
	return t, nil
}

// CandidateView adalah ternak yang boleh dipilih untuk mutasi.
type CandidateView struct {
	Animal
	Pen   *PenRef
	Block *BlockRef
}

// CandidateParams adalah query GET /v1/transfers/candidates.
type CandidateParams struct {
	Type, SourcePenID, SourceBlockID, Scope, Q string
	Limit                                      int
	AfterEartag                                string
}

// ListCandidates — GET /v1/transfers/candidates (AFMS-205 langkah 2). Mengembalikan item, total,
// source_population, quarantined_count, dan eartag terakhir bila ada halaman berikutnya ("" = tidak ada).
func (s *Service) ListCandidates(ctx context.Context, p *auth.Principal, cp CandidateParams) (items []CandidateView, total, srcPop, quarantined int, nextAfter string, err error) {
	var v apperr.Validation
	if !transferTypes[cp.Type] {
		v.Add("type", apperr.FieldRequired, "Jenis mutasi wajib dipilih.")
	}
	if cp.Type != TypeAnimal && cp.Type != "" && cp.SourcePenID == "" {
		v.Add("source_pen_id", apperr.FieldRequired, "Kandang asal wajib dipilih.")
	}
	if cp.Type == TypeBlock && cp.SourceBlockID == "" {
		v.Add("source_block_id", apperr.FieldRequired, "Blok asal wajib dipilih.")
	}
	if cp.Scope != "" && cp.Scope != "quarantined" && cp.Scope != "all" {
		v.Add("scope", apperr.FieldInvalid, "Parameter scope tidak dikenal.")
	}
	if e := v.Err(); e != nil {
		return nil, 0, 0, 0, "", e
	}
	cq := CandidateQuery{Q: cp.Q, Limit: cp.Limit + 1, AfterEartag: cp.AfterEartag}
	switch cp.Type {
	case TypePen, TypeBlock:
		pen, e := s.penRef(ctx, p.FarmID, cp.SourcePenID)
		if e != nil {
			return nil, 0, 0, 0, "", e
		}
		if pen == nil {
			return nil, 0, 0, 0, "", refNotFound("", "source_pen_id", "Kandang tidak ditemukan.")
		}
		cq.PenID = pen.ID
		if cp.Type == TypeBlock {
			blk, e := s.blockByID(ctx, p.FarmID, cp.SourceBlockID, false)
			if e != nil {
				return nil, 0, 0, 0, "", e
			}
			if blk == nil || blk.Pen.ID != pen.ID {
				return nil, 0, 0, 0, "", refNotFound("", "source_block_id", "Blok tidak ditemukan.")
			}
			cq.BlockID = blk.ID
		}
	default:
		cq.OnlyQuarantined = cp.Scope != "all"
	}
	excl, e := s.inTransitIDs(ctx, p.FarmID)
	if e != nil {
		return nil, 0, 0, 0, "", e
	}
	cq.ExcludeIDs = excl
	page, e := s.ls.Candidates(ctx, p.FarmID, cq)
	if e != nil {
		return nil, 0, 0, 0, "", internal(e)
	}
	list := page.Items
	if len(list) > cp.Limit {
		list = list[:cp.Limit]
		nextAfter = list[len(list)-1].Eartag
	}
	var pids, bids []string
	for _, a := range list {
		pids, bids = append(pids, a.PenID), append(bids, a.BlockID)
	}
	pm, e := s.penRefs(ctx, p.FarmID, pids...)
	if e != nil {
		return nil, 0, 0, 0, "", e
	}
	bm, e := s.blockRefs(ctx, p.FarmID, bids...)
	if e != nil {
		return nil, 0, 0, 0, "", e
	}
	for _, a := range list {
		cv := CandidateView{Animal: a}
		if r, ok := pm[a.PenID]; ok {
			rr := r
			cv.Pen = &rr
		}
		if r, ok := bm[a.BlockID]; ok {
			rr := r
			cv.Block = &rr
		}
		items = append(items, cv)
	}
	return items, page.Total, page.SourcePopulation, page.QuarantinedCount, nextAfter, nil
}

// inTransitIDs = ternak pada mutasi lama berstatus Dikirim yang masih dalam perjalanan.
func (s *Service) inTransitIDs(ctx context.Context, farmID string) ([]string, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT i.livestock_id FROM transfer_items i JOIN transfers t ON t.id = i.transfer_id
		WHERE t.farm_id = $1 AND t.status = 'sent' AND i.result = 'in_transit'`, farmID)
	if err != nil {
		return nil, internal(err)
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var x string
		if err := rows.Scan(&x); err != nil {
			return nil, internal(err)
		}
		ids = append(ids, x)
	}
	return ids, internal0(rows.Err())
}

// TransferInput adalah isian Simpan Mutasi (string kosong = tidak dikirim).
type TransferInput struct {
	Type, Date                                  string
	SourcePenID, SourceBlockID                  string
	LivestockIDs                                []string
	DestPenID, DestBlockID                      string
	Reason, QuarantineReason, ReasonNote, Notes string
}

const maxTransferAnimals = 200

// CreateTransfer — POST /v1/transfers (AFMS-205). Dijalankan dalam transaksi permintaan; mutasi langsung
// selesai (recorded, semua butir moved).
func (s *Service) CreateTransfer(ctx context.Context, p *auth.Principal, in TransferInput) (*TransferView, error) {
	farm := p.FarmID
	var v apperr.Validation
	notes := strings.TrimSpace(in.Notes)
	note := strings.TrimSpace(in.ReasonNote)
	if !transferTypes[in.Type] {
		v.Add("type", apperr.FieldRequired, "Jenis mutasi wajib dipilih.")
	}
	date, derr := parseDate(in.Date)
	switch {
	case in.Date == "" || derr != nil:
		v.Add("date", apperr.FieldRequired, "Tanggal mutasi wajib diisi.")
	case date.After(s.today()):
		v.Add("date", apperr.FieldInvalid, "Tanggal mutasi tidak boleh melewati hari ini.")
	}
	if in.Type == TypePen || in.Type == TypeBlock {
		if in.SourcePenID == "" {
			v.Add("source_pen_id", apperr.FieldRequired, "Kandang asal wajib dipilih.")
		}
	}
	if in.Type == TypeBlock && in.SourceBlockID == "" {
		v.Add("source_block_id", apperr.FieldRequired, "Blok asal wajib dipilih.")
	}
	switch {
	case len(in.LivestockIDs) == 0:
		v.Add("livestock_ids", apperr.FieldRequired, "Pilih minimal satu ternak.")
	case len(in.LivestockIDs) > maxTransferAnimals:
		v.Add("livestock_ids", apperr.FieldTooLarge, "Pilih paling banyak 200 ternak sekali mutasi.")
	default:
		seen := map[string]bool{}
		for i, x := range in.LivestockIDs {
			if seen[x] {
				v.Add(fmt.Sprintf("livestock_ids.%d", i), apperr.FieldDuplicate, "Ternak dipilih lebih dari sekali.")
			}
			seen[x] = true
		}
	}
	if in.DestPenID == "" {
		v.Add("dest_pen_id", apperr.FieldRequired, "Kandang tujuan wajib dipilih.")
	} else {
		switch in.Type {
		case TypePen:
			if in.DestPenID == in.SourcePenID {
				v.Add("dest_pen_id", apperr.FieldInvalid, "Mutasi Kandang harus ke kandang lain.")
			}
		case TypeBlock:
			if in.DestPenID != in.SourcePenID {
				v.Add("dest_pen_id", apperr.FieldInvalid, "Mutasi Blok harus di kandang yang sama.")
			}
		}
	}
	if in.DestBlockID == "" {
		v.Add("dest_block_id", apperr.FieldRequired, "Blok tujuan wajib dipilih.")
	} else if in.Type == TypeBlock && in.DestBlockID == in.SourceBlockID {
		v.Add("dest_block_id", apperr.FieldInvalid, "Blok tujuan sama dengan blok asal.")
	}
	if !reasons[in.Reason] {
		v.Add("reason", apperr.FieldRequired, "Alasan mutasi wajib dipilih.")
	}
	if in.Reason == ReasonQuarantine {
		if in.QuarantineReason != QuarantineSick && in.QuarantineReason != QuarantineBirth {
			v.Add("quarantine_reason", apperr.FieldRequired, "Alasan karantina wajib dipilih.")
		}
	} else if in.QuarantineReason != "" {
		v.Add("quarantine_reason", apperr.FieldNotAllowed, "Alasan karantina hanya untuk alasan Karantina.")
	}
	if in.Reason == ReasonOther {
		switch {
		case note == "":
			v.Add("reason_note", apperr.FieldRequired, "Keterangan alasan wajib diisi.")
		case utf8.RuneCountInString(note) > 120:
			v.Add("reason_note", apperr.FieldTooLong, "Keterangan alasan maksimal 120 karakter.")
		}
	} else {
		note = ""
	}
	if utf8.RuneCountInString(notes) > 500 {
		v.Add("notes", apperr.FieldTooLong, "Catatan maksimal 500 karakter.")
	}
	if err := v.Err(); err != nil {
		return nil, err
	}

	// --- rujukan ---
	destPen, err := s.penRef(ctx, farm, in.DestPenID)
	if err != nil {
		return nil, err
	}
	if destPen == nil {
		return nil, refNotFound("Mutasi tidak dapat diproses.", "dest_pen_id", "Kandang tidak ditemukan.")
	}
	dest, err := s.blockByID(ctx, farm, in.DestBlockID, true) // dikunci: serialisasi cek kapasitas
	if err != nil {
		return nil, err
	}
	if dest == nil || dest.Pen.ID != destPen.ID {
		return nil, refNotFound("Mutasi tidak dapat diproses.", "dest_block_id", "Blok tidak ditemukan.")
	}
	var srcPen *PenRef
	var srcBlock *blockRow
	if in.Type != TypeAnimal {
		if srcPen, err = s.penRef(ctx, farm, in.SourcePenID); err != nil {
			return nil, err
		}
		if srcPen == nil {
			return nil, refNotFound("Mutasi tidak dapat diproses.", "source_pen_id", "Kandang tidak ditemukan.")
		}
		if in.Type == TypeBlock {
			if srcBlock, err = s.blockByID(ctx, farm, in.SourceBlockID, false); err != nil {
				return nil, err
			}
			if srcBlock == nil || srcBlock.Pen.ID != srcPen.ID {
				return nil, refNotFound("Mutasi tidak dapat diproses.", "source_block_id", "Blok tidak ditemukan.")
			}
		}
	}

	// --- ternak (dikunci) ---
	validIDs := make([]string, 0, len(in.LivestockIDs))
	for _, x := range in.LivestockIDs {
		if validID(x) {
			validIDs = append(validIDs, x)
		}
	}
	found, err := s.ls.Locate(ctx, farm, validIDs, true)
	if err != nil {
		return nil, internal(err)
	}
	byID := map[string]Animal{}
	for _, a := range found {
		byID[a.ID] = a
	}
	animals := make([]Animal, 0, len(in.LivestockIDs))
	for i, x := range in.LivestockIDs {
		a, ok := byID[x]
		if !ok {
			return nil, refNotFound("Mutasi tidak dapat diproses.", fmt.Sprintf("livestock_ids.%d", i), "Ternak tidak ditemukan.")
		}
		animals = append(animals, a)
	}
	conflict := apperr.StateConflict("Sebagian ternak sudah berpindah atau tidak aktif. Muat ulang daftar ternak.")
	transit, err := s.inTransitIDs(ctx, farm)
	if err != nil {
		return nil, err
	}
	inTransit := map[string]bool{}
	for _, x := range transit {
		inTransit[x] = true
	}
	for _, a := range animals {
		if !a.Active || inTransit[a.ID] {
			return nil, conflict
		}
		switch in.Type {
		case TypePen:
			if a.PenID != srcPen.ID {
				return nil, conflict
			}
		case TypeBlock:
			if a.PenID != srcPen.ID || a.BlockID != srcBlock.ID {
				return nil, conflict
			}
		}
	}
	// Asal mutasi hewan diturunkan dari lokasi ternak.
	var srcBlockRef *BlockRef
	if in.Type == TypeAnimal {
		first := animals[0]
		for _, a := range animals {
			if a.PenID == "" || a.PenID != first.PenID {
				return nil, fieldErr(apperr.CodeValidationFailed, "Ada isian yang belum benar.", "livestock_ids", apperr.FieldInvalid,
					"Ternak yang dipilih harus berada di kandang asal yang sama.")
			}
		}
		if srcPen, err = s.penRef(ctx, farm, first.PenID); err != nil {
			return nil, err
		}
		if srcPen == nil {
			return nil, conflict
		}
		same := first.BlockID != ""
		for _, a := range animals {
			if a.BlockID != first.BlockID {
				same = false
			}
		}
		if same {
			if srcBlock, err = s.blockByID(ctx, farm, first.BlockID, false); err != nil {
				return nil, err
			}
		}
	}
	if srcBlock != nil {
		srcBlockRef = &BlockRef{ID: srcBlock.ID, Name: srcBlock.Name, Code: srcBlock.Code}
	}

	// --- aturan karantina & blok tujuan ---
	var bv apperr.Validation
	if dest.IsQuarantine && in.Reason != ReasonQuarantine {
		bv.Add("dest_block_id", apperr.FieldNotAllowed,
			fmt.Sprintf("Blok %s adalah blok karantina — pilih alasan Karantina (Sakit / Melahirkan) agar ternak tercatat di halaman Karantina.", dest.Name))
	}
	if in.Reason == ReasonQuarantine && !dest.IsQuarantine {
		bv.Add("reason", apperr.FieldNotAllowed, "Alasan Karantina hanya untuk tujuan blok karantina.")
	}
	for _, a := range animals {
		if a.BlockID == dest.ID {
			bv.Add("dest_block_id", apperr.FieldInvalid, "Blok tujuan sama dengan blok asal.")
			break
		}
	}
	if bv.Failed() {
		e := bv.Err().(*apperr.Error)
		e.Message = "Mutasi tidak dapat diproses."
		return nil, e
	}

	// --- kapasitas (blok tujuan sudah dikunci) ---
	pop, err := s.ls.ActiveCount(ctx, farm, dest.Pen.ID, dest.ID)
	if err != nil {
		return nil, internal(err)
	}
	if rem := remaining(pop, dest.Capacity); len(animals) > rem {
		return nil, fieldErr(apperr.CodeOutOfRange, "Mutasi tidak dapat diproses.", "dest_block_id", apperr.FieldTooLarge,
			fmt.Sprintf("Blok %s (%s) tidak cukup: sisa %d ekor.", dest.Name, dest.Code, rem))
	}

	// --- efek karantina ---
	moves := make([]AnimalMove, 0, len(animals))
	started, ended := 0, 0
	for _, a := range animals {
		mv := AnimalMove{LivestockID: a.ID, FromPenID: a.PenID, FromBlockID: a.BlockID, ToPenID: dest.Pen.ID, ToBlockID: dest.ID}
		switch {
		case dest.IsQuarantine && in.Reason == ReasonQuarantine && !a.Quarantined:
			mv.Quarantine, mv.QuarantineReason = "start", in.QuarantineReason
			started++
		case !dest.IsQuarantine && a.Quarantined:
			mv.Quarantine = "end"
			ended++
		}
		moves = append(moves, mv)
	}
	effect, qcount := EffectNone, 0
	switch {
	case started > 0:
		effect, qcount = EffectStarted, started
	case ended > 0:
		effect, qcount = EffectEnded, ended
	}

	// --- simpan ---
	tid := id.New()
	number, err := docseq.Next(ctx, s.q(ctx), farm, "MUTASI", date)
	if err != nil {
		return nil, internal(err)
	}
	q := s.q(ctx)
	if _, err := q.Exec(ctx, `INSERT INTO transfers (id, farm_id, number, type, status, date, source_pen_id, source_block_id, dest_pen_id, dest_block_id,
			livestock_count, reason, quarantine_reason, reason_note, notes, quarantine_effect, quarantine_count, pic_id, created_by)
		VALUES ($1, $2, $3, $4, 'recorded', $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $17)`,
		tid, farm, number, in.Type, date, srcPen.ID, nilStr(blockID(srcBlockRef)), destPen.ID, dest.ID,
		len(animals), in.Reason, nilStr(in.QuarantineReason), nilStr(note), nilStr(notes), effect, qcount, p.UserID); err != nil {
		return nil, internal(err)
	}
	days, err := s.ls.Relocate(ctx, farm, Relocation{TransferID: tid, TransferNumber: number, Date: date, ActorID: p.UserID, Moves: moves})
	if err != nil {
		return nil, internal(err)
	}
	for i, a := range animals {
		var d any
		if dd, ok := days[a.ID]; ok {
			d = dd
		}
		if _, err := q.Exec(ctx, `INSERT INTO transfer_items (id, transfer_id, farm_id, livestock_id, eartag, from_pen_id, from_block_id, to_pen_id, to_block_id,
				weight_g, health_status, result, quarantine_changed, quarantine_days)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, 'moved', $12, $13)`,
			id.New(), tid, farm, a.ID, a.Eartag, nilStr(a.PenID), nilStr(a.BlockID), dest.Pen.ID, dest.ID,
			a.WeightG, nonEmpty(a.HealthStatus, "healthy"), moves[i].Quarantine != "", d); err != nil {
			return nil, internal(err)
		}
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "transfer.create", EntityType: "transfer", EntityID: tid,
		Changes: map[string]any{"number": number, "type": in.Type, "count": len(animals), "effect": effect}}); err != nil {
		return nil, internal(err)
	}
	return s.GetTransfer(ctx, p, tid)
}

func blockID(b *BlockRef) string {
	if b == nil {
		return ""
	}
	return b.ID
}

func nonEmpty(s, def string) string {
	if s == "" {
		return def
	}
	return s
}
