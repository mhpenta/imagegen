package ratelimiter

import (
	"context"
	"fmt"
	"math"
	"sync"
	"time"
)

// RateLimiter holds the state of the rate limits.
type RateLimiter struct {
	mu             sync.Mutex
	TokensBucket   *TokenBucket
	RequestsBucket *TokenBucket
}

// Ensure RateLimiter implements Limiter.
var _ Limiter = (*RateLimiter)(nil)

// TryConsume atomically checks capacity and consumes tokens if available.
// Both token and request buckets are checked together before consuming from either,
// ensuring that a failed request check doesn't leave tokens consumed.
func (rl *RateLimiter) TryConsume(numTokens int) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	// Check all configured buckets before consuming from either.
	if rl.TokensBucket != nil && !rl.TokensBucket.HasCapacity(numTokens) {
		return false
	}
	if rl.RequestsBucket != nil && !rl.RequestsBucket.HasCapacity(1) {
		return false
	}

	// Both have capacity, now consume from configured buckets.
	if rl.TokensBucket != nil {
		rl.TokensBucket.consume(numTokens)
	}
	if rl.RequestsBucket != nil {
		rl.RequestsBucket.consume(1)
	}
	return true
}

// TokenBucket implements a token bucket rate limit algorithm.
type TokenBucket struct {
	mu             sync.Mutex
	capacity       int
	remaining      int
	partialToken   float64
	refillInterval time.Duration
	lastRefill     time.Time
}

// NewTokenBucket creates a new token bucket.
func NewTokenBucket(capacity int, initialTokens int, refillInterval time.Duration) *TokenBucket {
	if capacity < 0 {
		capacity = 0
	}
	if initialTokens < 0 {
		initialTokens = 0
	}
	if initialTokens > capacity {
		initialTokens = capacity
	}
	return &TokenBucket{
		capacity:       capacity,
		remaining:      initialTokens,
		refillInterval: refillInterval,
		lastRefill:     time.Now(),
	}
}

// TryConsume tries to consume a specified number of tokens from the bucket.
// Returns true if tokens were consumed, false if insufficient capacity.
func (tb *TokenBucket) TryConsume(tokens int) bool {
	if tokens <= 0 {
		return true
	}
	tb.mu.Lock()
	defer tb.mu.Unlock()
	tb.refillLocked()
	if tokens <= tb.remaining {
		tb.remaining -= tokens
		return true
	}
	return false
}

// HasCapacity checks if the bucket has capacity for the specified tokens.
// This refreshes the bucket and checks without consuming.
func (tb *TokenBucket) HasCapacity(tokens int) bool {
	if tokens <= 0 {
		return true
	}
	tb.mu.Lock()
	defer tb.mu.Unlock()
	tb.refillLocked()
	return tokens <= tb.remaining
}

// consume deducts tokens from the bucket.
// Callers should ensure they've checked capacity first.
func (tb *TokenBucket) consume(tokens int) {
	if tokens <= 0 {
		return
	}
	tb.mu.Lock()
	defer tb.mu.Unlock()
	tb.refillLocked()
	tb.remaining -= tokens
}

// refillLocked refills the bucket based on elapsed time.
// Must be called while holding tb.mu.
func (tb *TokenBucket) refillLocked() {
	if tb.capacity <= 0 {
		tb.remaining = 0
		tb.partialToken = 0
		tb.lastRefill = time.Now()
		return
	}

	now := time.Now()
	elapsed := now.Sub(tb.lastRefill)
	if elapsed <= 0 || tb.refillInterval <= 0 {
		return
	}

	refillFloat := (float64(tb.capacity) * elapsed.Seconds() / tb.refillInterval.Seconds()) + tb.partialToken
	refillWhole := int(refillFloat)
	tb.partialToken = refillFloat - float64(refillWhole)

	if refillWhole > 0 {
		tb.remaining = min(tb.capacity, tb.remaining+refillWhole)
		if tb.remaining == tb.capacity {
			tb.partialToken = 0
		}
	}
	tb.lastRefill = now
}

// Wait returns the time the goroutine needs to wait to consume the specified number of tokens.
func (rl *RateLimiter) Wait(tokens int) time.Duration {
	if rl.TokensBucket == nil {
		return 0
	}
	return rl.TokensBucket.Wait(tokens)
}

