// Package middleware 提供 Gin 框架的通用中间件。
package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// BodyLimit 返回一个限制请求体大小的中间件。
// 超过 maxBytes 后，后续 Read 会返回 http.MaxBytesError，
// Gin 的 JSON 绑定会自动将其转为 413 响应。
// 用于防止 OOM：代理端点 10MB，管理端点 1MB。
func BodyLimit(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body == nil {
			c.Next()
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}
