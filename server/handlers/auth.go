package handlers

import (
	"crypto/subtle"
	"log"
	"net/http"
	"time"

	"tokenmanager/auth"
	"tokenmanager/database"
	"tokenmanager/models"

	"github.com/gin-gonic/gin"
)

const maxPasswordLength = 72

// AuthHandler 认证处理器
type AuthHandler struct {
	DB           *database.DB
	Secret       string // JWT 签名密钥
	RegisterCode string // 注册邀请码
}

// Login 用户名密码登录 POST /api/auth/login
// 验证成功后返回 JWT token 和用户信息。
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供用户名和密码"})
		return
	}

	var user models.User
	err := h.DB.QueryRow(
		"SELECT id, username, email, password_hash, role FROM users WHERE username = ?",
		req.Username,
	).Scan(&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.Role)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
		return
	}

	if !database.CheckPassword(req.Password, user.PasswordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
		return
	}

	token, err := auth.GenerateToken(user.ID, user.Username, user.Role, h.Secret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成 token 失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"role":     user.Role,
		},
	})
}

// Register 注册新用户 POST /api/auth/register
// 需要有效邀请码。注册后直接返回 token，自动登录。
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供用户名和6位以上密码"})
		return
	}

	if len(req.Password) > maxPasswordLength {
		c.JSON(http.StatusBadRequest, gin.H{"error": "密码长度不能超过72字节"})
		return
	}

	if subtle.ConstantTimeCompare([]byte(req.InviteCode), []byte(h.RegisterCode)) != 1 {
		c.JSON(http.StatusForbidden, gin.H{"error": "邀请码无效"})
		return
	}

	var exists int
	h.DB.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", req.Username).Scan(&exists)
	if exists > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "该用户名已注册"})
		return
	}

	now := time.Now().Unix()
	hash := database.HashPassword(req.Password)
	result, err := h.DB.Exec(
		"INSERT INTO users (username, email, password_hash, role, created_at, updated_at) VALUES (?, ?, ?, 'user', ?, ?)",
		req.Username, req.Username+"@user", hash, now, now,
	)
	if err != nil {
		log.Printf("[Auth] 注册失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "注册失败"})
		return
	}

	userID, _ := result.LastInsertId()
	token, err := auth.GenerateToken(userID, req.Username, "user", h.Secret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成 token 失败"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"token": token,
		"user": gin.H{
			"id":       userID,
			"username": req.Username,
			"role":     "user",
		},
	})
}
