package penjualan

import (
	"context"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/auth"
)

// ServiceCatalog — GET /v1/services/catalog.
func (s *Service) ListCatalog(ctx context.Context, p *auth.Principal) ([]ServiceCatalogItem, error) {
	var out []ServiceCatalogItem
	err := s.read(ctx, func(ctx context.Context) error {
		var err error
		out, err = s.st.listCatalog(ctx, p.FarmID)
		return err
	})
	if err != nil {
		return nil, internalErr(err)
	}
	return out, nil
}

// UnitQty adalah jumlah jasa untuk satu satuan.
type UnitQty struct {
	Unit     string
	QtyMilli int64
}

// ServiceStat adalah ringkasan satu jenis jasa. Satuan diatur di Master Data dan dicuplik ke baris SO, jadi satu periode
// bisa memuat lebih dari satu satuan (mis. sesudah "karung" diganti "plastik PE").
type ServiceStat struct {
	Amount     int64
	OrderCount int
	QtyMilli   int64
	ByUnit     []UnitQty // terbesar dulu
	Unit       string    // satuan ByUnit digabung "/"; tanpa order = satuan jasa aktif di master
}

func (m *ServiceStat) setUnit(master []string) {
	units := master
	if len(m.ByUnit) > 0 {
		units = make([]string, len(m.ByUnit))
		for i, u := range m.ByUnit {
			units[i] = u.Unit
		}
	}
	m.Unit = strings.Join(units, "/")
}

// ServiceSummary: dua kartu bulan berjalan (tidak ikut kind/q) + hasil saringan.
type ServiceSummary struct {
	Aqiqah, Fertilizer ServiceStat
	Filtered           ServiceStat
}

type ServiceListed struct {
	Listed[ServiceOrderLine]
	Summary ServiceSummary
}

func (s *Service) ListServiceOrders(ctx context.Context, p *auth.Principal, kind, q string, pg Page) (*ServiceListed, error) {
	if kind != "aqiqah" && kind != "fertilizer" {
		return nil, apperr.Unprocessable(apperr.CodeValidationFailed, "Ada isian yang belum benar.",
			apperr.Field{Field: "kind", Code: apperr.FieldRequired, Message: "Jenis jasa wajib dipilih."})
	}
	var out ServiceListed
	err := s.read(ctx, func(ctx context.Context) error {
		rows, total, sum, err := s.st.listServiceOrders(ctx, p.FarmID, kind, q, s.today(), pg)
		if err != nil {
			return err
		}
		out.Items, out.HasMore = trimPage(rows, pg.Limit)
		out.Total, out.Summary = total, sum
		return nil
	})
	if err != nil {
		return nil, internalErr(err)
	}
	return &out, nil
}

