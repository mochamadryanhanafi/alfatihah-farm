// Package gajimutasi adalah orkestrator tulis lintas domain di sekitar modul Tim/Kandang gelombang 2:
//   - penerimaan & penyelesaian Mutasi lama berstatus Dikirim (docs/endpoints/07-web-admin.md §6.16):
//     POST /v1/transfers/{id}/receive dan /complete;
//   - gaji tulis (buat/ubah/batal, gaji pokok ABK) hidup di paket tim (payroll_write.go, handler_gaji.go) karena
//     memakai internal modul itu; wire_gajimutasi.go merakit keduanya.
//
// Paket ini memakai port kandang.Livestock (Locate/Relocate/ActiveCount) yang SAMA dengan modul Kandang, sehingga
// lokasi ternak, riwayat lokasi (pergerakan transfer_in), dan episode karantina dikerjakan modul Ternak.
package gajimutasi

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/modules/kandang"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/period"
)

// Izin & status.
const (
	PermTransferManage = "transfer.manage"
	PermTransferRecv   = "transfer.receive"

	StatusSent      = "sent"
	StatusReceived  = "received"
	StatusCompleted = "completed"
	StatusRecorded  = "recorded"

	ResultInTransit = "in_transit"
	ResultReceived  = "received"

	maxReceiveNote  = 255
	maxCompleteNote = 500
)

// Service memuat aturan penerimaan/penyelesaian mutasi.
type Service struct {
	d   *db.DB
	ls  kandang.Livestock
	kd  *kandang.Service // hanya GetTransfer (baca detail)
	now func() time.Time
}

// NewService merakit Service. ls = port Ternak yang sama dengan modul Kandang.
func NewService(d *db.DB, ls kandang.Livestock) *Service {
	return &Service{d: d, ls: ls, kd: kandang.NewService(kandang.Deps{DB: d, Livestock: ls}), now: time.Now}
}

// WithClock mengganti jam (uji).
func (s *Service) WithClock(now func() time.Time) *Service { s.now = now; return s }

func (s *Service) today() string { return httpx.FormatDate(s.now()) }

func internal(err error) error { return apperr.Internal(err) }

var bulan = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// TransferDetail = detail mutasi dari modul Kandang + kolom penerimaan.
type TransferDetail struct {
	View           *kandang.TransferView
	ReceivedCount  int
	RemainingCount int
	ReceivedAt     *time.Time
	Status         string
}

// ReceiveInput adalah isian Konfirmasi Penerimaan.
type ReceiveInput struct {
	LivestockIDs []string
	Eartags      []string
	ReceivedDate string // "" = hari ini
	Note         string
}

type lockedTransfer struct {
	Number, Status, Reason, QuarantineReason, Effect string
	Date                                             time.Time
	QuarantineCount                                  int
}

// lockTransfer membaca mutasi milik farm dengan FOR UPDATE; 404 bila tak ada/di luar farm.
func (s *Service) lockTransfer(ctx context.Context, farmID, transferID string) (*lockedTransfer, error) {
	if !id.Valid(transferID) {
		return nil, apperr.NotFound()
	}
	var t lockedTransfer
	err := s.d.Q(ctx).QueryRow(ctx, `SELECT number, status, reason, coalesce(quarantine_reason, ''), quarantine_effect, quarantine_count, date
		FROM transfers WHERE farm_id = $1 AND id = $2 FOR UPDATE`, farmID, transferID).
		Scan(&t.Number, &t.Status, &t.Reason, &t.QuarantineReason, &t.Effect, &t.QuarantineCount, &t.Date)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, apperr.NotFound()
		}
		return nil, internal(err)
	}
	return &t, nil
}

type transferItem struct {
	ID, LivestockID, Eartag, Result string
	ToPenID, ToBlockID              string
}

func (s *Service) items(ctx context.Context, transferID string) ([]transferItem, error) {
	rows, err := s.d.Q(ctx).Query(ctx, `SELECT id::text, livestock_id::text, eartag, result, to_pen_id::text, coalesce(to_block_id::text, '')
		FROM transfer_items WHERE transfer_id = $1 ORDER BY eartag FOR UPDATE`, transferID)
	if err != nil {
		return nil, internal(err)
	}
	defer rows.Close()
	var out []transferItem
	for rows.Next() {
		var it transferItem
		if err := rows.Scan(&it.ID, &it.LivestockID, &it.Eartag, &it.Result, &it.ToPenID, &it.ToBlockID); err != nil {
			return nil, internal(err)
		}
		out = append(out, it)
	}
	return out, internal0(rows.Err())
}

