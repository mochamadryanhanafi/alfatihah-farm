package penjualan

import (
	"context"
	"fmt"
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

// MonthStat adalah kartu "bulan ini" per jenis jasa.
type MonthStat struct {
	Amount     int64
	OrderCount int
	QtyMilli   int64
	Unit       string
}

// ServiceSummary: dua kartu bulan berjalan (tidak ikut kind/q) + hasil saringan.
type ServiceSummary struct {
	Aqiqah, Fertilizer MonthStat
	FilteredOrders     int
	FilteredQtyMilli   int64
	FilteredAmount     int64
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
	rows, err := s.q(ctx).Query(ctx, `SELECT sv.kind, sv.unit, count(DISTINCT so.id), coalesce(sum(it.subtotal_amount), 0)::bigint, coalesce(sum(it.qty), 0)::text
		FROM sales_order_items it JOIN sales_orders so ON so.id = it.sales_order_id JOIN sales_services sv ON sv.id = it.service_id
		WHERE it.farm_id = $1 AND it.item_type = 'service' AND so.status <> 'cancelled' AND so.order_date >= $2 AND so.order_date < $3
		GROUP BY sv.kind, sv.unit`, farmID, first, next)
	if err != nil {
		return nil, 0, sum, err
	}
	sum.Aqiqah.Unit, sum.Fertilizer.Unit = "ekor", "karung"
	for rows.Next() {
		var k, unit, qty string
		var m MonthStat
		if err := rows.Scan(&k, &unit, &m.OrderCount, &m.Amount, &qty); err != nil {
			rows.Close()
			return nil, 0, sum, err
		}
		m.QtyMilli, m.Unit = qtyFromNumeric(qty), unit
		if k == "aqiqah" {
			sum.Aqiqah = m
		} else {
			sum.Fertilizer = m
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, 0, sum, err
	}

	b := &qb{}
	b.add("it.farm_id = ?", farmID)
	b.conds = append(b.conds, "it.item_type = 'service' AND so.status <> 'cancelled'")
	b.add("sv.kind = ?", kind)
	if q != "" {
		x := b.arg(like(q))
		b.conds = append(b.conds, "(so.number ILIKE "+x+" OR c.name ILIKE "+x+")")
	}
	var qty string
	var total int
	if err := s.q(ctx).QueryRow(ctx, `SELECT count(*), count(DISTINCT so.id), coalesce(sum(it.qty), 0)::text, coalesce(sum(it.subtotal_amount), 0)::bigint
		FROM sales_order_items it JOIN sales_orders so ON so.id = it.sales_order_id JOIN sales_services sv ON sv.id = it.service_id JOIN customers c ON c.id = so.customer_id
		WHERE `+b.where(), b.args...).Scan(&total, &sum.FilteredOrders, &qty, &sum.FilteredAmount); err != nil {
		return nil, 0, sum, err
	}
	sum.FilteredQtyMilli = qtyFromNumeric(qty)
	rs, err := s.q(ctx).Query(ctx, fmt.Sprintf(`SELECT so.id, so.number, so.status, c.name, so.order_date, sv.kind, sv.name, it.qty::text, it.unit, it.unit_price, it.subtotal_amount,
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
