package doccrawler

import (
	"math"
	"math/rand"
	"time"
)

const (
	backoffBase   = 1 * time.Second
	backoffMax    = 60 * time.Second
	backoffFactor = 2.0
)

type Backoff struct {
	base    time.Duration
	max     time.Duration
	attempt int
}

func NewBackoff() *Backoff {
	return &Backoff{
		base: backoffBase,
		max:  backoffMax,
	}
}

func (b *Backoff) Duration() time.Duration {
	d := float64(b.base) * math.Pow(backoffFactor, float64(b.attempt))
	d = math.Min(d, float64(b.max))
	jitter := 0.8 + rand.Float64()*0.4
	return time.Duration(d * jitter)
}

func (b *Backoff) Reset() {
	b.attempt = 0
}

func (b *Backoff) Increment() {
	b.attempt++
}
