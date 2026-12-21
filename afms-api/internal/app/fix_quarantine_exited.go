package app

import (
	"context"
	"fmt"
	"time"

	"afms-api/internal/platform/db"
)

// FixQuarantineReport adalah hasil CloseExitedQuarantines (dry-run maupun commit).
type FixQuarantineReport struct {
	Committed bool
	// Karantina aktif milik ternak yang sudah keluar, per status ternak (dead, sold_alive, …).
	ByStatus map[string]int
	// Ditutup (atau akan ditutup) sebagai 'dead' / 'cleared'.
	ToDead, ToCleared int
	// Ternak sudah tidak aktif tetapi tidak punya catatan keluar → tanggal tutup tidak diketahui; dilewati.
	SkippedNoExit int
}

// endNotesExited dicatat pada karantina yang ditutup oleh perapian ini (teks internal, terlihat di detail karantina).
const endNotesExited = "Ditutup otomatis saat merapikan data impor: ternak sudah keluar dari farm sebelum karantina diakhiri."

// CloseExitedQuarantines menutup karantina berstatus 'active' milik ternak yang sudah tidak aktif (mati, terjual,
// dipotong, …) — meniru alur keluar di aplikasi (ternak.service_exit): status 'dead' bila ternak mati, selain itu
// 'cleared'; tanggal selesai = tanggal keluar (tidak lebih awal dari tanggal mulai); tanda karantina pada ternak
// dikosongkan. Ternak tanpa catatan keluar dilewati (tanggal tidak ditebak). Hanya farm `farmID`.
func CloseExitedQuarantines(ctx context.Context, d *db.DB, farmID string, commit bool) (FixQuarantineReport, error) {
	var rep FixQuarantineReport
	if commit {
		err := d.InTx(ctx, func(ctx context.Context) error {
			var err error
			rep, err = closeExitedQuarantines(ctx, d.Q(ctx), farmID, true)
			return err
		})
		return rep, err
	}
	return closeExitedQuarantines(ctx, d.Q(ctx), farmID, false)
}

func closeExitedQuarantines(ctx context.Context, q db.Querier, farmID string, commit bool) (FixQuarantineReport, error) {
	rep := FixQuarantineReport{ByStatus: map[string]int{}}
	rows, err := q.Query(ctx, `SELECT q.id::text, l.id::text, l.status, q.start_date, x.category, x.date
		FROM quarantines q
		JOIN livestock l ON l.id = q.livestock_id
		LEFT JOIN livestock_exits x ON x.livestock_id = l.id
		WHERE q.farm_id = $1 AND q.status = 'active' AND l.status <> 'active'
		ORDER BY q.start_date, q.id`, farmID)
	if err != nil {
		return rep, err
	}
	type item struct {
		qID, lID, status string
		start            time.Time
		category         *string
		exitDate         *time.Time
	}
	var items []item
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.qID, &it.lID, &it.status, &it.start, &it.category, &it.exitDate); err != nil {
			rows.Close()
			return rep, err
		}
		items = append(items, it)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return rep, err
	}

	for _, it := range items {
		rep.ByStatus[it.status]++
		if it.exitDate == nil {
			rep.SkippedNoExit++
			continue
		}
		qs := "cleared"
		if it.status == "dead" || (it.category != nil && *it.category == "dead") {
			qs = "dead"
		}
		end := *it.exitDate
		if end.Before(it.start) {
			end = it.start
		}
		if qs == "dead" {
			rep.ToDead++
		} else {
			rep.ToCleared++
		}
		if !commit {
			continue
		}
		if _, err := q.Exec(ctx, `UPDATE quarantines SET status = $2, end_date = $3, end_notes = $4, updated_at = now()
			WHERE id = $1 AND status = 'active'`, it.qID, qs, end, endNotesExited); err != nil {
			return rep, fmt.Errorf("tutup karantina %s: %w", it.qID, err)
		}
		if _, err := q.Exec(ctx, `UPDATE livestock SET is_quarantined = false, active_quarantine_id = NULL, updated_at = now()
			WHERE id = $1 AND status <> 'active'`, it.lID); err != nil {
			return rep, fmt.Errorf("tanda karantina ternak %s: %w", it.lID, err)
		}
	}
	rep.Committed = commit
	return rep, nil
}
