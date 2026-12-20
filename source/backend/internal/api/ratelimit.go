package api

import (
	"sync"
	"time"
)

// 简单的内存滑窗限流：单机自用足够，重启即清零。
// 目的不是防住 DDoS，而是挡住脚本无脑刷注册 / 撞库。
type rateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
}

type bucket struct {
	count int
	reset time.Time
}

func newRateLimiter() *rateLimiter {
	return &rateLimiter{buckets: make(map[string]*bucket)}
}

// allow 在 window 内最多 limit 次
func (rl *rateLimiter) allow(key string, limit int, window time.Duration) (bool, int) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	b, ok := rl.buckets[key]
	if !ok || now.After(b.reset) {
		rl.buckets[key] = &bucket{count: 1, reset: now.Add(window)}
		return true, limit - 1
	}
	if b.count >= limit {
		return false, 0
	}
	b.count++
	return true, limit - b.count
}

// 定期清理过期桶，避免 map 无限增长
func (rl *rateLimiter) gc() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := time.Now()
	for k, b := range rl.buckets {
		if now.After(b.reset) {
			delete(rl.buckets, k)
		}
	}
}
