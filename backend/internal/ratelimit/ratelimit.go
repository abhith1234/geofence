// Package ratelimit provides a keyed token-bucket limiter.
package ratelimit

import (
	"context"
	"math"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type entry struct {
	lim      *rate.Limiter
	lastSeen time.Time
}

// Limiter hands out one token bucket per key (e.g. per vehicle).
type Limiter struct {
	mu      sync.Mutex
	entries map[string]*entry
	rps     rate.Limit
	burst   int
}

// New returns a limiter, or nil (which allows everything) if rps <= 0.
func New(rps float64, burst int) *Limiter {
	if rps <= 0 || burst < 1 {
		return nil
	}
	return &Limiter{entries: make(map[string]*entry), rps: rate.Limit(rps), burst: burst}
}

// Allow reports whether key may proceed. If not, retryAfter is the suggested
// wait in whole seconds. A nil Limiter always allows.
func (l *Limiter) Allow(key string) (ok bool, retryAfter int) {
	if l == nil {
		return true, 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	e, found := l.entries[key]
	if !found {
		e = &entry{lim: rate.NewLimiter(l.rps, l.burst)}
		l.entries[key] = e
	}
	e.lastSeen = time.Now()
	if e.lim.Allow() {
		return true, 0
	}
	return false, max(1, int(math.Ceil(1/float64(l.rps))))
}

// Cleanup periodically evicts keys idle for over ttl until ctx is done.
func (l *Limiter) Cleanup(ctx context.Context, interval, ttl time.Duration) {
	if l == nil {
		return
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			l.mu.Lock()
			for k, e := range l.entries {
				if now.Sub(e.lastSeen) > ttl {
					delete(l.entries, k)
				}
			}
			l.mu.Unlock()
		}
	}
}