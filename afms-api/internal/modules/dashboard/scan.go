package dashboard

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
)

// Jenis hasil scan (scan_kind).
const (
	KindLivestock      = "livestock"
	KindCarcass        = "carcass"
	KindProductLot     = "product_lot"
	KindShipment       = "shipment"
	KindDeliveryNote   = "delivery_note"
	KindSlaughterBatch = "slaughter_batch"
	KindBlock          = "block"
)

// Fact adalah satu baris fakta siap tampil (tanpa rupiah).
type Fact struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Value string `json:"value"`
}

// ScanMatch adalah satu kecocokan kode (07 §6.8).
type ScanMatch struct {
	Kind           string   `json:"kind"`
	ID             string   `json:"id"`
	Code           string   `json:"code"`
	QRPayload      string   `json:"qr_payload"`
	Title          string   `json:"title"`
	Subtitle       string   `json:"subtitle"`
	Facts          []Fact   `json:"facts"`
	AllowedActions []string `json:"allowed_actions"`
}

// NotFoundCode adalah galat 404 "Kode … tidak ditemukan." (kotak amber di web); tidak membocorkan keberadaan.
func NotFoundCode(code string) *apperr.Error {
	return &apperr.Error{Status: 404, Code: apperr.CodeNotFound, Message: fmt.Sprintf("Kode %q tidak ditemukan.", code)}
}

// NormalizeCode: trim + huruf besar; 1–64 karakter.
func NormalizeCode(raw string) (string, error) {
	code := strings.ToUpper(strings.TrimSpace(raw))
	var v apperr.Validation
	switch n := len([]rune(code)); {
	case n == 0:
		v.Add("code", apperr.FieldRequired, "Kode wajib diisi.")
	case n > 64:
		v.Add("code", apperr.FieldTooLong, "Kode maksimal 64 karakter.")
	}
	if v.Failed() {
		return "", v.Err()
	}
	return code, nil
}

var (
	statusLivestock = map[string]string{"active": "Aktif", "dead": "Mati", "sold_alive": "Terjual Hidup", "slaughtered": "Dipotong", "exited": "Keluar"}
	condLabel       = map[string]string{"healthy": "Sehat", "sick": "Sakit", "weak": "Lemah", "nursing": "Menyusui", "weaned": "Sapih", "adapting": "Adaptasi Ternak Baru"}
	sexLabel        = map[string]string{"male": "Jantan", "female": "Betina"}
	carcassLabel    = map[string]string{"fresh": "Fresh", "stored": "Tersimpan", "processed": "Diproses", "shipped": "Terkirim", "rejected": "Reject"}
	shipmentLabel   = map[string]string{"not_departed": "Belum Berangkat", "in_transit": "Dalam Perjalanan", "received": "Diterima Customer", "completed": "Selesai", "cancelled": "Dibatalkan"}
	batchLabel      = map[string]string{"scheduled": "Terjadwal", "slaughtering": "Dipotong", "carcass_recorded": "Karkas Tercatat", "completed": "Selesai", "cancelled": "Dibatalkan"}
	reasonLabel     = map[string]string{"sale": "Dijual", "sick": "Sakit"}
	noteLabel       = map[string]string{"issued": "Terbit", "void": "Dibatalkan"}
	noteTypeLabel   = map[string]string{"live_animal": "Ternak Hidup", "meat_product": "Produk Daging"}
	stockCondLabel  = map[string]string{"in_stock": "Ada stok", "near_expiry": "Hampir Kedaluwarsa", "expired": "Kedaluwarsa", "out_of_stock": "Habis"}
	monthShort      = [...]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agt", "Sep", "Okt", "Nov", "Des"}
)

// fmtKg memformat gram menjadi "38,5 kg" (koma desimal, titik ribuan).
func fmtKg(g int64) string {
	neg := ""
	if g < 0 {
		neg, g = "-", -g
	}
	tenths := (g + 50) / 100 // 1 desimal, dibulatkan
	kg, frac := tenths/10, tenths%10
	s := strconv.FormatInt(kg, 10)
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	parts = append([]string{s}, parts...)
	out := strings.Join(parts, ".")
	if frac > 0 {
		out += "," + strconv.FormatInt(frac, 10)
	}
	return neg + out + " kg"
}

// fmtDate memformat "2026-09-02" menjadi "2 Sep 2026".
func fmtDate(iso string) string {
	t, err := time.Parse("2006-01-02", iso)
	if err != nil {
		return iso
	}
	return fmt.Sprintf("%d %s %d", t.Day(), monthShort[t.Month()-1], t.Year())
}

