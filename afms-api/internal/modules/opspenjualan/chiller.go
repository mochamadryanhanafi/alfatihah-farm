package opspenjualan

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/salesfee"
)

// Pesan persis §6.13.4.
const (
	msgChillerRoute       = "Rute wajib diisi."
	msgChillerDistance    = "Jarak harus 0–2.000 km."
	msgChillerReturn      = "Jam kembali tidak boleh sebelum jam berangkat."
	msgChillerReason      = "Alasan perubahan wajib diisi (minimal 5 karakter)."
	msgChillerNotEditable = "Lampiran chiller tidak dapat diubah pada status ini."
	msgChillerRateMissing = "Tarif chiller belum diatur di Template Dokumen."
)

// Chiller adalah lampiran biaya mobil chiller (ChillerDetails).
type Chiller struct {
	Route           string
	DistanceHundred int64 // km × 100
	DepartAt        time.Time
	ReturnAt        time.Time
	OvertimeHundred int64 // jam × 100
	ChillerAmount   int64
	OvertimeAmount  int64
	RatePerKm       int64
	OvertimeRate    int64
	WorkStart       string
	WorkEnd         string
	UpdatedAt       time.Time
}

// Hundredths memformat nilai ×100 sebagai string desimal 2 angka ("12.50").
func Hundredths(v int64) string { return fmt.Sprintf("%d.%02d", v/100, v%100) }

// ChillerInput adalah body PUT /v1/sales-orders/{id}/chiller-details.
type ChillerInput struct {
	Route    string
	Distance *string // string desimal / angka JSON apa adanya
	DepartAt *time.Time
	ReturnAt *time.Time
	Version  *int
	Reason   string
	Clear    bool
}

type chillerRates struct {
	PerKm, Overtime int64
	Start, End      string
}

// readRates membaca tarif & jendela kerja dari Template Dokumen (farm_settings.document_templates.chiller).
func (s *Service) readRates(ctx context.Context, farmID string) (chillerRates, error) {
	r := chillerRates{Start: "08:00", End: "17:00"}
	var perKm, ot *string
	var st, en *string
	err := s.q(ctx).QueryRow(ctx, `SELECT value->'chiller'->>'rate_per_km_amount', value->'chiller'->>'driver_overtime_rate_per_hour_amount',
			value->'chiller'->>'work_start_time', value->'chiller'->>'work_end_time'
		FROM farm_settings WHERE farm_id = $1 AND key = 'document_templates'`, farmID).Scan(&perKm, &ot, &st, &en)
	if err != nil {
		if db.IsNoRows(err) {
			return r, nil
		}
		return r, internalErr(err)
	}
	parse := func(p *string) int64 {
		if p == nil {
			return 0
		}
		f, err := strconv.ParseFloat(*p, 64)
		if err != nil || f < 0 {
			return 0
		}
		return int64(f + 0.5)
	}
	r.PerKm, r.Overtime = parse(perKm), parse(ot)
	if st != nil && hhmm(*st) >= 0 {
		r.Start = *st
	}
	if en != nil && hhmm(*en) >= 0 {
		r.End = *en
	}
	return r, nil
}

// hhmm mengubah "HH:MM" menjadi menit sejak tengah malam (-1 bila tak valid).
func hhmm(s string) int {
	if len(s) != 5 || s[2] != ':' {
		return -1
	}
	h, e1 := strconv.Atoi(s[:2])
	m, e2 := strconv.Atoi(s[3:])
	if e1 != nil || e2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return -1
	}
	return h*60 + m
}

// overtimeSeconds = detik di luar jendela kerja [start, end] per hari kalender Asia/Jakarta antara berangkat dan kembali.
func overtimeSeconds(depart, ret time.Time, start, end string) int64 {
	depart, ret = depart.In(httpx.Jakarta), ret.In(httpx.Jakarta)
	total := int64(ret.Sub(depart) / time.Second)
	sm, em := hhmm(start), hhmm(end)
	if sm < 0 || em < 0 || em <= sm {
		return total
	}
	var inside int64
	y, m, d := depart.Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, httpx.Jakarta)
	for ; !day.After(ret); day = day.AddDate(0, 0, 1) {
		ws := day.Add(time.Duration(sm) * time.Minute)
		we := day.Add(time.Duration(em) * time.Minute)
		lo, hi := ws, we
		if depart.After(lo) {
			lo = depart
		}
		if ret.Before(hi) {
			hi = ret
		}
		if hi.After(lo) {
			inside += int64(hi.Sub(lo) / time.Second)
		}
	}
	if o := total - inside; o > 0 {
		return o
	}
	return 0
}

