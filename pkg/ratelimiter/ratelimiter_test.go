package ratelimiter

import (
	"testing"
	"time"
)

func TestLimiterAllow(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	limiter := New(Config{
		RPS:   1,
		Burst: 1,
		Now:   func() time.Time { return now },
	})

	if limiter == nil {
		t.Fatal("expected limiter to be created")
	}

	if !limiter.Allow("client-1") {
		t.Fatal("expected first request to pass")
	}
	if limiter.Allow("client-1") {
		t.Fatal("expected second request to be rate limited")
	}

	now = now.Add(time.Second)
	if !limiter.Allow("client-1") {
		t.Fatal("expected token to refill after 1s")
	}
}