func (s *store) listServiceOrders(ctx context.Context, farmID, kind, q string, today time.Time, pg Page) ([]ServiceOrderLine, int, ServiceSummary, error) {
	var sum ServiceSummary
	first := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
	next := first.AddDate(0, 1, 0)
	units, err := s.serviceUnits(ctx, farmID)
	if err != nil {
		return nil, 0, sum, err
	}
	// Baris total per jenis + baris per satuan sekaligus: order yang memuat dua satuan tetap dihitung satu order.
	rows, err := s.q(ctx).Query(ctx, `SELECT sv.kind, grouping(it.unit) = 1, coalesce(it.unit, ''), count(DISTINCT so.id), coalesce(sum(it.subtotal_amount), 0)::bigint, coalesce(sum(it.qty), 0)::text
		FROM sales_order_items it JOIN sales_orders so ON so.id = it.sales_order_id JOIN sales_services sv ON sv.id = it.service_id
		WHERE it.farm_id = $1 AND it.item_type = 'service' AND so.status <> 'cancelled' AND so.order_date >= $2 AND so.order_date < $3
		GROUP BY GROUPING SETS ((sv.kind), (sv.kind, it.unit)) ORDER BY sum(it.qty) DESC, it.unit`, farmID, first, next)
	if err != nil {
		return nil, 0, sum, err
	}
	for rows.Next() {
		var k, unit, qty string
		var isTotal bool
		var orders int
		var amount int64
		if err := rows.Scan(&k, &isTotal, &unit, &orders, &amount, &qty); err != nil {
			rows.Close()
			return nil, 0, sum, err
		}
		m := &sum.Fertilizer
		if k == "aqiqah" {
			m = &sum.Aqiqah
		}
		if isTotal {
			m.OrderCount, m.Amount, m.QtyMilli = orders, amount, qtyFromNumeric(qty)
		} else {
			m.ByUnit = append(m.ByUnit, UnitQty{Unit: unit, QtyMilli: qtyFromNumeric(qty)})
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, 0, sum, err
	}
	sum.Aqiqah.setUnit(units["aqiqah"])
	sum.Fertilizer.setUnit(units["fertilizer"])

	b := &qb{}
	b.add("it.farm_id = ?", farmID)
	b.conds = append(b.conds, "it.item_type = 'service' AND so.status <> 'cancelled'")
	b.add("sv.kind = ?", kind)
	if q != "" {
		x := b.arg(like(q))
		b.conds = append(b.conds, "(so.number ILIKE "+x+" OR c.name ILIKE "+x+")")
	}
	var total int
	fr, err := s.q(ctx).Query(ctx, `SELECT grouping(it.unit) = 1, coalesce(it.unit, ''), count(*), count(DISTINCT so.id), coalesce(sum(it.subtotal_amount), 0)::bigint, coalesce(sum(it.qty), 0)::text
		FROM sales_order_items it JOIN sales_orders so ON so.id = it.sales_order_id JOIN sales_services sv ON sv.id = it.service_id JOIN customers c ON c.id = so.customer_id
		WHERE `+b.where()+` GROUP BY GROUPING SETS ((), (it.unit)) ORDER BY sum(it.qty) DESC, it.unit`, b.args...)
	if err != nil {
		return nil, 0, sum, err
	}
	for fr.Next() {
		var isTotal bool
		var unit, qty string
		var lines, orders int
		var amount int64
		if err := fr.Scan(&isTotal, &unit, &lines, &orders, &amount, &qty); err != nil {
			fr.Close()
			return nil, 0, sum, err
		}
		if isTotal {
			total = lines
			sum.Filtered.OrderCount, sum.Filtered.Amount, sum.Filtered.QtyMilli = orders, amount, qtyFromNumeric(qty)
		} else {
			sum.Filtered.ByUnit = append(sum.Filtered.ByUnit, UnitQty{Unit: unit, QtyMilli: qtyFromNumeric(qty)})
		}
	}
	fr.Close()
	if err := fr.Err(); err != nil {
		return nil, 0, sum, err
	}
	sum.Filtered.setUnit(units[kind])
	rs, err := s.q(ctx).Query(ctx, fmt.Sprintf(`SELECT so.id, so.number, so.status, c.name, so.order_date, sv.kind, it.title, it.qty::text, it.unit, it.unit_price, it.subtotal_amount,
			coalesce(inv.id::text, ''), coalesce(inv.number, ''), coalesce(inv.status, ''), inv.due_date
		FROM sales_order_items it JOIN sales_orders so ON so.id = it.sales_order_id JOIN sales_services sv ON sv.id = it.service_id JOIN customers c ON c.id = so.customer_id
		LEFT JOIN LATERAL (SELECT id, number, status, due_date FROM invoices x WHERE x.sales_order_id = so.id ORDER BY x.created_at DESC LIMIT 1) inv ON true
		WHERE %s ORDER BY so.order_date DESC, so.number DESC, it.seq LIMIT %s OFFSET %s`, b.where(), b.arg(pg.Limit+1), b.arg(pg.Offset)), b.args...)
	if err != nil {
		return nil, 0, sum, err
	}
	defer rs.Close()
	var out []ServiceOrderLine
	for rs.Next() {
		var l ServiceOrderLine
		var qty string
		var invID, invNo, invStatus string
		var due *time.Time
		if err := rs.Scan(&l.SalesOrderID, &l.SalesOrderNumber, &l.SalesOrderStatus, &l.CustomerName, &l.OrderDate, &l.Kind, &l.ServiceName, &qty, &l.Unit,
			&l.UnitPrice, &l.Subtotal, &invID, &invNo, &invStatus, &due); err != nil {
			return nil, 0, sum, err
		}
		l.OrderDate = civil(l.OrderDate)
		l.QtyMilli = qtyFromNumeric(qty)
		if invID != "" && due != nil {
			l.Invoice = &DocLink{ID: invID, Number: invNo, Status: effInvoiceStatus(invStatus, *due, today)}
		}
		out = append(out, l)
	}
	return out, total, sum, rs.Err()
}

// serviceUnits mengembalikan satuan jasa aktif per jenis menurut Master Data (urut abjad).
func (s *store) serviceUnits(ctx context.Context, farmID string) (map[string][]string, error) {
	rows, err := s.q(ctx).Query(ctx, `SELECT DISTINCT kind, unit FROM sales_services WHERE farm_id = $1 AND is_active ORDER BY kind, unit`, farmID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]string{}
	for rows.Next() {
		var k, u string
		if err := rows.Scan(&k, &u); err != nil {
			return nil, err
		}
		out[k] = append(out[k], u)
	}
	return out, rows.Err()
}