// parseHundredths membaca desimal ≤ 2 angka di belakang titik menjadi ×100 (tanpa float).
func parseHundredths(s string) (int64, bool) {
	s = strings.TrimSpace(s)
	if s == "" || strings.HasPrefix(s, "-") || strings.HasPrefix(s, "+") {
		return 0, false
	}
	whole, frac, hasDot := strings.Cut(s, ".")
	if whole == "" || (hasDot && (frac == "" || len(frac) > 2)) {
		return 0, false
	}
	for _, r := range whole + frac {
		if r < '0' || r > '9' {
			return 0, false
		}
	}
	w, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || w > 1_000_000 {
		return 0, false
	}
	for len(frac) < 2 {
		frac += "0"
	}
	f, _ := strconv.ParseInt(frac, 10, 64)
	return w*100 + f, true
}

// GetChiller — GET /v1/sales-orders/{id}/chiller-details. nil = belum ada lampiran. Juga mengembalikan status SO
// (untuk allowed_actions).
func (s *Service) GetChiller(ctx context.Context, p *auth.Principal, soID string) (*Chiller, string, error) {
	if !validUUID(soID) {
		return nil, "", apperr.NotFound()
	}
	var status string
	if err := s.q(ctx).QueryRow(ctx, `SELECT status FROM sales_orders WHERE farm_id = $1 AND id = $2`, p.FarmID, soID).Scan(&status); err != nil {
		if db.IsNoRows(err) {
			return nil, "", apperr.NotFound()
		}
		return nil, "", internalErr(err)
	}
	c, err := s.loadChiller(ctx, soID)
	return c, status, err
}

func (s *Service) loadChiller(ctx context.Context, soID string) (*Chiller, error) {
	var c Chiller
	err := s.q(ctx).QueryRow(ctx, `SELECT route, (distance_km * 100)::bigint, depart_at, return_at, (overtime_hours * 100)::bigint, chiller_amount, overtime_amount,
			rate_per_km_amount, driver_overtime_rate_per_hour_amount, work_start_time, work_end_time, updated_at
		FROM sales_order_chiller_details WHERE sales_order_id = $1`, soID).
		Scan(&c.Route, &c.DistanceHundred, &c.DepartAt, &c.ReturnAt, &c.OvertimeHundred, &c.ChillerAmount, &c.OvertimeAmount,
			&c.RatePerKm, &c.OvertimeRate, &c.WorkStart, &c.WorkEnd, &c.UpdatedAt)
	if err != nil {
		if db.IsNoRows(err) {
			return nil, nil
		}
		return nil, internalErr(err)
	}
	return &c, nil
}