func internal0(err error) error {
	if err == nil {
		return nil
	}
	return internal(err)
}

func (s *Service) periodClosed(ctx context.Context, farmID string, date time.Time, field string) error {
	closed, err := period.IsClosed(ctx, s.d.Q(ctx), farmID, date)
	if err != nil {
		return internal(err)
	}
	if !closed {
		return nil
	}
	msg := fmt.Sprintf("Periode %s %d sudah ditutup (CLOSED). Data tidak dapat diubah langsung — buat Adjustment untuk koreksi.", bulan[date.Month()-1], date.Year())
	return apperr.Unprocessable(apperr.CodePeriodClosed, msg,
		apperr.Field{Field: field, Code: apperr.FieldNotAllowed, Message: "Harus berada di periode yang masih terbuka."})
}

// Receive — transfer.Receive (§6.16). Satu transaksi: tiap ternak pindah ke tujuan (modul Ternak: lokasi, riwayat
// transfer_in, karantina), butir menjadi received; penerimaan ternak terakhir menjadikan mutasi received.
func (s *Service) Receive(ctx context.Context, p *auth.Principal, transferID string, in ReceiveInput) (*TransferDetail, error) {
	t, err := s.lockTransfer(ctx, p.FarmID, transferID)
	if err != nil {
		return nil, err
	}
	if t.Status != StatusSent {
		return nil, apperr.StateConflict("Mutasi ini tidak menunggu penerimaan.")
	}

	var v apperr.Validation
	note := strings.TrimSpace(in.Note)
	if len([]rune(note)) > maxReceiveNote {
		v.Add("note", apperr.FieldTooLong, "Catatan terlalu panjang.")
	}
	if len(in.LivestockIDs) == 0 && len(in.Eartags) == 0 {
		v.Add("livestock_ids", apperr.FieldRequired, "Pilih atau scan minimal satu ternak.")
	}
	recvDay := s.today()
	var recvDate time.Time
	if in.ReceivedDate != "" {
		d, derr := httpx.ParseDate(in.ReceivedDate)
		if derr != nil {
			v.Add("received_date", apperr.FieldInvalid, "Tanggal terima tidak valid.")
		} else {
			recvDay, recvDate = httpx.FormatDate(d), d
		}
	}
	if recvDate.IsZero() && in.ReceivedDate == "" {
		recvDate, _ = httpx.ParseDate(recvDay)
	}
	if !recvDate.IsZero() {
		switch {
		case recvDay < httpx.FormatDate(t.Date):
			v.Add("received_date", apperr.FieldOutOfRange, "Tanggal terima tidak boleh sebelum tanggal mutasi.")
		case recvDay > s.today():
			v.Add("received_date", apperr.FieldOutOfRange, "Tanggal terima tidak boleh melewati hari ini.")
		}
	}

	all, err := s.items(ctx, transferID)
	if err != nil {
		return nil, err
	}
	byLS, byTag := map[string]*transferItem{}, map[string]*transferItem{}
	for i := range all {
		byLS[strings.ToLower(all[i].LivestockID)] = &all[i]
		byTag[strings.ToUpper(all[i].Eartag)] = &all[i]
	}
	var picked []*transferItem
	seen := map[string]bool{}
	pick := func(it *transferItem, field, tagLabel string) {
		if it.Result == ResultReceived {
			v.Add(field, apperr.FieldDuplicate, fmt.Sprintf("Ternak %s sudah diterima.", it.Eartag))
			return
		}
		if it.Result != ResultInTransit {
			v.Add(field, apperr.FieldNotFound, fmt.Sprintf("Ternak %s bukan bagian dari mutasi ini.", tagLabel))
			return
		}
		if !seen[it.ID] {
			seen[it.ID] = true
			picked = append(picked, it)
		}
	}
	for i, x := range in.LivestockIDs {
		field := fmt.Sprintf("livestock_ids.%d", i)
		it := byLS[strings.ToLower(strings.TrimSpace(x))]
		if it == nil {
			v.Add(field, apperr.FieldNotFound, "Ternak tidak ditemukan dalam mutasi ini.")
			continue
		}
		pick(it, field, it.Eartag)
	}
	for i, x := range in.Eartags {
		field := fmt.Sprintf("eartags.%d", i)
		tag := strings.ToUpper(strings.TrimSpace(x))
		it := byTag[tag]
		if it == nil {
			v.Add(field, apperr.FieldNotFound, fmt.Sprintf("Ternak %s bukan bagian dari mutasi ini.", tag))
			continue
		}
		pick(it, field, tag)
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	if err := s.periodClosed(ctx, p.FarmID, recvDate, "received_date"); err != nil {
		return nil, err
	}

	// Blok tujuan dikunci (serialisasi cek kapasitas) lalu kapasitas diperiksa per blok.
	type blk struct {
		name, code, penID string
		quarantine        bool
		capacity          int
	}
	blocks := map[string]blk{}
	var bids []string
	perBlock := map[string]int{}
	for _, it := range picked {
		if it.ToBlockID != "" {
			if perBlock[it.ToBlockID] == 0 {
				bids = append(bids, it.ToBlockID)
			}
			perBlock[it.ToBlockID]++
		}
	}
	q := s.d.Q(ctx)
	if len(bids) > 0 {
		rows, err := q.Query(ctx, `SELECT id::text, name, code, pen_id::text, is_quarantine, capacity FROM blocks
			WHERE farm_id = $1 AND id = ANY($2::uuid[]) ORDER BY id FOR UPDATE`, p.FarmID, bids)
		if err != nil {
			return nil, internal(err)
		}
		for rows.Next() {
			var bid string
			var b blk
			if err := rows.Scan(&bid, &b.name, &b.code, &b.penID, &b.quarantine, &b.capacity); err != nil {
				rows.Close()
				return nil, internal(err)
			}
			blocks[bid] = b
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, internal(err)
		}
	}
	for _, bid := range bids {
		b, ok := blocks[bid]
		if !ok {
			return nil, apperr.Unprocessable(apperr.CodeReferenceNotFound, "Penerimaan tidak dapat diproses.",
				apperr.Field{Field: "livestock_ids", Code: apperr.FieldNotFound, Message: "Blok tujuan tidak ditemukan."})
		}
		pop, err := s.ls.ActiveCount(ctx, p.FarmID, b.penID, bid)
		if err != nil {
			return nil, internal(err)
		}
		if rem := max(b.capacity-pop, 0); perBlock[bid] > rem {
			return nil, apperr.Unprocessable(apperr.CodeOutOfRange, "Penerimaan tidak dapat diproses.",
				apperr.Field{Field: "livestock_ids", Code: apperr.FieldTooLarge, Message: fmt.Sprintf("Blok %s (%s) tidak cukup: sisa %d ekor.", b.name, b.code, rem)})
		}
	}

	// Ternak (dikunci) dan efek karantina.
	ids := make([]string, 0, len(picked))
	for _, it := range picked {
		ids = append(ids, it.LivestockID)
	}
	found, err := s.ls.Locate(ctx, p.FarmID, ids, true)
	if err != nil {
		return nil, internal(err)
	}
	animals := map[string]kandang.Animal{}
	for _, a := range found {
		animals[a.ID] = a
	}
	moves := make([]kandang.AnimalMove, 0, len(picked))
	started, ended := 0, 0
	for _, it := range picked {
		a, ok := animals[it.LivestockID]
		if !ok || !a.Active {
			return nil, apperr.StateConflict("Sebagian ternak sudah berpindah atau tidak aktif. Muat ulang daftar ternak.")
		}
		mv := kandang.AnimalMove{LivestockID: a.ID, FromPenID: a.PenID, FromBlockID: a.BlockID, ToPenID: it.ToPenID, ToBlockID: it.ToBlockID}
		b := blocks[it.ToBlockID]
		switch {
		case b.quarantine && t.Reason == "quarantine" && !a.Quarantined:
			mv.Quarantine, mv.QuarantineReason = "start", t.QuarantineReason
			if mv.QuarantineReason == "" {
				mv.QuarantineReason = "sick"
			}
			started++
		case !b.quarantine && a.Quarantined:
			mv.Quarantine = "end"
			ended++
		}
		moves = append(moves, mv)
	}
	days, err := s.ls.Relocate(ctx, p.FarmID, kandang.Relocation{TransferID: transferID, TransferNumber: t.Number, Date: recvDate, ActorID: p.UserID, Moves: moves})
	if err != nil {
		var ae *apperr.Error
		if errors.As(err, &ae) {
			return nil, err
		}
		return nil, internal(err)
	}
	for i, it := range picked {
		var d any
		if dd, ok := days[it.LivestockID]; ok {
			d = dd
		}
		if _, err := q.Exec(ctx, `UPDATE transfer_items SET result = 'received', received_date = $2::date, quarantine_changed = $3, quarantine_days = $4 WHERE id = $1`,
			it.ID, recvDay, moves[i].Quarantine != "", d); err != nil {
			return nil, internal(err)
		}
	}
	// Efek karantina tercatat di dokumen (satu jenis efek; yang pertama menang).
	effect, qcount := t.Effect, t.QuarantineCount
	switch {
	case started > 0 && (effect == "none" || effect == "started"):
		effect, qcount = "started", qcount+started
	case ended > 0 && (effect == "none" || effect == "ended"):
		effect, qcount = "ended", qcount+ended
	}
	var remaining int
	if err := q.QueryRow(ctx, `SELECT count(*) FROM transfer_items WHERE transfer_id = $1 AND result = 'in_transit'`, transferID).Scan(&remaining); err != nil {
		return nil, internal(err)
	}
	now := s.now()
	if remaining == 0 {
		_, err = q.Exec(ctx, `UPDATE transfers SET status = 'received', received_at = $2, received_note = coalesce(NULLIF($3, ''), received_note),
			quarantine_effect = $4, quarantine_count = $5 WHERE id = $1`, transferID, now, note, effect, qcount)
	} else {
		_, err = q.Exec(ctx, `UPDATE transfers SET received_note = coalesce(NULLIF($2, ''), received_note), quarantine_effect = $3, quarantine_count = $4 WHERE id = $1`,
			transferID, note, effect, qcount)
	}
	if err != nil {
		return nil, internal(err)
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "transfer.receive", EntityType: "transfer", EntityID: transferID,
		Changes: map[string]any{"number": t.Number, "received": len(picked), "remaining": remaining}}); err != nil {
		return nil, internal(err)
	}
	return s.detail(ctx, p, transferID)
}

