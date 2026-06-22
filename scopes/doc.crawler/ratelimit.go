package doccrawler

import (
	"sync"
	"time"
)

type RateLimiter struct {
	mu      sync.Mutex
	delay   time.Duration
	lastReq time.Time
}

func NewRateLimiter(delay time.Duration) *RateLimiter {
	return &RateLimiter{
		delay: delay,
	}
}

func (r *RateLimiter) Wait() {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.lastReq.IsZero() {
		r.lastReq = time.Now()
		return
	}

	elapsed := time.Since(r.lastReq)
	if elapsed < r.delay {
		time.Sleep(r.delay - elapsed)
	}
	r.lastReq = time.Now()
}

func (r *RateLimiter) SetDelay(d time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.delay = d
}
