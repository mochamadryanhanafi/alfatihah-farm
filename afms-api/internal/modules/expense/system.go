package expense

import (
	"context"
	"fmt"
	"time"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/docseq"
	"afms-api/internal/platform/id"
)

// SystemInput adalah biaya yang diposting otomatis oleh modul lain (pembelian stok, pakan, pemotongan,
// pembelian ternak, gaji, …). Hanya-baca di API (hanya dikoreksi dari transaksi sumbernya).
type SystemInput struct {
	FarmID      string
	Date        time.Time // tanggal kalender farm
	Group       string    // salah satu Groups ("feed", "purchase", …); menentukan kategori bawaan
	Amount      int64     // rupiah > 0
	Description string
	// SourceRef WAJIB dan unik per transaksi sumber, mis. "stock-purchase-<uuid>". Memposting ulang dengan
	// SourceRef sama MEMPERBARUI tanggal/nominal/keterangan (idempoten), tidak membuat baris baru.
	SourceRef                                            string
	SupplierID, PenID, LivestockID, PartnerID, ProductID string // opsional (uuid)
}

// PostSystem memposting (atau memperbarui) biaya sistem dalam transaksi pemanggil (q = d.Q(ctx)).
// Pemanggil memeriksa periode tertutup lebih dulu (period.IsClosed). Mengembalikan id dan nomor biaya.
func PostSystem(ctx context.Context, q db.Querier, in SystemInput) (expenseID, number string, err error) {
	if in.FarmID == "" || in.SourceRef == "" || in.Amount <= 0 || !Groups[in.Group] {
		return "", "", fmt.Errorf("expense: SystemInput tidak valid (farm, source_ref, amount > 0, group wajib)")
	}
	catID, err := defaultCategory(ctx, q, in.FarmID, in.Group)
	if err != nil {
		return "", "", err
	}
	// Sudah ada? perbarui.
	err = q.QueryRow(ctx, `UPDATE expenses SET date = $3, category_id = $4, amount = $5, description = NULLIF($6, ''),
			supplier_id = $7, pen_id = $8, livestock_id = $9, partner_id = $10, product_id = $11,
			status = 'posted', void_reason = NULL, voided_at = NULL, version = version + 1, updated_at = now()
		WHERE farm_id = $1 AND source = 'system' AND source_ref = $2
		RETURNING id, number`,
		in.FarmID, in.SourceRef, in.Date, catID, in.Amount, in.Description,
		nilIfEmpty(in.SupplierID), nilIfEmpty(in.PenID), nilIfEmpty(in.LivestockID), nilIfEmpty(in.PartnerID), nilIfEmpty(in.ProductID)).
		Scan(&expenseID, &number)
	if err == nil {
		return expenseID, number, nil
	}
	if !db.IsNoRows(err) {
		return "", "", err
	}
	number, err = docseq.Next(ctx, q, in.FarmID, "BIAYA", in.Date)
	if err != nil {
		return "", "", err
	}
	expenseID = id.New()
	_, err = q.Exec(ctx, `INSERT INTO expenses (id, farm_id, number, date, status, source, source_ref, category_id, amount, description,
			supplier_id, pen_id, livestock_id, partner_id, product_id)
		VALUES ($1, $2, $3, $4, 'posted', 'system', $5, $6, $7, NULLIF($8, ''), $9, $10, $11, $12, $13)`,
		expenseID, in.FarmID, number, in.Date, in.SourceRef, catID, in.Amount, in.Description,
		nilIfEmpty(in.SupplierID), nilIfEmpty(in.PenID), nilIfEmpty(in.LivestockID), nilIfEmpty(in.PartnerID), nilIfEmpty(in.ProductID))
	return expenseID, number, err
}

// VoidSystem membatalkan biaya sistem karena transaksi sumbernya dibatalkan/dihapus. Tidak ada galat bila tidak ada.
func VoidSystem(ctx context.Context, q db.Querier, farmID, sourceRef, reason string) error {
	_, err := q.Exec(ctx, `UPDATE expenses SET status = 'void', void_reason = $3, voided_at = now(), version = version + 1, updated_at = now()
		WHERE farm_id = $1 AND source = 'system' AND source_ref = $2 AND status = 'posted'`, farmID, sourceRef, reason)
	return err
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

var groupLabel = map[string]string{
	"purchase": "Pembelian", "feed": "Pakan", "medical": "Kesehatan", "slaughter": "Pemotongan",
	"transport": "Transport", "labor": "Tenaga Kerja", "operational": "Operasional", "other": "Lainnya",
}

// defaultCategory memilih kategori aktif pertama (menurut nama) pada kelompok itu; bila farm belum punya,
// membuat kategori bawaan "<Kelompok> (Sistem)".
func defaultCategory(ctx context.Context, q db.Querier, farmID, group string) (string, error) {
	var cid string
	err := q.QueryRow(ctx, `SELECT id FROM expense_categories WHERE farm_id = $1 AND "group" = $2 AND is_active ORDER BY name LIMIT 1`, farmID, group).Scan(&cid)
	if err == nil {
		return cid, nil
	}
	if !db.IsNoRows(err) {
		return "", err
	}
	cid = id.New()
	_, err = q.Exec(ctx, `INSERT INTO expense_categories (id, farm_id, name, "group") VALUES ($1, $2, $3, $4)`, cid, farmID, groupLabel[group]+" (Sistem)", group)
	return cid, err
}
