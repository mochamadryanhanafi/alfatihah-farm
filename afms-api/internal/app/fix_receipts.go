package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"afms-api/internal/modules/penjualan"
	"afms-api/internal/platform/audit"
	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/rbac"
)

// FixReceipts — `api fix-receipts [--commit]`: merapikan kwitansi lama ke aturan "kwitansi per pembayaran" (05 §3).
//
// Untuk setiap kwitansi lama yang masih aktif (tanpa payment_id):
//   - DITAUTKAN bila invoice-nya punya tepat satu pembayaran posted dengan nominal sama persis dan pembayaran itu belum
//     punya kwitansi → kwitansi tetap dengan nomornya, hanya diberi tautan pembayaran + terbilang nominalnya.
//   - selain itu DIBATALKAN (is_void + alasan; nomor tetap tercatat untuk jejak audit).
//
// Lalu setiap pembayaran posted yang belum punya kwitansi aktif mendapat kwitansi BARU (nominal = pembayaran,
// tanggal = tanggal bayar). Tidak ada yang dihapus. Satu transaksi; pratinjau = jalankan lalu rollback.
type FixReceiptsReport struct {
	Committed bool
	Linked    []string // "KW-… ↔ BAYAR-… (INV-…)"
	Voided    []string // "KW-… (INV-…): alasan"
	Issued    []string // "KW-… untuk BAYAR-… (INV-…)"
	// Total nominal (rupiah) kwitansi aktif sebelum & sesudah; sesudah = Σ pembayaran posted yang berkwitansi.
	ActiveBefore, ActiveAfter int64
	PostedPayments            int64
}

const fixReceiptsVoidReason = "Kwitansi lama (terbit dari sales order, nominal = total invoice). Diganti kwitansi per pembayaran sesuai aturan baru."

var errFixReceiptsDryRun = errors.New("pratinjau fix-receipts: rollback")

