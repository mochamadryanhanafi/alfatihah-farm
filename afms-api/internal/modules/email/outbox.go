package email

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"time"

	"afms-api/internal/platform/db"
	"afms-api/internal/platform/id"
	"afms-api/internal/platform/secret"
)

const (
	messageLabel = "afms-email-outbox-v1"
	pollEvery    = 3 * time.Second
	maxAttempts  = 5
	keepRows     = 30 * 24 * time.Hour
)

// Enqueue menitipkan email ke antrean dalam transaksi pemanggil: batal bila transaksinya batal, dan tidak hilang bila server
// mati setelahnya. Tidak melakukan apa pun selama email belum aktif.
func (s *Service) Enqueue(ctx context.Context, kind string, m Message, expires time.Time) error {
	if ok, err := s.Active(ctx); err != nil || !ok {
		return err
	}
	plain, err := json.Marshal(m)
	if err != nil {
		return err
	}
	sealed, err := secret.Seal(s.set.SealKey, messageLabel, plain)
	if err != nil {
		return err
	}
	now := s.now()
	_, err = s.db.Q(ctx).Exec(ctx, `INSERT INTO email_outbox (id, kind, sealed_message, created_at, next_attempt_at, expires_at) VALUES ($1, $2, $3, $4, $4, $5)`,
		id.New(), kind, sealed, now, expires)
	return err
}

// Start menjalankan pengirim antrean sampai ctx selesai atau stop dipanggil.
func (s *Service) Start(ctx context.Context) (stop func()) {
	ctx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		// Memeriksa kunci saat start: bila berganti, email langsung dianggap tidak aktif (lihat account).
		if _, err := s.account(ctx); err != nil && !errors.Is(err, ErrInactive) && ctx.Err() == nil {
			slog.Warn("email: pengaturan tidak dapat dipakai", "err", err)
		}
		t := time.NewTicker(pollEvery)
		defer t.Stop()
		var cleaned time.Time
		for {
			for {
				more, err := s.ProcessOne(ctx)
				if err != nil && ctx.Err() == nil {
					slog.Error("email: antrean gagal diproses", "err", err)
				}
				if err != nil || !more {
					break
				}
			}
			if now := s.now(); now.Sub(cleaned) > time.Hour {
				cleaned = now
				if err := s.cleanup(ctx, now); err != nil && ctx.Err() == nil {
					slog.Error("email: pembersihan gagal", "err", err)
				}
			}
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
	var once sync.Once
	return func() { once.Do(func() { cancel(); wg.Wait() }) }
}

// ProcessOne mengirim satu email yang sudah waktunya; more=false bila tidak ada. Percobaan berikutnya dijadwalkan sebelum
// mengirim, sehingga email tetap diulang bila server mati di tengah jalan.
func (s *Service) ProcessOne(ctx context.Context) (more bool, err error) {
	now, pool := s.now(), s.db.Pool()
	if _, err := pool.Exec(ctx, `UPDATE email_outbox SET failed_at = $1, sealed_message = NULL WHERE sent_at IS NULL AND failed_at IS NULL AND expires_at <= $1`, now); err != nil {
		return false, err
	}
	if ok, err := s.Active(ctx); err != nil || !ok {
		return false, err
	}
	var oid string
	var sealed []byte
	var attempts int
	err = pool.QueryRow(ctx, `UPDATE email_outbox SET attempts = attempts + 1, next_attempt_at = $1::timestamptz + interval '1 minute' * power(2, attempts)
		WHERE id = (SELECT id FROM email_outbox WHERE sent_at IS NULL AND failed_at IS NULL AND next_attempt_at <= $1
			ORDER BY next_attempt_at LIMIT 1 FOR UPDATE SKIP LOCKED)
		RETURNING id::text, sealed_message, attempts`, now).Scan(&oid, &sealed, &attempts)
	if db.IsNoRows(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var m Message
	plain, serr := secret.Open(s.set.SealKey, messageLabel, sealed)
	if serr == nil {
		serr = json.Unmarshal(plain, &m)
	}
	unreadable := serr != nil
	if !unreadable {
		serr = s.Send(ctx, m)
	}
	var se *SendError
	switch {
	case serr == nil:
		_, err = pool.Exec(context.WithoutCancel(ctx), `UPDATE email_outbox SET sent_at = $2, sealed_message = NULL WHERE id = $1`, oid, s.now())
	case unreadable, errors.As(serr, &se) && se.Permanent, attempts >= maxAttempts:
		_, err = pool.Exec(context.WithoutCancel(ctx), `UPDATE email_outbox SET failed_at = $2, sealed_message = NULL WHERE id = $1`, oid, s.now())
	}
	return true, err
}

func (s *Service) cleanup(ctx context.Context, now time.Time) error {
	if _, err := s.db.Pool().Exec(ctx, `DELETE FROM email_outbox WHERE created_at < $1`, now.Add(-keepRows)); err != nil {
		return err
	}
	_, err := s.db.Pool().Exec(ctx, `DELETE FROM email_codes WHERE created_at < $1`, now.Add(-24*time.Hour))
	return err
}
