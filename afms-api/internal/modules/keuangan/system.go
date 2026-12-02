package keuangan

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/id"
)

// ErrRevenueVoided dikembalikan PostRevenue bila pendapatan untuk SourceRef itu sudah dibatalkan (void):
// invoice yang dibatalkan tidak boleh kembali menjadi pendapatan lewat posting ulang.
var ErrRevenueVoided = errors.New("keuangan: pendapatan sumber ini sudah dibatalkan (void)")

var uuidRE = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func isUUID(s string) bool { return uuidRE.MatchString(s) }

func validGroup(g string) bool {
	for _, v := range ProductGroups {
		if v == g {
			return true
		}
	}
	return false
}

// PostRevenue memposting (atau memperbarui) pendapatan dari invoice dalam transaksi pemanggil (q = d.Q(ctx)).
// Dipanggil domain Penjualan (lewat adaptor koordinator) saat invoice terbit/berubah — mirip expense.PostSystem.
//   - Idempoten per in.SourceRef: posting ulang memperbarui baris yang sama (tanggal, pihak, kategori,
//     keterangan, total, alokasi) dan mengembalikan id/nomor yang sama.
//   - Bila pendapatan itu sudah void, mengembalikan ErrRevenueVoided (tidak dihidupkan lagi).
//   - Pemanggil memeriksa periode tertutup lebih dulu (period.IsClosed), seperti expense.PostSystem.
//   - Nomor dari docseq (REV-YYYY-MM-NNNN) memakai bulan tanggal pertama kali diposting; tidak berubah
//     bila tanggal dipindah ke bulan lain.
func PostRevenue(ctx context.Context, q db.Querier, in RevenueInput) (revenueID, number string, err error) {
	var total int64
	bad := in.FarmID == "" || in.SourceRef == "" || in.Date.IsZero() || strings.TrimSpace(in.PartyName) == "" ||
		strings.TrimSpace(in.CategoryName) == "" || in.InvoiceID == "" || in.InvoiceNumber == "" || len(in.Lines) == 0
	for _, l := range in.Lines {
		if l.Amount <= 0 || !validGroup(l.ProductGroup) || (l.PenID != "" && !isUUID(l.PenID)) {
			bad = true
		}
		total += l.Amount
	}
	if bad || !isUUID(in.InvoiceID) {
		return "", "", fmt.Errorf("keuangan: RevenueInput tidak valid (farm, source_ref, tanggal, pihak, kategori, invoice, baris alokasi > 0 dengan product_group sah wajib)")
	}

	var status string
	err = q.QueryRow(ctx, `SELECT id, number, status FROM revenues WHERE farm_id = $1 AND source_ref = $2 FOR UPDATE`,
		in.FarmID, in.SourceRef).Scan(&revenueID, &number, &status)
	switch {
	case err == nil:
		if status == StatusVoid {
			return "", "", ErrRevenueVoided
		}
		if _, err = q.Exec(ctx, `UPDATE revenues SET date = $2, party_name = $3, category_name = $4, description = NULLIF($5, ''),
				total_amount = $6, invoice_id = $7, invoice_number = $8, updated_at = now() WHERE id = $1`,
			revenueID, in.Date, in.PartyName, in.CategoryName, in.Description, total, in.InvoiceID, in.InvoiceNumber); err != nil {
			return "", "", err
		}
		if _, err = q.Exec(ctx, `DELETE FROM revenue_lines WHERE revenue_id = $1`, revenueID); err != nil {
			return "", "", err
		}
	case db.IsNoRows(err):
		number, err = docseq.Next(ctx, q, in.FarmID, "REV", in.Date)
		if err != nil {
			return "", "", err
		}
		revenueID = id.New()
		tag, err := q.Exec(ctx, `INSERT INTO revenues (id, farm_id, number, date, status, source, source_ref, party_name, category_name,
				description, total_amount, invoice_id, invoice_number)
			VALUES ($1, $2, $3, $4, 'posted', 'invoice', $5, $6, $7, NULLIF($8, ''), $9, $10, $11)
			ON CONFLICT (farm_id, source_ref) WHERE source_ref IS NOT NULL DO NOTHING`,
			revenueID, in.FarmID, number, in.Date, in.SourceRef, in.PartyName, in.CategoryName, in.Description, total, in.InvoiceID, in.InvoiceNumber)
		if err != nil {
			return "", "", err
		}
		if tag.RowsAffected() == 0 {
			// Balapan: transaksi lain memposting SourceRef yang sama dan baru commit. Nomor di atas ikut terpakai
			// (boleh bolong); ambil baris pemenang dan perbarui seperti jalur "sudah ada".
			return PostRevenue(ctx, q, in)
		}
	default:
		return "", "", err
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

// VoidRevenue membatalkan pendapatan karena invoice sumbernya dibatalkan. Tidak ada galat bila tidak ada
// atau sudah void. Pendapatan void tetap tampil di daftar tetapi tidak dihitung di total maupun Profitabilitas.
func VoidRevenue(ctx context.Context, q db.Querier, farmID, sourceRef, reason string) error {
	_, err := q.Exec(ctx, `UPDATE revenues SET status = 'void', void_reason = NULLIF($3, ''), voided_at = now(), updated_at = now()
		WHERE farm_id = $1 AND source_ref = $2 AND status = 'posted'`, farmID, sourceRef, reason)
	return err
}

// PostLedger mencatat mutasi kewajiban ke mitra dalam transaksi pemanggil dan mengembalikan id entri.
// Baris mitra dikunci (FOR UPDATE) agar saldo berjalan konsisten saat ada dua pencatat bersamaan.
// Dengan in.SourceRef terisi, pemanggilan ulang mengembalikan entri yang sama tanpa menggandakan.
// Mobile hanya membaca; fungsi ini untuk modul web/domain lain dan seed. Galat bila mitra tidak ada di farm itu.
func PostLedger(ctx context.Context, q db.Querier, in LedgerInput) (entryID string, err error) {
	if in.FarmID == "" || !isUUID(in.PartnerID) || in.Date.IsZero() || strings.TrimSpace(in.Description) == "" || in.Amount <= 0 ||
		(in.Direction != DirIncrease && in.Direction != DirDecrease) {
		return "", fmt.Errorf("keuangan: LedgerInput tidak valid (farm, partner, tanggal, keterangan, arah, nominal > 0 wajib)")
	}
	var locked string
	if err = q.QueryRow(ctx, `SELECT id FROM partners WHERE id = $1 AND farm_id = $2 FOR UPDATE`, in.PartnerID, in.FarmID).Scan(&locked); err != nil {
		if db.IsNoRows(err) {
			return "", fmt.Errorf("keuangan: mitra tidak ditemukan di farm ini")
		}
		return "", err
	}
	if in.SourceRef != "" {
		err = q.QueryRow(ctx, `SELECT id FROM partner_ledger_entries WHERE farm_id = $1 AND source_ref = $2`, in.FarmID, in.SourceRef).Scan(&entryID)
		if err == nil {
			return entryID, nil
		}
		if !db.IsNoRows(err) {
			return "", err
		}
	}
	var balance int64
	if err = q.QueryRow(ctx, `SELECT balance_after_amount FROM partner_ledger_entries WHERE farm_id = $1 AND partner_id = $2 ORDER BY seq DESC LIMIT 1`,
		in.FarmID, in.PartnerID).Scan(&balance); err != nil && !db.IsNoRows(err) {
		return "", err
	}
	if in.Direction == DirIncrease {
		balance += in.Amount
	} else {
		balance -= in.Amount
	}
	var ref any
	if in.SourceRef != "" {
		ref = in.SourceRef
	}
	entryID = id.New()
	_, err = q.Exec(ctx, `INSERT INTO partner_ledger_entries (id, farm_id, partner_id, date, description, direction, amount, balance_after_amount, source_ref)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		entryID, in.FarmID, in.PartnerID, in.Date, in.Description, in.Direction, in.Amount, balance, ref)
	return entryID, err
}
