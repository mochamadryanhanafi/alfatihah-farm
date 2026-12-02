package idem

import (
	"context"
	"time"

	"afms-api/internal/platform/db"
)

// Postgres menyimpan kunci idempotensi di tabel idempotency_keys.
//
// Begin berjalan di luar transaksi permintaan (autocommit) agar permintaan kembar langsung melihat
// kunci "sedang diproses" (409). Finish memakai d.Q(ctx): bila dipanggil di dalam transaksi permintaan,
// pencatatan respons ikut commit bersama efek handler.
type Postgres struct{ d *db.DB }

func NewPostgres(d *db.DB) *Postgres { return &Postgres{d: d} }

func (p *Postgres) Begin(ctx context.Context, key, bodyHash string, ttl time.Duration) (Record, bool, error) {
	q := p.d.Q(ctx)
	// Kunci kedaluwarsa dianggap tidak ada.
	if _, err := q.Exec(ctx, `DELETE FROM idempotency_keys WHERE key = $1 AND expires_at <= now()`, key); err != nil {
		return Record{}, false, err
	}
	tag, err := q.Exec(ctx, `INSERT INTO idempotency_keys (key, body_hash, expires_at) VALUES ($1, $2, now() + $3 * interval '1 second')
		ON CONFLICT (key) DO NOTHING`, key, bodyHash, ttl.Seconds())
	if err != nil {
		return Record{}, false, err
	}
	if tag.RowsAffected() == 1 {
		return Record{BodyHash: bodyHash, ExpiresAt: time.Now().Add(ttl)}, false, nil
	}
	var (
		rec    Record
		status *int
		ct     *string
		body   []byte
	)
	err = q.QueryRow(ctx, `SELECT body_hash, status, content_type, body, expires_at FROM idempotency_keys WHERE key = $1`, key).
		Scan(&rec.BodyHash, &status, &ct, &body, &rec.ExpiresAt)
	if err != nil {
		if db.IsNoRows(err) { // dihapus bersamaan (Abort): perlakukan sebagai baru berikutnya
			return Record{BodyHash: bodyHash}, false, nil
		}
		return Record{}, false, err
	}
	if status != nil {
		rec.Done, rec.Status, rec.Body = true, *status, body
		if ct != nil {
			rec.ContentType = *ct
		}
	}
	return rec, true, nil
}

func (p *Postgres) Finish(ctx context.Context, key string, status int, contentType string, body []byte) error {
	_, err := p.d.Q(ctx).Exec(ctx, `UPDATE idempotency_keys SET status = $2, content_type = $3, body = $4 WHERE key = $1`, key, status, contentType, body)
	return err
}

func (p *Postgres) Abort(ctx context.Context, key string) error {
	_, err := p.d.Q(ctx).Exec(ctx, `DELETE FROM idempotency_keys WHERE key = $1`, key)
	return err
}

// PurgeExpired menghapus kunci kedaluwarsa (dipanggil berkala oleh pekerjaan latar).
func (p *Postgres) PurgeExpired(ctx context.Context) (int64, error) {
	tag, err := p.d.Q(ctx).Exec(ctx, `DELETE FROM idempotency_keys WHERE expires_at <= now()`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