func joinParts(parts ...string) string {
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, " · ")
}

func actions(p *auth.Principal, traceable bool) []string {
	a := []string{"view_detail"}
	if traceable && p.Can("trace.view") {
		a = append(a, "trace")
	}
	return a
}

// Identify — GET /v1/scan/identify. code sudah dinormalkan (NormalizeCode). Hanya jenis yang boleh dilihat p
// yang dikembalikan; tak ada kecocokan (atau semuanya terbuang) → 404 yang sama.
func (s *Service) Identify(ctx context.Context, p *auth.Principal, code string) ([]ScanMatch, error) {
	out := []ScanMatch{}
	err := s.db.InReadTx(ctx, func(ctx context.Context) error {
		q := s.db.Q(ctx)
		today := s.Today()
		for _, fn := range []func() ([]ScanMatch, error){
			func() ([]ScanMatch, error) { return s.idLivestock(ctx, q, p, code) },
			func() ([]ScanMatch, error) { return s.idCarcass(ctx, q, p, code) },
			func() ([]ScanMatch, error) { return s.idLot(ctx, q, p, code, today) },
			func() ([]ScanMatch, error) { return s.idShipment(ctx, q, p, code) },
			func() ([]ScanMatch, error) { return s.idDeliveryNote(ctx, q, p, code) },
			func() ([]ScanMatch, error) { return s.idBatch(ctx, q, p, code) },
			func() ([]ScanMatch, error) { return s.idBlock(ctx, q, p, code) },
		} {
			m, err := fn()
			if err != nil {
				return err
			}
			out = append(out, m...)
		}
		return nil
	})
	if err != nil {
		return nil, internal(err)
	}
	if len(out) == 0 {
		return nil, NotFoundCode(code)
	}
	return out, nil
}

func (s *Service) idLivestock(ctx context.Context, q db.Querier, p *auth.Principal, code string) ([]ScanMatch, error) {
	if !p.Can("livestock.view") {
		return nil, nil
	}
	// Catatan: kontrak menyebut kode ternak & rfid_tag (WA-13), tetapi skema ternak hanya punya eartag.
	rows, err := q.Query(ctx, `SELECT l.id::text, l.eartag, l.sex, coalesce(br.name, ''), l.status, l.condition, l.is_quarantined, l.last_weight_g,
			coalesce(pn.name, ''), coalesce(b.name, ''), l.entry_date::text
		FROM livestock l LEFT JOIN breeds br ON br.id = l.breed_id LEFT JOIN pens pn ON pn.id = l.pen_id LEFT JOIN blocks b ON b.id = l.block_id
		WHERE l.farm_id = $1 AND upper(l.eartag) = $2 ORDER BY l.eartag`, p.FarmID, code)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	var out []ScanMatch
	for rows.Next() {
		var id, eartag, sex, breed, status, cond, pen, block, entry string
		var quar bool
		var lw *int64
		if err := rows.Scan(&id, &eartag, &sex, &breed, &status, &cond, &quar, &lw, &pen, &block, &entry); err != nil {
			return nil, apperr.Internal(err)
		}
		facts := []Fact{{"status", "Status", statusLivestock[status]}, {"condition", "Kondisi", condLabel[cond]}}
		if quar {
			facts = append(facts, Fact{"quarantine", "Karantina", "Ya"})
		}
		if lw != nil {
			facts = append(facts, Fact{"last_weight", "Bobot terakhir", fmtKg(*lw)})
		}
		facts = append(facts, Fact{"entry_date", "Tanggal masuk", fmtDate(entry)})
		out = append(out, ScanMatch{Kind: KindLivestock, ID: id, Code: eartag, QRPayload: eartag, Title: eartag,
			Subtitle: joinParts(sexLabel[sex], breed, pen, block), Facts: facts, AllowedActions: actions(p, true)})
	}
	return out, internal(rows.Err())
}

