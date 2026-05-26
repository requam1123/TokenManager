// Package middleware 提供 Gin 框架的通用中间件。
package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// visitor 表示一个访客的令牌桶状态。
// 每次请求消耗一个 token，token 按 refillRate（个/秒）恢复。
type visitor struct {
	tokens     float64
	lastSeen   time.Time
	maxTokens  float64
	refillRate float64
}

// RateLimiter 基于令牌桶算法的内存速率限制器。
// 每个 key（IP 或 Bearer token）独立计数，定期清理过期条目防止内存泄漏。
type RateLimiter struct {
	mu        sync.Mutex
	visitors  map[string]*visitor
	rate      float64 // 每秒恢复的 token 数
	burst     int     // 桶容量（允许的突发请求数）
	cleanupAt time.Time
}

// NewRateLimiter 创建速率限制器。
// requestsPerSecond 控制稳态吞吐量，burst 控制突发容忍度。
// 示例：NewRateLimiter(0.17, 10) 表示约 10 次/分钟，允许瞬时 10 次突发。
func NewRateLimiter(requestsPerSecond float64, burst int) *RateLimiter {
	return &RateLimiter{
		visitors: make(map[string]*visitor),
		rate:     requestsPerSecond,
		burst:    burst,
	}
}

// allow 判断 key 是否允许本次请求。
// 内部完成 token 恢复计算和过期访客清理（每 5 分钟一次）。
func (rl *RateLimiter) allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	if now.Sub(rl.cleanupAt) > 5*time.Minute {
		for k, v := range rl.visitors {
			if now.Sub(v.lastSeen) > 10*time.Minute {
				delete(rl.visitors, k)
			}
		}
		rl.cleanupAt = now
	}

	v, exists := rl.visitors[key]
	if !exists {
		rl.visitors[key] = &visitor{
			tokens:    float64(rl.burst) - 1,
			lastSeen:  now,
			maxTokens: float64(rl.burst),
			refillRate: rl.rate,
		}
		return true
	}

	elapsed := now.Sub(v.lastSeen).Seconds()
	v.tokens += elapsed * v.refillRate
	if v.tokens > v.maxTokens {
		v.tokens = v.maxTokens
	}
	v.lastSeen = now

	if v.tokens < 1 {
		return false
	}

	v.tokens--
	return true
}

// Middleware 返回以 ClientIP 为 key 的速率限制中间件。
// 适用于登录/注册等无认证端点。
func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.ClientIP()
		if !rl.allow(key) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "请求过于频繁，请稍后再试",
			})
			return
		}
		c.Next()
	}
}

// KeyMiddleware 返回以自定义 key 函数为限流维度的中间件。
// keyFn 可按 Bearer token、用户 ID 等自定义维度限速。
// 适用于代理端点——同一 API key 的请求共享配额。
func (rl *RateLimiter) KeyMiddleware(keyFn func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := keyFn(c)
		if !rl.allow(key) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "请求过于频繁，请稍后再试",
			})
			return
		}
		c.Next()
	}
}
