// Package idem menyimpan hasil permintaan ber-Idempotency-Key (docs/API-CONVENTIONS.md §7).
package idem

import (
	"context"
	"sync"
	"time"
)

// Record adalah respons tersimpan untuk satu kunci.
type Record struct {
	BodyHash    string // hash body permintaan pertama
	Done        bool   // false = masih diproses
	Status      int
	ContentType string
	Body        []byte
	ExpiresAt   time.Time
}

// Store adalah penyimpanan kunci idempotensi. Implementasi produksi: tabel
// idempotency_keys di PostgreSQL (lihat migrations/0001_core.sql).
type Store interface {
	// Begin mendaftarkan kunci. Bila kunci sudah ada, mengembalikan record yang ada dan existed=true.
	Begin(ctx context.Context, key, bodyHash string, ttl time.Duration) (rec Record, existed bool, err error)
	// Finish menyimpan respons akhir.
	Finish(ctx context.Context, key string, status int, contentType string, body []byte) error
	// Abort menghapus kunci yang gagal diproses (5xx) agar boleh dicoba lagi.
	Abort(ctx context.Context, key string) error
}

// Memory adalah Store di memori untuk pengembangan dan pengujian (satu proses saja).
type Memory struct {
	mu   sync.Mutex
	data map[string]Record
	now  func() time.Time
}

func NewMemory() *Memory { return &Memory{data: map[string]Record{}, now: time.Now} }

func (m *Memory) Begin(_ context.Context, key, bodyHash string, ttl time.Duration) (Record, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	if rec, ok := m.data[key]; ok && rec.ExpiresAt.After(now) {
		return rec, true, nil
	}
	rec := Record{BodyHash: bodyHash, ExpiresAt: now.Add(ttl)}
	m.data[key] = rec
	return rec, false, nil
}

func (m *Memory) Finish(_ context.Context, key string, status int, contentType string, body []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec := m.data[key]
	rec.Done, rec.Status, rec.ContentType, rec.Body = true, status, contentType, body
	m.data[key] = rec
	return nil
}

func (m *Memory) Abort(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, key)
	return nil
}
