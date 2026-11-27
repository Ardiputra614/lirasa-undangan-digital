// Package ratelimit: fixed-window counter. Redis di produksi, memori untuk dev/test.
package ratelimit

import (
	"sync"
	"time"

	"undangan-niskala/server/internal/redisx"
)

type Limiter interface {
	// Allow menaikkan counter kunci dan mengembalikan false bila melewati limit dalam window.
	Allow(key string, limit int, window time.Duration) (ok bool, retryAfter time.Duration, err error)
}

type Redis struct{ C *redisx.Client }

func (r Redis) Allow(key string, limit int, window time.Duration) (bool, time.Duration, error) {
	k := "rl:" + key
	n, err := r.C.Incr(k)
	if err != nil {
		return true, 0, err // fail-open: jangan blokir tamu saat Redis bermasalah
	}
	if n == 1 {
		_ = r.C.Expire(k, window)
	}
	if int(n) > limit {
		ttl, _ := r.C.PTTL(k)
		return false, ttl, nil
	}
	return true, 0, nil
}

type Memory struct {
	mu  sync.Mutex
	m   map[string]*entry
	Now func() time.Time
}

type entry struct {
	n     int
	until time.Time
}

func NewMemory() *Memory { return &Memory{m: map[string]*entry{}, Now: time.Now} }

func (l *Memory) Allow(key string, limit int, window time.Duration) (bool, time.Duration, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.Now()
	e, ok := l.m[key]
	if !ok || now.After(e.until) {
		e = &entry{until: now.Add(window)}
		l.m[key] = e
	}
	e.n++
	if e.n > limit {
		return false, e.until.Sub(now), nil
	}
	return true, 0, nil
}
