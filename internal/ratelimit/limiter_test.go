package ratelimit

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLimiterBurstAndRefill(t *testing.T) {
	limiter, err := New(Config{
		Burst:          5,
		RefillInterval: 12 * time.Second,
		MaxEntries:     100,
		IdleTTL:        5 * time.Minute,
	})
	if err != nil {
		t.Fatalf("failed to create limiter: %v", err)
	}

	// Use a controlled clock instead of waiting in real time.
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	limiter.now = func() time.Time {
		return now
	}

	key := "login:ip:192.0.2.1"

	// First five requests should succeed.
	for i := 1; i <= 5; i++ {
		allowed, retryAfter := limiter.Allow(key)

		if !allowed || retryAfter != 0 {
			t.Fatalf(
				"request %d: expected allowed, got allowed=%v retryAfter=%v",
				i, allowed, retryAfter,
			)
		}
	}

	// Sixth request should be rejected.
	allowed, retryAfter := limiter.Allow(key)

	if allowed || retryAfter != 12*time.Second {
		t.Fatalf(
			"expected rejection with 12s retry, got allowed=%v retryAfter=%v",
			allowed, retryAfter,
		)
	}

	// Advance the clock by six seconds.
	now = now.Add(6 * time.Second)

	allowed, retryAfter = limiter.Allow(key)

	if allowed || retryAfter != 6*time.Second {
		t.Fatalf(
			"expected rejection with 6s retry, got allowed=%v retryAfter=%v",
			allowed, retryAfter,
		)
	}

	// After twelve seconds, one token should be available.
	now = now.Add(6 * time.Second)

	allowed, retryAfter = limiter.Allow(key)

	if !allowed || retryAfter != 0 {
		t.Fatalf(
			"expected one refilled token, got allowed=%v retryAfter=%v",
			allowed, retryAfter,
		)
	}

	// The refilled token has already been consumed.
	allowed, retryAfter = limiter.Allow(key)

	if allowed || retryAfter != 12*time.Second {
		t.Fatalf(
			"expected rejection after consuming token, got allowed=%v retryAfter=%v",
			allowed, retryAfter,
		)
	}
}

func TestLimiterIndependentKeys(t *testing.T) {
	limiter, err := New(Config{
		Burst:          2,
		RefillInterval: time.Minute,
		MaxEntries:     100,
		IdleTTL:        5 * time.Minute,
	})
	if err != nil {
		t.Fatalf("failed to create limiter: %v", err)
	}

	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	limiter.now = func() time.Time {
		return now
	}

	keys := []string{
		"login:ip:192.0.2.1",
		"login:ip:192.0.2.2",
		"login:account:user1@example.com",
		"login:account:user2@example.com",
		"register:ip:192.0.2.1",
		"refresh:ip:192.0.2.1",
	}

	// Each key should receive its own independent bucket.
	for _, key := range keys {
		for i := 1; i <= 2; i++ {
			allowed, retryAfter := limiter.Allow(key)

			if !allowed || retryAfter != 0 {
				t.Fatalf(
					"key %q request %d: expected allowed, got %v, retry=%v",
					key, i, allowed, retryAfter,
				)
			}
		}

		// Only this particular bucket should be exhausted.
		allowed, retryAfter := limiter.Allow(key)

		if allowed || retryAfter != time.Minute {
			t.Fatalf(
				"key %q: expected rejection with 1m retry, got %v, retry=%v",
				key, allowed, retryAfter,
			)
		}
	}
}