// SaveChiller — PUT /v1/sales-orders/{id}/chiller-details (salesorder.SaveChillerDetails). Nominal & jam lembur
// dihitung server. Efek: extra_costs SO bertipe chiller & driver_overtime DIGANTI (nol → baris dihapus), total SO
// dihitung ulang; bila SO punya invoice aktif berlaku semua aturan & efek revisi invoice (Pendapatan,
// revision, total tak boleh < pembayaran, periode). Mengembalikan lampiran baru (nil bila dihapus) + peringatan.
func (s *Service) SaveChiller(ctx context.Context, p *auth.Principal, soID string, in ChillerInput) (*Chiller, []httpx.Warning, error) {
	so, err := s.lockSO(ctx, p.FarmID, soID)
	if err != nil {
		return nil, nil, err
	}
	switch so.Status {
	case "draft", "proposed", "processing":
	default:
		return nil, nil, apperr.StateConflict(msgChillerNotEditable)
	}
	// Invoice aktif (bila ada) dikunci.
	var inv *invRow
	{
		i, err := scanInv(s.q(ctx).QueryRow(ctx, `SELECT `+invCols+` FROM invoices i WHERE i.farm_id = $1 AND i.sales_order_id = $2 AND i.status <> 'cancelled' FOR UPDATE`, p.FarmID, so.ID))
		switch {
		case err == nil:
			inv = i
		case !db.IsNoRows(err):
			return nil, nil, internalErr(err)
		}
	}
	if inv != nil && (inv.Status == "paid" || inv.Status == "cancelled") {
		return nil, nil, apperr.StateConflict(msgInvNotEditable)
	}

	var v apperr.Validation
	checkVersion(&v, in.Version)
	rsn := strings.TrimSpace(in.Reason)
	if inv != nil {
		if n := len([]rune(rsn)); n < 5 {
			v.Add("reason", apperr.FieldRequired, msgChillerReason)
		} else if n > 500 {
			v.Add("reason", apperr.FieldTooLong, msgReasonTooLong)
		}
	} else if n := len([]rune(rsn)); n > 500 {
		v.Add("reason", apperr.FieldTooLong, msgReasonTooLong)
	}
	var dist int64
	route := strings.TrimSpace(in.Route)
	if !in.Clear {
		switch n := len([]rune(route)); {
		case n == 0:
			v.Add("route", apperr.FieldRequired, msgChillerRoute)
		case n > 300:
			v.Add("route", apperr.FieldTooLong, "Rute terlalu panjang (maksimal 300 karakter).")
		}
		d, ok := int64(0), false
		if in.Distance != nil {
			d, ok = parseHundredths(*in.Distance)
		}
		if !ok || d > 200_000 {
			v.Add("distance_km", apperr.FieldOutOfRange, msgChillerDistance)
		}
		dist = d
		switch {
		case in.DepartAt == nil:
			v.Add("depart_at", apperr.FieldRequired, "Jam berangkat wajib diisi.")
		case in.ReturnAt == nil:
			v.Add("return_at", apperr.FieldRequired, "Jam kembali wajib diisi.")
		case in.ReturnAt.Before(*in.DepartAt), in.ReturnAt.Sub(*in.DepartAt) > 72*time.Hour:
			v.Add("return_at", apperr.FieldOutOfRange, msgChillerReturn)
		}
	}
	if err := v.Err(); err != nil {
		return nil, nil, err
	}
	if *in.Version != so.Version {
		return nil, nil, apperr.StaleVersion()
	}
	if inv != nil {
		if err := s.checkPeriod(ctx, p.FarmID, inv.InvoiceDate); err != nil {
			return nil, nil, err
		}
	} else if err := s.checkPeriod(ctx, p.FarmID, so.OrderDate); err != nil {
		return nil, nil, err
	}

	q := s.q(ctx)
	var out *Chiller
	var warnings []httpx.Warning
	var chillerAmt, otAmt int64
	if in.Clear {
		if _, err := q.Exec(ctx, `DELETE FROM sales_order_chiller_details WHERE sales_order_id = $1`, so.ID); err != nil {
			return nil, nil, internalErr(err)
		}
	} else {
		rates, err := s.readRates(ctx, p.FarmID)
		if err != nil {
			return nil, nil, err
		}
		otSec := overtimeSeconds(*in.DepartAt, *in.ReturnAt, rates.Start, rates.End)
		otH := roundDiv(otSec*100, 3600)
		chillerAmt = roundDiv(dist*rates.PerKm, 100)
		otAmt = roundDiv(otH*rates.Overtime, 100)
		if rates.PerKm == 0 || (otH > 0 && rates.Overtime == 0) {
			warnings = append(warnings, httpx.Warning{Code: "chiller_rate_missing", Message: msgChillerRateMissing})
		}
		if p.Can(permFinanceView) { // nominal hasil hitung 💰: tanpa izin, tak ada petunjuk apa pun tentangnya
			for _, f := range []struct {
				kind string
				amt  int64
			}{{"chiller", chillerAmt}, {"driver_overtime", otAmt}} {
				if w, low := salesfee.LowWarning(f.kind, f.amt, salesfee.HintChiller); low {
					warnings = append(warnings, w)
				}
			}
		}
		if _, err := q.Exec(ctx, `INSERT INTO sales_order_chiller_details (sales_order_id, farm_id, route, distance_km, depart_at, return_at, overtime_hours,
				chiller_amount, overtime_amount, rate_per_km_amount, driver_overtime_rate_per_hour_amount, work_start_time, work_end_time, updated_by, updated_at)
			VALUES ($1, $2, $3, $4::numeric / 100, $5, $6, $7::numeric / 100, $8, $9, $10, $11, $12, $13, $14, $15)
			ON CONFLICT (sales_order_id) DO UPDATE SET route = EXCLUDED.route, distance_km = EXCLUDED.distance_km, depart_at = EXCLUDED.depart_at,
				return_at = EXCLUDED.return_at, overtime_hours = EXCLUDED.overtime_hours, chiller_amount = EXCLUDED.chiller_amount,
				overtime_amount = EXCLUDED.overtime_amount, rate_per_km_amount = EXCLUDED.rate_per_km_amount,
				driver_overtime_rate_per_hour_amount = EXCLUDED.driver_overtime_rate_per_hour_amount, work_start_time = EXCLUDED.work_start_time,
				work_end_time = EXCLUDED.work_end_time, updated_by = EXCLUDED.updated_by, updated_at = EXCLUDED.updated_at`,
			so.ID, p.FarmID, route, dist, *in.DepartAt, *in.ReturnAt, otH, chillerAmt, otAmt, rates.PerKm, rates.Overtime, rates.Start, rates.End, p.UserID, s.now()); err != nil {
			return nil, nil, internalErr(err)
		}
		if out, err = s.loadChiller(ctx, so.ID); err != nil {
			return nil, nil, err
		}
	}

	// Biaya SO: ganti baris chiller & driver_overtime (jenis lain tidak disentuh).
	for _, f := range []struct {
		kind string
		amt  int64
	}{{"chiller", chillerAmt}, {"driver_overtime", otAmt}} {
		if err := s.setFee(ctx, "sales_order_fees", "sales_order_id", p.FarmID, so.ID, f.kind, f.amt); err != nil {
			return nil, nil, err
		}
	}
	var extra int64
	if err := q.QueryRow(ctx, `SELECT coalesce(sum(amount), 0)::bigint FROM sales_order_fees WHERE sales_order_id = $1`, so.ID).Scan(&extra); err != nil {
		return nil, nil, internalErr(err)
	}
	if _, err := q.Exec(ctx, `UPDATE sales_orders SET extra_cost_amount = $2, total_amount = subtotal_amount + $2, version = version + 1, updated_at = now() WHERE id = $1`, so.ID, extra); err != nil {
		return nil, nil, internalErr(err)
	}

	// Invoice aktif: aturan & efek revisi invoice.
	if inv != nil {
		for _, f := range []struct {
			kind string
			amt  int64
		}{{"chiller", chillerAmt}, {"driver_overtime", otAmt}} {
			if err := s.setFee(ctx, "invoice_fees", "invoice_id", p.FarmID, inv.ID, f.kind, f.amt); err != nil {
				return nil, nil, err
			}
		}
		var invExtra int64
		if err := q.QueryRow(ctx, `SELECT coalesce(sum(amount), 0)::bigint FROM invoice_fees WHERE invoice_id = $1`, inv.ID).Scan(&invExtra); err != nil {
			return nil, nil, internalErr(err)
		}
		sum, _, err := s.postedSum(ctx, inv.ID)
		if err != nil {
			return nil, nil, internalErr(err)
		}
		if inv.Subtotal+invExtra < sum {
			return nil, nil, apperr.Unprocessable(apperr.CodeValidationFailed, msgInvTotalBelowPay,
				apperr.Field{Field: "distance_km", Code: apperr.FieldOutOfRange, Message: msgInvTotalBelowPay})
		}
		oldTotal := inv.Total
		if err := s.setInvoiceMoney(ctx, inv, inv.Subtotal, invExtra, sum, true); err != nil {
			return nil, nil, err
		}
		inv.Total = inv.Subtotal + invExtra
		name, err := s.customerName(ctx, p.FarmID, inv.CustomerID)
		if err != nil {
			return nil, nil, err
		}
		if err := s.repostRevenue(ctx, p.FarmID, inv, name); err != nil {
			return nil, nil, err
		}
		if err := s.auditAction(ctx, "invoice.update", "invoice", inv.ID, inv.Number, rsn,
			map[string]any{"chiller": map[string]any{"changed": true}, "total_amount": map[string]any{"old": oldTotal, "new": inv.Total}}); err != nil {
			return nil, nil, err
		}
	}
	if err := s.auditAction(ctx, "sales_order.update", "sales_order", so.ID, so.Number, rsn, map[string]any{"chiller": map[string]any{"changed": true, "clear": in.Clear}}); err != nil {
		return nil, nil, err
	}
	return out, warnings, nil
}

// setFee mengganti satu baris biaya (tabel fee milik SO atau invoice): nominal 0 → baris dihapus.
func (s *Service) setFee(ctx context.Context, table, fk, farmID, parentID, kind string, amount int64) error {
	q := s.q(ctx)
	if amount <= 0 {
		_, err := q.Exec(ctx, `DELETE FROM `+table+` WHERE `+fk+` = $1 AND kind = $2`, parentID, kind)
		if err != nil {
			return internalErr(err)
		}
		return nil
	}
	if _, err := q.Exec(ctx, `INSERT INTO `+table+` (id, farm_id, `+fk+`, kind, amount) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (`+fk+`, kind) DO UPDATE SET amount = EXCLUDED.amount`, id.New(), farmID, parentID, kind, amount); err != nil {
		return internalErr(err)
	}
	return nil
}
