package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"afms-api/internal/modules/penjualan"
	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/db"
)

// BackfillRevenueReport adalah hasil `backfill-revenue` (pratinjau atau sudah ditulis).
type BackfillRevenueReport struct {
	Committed bool
	// Invoice tanpa Pendapatan (belum dibatalkan, total > 0).
	Missing int
	// Total rupiah per bulan (YYYY-MM) dari invoice yang akan/sudah diposting.
	MonthTotals map[string]int64
	Months      []string
	Posted      int
	// Nomor invoice yang dilewati beserta alasannya (mis. periode sudah ditutup).
	Skipped []string
}

// BackfillRevenue memposting Pendapatan untuk invoice yang belum punya baris di `revenues`.
//
// Latar: `import-real-sales` menulis invoice langsung ke tabel tanpa lewat domain Penjualan, sehingga
// Pendapatan (dan kartu Keuangan dasbor, grafik 6 bulan, Profitabilitas) tidak ikut terisi. Perintah ini
// memakai jalur resmi yang sama dengan pembayaran invoice (miscRevenue, kejadian "payment"): tanggal =
// tanggal invoice, kategori dari jenis penjualan, alokasi per kandang × kelompok produk. Idempoten
// (source_ref "invoice-<id>"); invoice di periode yang sudah ditutup dilewati dan dilaporkan.
// Tiap invoice ditulis dalam transaksinya sendiri; commit=false hanya menghitung.
func BackfillRevenue(ctx context.Context, d *db.DB, farmID string, commit bool) (*BackfillRevenueReport, error) {
	type cand struct {
		id, number, customerID string
		date                   time.Time
		total                  int64
	}
	rows, err := d.Pool().Query(ctx, `SELECT i.id::text, i.number, i.customer_id::text, i.invoice_date, i.total_amount
		FROM invoices i
		WHERE i.farm_id = $1 AND i.status <> 'cancelled' AND i.total_amount > 0
		  AND NOT EXISTS (SELECT 1 FROM revenues r WHERE r.farm_id = i.farm_id AND r.source_ref = 'invoice-' || i.id::text)
		ORDER BY i.invoice_date, i.number`, farmID)
	if err != nil {
		return nil, err
	}
	var cands []cand
	for rows.Next() {
		var c cand
		if err := rows.Scan(&c.id, &c.number, &c.customerID, &c.date, &c.total); err != nil {
			rows.Close()
			return nil, err
		}
		cands = append(cands, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rep := &BackfillRevenueReport{Committed: commit, Missing: len(cands), MonthTotals: map[string]int64{}}
	addMonth := func(c cand) {
		k := c.date.Format("2006-01")
		if _, ok := rep.MonthTotals[k]; !ok {
			rep.Months = append(rep.Months, k)
		}
		rep.MonthTotals[k] += c.total
	}
	rev := miscRevenue{d: d}
	for _, c := range cands {
		if !commit {
			if err := miscPeriodClosed(ctx, d.Pool(), farmID, c.date); err != nil {
				rep.Skipped = append(rep.Skipped, fmt.Sprintf("%s (%s)", c.number, apperrMessage(err)))
				continue
			}
			addMonth(c)
			continue
		}
		err := d.InTx(ctx, func(ctx context.Context) error {
			return rev.PostRevenue(ctx, penjualan.RevenueEvent{FarmID: farmID, Kind: "payment", InvoiceID: c.id,
				InvoiceNumber: c.number, CustomerID: c.customerID})
		})
		if err != nil {
			var ae *apperr.Error
			if errors.As(err, &ae) {
				rep.Skipped = append(rep.Skipped, fmt.Sprintf("%s (%s)", c.number, ae.Message))
				continue
			}
			return rep, fmt.Errorf("invoice %s: %w", c.number, err)
		}
		rep.Posted++
		addMonth(c)
	}
	return rep, nil
}

func apperrMessage(err error) string {
	var ae *apperr.Error
	if errors.As(err, &ae) {
		return ae.Message
	}
	return err.Error()
}