// FixReceipts menjalankan perapian untuk farmID; actorEmail = akun aktif farm itu (dicatat di audit).
func FixReceipts(ctx context.Context, d *db.DB, farmID, actorEmail string, commit bool) (*FixReceiptsReport, error) {
	rep := &FixReceiptsReport{}
	err := d.InTx(ctx, func(ctx context.Context) error {
		q := d.Q(ctx)
		var actorID, actorName string
		if err := q.QueryRow(ctx, `SELECT u.id::text, u.display_name FROM users u JOIN farm_members fm ON fm.user_id = u.id AND fm.farm_id = $1 AND fm.is_active
			WHERE lower(u.email) = lower($2) AND u.is_active`, farmID, actorEmail).Scan(&actorID, &actorName); err != nil {
			if db.IsNoRows(err) {
				return fmt.Errorf("akun %q tidak ditemukan atau bukan anggota aktif farm ini", actorEmail)
			}
			return err
		}
		ctx = auth.WithPrincipal(ctx, &auth.Principal{UserID: actorID, Name: actorName, FarmID: farmID, Permissions: rbac.NewSet("*")})
		q = d.Q(ctx)
		activeSum := func() (int64, error) {
			var n int64
			err := q.QueryRow(ctx, `SELECT coalesce(sum(amount), 0)::bigint FROM receipts WHERE farm_id = $1 AND NOT is_void`, farmID).Scan(&n)
			return n, err
		}
		var err error
		if rep.ActiveBefore, err = activeSum(); err != nil {
			return err
		}

		// 1) kwitansi lama aktif
		type legacy struct {
			id, number, invID, invNumber, invStatus string
			amount                                  int64
		}
		rows, err := q.Query(ctx, `SELECT r.id, r.number, i.id, i.number, i.status, r.amount FROM receipts r JOIN invoices i ON i.id = r.invoice_id
			WHERE r.farm_id = $1 AND r.payment_id IS NULL AND NOT r.is_void ORDER BY r.date, r.number`, farmID)
		if err != nil {
			return err
		}
		var olds []legacy
		for rows.Next() {
			var l legacy
			if err := rows.Scan(&l.id, &l.number, &l.invID, &l.invNumber, &l.invStatus, &l.amount); err != nil {
				rows.Close()
				return err
			}
			olds = append(olds, l)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		for _, l := range olds {
			var payID, payNumber string
			var payAmount int64
			var n int
			if err := q.QueryRow(ctx, `SELECT count(*), coalesce(min(id::text), ''), coalesce(min(number), ''), coalesce(min(amount), 0)::bigint
				FROM payments WHERE invoice_id = $1 AND status = 'posted'`, l.invID).Scan(&n, &payID, &payNumber, &payAmount); err != nil {
				return err
			}
			taken := false
			if n == 1 {
				if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM receipts WHERE payment_id = $1 AND NOT is_void)`, payID).Scan(&taken); err != nil {
					return err
				}
			}
			if l.invStatus != "cancelled" && n == 1 && payAmount == l.amount && !taken {
				if _, err := q.Exec(ctx, `UPDATE receipts SET payment_id = $2, kind = 'payment', amount_in_words = $3 WHERE id = $1`,
					l.id, payID, penjualan.Terbilang(l.amount)); err != nil {
					return err
				}
				if err := audit.Write(ctx, q, audit.Entry{Action: "receipt.link_payment", EntityType: "receipt", EntityID: l.id,
					Changes: map[string]any{"payment": payNumber, "invoice": l.invNumber}}); err != nil {
					return err
				}
				rep.Linked = append(rep.Linked, fmt.Sprintf("%s ↔ %s (%s)", l.number, payNumber, l.invNumber))
				continue
			}
			why := "belum ada pembayaran"
			switch {
			case l.invStatus == "cancelled":
				why = "invoice dibatalkan"
			case n > 1:
				why = fmt.Sprintf("%d pembayaran", n)
			case n == 1 && payAmount != l.amount:
				why = "nominal ≠ pembayaran"
			case n == 1 && taken:
				why = "pembayaran sudah berkwitansi"
			}
			if _, err := q.Exec(ctx, `UPDATE receipts SET is_void = true, void_reason = $2, voided_at = now() WHERE id = $1`, l.id, fixReceiptsVoidReason); err != nil {
				return err
			}
			if err := audit.Write(ctx, q, audit.Entry{Action: "receipt.void", EntityType: "receipt", EntityID: l.id,
				Changes: map[string]any{"reason": fixReceiptsVoidReason, "invoice": l.invNumber}}); err != nil {
				return err
			}
			rep.Voided = append(rep.Voided, fmt.Sprintf("%s (%s): %s", l.number, l.invNumber, why))
		}

		// 2) pembayaran posted tanpa kwitansi aktif → kwitansi baru
		type pay struct {
			id, number, invID, invNumber, outcome, payer, receiver string
			date                                                   time.Time
			amount                                                 int64
		}
		prow, err := q.Query(ctx, `SELECT p.id, p.number, i.id, i.number, p.outcome, c.name, coalesce(p.received_by::text, ''), p.payment_date, p.amount
			FROM payments p JOIN invoices i ON i.id = p.invoice_id JOIN customers c ON c.id = p.customer_id
			WHERE p.farm_id = $1 AND p.status = 'posted'
			  AND NOT EXISTS (SELECT 1 FROM receipts r WHERE r.payment_id = p.id AND NOT r.is_void)
			ORDER BY p.payment_date, p.number`, farmID)
		if err != nil {
			return err
		}
		var pays []pay
		for prow.Next() {
			var x pay
			if err := prow.Scan(&x.id, &x.number, &x.invID, &x.invNumber, &x.outcome, &x.payer, &x.receiver, &x.date, &x.amount); err != nil {
				prow.Close()
				return err
			}
			pays = append(pays, x)
		}
		prow.Close()
		if err := prow.Err(); err != nil {
			return err
		}
		for _, x := range pays {
			num, err := docseq.Next(ctx, q, farmID, "KW", x.date)
			if err != nil {
				return err
			}
			purpose := "Pelunasan Invoice " + x.invNumber
			if x.outcome == "partial" {
				purpose = "Pembayaran sebagian Invoice " + x.invNumber
			}
			rid := id.New()
			var receiver any
			if x.receiver != "" {
				receiver = x.receiver
			}
			if _, err := q.Exec(ctx, `INSERT INTO receipts (id, farm_id, number, invoice_id, payer_name, date, amount, purpose, kind, receiver_id, payment_id, amount_in_words)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'payment',$9,$10,$11)`,
				rid, farmID, num, x.invID, x.payer, x.date, x.amount, purpose, receiver, x.id, penjualan.Terbilang(x.amount)); err != nil {
				return err
			}
			if err := audit.Write(ctx, q, audit.Entry{Action: "receipt.issue", EntityType: "receipt", EntityID: rid,
				Changes: map[string]any{"payment": x.number, "invoice": x.invNumber, "number": num}}); err != nil {
				return err
			}
			rep.Issued = append(rep.Issued, fmt.Sprintf("%s untuk %s (%s)", num, x.number, x.invNumber))
		}

		if rep.ActiveAfter, err = activeSum(); err != nil {
			return err
		}
		if err := q.QueryRow(ctx, `SELECT coalesce(sum(amount), 0)::bigint FROM payments WHERE farm_id = $1 AND status = 'posted'`, farmID).Scan(&rep.PostedPayments); err != nil {
			return err
		}
		if !commit {
			return errFixReceiptsDryRun
		}
		return nil
	})
	if errors.Is(err, errFixReceiptsDryRun) {
		return rep, nil
	}
	if err != nil {
		return nil, err
	}
	rep.Committed = true
	return rep, nil
}
