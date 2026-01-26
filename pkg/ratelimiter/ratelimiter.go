package ratelimiter

import (
	"math"
	"sync"
	"time"
)

const (
	ModeIP     = "ip"
	ModeGlobal = "global"
)

const (
	defaultTTL             = 10 * time.Minute
	defaultCleanupInterval = 1 * time.Minute
)

type Config struct {
	RPS             float64
	Burst           int
	Now             func() time.Time
	TTL             time.Duration
	CleanupInterval time.Duration
}

type Limiter struct {
	rate            float64
	burst           float64
	now             func() time.Time
	ttl             time.Duration
	cleanupInterval time.Duration

	mu          sync.Mutex
	buckets     map[string]*bucket
	lastCleanup time.Time
}

type bucket struct {
	tokens   float64
	last     time.Time
	lastSeen time.Time
}

func New(cfg Config) *Limiter {
	if cfg.RPS <= 0 || cfg.Burst <= 0 {
		return nil
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.TTL <= 0 {
		cfg.TTL = defaultTTL
	}
	if cfg.CleanupInterval <= 0 {
		cfg.CleanupInterval = defaultCleanupInterval
	}
	now := cfg.Now()
	return &Limiter{
		rate:            cfg.RPS,
		burst:           float64(cfg.Burst),
		now:             cfg.Now,
		ttl:             cfg.TTL,
		cleanupInterval: cfg.CleanupInterval,
		buckets:         make(map[string]*bucket),
		lastCleanup:     now,
	}
}

func (l *Limiter) Allow(key string) bool {
	if l == nil {
		return true
	}
	if key == "" {
		key = ModeGlobal
	}
	now := l.now()

	l.mu.Lock()
	defer l.mu.Unlock()

	l.cleanup(now)

	b := l.buckets[key]
	if b == nil {
		b = &bucket{tokens: l.burst, last: now, lastSeen: now}
		l.buckets[key] = b
	} else {
		elapsed := now.Sub(b.last).Seconds()
		if elapsed > 0 {
			b.tokens = math.Min(l.burst, b.tokens+elapsed*l.rate)
			b.last = now
		}
		b.lastSeen = now
	}

	if b.tokens >= 1 {
		b.tokens -= 1
		return true
	}
	return false
}

func (l *Limiter) cleanup(now time.Time) {
	if l.ttl <= 0 || l.cleanupInterval <= 0 {
		return
	}
	if now.Sub(l.lastCleanup) < l.cleanupInterval {
		return
	}
	cutoff := now.Add(-l.ttl)
	for key, b := range l.buckets {
		if b.lastSeen.Before(cutoff) {
			delete(l.buckets, key)
		}
	}
	l.lastCleanup = now
}