// TimeUntilAvailable returns how long until the specified tokens would be available.
// This does not modify state - use for informational purposes.
func (rl *RateLimiter) TimeUntilAvailable(tokens int) time.Duration {
	tokenWait := time.Duration(0)
	if rl.TokensBucket != nil {
		tokenWait = rl.TokensBucket.TimeUntilAvailable(tokens)
	}
	requestWait := time.Duration(0)
	if rl.RequestsBucket != nil {
		requestWait = rl.RequestsBucket.TimeUntilAvailable(1)
	}
	if tokenWait > requestWait {
		return tokenWait
	}
	return requestWait
}

// WaitAndConsume waits until tokens are available (up to maxWait), then consumes them.
// If maxWait is 0, there is no limit on how long to wait.
// Returns an error if the context is cancelled or maxWait is exceeded.
func (rl *RateLimiter) WaitAndConsume(ctx context.Context, tokens int, maxWait time.Duration) error {
	if tokens < 0 {
		return fmt.Errorf("tokens must be non-negative")
	}

	if rl.TokensBucket != nil && !rl.TokensBucket.canEverFit(tokens) {
		return fmt.Errorf("request needs %d tokens, but limit allows at most %d", tokens, rl.TokensBucket.capacity)
	}

	start := time.Now()
	for {
		if rl.TryConsume(tokens) {
			return nil
		}

		waitDuration := rl.TimeUntilAvailable(tokens)
		if waitDuration <= 0 {
			waitDuration = time.Millisecond
		}

		// Check if we would exceed maxWait
		if maxWait > 0 && time.Since(start)+waitDuration > maxWait {
			return fmt.Errorf("rate limit wait time %v exceeds max wait %v", waitDuration, maxWait)
		}

		timer := time.NewTimer(waitDuration)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

// TimeUntilAvailable returns how long until tokens would be available (read-only).
func (tb *TokenBucket) TimeUntilAvailable(tokens int) time.Duration {
	if tokens <= 0 {
		return 0
	}

	tb.mu.Lock()
	defer tb.mu.Unlock()
	tb.refillLocked()

	if tokens <= tb.remaining {
		return 0
	}
	if tb.capacity <= 0 || tb.refillInterval <= 0 {
		return 0
	}
	if !tb.canEverFit(tokens) {
		return time.Duration(math.MaxInt64)
	}

	tokensNeeded := float64(tokens - tb.remaining)
	ratePerSecond := float64(tb.capacity) / tb.refillInterval.Seconds()
	if ratePerSecond <= 0 {
		return time.Duration(math.MaxInt64)
	}

	neededWithPartial := tokensNeeded - tb.partialToken
	if neededWithPartial < 0 {
		neededWithPartial = 0
	}
	waitSeconds := neededWithPartial / ratePerSecond
	waitDuration := time.Duration(waitSeconds * float64(time.Second))
	if waitDuration < time.Millisecond {
		return time.Millisecond
	}
	return waitDuration
}

// Wait calculates a more precise wait time based on:
// 1. Partial token refills based on elapsed time
// 2. Proportional wait time based on tokens needed
// 3. Small buffer to ensure sufficient tokens
func (tb *TokenBucket) Wait(tokens int) time.Duration {
	return tb.TimeUntilAvailable(tokens)
}

// New creates a RateLimiter with the specified tokens and requests per minute limits.
func New(tokensPerMinute, requestsPerMinute int) *RateLimiter {
	refillInterval := time.Minute
	var tokensBucket *TokenBucket
	if tokensPerMinute > 0 {
		tokensBucket = NewTokenBucket(tokensPerMinute, tokensPerMinute, refillInterval)
	}
	var requestsBucket *TokenBucket
	if requestsPerMinute > 0 {
		requestsBucket = NewTokenBucket(requestsPerMinute, requestsPerMinute, refillInterval)
	}
	return &RateLimiter{
		TokensBucket:   tokensBucket,
		RequestsBucket: requestsBucket,
	}
}

func (tb *TokenBucket) canEverFit(tokens int) bool {
	if tokens <= 0 {
		return true
	}
	return tb.capacity > 0 && tokens <= tb.capacity
}
