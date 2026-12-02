package keuangan

import (
	"context"
	"fmt"
	"strings"
	"time"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/id"
)

// SourceSystem adalah revenue_source entri koreksi (Adjustment `revenue_correction`).
const SourceSystem = "system"

// CorrectionInput adalah entri pendapatan koreksi bertanda dari Adjustment (07-web-admin §6.6).
type CorrectionInput struct {
	FarmID       string
	SourceRef    string // "adjustment-<nomor>" — unik per Adjustment (idempotensi)
	Date         time.Time
	PartyName    string
	CategoryName string
	Description  string
	// Lines adalah alokasi per kandang & kelompok produk; Amount BERTANDA (negatif = pengurang) dan ≠ 0.
	// Jumlahnya menjadi total_amount entri dan ikut dijumlahkan Pendapatan & Profitabilitas.
	Lines []RevenueLine
}

// PostCorrection menulis pendapatan koreksi (source = 'system', status posted) dalam transaksi pemanggil
// (q = d.Q(ctx)). Berbeda dari PostRevenue: tanpa invoice dan nominal boleh negatif.
//   - Idempoten per in.SourceRef: pemanggilan ulang mengembalikan entri yang sama tanpa mengubahnya.
//   - Nomor REV-YYYY-MM-NNNN dari docseq menurut bulan in.Date (tanggal efektif di periode terbuka).
//   - Pemanggil memeriksa periode tertutup (period.IsClosed) seperti PostRevenue.
//
// Tidak mengubah perilaku PostRevenue/VoidRevenue.
func PostCorrection(ctx context.Context, q db.Querier, in CorrectionInput) (revenueID, number string, err error) {
	var total int64
	bad := in.FarmID == "" || strings.TrimSpace(in.SourceRef) == "" || in.Date.IsZero() ||
		strings.TrimSpace(in.PartyName) == "" || strings.TrimSpace(in.CategoryName) == "" || len(in.Lines) == 0
	for _, l := range in.Lines {
		if l.Amount == 0 || !validGroup(l.ProductGroup) || (l.PenID != "" && !isUUID(l.PenID)) {
			bad = true
		}
		total += l.Amount
	}
	if bad || total == 0 {
		return "", "", fmt.Errorf("keuangan: CorrectionInput tidak valid (farm, source_ref, tanggal, pihak, kategori, baris alokasi ≠ 0 dengan product_group sah, total ≠ 0 wajib)")
	}

	err = q.QueryRow(ctx, `SELECT id::text, number FROM revenues WHERE farm_id = $1 AND source_ref = $2 FOR UPDATE`, in.FarmID, in.SourceRef).Scan(&revenueID, &number)
	if err == nil {
		return revenueID, number, nil
	}
	if !db.IsNoRows(err) {
		return "", "", err
	}
	number, err = docseq.Next(ctx, q, in.FarmID, "REV", in.Date)
	if err != nil {
		return "", "", err
	}
	revenueID = id.New()
	tag, err := q.Exec(ctx, `INSERT INTO revenues (id, farm_id, number, date, status, source, source_ref, party_name, category_name, description, total_amount)
		VALUES ($1, $2, $3, $4, 'posted', 'system', $5, $6, $7, NULLIF($8, ''), $9)
		ON CONFLICT (farm_id, source_ref) WHERE source_ref IS NOT NULL DO NOTHING`,
		revenueID, in.FarmID, number, in.Date, in.SourceRef, in.PartyName, in.CategoryName, in.Description, total)
	if err != nil {
		return "", "", err
	}
	if tag.RowsAffected() == 0 {
		// Balapan: transaksi lain memposting SourceRef yang sama dan baru commit — kembalikan pemenangnya.
		return PostCorrection(ctx, q, in)
	}
	for _, l := range in.Lines {
		var pen any
		if l.PenID != "" {
			pen = l.PenID
		}
		if _, err = q.Exec(ctx, `INSERT INTO revenue_lines (id, farm_id, revenue_id, pen_id, product_group, amount) VALUES ($1, $2, $3, $4, $5, $6)`,
			id.New(), in.FarmID, revenueID, pen, l.ProductGroup, l.Amount); err != nil {
			return "", "", err
		}
	}
	return revenueID, number, nil
}
