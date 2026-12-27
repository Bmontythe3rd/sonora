package api

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// rateLimiter enforces sliding-window per-key request caps and single-use/bounded 2FA challenge tracking.
type rateLimiter struct {
	mu          sync.Mutex
	buckets     map[string][]time.Time
	challenges  map[string]challengeState
	lastCleanup time.Time
}

type challengeState struct {
	failures int
	burned   bool
	expires  time.Time
}

func newRateLimiter() *rateLimiter {
	return &rateLimiter{
		buckets:     make(map[string][]time.Time),
		challenges:  make(map[string]challengeState),
		lastCleanup: time.Now(),
	}
}

// Allow checks if key has made fewer than maxAttempts within window, recording the attempt if allowed.
func (rl *rateLimiter) Allow(key string, maxAttempts int, window time.Duration) bool {
	now := time.Now()
	cutoff := now.Add(-window)

	rl.mu.Lock()
	defer rl.mu.Unlock()
	rl.maybeCleanup(now)

	hist := rl.buckets[key]
	kept := hist[:0]
	for _, ts := range hist {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	if len(kept) >= maxAttempts {
		rl.buckets[key] = kept
		return false
	}
	rl.buckets[key] = append(kept, now)
	return true
}

// CheckChallengeAllowed returns false if a 2FA challenge JTI has already been consumed or exceeded maxFailures.
func (rl *rateLimiter) CheckChallengeAllowed(jti string, maxFailures int) bool {
	if jti == "" {
		return false
	}
	rl.mu.Lock()
	defer rl.mu.Unlock()
	st, ok := rl.challenges[jti]
	if !ok {
		return true
	}
	return !st.burned && st.failures < maxFailures
}

// RecordChallengeFailure increments the failure count for a 2FA challenge JTI, burning it once maxFailures is reached.
func (rl *rateLimiter) RecordChallengeFailure(jti string, maxFailures int) {
	if jti == "" {
		return
	}
	rl.mu.Lock()
	defer rl.mu.Unlock()
	st := rl.challenges[jti]
	st.failures++
	st.expires = time.Now().Add(10 * time.Minute)
	if st.failures >= maxFailures {
		st.burned = true
	}
	rl.challenges[jti] = st
}

// BurnChallenge marks a 2FA challenge JTI as used so it cannot be replayed.
func (rl *rateLimiter) BurnChallenge(jti string) {
	if jti == "" {
		return
	}
	rl.mu.Lock()
	defer rl.mu.Unlock()
	st := rl.challenges[jti]
	st.burned = true
	st.expires = time.Now().Add(10 * time.Minute)
	rl.challenges[jti] = st
}

func (rl *rateLimiter) maybeCleanup(now time.Time) {
	if now.Sub(rl.lastCleanup) < 5*time.Minute {
		return
	}
	rl.lastCleanup = now
	cutoff := now.Add(-15 * time.Minute)
	for k, hist := range rl.buckets {
		if len(hist) == 0 || hist[len(hist)-1].Before(cutoff) {
			delete(rl.buckets, k)
		}
	}
	for k, st := range rl.challenges {
		if now.After(st.expires) {
			delete(rl.challenges, k)
		}
	}
}

func clientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
			if idx := strings.IndexByte(xff, ','); idx != -1 {
				return strings.TrimSpace(xff[:idx])
			}
			return xff
		}
		if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
			return xri
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
