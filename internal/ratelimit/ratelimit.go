// Package ratelimit counts failures per key (an IP address, a username)
// and blocks a key once it fails too often within a time window.
package ratelimit

import (
	"sync"
	"time"
)

// entry tracks one key's failures in its current window.
type entry struct {
	count int
	reset time.Time
}

// Limiter allows at most max failures per key in each window. It is safe
// for use from many goroutines; every HTTP request runs in its own.
type Limiter struct {
	mu     sync.Mutex // guards hits: Go maps are not safe for concurrent use
	max    int
	window time.Duration
	now    func() time.Time
	hits   map[string]*entry
}

// New returns a Limiter that blocks a key after max failures within window.
func New(max int, window time.Duration) *Limiter {
	return &Limiter{
		max:    max,
		window: window,
		now:    time.Now,
		hits:   make(map[string]*entry),
	}
}

// Allow reports whether key may try again. When it may not, retryAfter is
// how long until its window ends. Allow does not count as a failure.
func (l *Limiter) Allow(key string) (ok bool, retryAfter time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	e, found := l.hits[key]
	now := l.now()
	if !found || !now.Before(e.reset) || e.count < l.max {
		return true, 0
	}
	return false, e.reset.Sub(now)
}

// Fail records one failure for key, starting a new window if needed.
func (l *Limiter) Fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.prune(now)

	e, found := l.hits[key]
	if !found {
		e = &entry{}
		l.hits[key] = e
	}
	if !now.Before(e.reset) {
		e.count = 0
		e.reset = now.Add(l.window)
	}

	e.count++
}

// Take uses up one of key's tries and reports whether it had one left.
// Unlike Allow followed by Fail, it checks and counts in one step, so many
// requests sent at the same moment can't all slip through. Call Reset
// after a success.
func (l *Limiter) Take(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.prune(now) // also drops key's own window if it has ended

	e, found := l.hits[key]
	if !found {
		e = &entry{reset: now.Add(l.window)}
		l.hits[key] = e
	}
	if e.count >= l.max {
		return false
	}
	e.count++
	return true
}

// Reset forgets key's failures, e.g. after a successful login.
func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	delete(l.hits, key)
}

// prune drops keys whose window has ended, so the map can't grow forever.
// The caller must hold l.mu.
func (l *Limiter) prune(now time.Time) {
	for k, e := range l.hits {
		if !now.Before(e.reset) {
			delete(l.hits, k)
		}
	}
}
