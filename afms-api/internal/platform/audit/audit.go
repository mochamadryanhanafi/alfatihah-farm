// Package audit menulis jejak audit ke tabel audit_log dalam transaksi yang sama dengan mutasinya.
package audit

import (
	"context"
	"encoding/json"

	"afms-api/internal/platform/auth"
	"afms-api/internal/platform/db"
	"afms-api/internal/platform/httpx"
	"afms-api/internal/platform/id"
)

// Entry adalah satu baris audit. Changes = field yang berubah {nama: {"old": …, "new": …}}; JANGAN memuat
// data pribadi mentah atau nominal di teks bebas.
type Entry struct {
	Action     string // 'expense.create', 'sales_order.submit', …
	EntityType string
	EntityID   string
	Changes    map[string]any
}

// Write mencatat Entry. farm/user/request_id diambil dari ctx (Principal + header permintaan).
func Write(ctx context.Context, q db.Querier, e Entry) error {
	var farmID, userID *string
	if p := auth.From(ctx); p != nil {
		if p.FarmID != "" {
			farmID = &p.FarmID
		}
		if p.UserID != "" {
			userID = &p.UserID
		}
	}
	var changes []byte
	if len(e.Changes) > 0 {
		b, err := json.Marshal(e.Changes)
		if err != nil {
			return err
		}
		changes = b
	}
	var entityID *string
	if e.EntityID != "" {
		entityID = &e.EntityID
	}
	_, err := q.Exec(ctx, `INSERT INTO audit_log (id, farm_id, user_id, action, entity_type, entity_id, changes, request_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		id.New(), farmID, userID, e.Action, e.EntityType, entityID, changes, httpx.RequestID(ctx))
	return err
}
