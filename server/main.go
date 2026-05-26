package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	"tokenmanager/config"
	"tokenmanager/database"
	"tokenmanager/handlers"
	"tokenmanager/middleware"
	"tokenmanager/proxy"

	"github.com/gin-gonic/gin"
)

const (
	proxyBodyLimit = 10 << 20 // 10 MB
	adminBodyLimit = 1 << 20  // 1 MB
)

func main() {
	cfg := config.Load()

	db, err := database.New(cfg.DBPath)
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}

	if err := database.Seed(db.DB, cfg.AdminEmail, cfg.AdminPassword); err != nil {
		log.Fatalf("预置数据失败: %v", err)
	}

	breaker := proxy.NewCircuitBreaker(5, 30*time.Second)

	// Rate limiters
	authLimiter := middleware.NewRateLimiter(0.17, 10)   // ~10 req/min per IP
	proxyLimiter := middleware.NewRateLimiter(10.0, 100)  // 10 req/s burst 100

	r := gin.Default()
	r.Use(middleware.RequestID())

	// ---- 公开端点 ----
	r.GET("/health", handlers.HealthCheck)

	// 认证接口（带速率限制）
	authH := &handlers.AuthHandler{DB: db, Secret: cfg.JWTSecret, RegisterCode: cfg.RegisterCode}
	authGroup := r.Group("/api/auth", authLimiter.Middleware())
	{
		authGroup.POST("/login", authH.Login)
		authGroup.POST("/register", authH.Register)
	}

	// ---- 代理端点（公开，带 body limit + rate limit） ----
	proxyH := &handlers.ProxyHandler{DB: db, Breaker: breaker}
	proxyMiddleware := []gin.HandlerFunc{
		middleware.BodyLimit(proxyBodyLimit),
		proxyLimiter.KeyMiddleware(proxyRateLimitKey),
	}
	r.POST("/v1/messages", append(proxyMiddleware, proxyH.HandleMessages)...)
	r.POST("/v1/chat/completions", append(proxyMiddleware, proxyH.HandleChatCompletions)...)
	r.POST("/v1/v1/messages", append(proxyMiddleware, proxyH.HandleMessages)...)
	r.POST("/v1/v1/chat/completions", append(proxyMiddleware, proxyH.HandleChatCompletions)...)
	r.POST("/:provider/v1/messages", append(proxyMiddleware, proxyH.HandleMessagesByProvider)...)
	r.POST("/:provider/v1/chat/completions", append(proxyMiddleware, proxyH.HandleChatCompletionsByProvider)...)
	r.POST("/:provider/v1/v1/messages", append(proxyMiddleware, proxyH.HandleMessagesByProvider)...)
	r.POST("/:provider/v1/v1/chat/completions", append(proxyMiddleware, proxyH.HandleChatCompletionsByProvider)...)
	r.POST("/:provider/v1/messages/v1/messages", append(proxyMiddleware, proxyH.HandleMessagesByProvider)...)
	r.POST("/:provider/v1/chat/completions/v1/chat/completions", append(proxyMiddleware, proxyH.HandleChatCompletionsByProvider)...)

	// ---- 图片代理端点 ----
	r.POST("/v1/images/generations", append(proxyMiddleware, proxyH.HandleImageGenerations)...)
	r.POST("/v1/images/edits", append(proxyMiddleware, proxyH.HandleImageEdits)...)
	r.POST("/:provider/v1/images/generations", append(proxyMiddleware, proxyH.HandleImageGenerationsByProvider)...)
	r.POST("/:provider/v1/images/edits", append(proxyMiddleware, proxyH.HandleImageEditsByProvider)...)

	// ---- 通用代理端点 ----
	r.POST("/v1/responses", append(proxyMiddleware, proxyH.HandleResponses)...)
	r.POST("/:provider/v1/responses", append(proxyMiddleware, proxyH.HandleResponsesByProvider)...)

	// ---- 模型列表代理端点 ----
	r.GET("/v1/models", append(proxyMiddleware, proxyH.HandleModels)...)
	r.GET("/:provider/v1/models", append(proxyMiddleware, proxyH.HandleModelsByProvider)...)

	// ---- 管理端点（需要 JWT 认证 + body limit） ----
	api := r.Group("/api", middleware.BodyLimit(adminBodyLimit), middleware.AuthRequired(cfg.JWTSecret))
	{
		providerH := &handlers.ProviderHandler{DB: db, OnChange: func() {
			if proxyH.CacheInvalidate != nil {
				proxyH.CacheInvalidate()
			}
		}}
		modelsH := &handlers.ModelsHandler{DB: db}
		api.POST("/providers/fetch-models", modelsH.FetchModels)
		api.GET("/providers", providerH.List)
		api.GET("/providers/:id", providerH.GetByID)
		api.POST("/providers", providerH.Create)
		api.PUT("/providers/:id", providerH.Update)
		api.DELETE("/providers/:id", providerH.Delete)
		api.POST("/providers/:id/test", modelsH.TestConnectivity)

		usageH := &handlers.UsageHandler{DB: db}
		api.GET("/usage", usageH.List)
		api.GET("/usage/stats", usageH.Stats)
		api.GET("/usage/daily", usageH.Daily)

		admin := api.Group("/users", middleware.AdminRequired())
		{
			admin.GET("", func(c *gin.Context) { c.JSON(200, []interface{}{}) })
		}
	}

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("TokenManager 启动于 http://localhost%s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}

func proxyRateLimitKey(c *gin.Context) string {
	if auth := c.GetHeader("Authorization"); strings.HasPrefix(auth, "Bearer ") {
		token := strings.TrimPrefix(auth, "Bearer ")
		if len(token) > 16 {
			return "bearer:" + token[:16]
		}
		return "bearer:" + token
	}
	return "ip:" + c.ClientIP()
}
