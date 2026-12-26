package ratelimit

import (
	"container/list"
	"crypto/sha256"
	"fmt"
	"math"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// Config defines the rate limiting rules.
type Config struct {
	Burst          int
	RefillInterval time.Duration
	MaxEntries     int
	IdleTTL        time.Duration
}

// entry represents an individual token bucket.
type entry struct {
	key      [32]byte
	bucket   *rate.Limiter
	lastSeen time.Time
}

// Limiter manages multiple independent token buckets.
type Limiter struct {
	mu      sync.Mutex
	config  Config
	entries map[[32]byte]*list.Element
	order   *list.List
	now     func() time.Time
}

// New creates a rate limiter with validated configuration.
func New(cfg Config) (*Limiter, error) {
	if cfg.Burst <= 0 {
		return nil, fmt.Errorf("burst must be greater than zero")
	}

	if cfg.RefillInterval <= 0 {
		return nil, fmt.Errorf("refill interval must be positive")
	}

	if cfg.MaxEntries <= 0 {
		return nil, fmt.Errorf("max entries must be greater than zero")
	}

	if cfg.IdleTTL <= 0 {
		return nil, fmt.Errorf("idle TTL must be positive")
	}

	// Prevent a bucket from expiring before it can fully refill.
	if cfg.IdleTTL/cfg.RefillInterval < time.Duration(cfg.Burst) {
		return nil, fmt.Errorf("idle TTL must cover a full bucket refill")
	}

	return &Limiter{
		config:  cfg,
		entries: make(map[[32]byte]*list.Element),
		order:   list.New(),
		now:     time.Now,
	}, nil
}

// Allow checks whether a request is permitted.
// It returns the decision and how long the caller should wait.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	hashedKey := sha256.Sum256([]byte(key))

	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()

	// Remove expired buckets before processing the request.
	l.removeExpired(now)

	element, exists := l.entries[hashedKey]

	if !exists {
		// Prevent unlimited memory growth.
		if len(l.entries) >= l.config.MaxEntries {
			oldest := l.order.Front().Value.(*entry)
			retryAfter := oldest.lastSeen.Add(l.config.IdleTTL).Sub(now)

			return false, retryAfter
		}

		// Create a new token bucket for a new customer.
		item := &entry{
			key: hashedKey,
			bucket: rate.NewLimiter(
				rate.Every(l.config.RefillInterval),
				l.config.Burst,
			),
			lastSeen: now,
		}

		element = l.order.PushBack(item)
		l.entries[hashedKey] = element
	}

	item := element.Value.(*entry)

	// Update the customer's latest visit.
	item.lastSeen = now
	l.order.MoveToBack(element)

	// Allow the request if a token is available.
	if item.bucket.AllowN(now, 1) {
		return true, 0
	}

	// Calculate the time required to earn the next token.
	remaining := item.bucket.TokensAt(now)

	retryAfter := time.Duration(math.Ceil(
		(1 - remaining) * float64(l.config.RefillInterval),
	))

	return false, max(retryAfter, time.Nanosecond)
}

// removeExpired removes inactive buckets from memory.
// The caller must hold the limiter mutex.
func (l *Limiter) removeExpired(now time.Time) {
	for {
		oldest := l.order.Front()

		if oldest == nil {
			return
		}

		item := oldest.Value.(*entry)

		if now.Sub(item.lastSeen) < l.config.IdleTTL {
			return
		}

		delete(l.entries, item.key)
		l.order.Remove(oldest)
	}
}
