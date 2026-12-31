// Package ratelimit membatasi permintaan per kunci dalam jendela 1 menit. Per proses: cukup untuk satu instans API,
// sama seperti pembatas login di modul identity.
package ratelimit

import (
	"sync"
	"time"
)

const (
	window  = time.Minute
	maxKeys = 10_000 // di atas ini kunci yang sudah lewat jendela dibuang, agar alamat acak tidak menumpuk di memori
)

type Limiter struct {
	mu   sync.Mutex
	now  func() time.Time
	hits map[string][]time.Time
}

// New membuat Limiter; now nil = time.Now.
func New(now func() time.Time) *Limiter {
	if now == nil {
		now = time.Now
	}
	return &Limiter{now: now, hits: map[string][]time.Time{}}
}

// Hit mencatat satu permintaan; mengembalikan detik tunggu (>0) bila batas terlampaui.
func (l *Limiter) Hit(key string, max int) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if len(l.hits) > maxKeys {
		for k, ts := range l.hits {
			if len(ts) == 0 || now.Sub(ts[len(ts)-1]) >= window {
				delete(l.hits, k)
			}
		}
	}
	kept := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if now.Sub(t) < window {
			kept = append(kept, t)
		}
	}
	if len(kept) >= max {
		l.hits[key] = kept
		wait := int(window.Seconds() - now.Sub(kept[0]).Seconds())
		if wait < 1 {
			wait = 1
		}
		return wait
	}
	l.hits[key] = append(kept, now)
	return 0
}
