package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// TestRateLimiterAllowsBurst 验证突发请求在 burst 范围内全部通过
func TestRateLimiterAllowsBurst(t *testing.T) {
	rl := NewRateLimiter(1, 5) // 1 req/s，burst 5

	for i := 0; i < 5; i++ {
		if !rl.allow("test-ip") {
			t.Errorf("第 %d 次请求应该被允许（burst=5）", i+1)
		}
	}

	// 第 6 次应该被拒绝
	if rl.allow("test-ip") {
		t.Error("超出 burst 后应该被拒绝")
	}
}

// TestRateLimiterIndependentKeys 不同 key 独立计数
func TestRateLimiterIndependentKeys(t *testing.T) {
	rl := NewRateLimiter(1, 2)

	rl.allow("ip-a")
	rl.allow("ip-a") // ip-a 用完 burst

	if rl.allow("ip-a") {
		t.Error("ip-a 应该被限流")
	}
	if !rl.allow("ip-b") {
		t.Error("ip-b 不应该受 ip-a 影响")
	}
}

// TestRateLimiterMiddleware 验证中间件返回 429 状态码
func TestRateLimiterMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rl := NewRateLimiter(1, 1) // 极低限制：burst=1

	router := gin.New()
	router.Use(rl.Middleware())
	router.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	// 第一次请求应该通过
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.RemoteAddr = "192.168.1.1:12345"
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("第一次请求应该返回 200，得到 %d", w.Code)
	}

	// 第二次请求应该被限流
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests {
		t.Errorf("超限后应该返回 429，得到 %d", w.Code)
	}
}

// TestRateLimiterKeyMiddleware 验证自定义 key 函数
func TestRateLimiterKeyMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rl := NewRateLimiter(1, 1)

	router := gin.New()
	router.Use(rl.KeyMiddleware(func(c *gin.Context) string {
		return c.GetHeader("X-API-Key")
	}))
	router.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	// key-a 第一次通过
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("X-API-Key", "key-a")
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("key-a 第一次应该通过，得到 %d", w.Code)
	}

	// key-a 第二次被限
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests {
		t.Errorf("key-a 超限应该返回 429，得到 %d", w.Code)
	}

	// key-b 不受影响
	w = httptest.NewRecorder()
	req.Header.Set("X-API-Key", "key-b")
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("key-b 不应该受 key-a 影响，得到 %d", w.Code)
	}
}
