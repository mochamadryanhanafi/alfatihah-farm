// Package period memeriksa periode akuntansi. Mutasi bertanggal di periode "closed" ditolak (422 period_closed).
package period

import (
	"context"
	"time"

	"afms-api/internal/platform/db"
)

// IsClosed melaporkan apakah bulan dari `date` sudah ditutup. Periode yang belum punya baris = terbuka.
// Di dalam transaksi, baris periode dikunci FOR SHARE sampai commit: penutupan periode (UPDATE) menunggu
// transaksi yang sedang memposting, dan sebaliknya — tidak ada posting lolos ke periode yang baru ditutup.
func IsClosed(ctx context.Context, q db.Querier, farmID string, date time.Time) (bool, error) {
	var status string
	lock := ""
	if db.InTransaction(ctx) {
		lock = " FOR SHARE"
	}
	err := q.QueryRow(ctx, `SELECT status FROM accounting_periods WHERE farm_id = $1 AND year = $2 AND month = $3`+lock,
		farmID, date.Year(), int(date.Month())).Scan(&status)
	if err != nil {
		if db.IsNoRows(err) {
			return false, nil
		}
		return false, err
	}
	return status == "closed", nil
}