func (s *Service) idCarcass(ctx context.Context, q db.Querier, p *auth.Principal, code string) ([]ScanMatch, error) {
	if !p.Can("carcass.view") {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT c.id::text, c.number, c.eartag, c.status, c.carcass_weight_g, c.live_weight_g, c.slaughter_date::text, coalesce(sl.code, '')
		FROM carcasses c LEFT JOIN storage_locations sl ON sl.id = c.location_id
		WHERE c.farm_id = $1 AND upper(c.number) = $2 ORDER BY c.number`, p.FarmID, code)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	var out []ScanMatch
	for rows.Next() {
		var id, number, eartag, status, date, loc string
		var cw, lw int64
		if err := rows.Scan(&id, &number, &eartag, &status, &cw, &lw, &date, &loc); err != nil {
			return nil, apperr.Internal(err)
		}
		facts := []Fact{{"status", "Status", carcassLabel[status]}, {"eartag", "Ternak asal", eartag},
			{"carcass_weight", "Bobot karkas", fmtKg(cw)}, {"live_weight", "Bobot hidup", fmtKg(lw)}, {"slaughter_date", "Tanggal potong", fmtDate(date)}}
		if loc != "" {
			facts = append(facts, Fact{"location", "Lokasi simpan", loc})
		}
		out = append(out, ScanMatch{Kind: KindCarcass, ID: id, Code: number, QRPayload: number, Title: number,
			Subtitle: joinParts("Karkas", eartag), Facts: facts, AllowedActions: actions(p, true)})
	}
	return out, internal(rows.Err())
}

func stockCondition(weightG int64, expires, today time.Time) string {
	switch days := int(expires.Sub(today).Hours() / 24); {
	case weightG <= 0:
		return "out_of_stock"
	case days < 0:
		return "expired"
	case days <= 7:
		return "near_expiry"
	}
	return "in_stock"
}

func (s *Service) idLot(ctx context.Context, q db.Querier, p *auth.Principal, code string, today time.Time) ([]ScanMatch, error) {
	if !p.Can("inventory.view") {
		return nil, nil
	}
	// Tidak ada HPP (cost_per_kg_price) pada hasil scan: tanpa rupiah.
	rows, err := q.Query(ctx, `SELECT ps.id::text, ps.number, pt.name, ps.weight_g, ps.expires_on, ps.received_on::text, coalesce(w.name, ''), coalesce(sl.code, '')
		FROM product_stocks ps JOIN product_types pt ON pt.id = ps.product_type_id
		LEFT JOIN storage_locations sl ON sl.id = ps.location_id LEFT JOIN warehouses w ON w.id = sl.warehouse_id
		WHERE ps.farm_id = $1 AND upper(ps.number) = $2 ORDER BY ps.number`, p.FarmID, code)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	var out []ScanMatch
	for rows.Next() {
		var id, number, product, received, wh, loc string
		var weight int64
		var exp time.Time
		if err := rows.Scan(&id, &number, &product, &weight, &exp, &received, &wh, &loc); err != nil {
			return nil, apperr.Internal(err)
		}
		facts := []Fact{{"condition", "Kondisi stok", stockCondLabel[stockCondition(weight, exp, today)]}, {"weight", "Bobot", fmtKg(weight)},
			{"expires_on", "Kedaluwarsa", fmtDate(exp.Format("2006-01-02"))}, {"received_on", "Tanggal terima", fmtDate(received)}}
		if l := joinParts(wh, loc); l != "" {
			facts = append(facts, Fact{"location", "Lokasi", l})
		}
		out = append(out, ScanMatch{Kind: KindProductLot, ID: id, Code: number, QRPayload: number, Title: number,
			Subtitle: product, Facts: facts, AllowedActions: actions(p, true)})
	}
	return out, internal(rows.Err())
}

func (s *Service) idShipment(ctx context.Context, q db.Querier, p *auth.Principal, code string) ([]ScanMatch, error) {
	if !p.Can("shipment.view") {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT sh.id::text, sh.number, sh.status, dn.number, dn.date::text, coalesce(dn.destination_city, ''), coalesce(c.name, '')
		FROM shipments sh JOIN delivery_notes dn ON dn.id = sh.delivery_note_id JOIN customers c ON c.id = dn.customer_id
		WHERE sh.farm_id = $1 AND sh.number IS NOT NULL AND upper(sh.number) = $2 ORDER BY sh.number`, p.FarmID, code)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	var out []ScanMatch
	for rows.Next() {
		var id, number, status, sj, date, city, customer string
		if err := rows.Scan(&id, &number, &status, &sj, &date, &city, &customer); err != nil {
			return nil, apperr.Internal(err)
		}
		facts := []Fact{{"status", "Status", shipmentLabel[status]}, {"delivery_note", "Surat jalan", sj}, {"date", "Tanggal", fmtDate(date)}}
		if city != "" {
			facts = append(facts, Fact{"destination_city", "Kota tujuan", city})
		}
		if p.Can("customer.view") {
			facts = append(facts, Fact{"customer", "Customer", customer})
		}
		out = append(out, ScanMatch{Kind: KindShipment, ID: id, Code: number, QRPayload: number, Title: number,
			Subtitle: joinParts("Pengiriman", sj), Facts: facts, AllowedActions: actions(p, true)})
	}
	return out, internal(rows.Err())
}