func TestLimiterMaxEntriesAndExpiry(t *testing.T) {
	limiter, err := New(Config{
		Burst:          1,
		RefillInterval: time.Minute,
		MaxEntries:     2,
		IdleTTL:        2 * time.Minute,
	})
	if err != nil {
		t.Fatalf("failed to create limiter: %v", err)
	}

	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	limiter.now = func() time.Time {
		return now
	}

	// Fill both available bucket slots.
	for _, key := range []string{"user1", "user2"} {
		allowed, _ := limiter.Allow(key)

		if !allowed {
			t.Fatalf("expected %s to be allowed", key)
		}
	}

	// A third bucket should not be created.
	allowed, retryAfter := limiter.Allow("user3")

	if allowed || retryAfter != 2*time.Minute {
		t.Fatalf(
			"expected capacity rejection, got allowed=%v retry=%v",
			allowed, retryAfter,
		)
	}

	if len(limiter.entries) != 2 || limiter.order.Len() != 2 {
		t.Fatal("limiter exceeded its configured capacity")
	}

	// After 90 seconds, user1 becomes active again.
	now = now.Add(90 * time.Second)

	allowed, _ = limiter.Allow("user1")

	if !allowed {
		t.Fatal("expected existing user1 to receive a refilled token")
	}

	// User2 should expire in another 30 seconds.
	allowed, retryAfter = limiter.Allow("user3")

	if allowed || retryAfter != 30*time.Second {
		t.Fatalf(
			"expected 30s retry, got allowed=%v retry=%v",
			allowed, retryAfter,
		)
	}

	// User2 expires, making space for user3.
	now = now.Add(30 * time.Second)

	allowed, retryAfter = limiter.Allow("user3")

	if !allowed || retryAfter != 0 {
		t.Fatal("expected user3 to be allowed after expiry")
	}

	// User1 must retain its existing bucket.
	allowed, retryAfter = limiter.Allow("user1")

	if allowed || retryAfter != 30*time.Second {
		t.Fatalf(
			"user1 bucket was unexpectedly reset: allowed=%v retry=%v",
			allowed, retryAfter,
		)
	}

	if len(limiter.entries) != 2 || limiter.order.Len() != 2 {
		t.Fatal("expected exactly two active buckets")
	}

	// Expire all remaining inactive buckets.
	now = now.Add(3 * time.Minute)

	allowed, _ = limiter.Allow("user4")

	if !allowed {
		t.Fatal("expected user4 to be allowed after cleanup")
	}

	if len(limiter.entries) != 1 || limiter.order.Len() != 1 {
		t.Fatal("expected all expired buckets to be removed")
	}
}

func TestLimiterConcurrentRequests(t *testing.T) {
	limiter, err := New(Config{
		Burst:          5,
		RefillInterval: time.Minute,
		MaxEntries:     100,
		IdleTTL:        10 * time.Minute,
	})
	if err != nil {
		t.Fatalf("failed to create limiter: %v", err)
	}

	// Freeze time to prevent token refill during the test.
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	limiter.now = func() time.Time {
		return now
	}

	const totalRequests = 100
	const expectedAllowed = 5

	key := "login:account:user@example.com"

	var wg sync.WaitGroup
	var allowedCount atomic.Int64
	var rejectedCount atomic.Int64

	// Release all goroutines together.
	start := make(chan struct{})

	for i := 0; i < totalRequests; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			<-start

			allowed, retryAfter := limiter.Allow(key)

			if allowed {
				allowedCount.Add(1)

				if retryAfter != 0 {
					t.Errorf("allowed request returned retry=%v", retryAfter)
				}
			} else {
				rejectedCount.Add(1)

				if retryAfter != time.Minute {
					t.Errorf("unexpected retry duration: %v", retryAfter)
				}
			}
		}()
	}

	close(start)
	wg.Wait()

	if allowedCount.Load() != expectedAllowed {
		t.Fatalf(
			"expected %d allowed requests, got %d",
			expectedAllowed, allowedCount.Load(),
		)
	}

	if rejectedCount.Load() != totalRequests-expectedAllowed {
		t.Fatalf(
			"expected %d rejected requests, got %d",
			totalRequests-expectedAllowed, rejectedCount.Load(),
		)
	}

	// Concurrent requests must create only one bucket.
	if len(limiter.entries) != 1 || limiter.order.Len() != 1 {
		t.Fatal("expected exactly one bucket for the same key")
	}

	t.Logf("Allowed: %d, Rejected: %d",
		allowedCount.Load(), rejectedCount.Load())
}

