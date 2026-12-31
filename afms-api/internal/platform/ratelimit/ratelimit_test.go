package ratelimit

import (
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	now := time.Now()
	l := New(func() time.Time { return now })
	for i := 0; i < 3; i++ {
		if w := l.Hit("k", 3); w != 0 {
			t.Fatalf("percobaan %d ditolak", i)
		}
	}
	if w := l.Hit("k", 3); w <= 0 {
		t.Fatal("percobaan ke-4 harus ditolak")
	}
	if w := l.Hit("lain", 3); w != 0 {
		t.Fatal("kunci lain independen")
	}
	now = now.Add(61 * time.Second)
	if w := l.Hit("k", 3); w != 0 {
		t.Fatal("jendela harus bergeser")
	}
}