func (s *Service) idDeliveryNote(ctx context.Context, q db.Querier, p *auth.Principal, code string) ([]ScanMatch, error) {
	if !p.Can("sales.view") {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT dn.id::text, dn.number, dn.status, dn.type, dn.date::text, dn.destination, coalesce(c.name, '')
		FROM delivery_notes dn JOIN customers c ON c.id = dn.customer_id
		WHERE dn.farm_id = $1 AND upper(dn.number) = $2 ORDER BY dn.number`, p.FarmID, code)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	var out []ScanMatch
	for rows.Next() {
		var id, number, status, typ, date, dest, customer string
		if err := rows.Scan(&id, &number, &status, &typ, &date, &dest, &customer); err != nil {
			return nil, apperr.Internal(err)
		}
		facts := []Fact{{"status", "Status", noteLabel[status]}, {"date", "Tanggal", fmtDate(date)}, {"destination", "Tujuan", dest}}
		if p.Can("customer.view") {
			facts = append(facts, Fact{"customer", "Customer", customer})
		}
		out = append(out, ScanMatch{Kind: KindDeliveryNote, ID: id, Code: number, QRPayload: number, Title: number,
			Subtitle: noteTypeLabel[typ], Facts: facts, AllowedActions: actions(p, false)})
	}
	return out, internal(rows.Err())
}

func (s *Service) idBatch(ctx context.Context, q db.Querier, p *auth.Principal, code string) ([]ScanMatch, error) {
	if !p.Can("slaughter.view") {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT sb.id::text, sb.number, sb.status, sb.reason, sb.slaughter_date::text,
			(SELECT count(*) FROM slaughter_batch_items i WHERE i.batch_id = sb.id AND i.active)
		FROM slaughter_batches sb WHERE sb.farm_id = $1 AND upper(sb.number) = $2 ORDER BY sb.number`, p.FarmID, code)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	var out []ScanMatch
	for rows.Next() {
		var id, number, status, reason, date string
		var n int
		if err := rows.Scan(&id, &number, &status, &reason, &date, &n); err != nil {
			return nil, apperr.Internal(err)
		}
		facts := []Fact{{"status", "Status", batchLabel[status]}, {"slaughter_date", "Tanggal potong", fmtDate(date)},
			{"head_count", "Jumlah ternak", fmt.Sprintf("%d ekor", n)}, {"reason", "Alasan", reasonLabel[reason]}}
		out = append(out, ScanMatch{Kind: KindSlaughterBatch, ID: id, Code: number, QRPayload: number, Title: number,
			Subtitle: "Batch potong", Facts: facts, AllowedActions: actions(p, true)})
	}
	return out, internal(rows.Err())
}

func (s *Service) idBlock(ctx context.Context, q db.Querier, p *auth.Principal, code string) ([]ScanMatch, error) {
	if !p.Can("farm.view") {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT b.id::text, b.code, b.name, pn.name, b.is_quarantine, b.capacity,
			(SELECT count(*) FROM livestock l WHERE l.farm_id = b.farm_id AND l.block_id = b.id AND l.status = 'active')
		FROM blocks b JOIN pens pn ON pn.id = b.pen_id WHERE b.farm_id = $1 AND upper(b.code) = $2 ORDER BY b.code`, p.FarmID, code)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	defer rows.Close()
	var out []ScanMatch
	for rows.Next() {
		var id, bcode, name, pen string
		var quar bool
		var capacity, pop int
		if err := rows.Scan(&id, &bcode, &name, &pen, &quar, &capacity, &pop); err != nil {
			return nil, apperr.Internal(err)
		}
		kind := "Blok reguler"
		if quar {
			kind = "Blok karantina"
		}
		facts := []Fact{{"pen", "Kandang", pen}, {"type", "Jenis", kind}, {"population", "Populasi", fmt.Sprintf("%d / %d ekor", pop, capacity)}}
		out = append(out, ScanMatch{Kind: KindBlock, ID: id, Code: bcode, QRPayload: bcode, Title: bcode,
			Subtitle: joinParts(pen, name), Facts: facts, AllowedActions: actions(p, false)})
	}
	return out, internal(rows.Err())
}