func TestLimiterSustainedTraffic(t *testing.T) {
	limiter, err := New(Config{
		Burst:          5,
		RefillInterval: 12 * time.Second,
		MaxEntries:     100,
		IdleTTL:        5 * time.Minute,
	})
	if err != nil {
		t.Fatalf("failed to create limiter: %v", err)
	}

	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	limiter.now = func() time.Time {
		return now
	}

	key := "login:ip:192.0.2.1"

	// Consume all five initial tokens.
	for i := 0; i < 5; i++ {
		allowed, _ := limiter.Allow(key)

		if !allowed {
			t.Fatalf("initial request %d should be allowed", i+1)
		}
	}

	allowedCount := 0
	rejectedCount := 0

	// Simulate one request every second for two minutes.
	for second := 1; second <= 120; second++ {
		now = now.Add(time.Second)

		allowed, retryAfter := limiter.Allow(key)

		// One token should refill every 12 seconds.
		expectedAllowed := second%12 == 0

		if allowed != expectedAllowed {
			t.Fatalf(
				"second %d: expected allowed=%v, got %v",
				second, expectedAllowed, allowed,
			)
		}

		if allowed {
			allowedCount++

			if retryAfter != 0 {
				t.Fatalf("unexpected retry duration: %v", retryAfter)
			}
		} else {
			rejectedCount++

			if retryAfter <= 0 {
				t.Fatalf("expected positive retry duration")
			}
		}
	}

	if allowedCount != 10 || rejectedCount != 110 {
		t.Fatalf(
			"expected 10 allowed and 110 rejected, got %d and %d",
			allowedCount, rejectedCount,
		)
	}

	t.Logf("Allowed: %d, Rejected: %d",
		allowedCount, rejectedCount)
}

func TestLimiterInvalidConfig(t *testing.T) {
	valid := Config{
		Burst:          5,
		RefillInterval: 12 * time.Second,
		MaxEntries:     100,
		IdleTTL:        5 * time.Minute,
	}

	tests := []struct {
		name   string
		modify func(*Config)
	}{
		{
			name: "zero burst",
			modify: func(c *Config) {
				c.Burst = 0
			},
		},
		{
			name: "negative burst",
			modify: func(c *Config) {
				c.Burst = -1
			},
		},
		{
			name: "zero refill interval",
			modify: func(c *Config) {
				c.RefillInterval = 0
			},
		},
		{
			name: "negative refill interval",
			modify: func(c *Config) {
				c.RefillInterval = -time.Second
			},
		},
		{
			name: "zero max entries",
			modify: func(c *Config) {
				c.MaxEntries = 0
			},
		},
		{
			name: "negative max entries",
			modify: func(c *Config) {
				c.MaxEntries = -1
			},
		},
		{
			name: "zero idle TTL",
			modify: func(c *Config) {
				c.IdleTTL = 0
			},
		},
		{
			name: "negative idle TTL",
			modify: func(c *Config) {
				c.IdleTTL = -time.Minute
			},
		},
		{
			name: "idle TTL shorter than full refill",
			modify: func(c *Config) {
				c.IdleTTL = 59 * time.Second
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := valid
			tt.modify(&cfg)

			limiter, err := New(cfg)

			if err == nil {
				t.Fatal("expected configuration error")
			}

			if limiter != nil {
				t.Fatal("expected nil limiter for invalid config")
			}
		})
	}
}

func TestLimiterNormalTraffic(t *testing.T) {
	limiter, err := New(Config{
		Burst:          5,
		RefillInterval: 12 * time.Second,
		MaxEntries:     100,
		IdleTTL:        5 * time.Minute,
	})
	if err != nil {
		t.Fatalf("failed to create limiter: %v", err)
	}

	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	limiter.now = func() time.Time {
		return now
	}

	key := "login:account:customer@example.com"

	// A genuine customer makes one request every 30 seconds.
	for i := 1; i <= 100; i++ {
		allowed, retryAfter := limiter.Allow(key)

		if !allowed || retryAfter != 0 {
			t.Fatalf(
				"request %d unexpectedly limited: allowed=%v retry=%v",
				i, allowed, retryAfter,
			)
		}

		now = now.Add(30 * time.Second)
	}
}
