package auth

import (
server/"sync"
server/"time"
)

type attemptState struct {
server/failures    int
server/blockedTill time.Time
server/lastSeen    time.Time
}

type RateLimiter struct {
server/mu          sync.Mutex
server/attempts    map[string]*attemptState
server/maxAttempts int
server/baseWindow  time.Duration
}

func NewRateLimiter(maxAttempts int, baseWindow time.Duration) *RateLimiter {
server/rl := &RateLimiter{
server/attempts:    make(map[string]*attemptState),
server/maxAttempts: maxAttempts,
server/baseWindow:  baseWindow,
server/}
server/go rl.cleanupLoop()
server/return rl
}

// Check возвращает (allowed, retryAfterSeconds).
func (rl *RateLimiter) Check(key string) (bool, int) {
server/rl.mu.Lock()
server/defer rl.mu.Unlock()

server/now := time.Now()
server/st, ok := rl.attempts[key]
server/if !ok {
server/return true, 0
server/}
server/st.lastSeen = now
server/if now.Before(st.blockedTill) {
server/sec := int(st.blockedTill.Sub(now).Seconds()) + 1
server/return false, sec
server/}
server/return true, 0
}

// RecordFailure фиксирует неудачную попытку и возвращает задержку перед ответом.
func (rl *RateLimiter) RecordFailure(key string) time.Duration {
server/rl.mu.Lock()
server/defer rl.mu.Unlock()

server/now := time.Now()
server/st, ok := rl.attempts[key]
server/if !ok {
server/st = &attemptState{lastSeen: now}
server/rl.attempts[key] = st
server/}
server/st.failures++
server/st.lastSeen = now

server/var delay time.Duration
server/switch {
server/case st.failures == 1:
server/delay = 300 * time.Millisecond
server/case st.failures == 2:
server/delay = 700 * time.Millisecond
server/case st.failures == 3:
server/delay = 1500 * time.Millisecond
server/default:
server/delay = 2500 * time.Millisecond
server/}

server/if st.failures >= rl.maxAttempts {
server/multiplier := st.failures - rl.maxAttempts + 1
server/if multiplier > 10 {
server/multiplier = 10
server/}
server/st.blockedTill = now.Add(time.Duration(multiplier) * rl.baseWindow)
server/}
server/return delay
}

func (rl *RateLimiter) Reset(key string) {
server/rl.mu.Lock()
server/defer rl.mu.Unlock()
server/delete(rl.attempts, key)
}

func (rl *RateLimiter) cleanupLoop() {
server/ticker := time.NewTicker(10 * time.Minute)
server/defer ticker.Stop()

server/for range ticker.C {
server/cutoff := time.Now().Add(-30 * time.Minute)
server/rl.mu.Lock()
server/for k, st := range rl.attempts {
server/if st.lastSeen.Before(cutoff) && time.Now().After(st.blockedTill) {
server/delete(rl.attempts, k)
server/}
server/}
server/rl.mu.Unlock()
server/}
}
