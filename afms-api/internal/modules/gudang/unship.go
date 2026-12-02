package gudang

import (
	"context"

	"afms-api/internal/platform/apperr"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
)

// UnshipCarcass mengembalikan karkas yang tadinya ditandai terkirim (`shipped`) karena pengiriman dibatalkan:
// status kembali `stored` (bila karkas sudah punya stok produk — lokasi mengikuti stok itu) atau `fresh` (belum
// masuk cold storage). Pengembalian BOBOT ke saldo stok dilakukan pemanggil lewat Inventory.Return.
// Idempoten: karkas yang tidak `shipped` dibiarkan (mengembalikan false). Dalam transaksi pemanggil; mengunci
// baris karkas. 404 bila karkas tidak ada di farm.
func (i *Inventory) UnshipCarcass(ctx context.Context, farmID, carcassID string) (bool, error) {
	if !id.Valid(carcassID) {
		return false, apperr.NotFound()
	}
	q := i.s.st.d.Q(ctx)
	var status string
	var stockID *string
	err := q.QueryRow(ctx, `SELECT status, product_stock_id::text FROM carcasses WHERE farm_id = $1 AND id = $2 FOR UPDATE`, farmID, carcassID).Scan(&status, &stockID)
	if err != nil {
		if db.IsNoRows(err) {
			return false, apperr.NotFound()
		}
		return false, apperr.Internal(err)
	}
	if status != CarcassShipped {
		return false, nil
	}
	if stockID == nil {
		_, err = q.Exec(ctx, `UPDATE carcasses SET status = 'fresh', location_id = NULL, updated_at = now() WHERE id = $1`, carcassID)
	} else {
		_, err = q.Exec(ctx, `UPDATE carcasses SET status = 'stored', location_id = (SELECT location_id FROM product_stocks WHERE id = $2), updated_at = now() WHERE id = $1`,
			carcassID, *stockID)
	}
	if err != nil {
		return false, apperr.Internal(err)
	}
	return true, nil
}
