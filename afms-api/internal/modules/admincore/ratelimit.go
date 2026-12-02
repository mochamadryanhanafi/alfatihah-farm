package admincore

import (
	"sync"
	"time"
)

// rateLimiter membatasi permintaan per kunci dalam jendela 1 menit (per proses; cukup untuk satu instans API,
// sama seperti pembatas login di modul identity). hit mengembalikan detik tunggu (>0) bila terlampaui.
type rateLimiter struct {
	mu   sync.Mutex
	now  func() time.Time
	hits map[string][]time.Time
}

const rateWindow = time.Minute

func newRateLimiter(now func() time.Time) *rateLimiter {
	if now == nil {
		now = time.Now
	}
	return &rateLimiter{now: now, hits: map[string][]time.Time{}}
}

func (l *rateLimiter) hit(key string, max int) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	kept := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if now.Sub(t) < rateWindow {
			kept = append(kept, t)
		}
	}
	if len(kept) >= max {
		l.hits[key] = kept
		wait := int(rateWindow.Seconds() - now.Sub(kept[0]).Seconds())
		if wait < 1 {
			wait = 1
		}
		return wait
	}
	l.hits[key] = append(kept, now)
	return 0
}