// Complete — transfer.Complete (§6.16): received → completed.
func (s *Service) Complete(ctx context.Context, p *auth.Principal, transferID, note string) (*TransferDetail, error) {
	t, err := s.lockTransfer(ctx, p.FarmID, transferID)
	if err != nil {
		return nil, err
	}
	switch t.Status {
	case StatusSent:
		return nil, apperr.StateConflict("Selesaikan penerimaan seluruh ternak lebih dulu.")
	case StatusCompleted:
		return nil, apperr.StateConflict("Mutasi sudah selesai.")
	case StatusRecorded:
		return nil, apperr.StateConflict("Mutasi ini sudah langsung tercatat.")
	}
	note = strings.TrimSpace(note)
	if len([]rune(note)) > maxCompleteNote {
		return nil, apperr.Unprocessable(apperr.CodeValidationFailed, "Ada isian yang belum benar.",
			apperr.Field{Field: "note", Code: apperr.FieldTooLong, Message: "Catatan terlalu panjang."})
	}
	q := s.d.Q(ctx)
	if _, err := q.Exec(ctx, `UPDATE transfers SET status = 'completed', completed_at = $2, completed_by = $3, complete_note = NULLIF($4, '') WHERE id = $1`,
		transferID, s.now(), p.UserID, note); err != nil {
		return nil, internal(err)
	}
	if err := audit.Write(ctx, q, audit.Entry{Action: "transfer.complete", EntityType: "transfer", EntityID: transferID,
		Changes: map[string]any{"number": t.Number}}); err != nil {
		return nil, internal(err)
	}
	return s.detail(ctx, p, transferID)
}

func (s *Service) detail(ctx context.Context, p *auth.Principal, transferID string) (*TransferDetail, error) {
	v, err := s.kd.GetTransfer(ctx, p, transferID)
	if err != nil {
		return nil, err
	}
	d := &TransferDetail{View: v, Status: v.Status}
	for _, it := range v.Items {
		if it.Result == ResultReceived {
			d.ReceivedCount++
		}
		if it.Result == ResultInTransit {
			d.RemainingCount++
		}
	}
	if err := s.d.Q(ctx).QueryRow(ctx, `SELECT received_at FROM transfers WHERE id = $1`, transferID).Scan(&d.ReceivedAt); err != nil {
		return nil, internal(err)
	}
	return d, nil
}
