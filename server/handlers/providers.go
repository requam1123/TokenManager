package handlers

import (
	"database/sql"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"tokenmanager/database"
	"tokenmanager/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ProviderHandler 供应商 CRUD 处理器
type ProviderHandler struct {
	DB       *database.DB
	OnChange func() // 供应商变更后的回调，用于清除缓存
}

// List 获取供应商列表 GET /api/providers
// 普通用户只看自己的，管理员看全部。
func (h *ProviderHandler) List(c *gin.Context) {
	role, _ := c.Get("role")
	userID, _ := c.Get("user_id")
	where := ""
	args := []interface{}{}
	if role != "admin" {
		where = " WHERE user_id = ?"
		args = append(args, userID)
	}
	rows, err := h.DB.Query(
		`SELECT id, name, base_url, api_token, api_format, models,
		 in_failover_queue, sort_index, is_enabled, notes, user_id, created_at, updated_at
		 FROM providers`+where+` ORDER BY sort_index, created_at DESC`,
		args...,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询供应商失败"})
		return
	}
	defer rows.Close()

	providers := make([]models.Provider, 0)
	for rows.Next() {
		var p models.Provider
		if err := rows.Scan(
			&p.ID, &p.Name, &p.BaseURL, &p.APIToken, &p.APIFormat, &p.Models,
			&p.InFailoverQueue, &p.SortIndex, &p.IsEnabled, &p.Notes,
			&p.UserID, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			continue
		}
		providers = append(providers, p)
	}

	c.JSON(http.StatusOK, providers)
}

// Create 创建供应商 POST /api/providers
// 检查名称（同用户下唯一）和 api_token（全局唯一，用于 Bearer 路由）。
func (h *ProviderHandler) Create(c *gin.Context) {
	var p models.Provider
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求格式错误"})
		return
	}

	if p.Name == "" || p.BaseURL == "" || p.APIToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name, base_url, api_token 为必填项"})
		return
	}
	if err := validateBaseURL(p.BaseURL); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if p.APIFormat == "" {
		p.APIFormat = models.APIFormatOpenAIChat
	}
	if !isValidAPIFormat(p.APIFormat) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "api_format 必须是 anthropic, openai_chat, openai_responses 或 openai_images"})
		return
	}
	if p.Models == "" {
		p.Models = "[]"
	}

	userID, _ := c.Get("user_id")
	var existingName string
	h.DB.QueryRow("SELECT name FROM providers WHERE LOWER(name) = LOWER(?) AND user_id = ? LIMIT 1", p.Name, userID).Scan(&existingName)
	if existingName != "" {
		c.JSON(http.StatusConflict, gin.H{"error": "供应商名称已存在"})
		return
	}

	var existingToken string
	h.DB.QueryRow("SELECT api_token FROM providers WHERE api_token = ? AND user_id = ? LIMIT 1", p.APIToken, userID).Scan(&existingToken)
	if existingToken != "" {
		c.JSON(http.StatusConflict, gin.H{"error": "API Token 已被其他供应商使用"})
		return
	}

	p.ID = uuid.New().String()
	now := time.Now().Unix()
	uid, ok := userID.(int64)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "用户身份无效"})
		return
	}
	p.UserID = uid
	p.CreatedAt = now
	p.UpdatedAt = now

	_, err := h.DB.Exec(
		`INSERT INTO providers (id, name, base_url, api_token, api_format, models,
		 in_failover_queue, sort_index, is_enabled, notes, user_id, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ID, p.Name, p.BaseURL, p.APIToken, p.APIFormat, p.Models,
		b2i(p.InFailoverQueue), p.SortIndex, b2i(p.IsEnabled), p.Notes,
		p.UserID, p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建供应商失败"})
		return
	}

	h.notifyChange()
	c.JSON(http.StatusCreated, p)
}

// Update 更新供应商 PUT /api/providers/:id
// 管理员可改任意供应商，普通用户只能改自己的。
func (h *ProviderHandler) Update(c *gin.Context) {
	role, _ := c.Get("role")
	userID, _ := c.Get("user_id")
	id := c.Param("id")

	var p models.Provider
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求格式错误"})
		return
	}

	if err := validateBaseURL(p.BaseURL); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var existingToken string
	h.DB.QueryRow("SELECT api_token FROM providers WHERE api_token = ? AND id != ? AND user_id = ? LIMIT 1", p.APIToken, id, userID).Scan(&existingToken)
	if existingToken != "" {
		c.JSON(http.StatusConflict, gin.H{"error": "API Token 已被其他供应商使用"})
		return
	}

	now := time.Now().Unix()
	if role == "admin" {
		_, err := h.DB.Exec(
			`UPDATE providers SET name=?, base_url=?, api_token=?, api_format=?, models=?,
			 in_failover_queue=?, sort_index=?, is_enabled=?, notes=?, updated_at=?
			 WHERE id=?`,
			p.Name, p.BaseURL, p.APIToken, p.APIFormat, p.Models,
			b2i(p.InFailoverQueue), p.SortIndex, b2i(p.IsEnabled), p.Notes, now,
			id,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新供应商失败"})
			return
		}
	} else {
		_, err := h.DB.Exec(
			`UPDATE providers SET name=?, base_url=?, api_token=?, api_format=?, models=?,
			 in_failover_queue=?, sort_index=?, is_enabled=?, notes=?, updated_at=?
			 WHERE id=? AND user_id = ?`,
			p.Name, p.BaseURL, p.APIToken, p.APIFormat, p.Models,
			b2i(p.InFailoverQueue), p.SortIndex, b2i(p.IsEnabled), p.Notes, now,
			id, userID,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新供应商失败"})
			return
		}
	}

	p.ID = id
	p.UpdatedAt = now
	h.notifyChange()
	c.JSON(http.StatusOK, p)
}

// Delete 删除供应商 DELETE /api/providers/:id
func (h *ProviderHandler) Delete(c *gin.Context) {
	role, _ := c.Get("role")
	userID, _ := c.Get("user_id")
	id := c.Param("id")
	var result sql.Result
	var err error
	if role == "admin" {
		result, err = h.DB.Exec("DELETE FROM providers WHERE id = ?", id)
	} else {
		result, err = h.DB.Exec("DELETE FROM providers WHERE id = ? AND user_id = ?", id, userID)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除供应商失败"})
		return
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "供应商不存在"})
		return
	}
	h.notifyChange()
	c.JSON(http.StatusOK, gin.H{"message": "已删除"})
}

// GetByID 获取单个供应商 GET /api/providers/:id
func (h *ProviderHandler) GetByID(c *gin.Context) {
	role, _ := c.Get("role")
	userID, _ := c.Get("user_id")
	id := c.Param("id")
	var p models.Provider
	var err error
	if role == "admin" {
		err = h.DB.QueryRow(
			`SELECT id, name, base_url, api_token, api_format, models,
			 in_failover_queue, sort_index, is_enabled, notes, user_id, created_at, updated_at
			 FROM providers WHERE id = ?`, id,
		).Scan(
			&p.ID, &p.Name, &p.BaseURL, &p.APIToken, &p.APIFormat, &p.Models,
			&p.InFailoverQueue, &p.SortIndex, &p.IsEnabled, &p.Notes,
			&p.UserID, &p.CreatedAt, &p.UpdatedAt,
		)
	} else {
		err = h.DB.QueryRow(
			`SELECT id, name, base_url, api_token, api_format, models,
			 in_failover_queue, sort_index, is_enabled, notes, user_id, created_at, updated_at
			 FROM providers WHERE id = ? AND user_id = ?`, id, userID,
		).Scan(
			&p.ID, &p.Name, &p.BaseURL, &p.APIToken, &p.APIFormat, &p.Models,
			&p.InFailoverQueue, &p.SortIndex, &p.IsEnabled, &p.Notes,
			&p.UserID, &p.CreatedAt, &p.UpdatedAt,
		)
	}
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "供应商不存在"})
		return
	}
	c.JSON(http.StatusOK, p)
}

// GetAllEnabled 获取所有已启用的供应商（代理路由 fallback 用）
func (h *ProviderHandler) GetAllEnabled() ([]models.Provider, error) {
	rows, err := h.DB.Query(
		`SELECT id, name, base_url, api_token, api_format, models,
		 in_failover_queue, sort_index, is_enabled, notes, user_id, created_at, updated_at
		 FROM providers WHERE is_enabled = 1
		 ORDER BY sort_index, created_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	providers := make([]models.Provider, 0)
	for rows.Next() {
		var p models.Provider
		if err := rows.Scan(
			&p.ID, &p.Name, &p.BaseURL, &p.APIToken, &p.APIFormat, &p.Models,
			&p.InFailoverQueue, &p.SortIndex, &p.IsEnabled, &p.Notes,
			&p.UserID, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			continue
		}
		providers = append(providers, p)
	}
	return providers, nil
}

// GetByAPIToken 根据 api_token 获取供应商（保留，向前兼容）
func (h *ProviderHandler) GetByAPIToken(token string) (*models.Provider, error) {
	row := h.DB.QueryRow(
		`SELECT id, name, base_url, api_token, api_format, models,
		 in_failover_queue, sort_index, is_enabled, notes, user_id, created_at, updated_at
		 FROM providers WHERE api_token = ? AND is_enabled = 1
		 LIMIT 1`,
		token,
	)
	var p models.Provider
	err := row.Scan(
		&p.ID, &p.Name, &p.BaseURL, &p.APIToken, &p.APIFormat, &p.Models,
		&p.InFailoverQueue, &p.SortIndex, &p.IsEnabled, &p.Notes,
		&p.UserID, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// GetByBearerKey 根据 api_token 获取供应商（Bearer token 路由匹配用）
func (h *ProviderHandler) GetByBearerKey(key string) (*models.Provider, error) {
	row := h.DB.QueryRow(
		`SELECT id, name, base_url, api_token, api_format, models,
		 in_failover_queue, sort_index, is_enabled, notes, user_id, created_at, updated_at
		 FROM providers WHERE api_token = ? AND is_enabled = 1
		 LIMIT 1`,
		key,
	)
	var p models.Provider
	err := row.Scan(
		&p.ID, &p.Name, &p.BaseURL, &p.APIToken, &p.APIFormat, &p.Models,
		&p.InFailoverQueue, &p.SortIndex, &p.IsEnabled, &p.Notes,
		&p.UserID, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// GetByName 根据名称获取供应商（URL 路径路由用，大小写不敏感）
func (h *ProviderHandler) GetByName(name string) (*models.Provider, error) {
	row := h.DB.QueryRow(
		`SELECT id, name, base_url, api_token, api_format, models,
		 in_failover_queue, sort_index, is_enabled, notes, user_id, created_at, updated_at
		 FROM providers WHERE LOWER(name) = LOWER(?) AND is_enabled = 1
		 LIMIT 1`,
		name,
	)
	var p models.Provider
	err := row.Scan(
		&p.ID, &p.Name, &p.BaseURL, &p.APIToken, &p.APIFormat, &p.Models,
		&p.InFailoverQueue, &p.SortIndex, &p.IsEnabled, &p.Notes,
		&p.UserID, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// b2i bool 转 int（SQLite 用 0/1 表示布尔值）
func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// notifyChange 供应商变更后触发缓存失效
func (h *ProviderHandler) notifyChange() {
	if h.OnChange != nil {
		h.OnChange()
	}
}

func isValidAPIFormat(format string) bool {
	switch format {
	case models.APIFormatAnthropic, models.APIFormatOpenAIChat,
		models.APIFormatOpenAIResponses, models.APIFormatOpenAIImages:
		return true
	}
	return false
}

func validateBaseURL(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("base_url 格式无效")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("base_url 必须使用 http 或 https 协议")
	}
	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("base_url 缺少主机名")
	}

	// 拦截已知的本地主机名
	lower := strings.ToLower(host)
	if lower == "localhost" || lower == "127.0.0.1" || lower == "::1" || lower == "0.0.0.0" ||
		strings.HasSuffix(lower, ".local") || strings.HasSuffix(lower, ".internal") {
		return fmt.Errorf("base_url 不能指向内部地址")
	}

	// IP 字面量检查：拦截回环、私有、链路本地地址
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
			return fmt.Errorf("base_url 不能指向内部地址")
		}
	}

	// DNS 解析检查：防止 DNS 重绑定攻击
	ips, err := net.LookupHost(host)
	if err != nil {
		return fmt.Errorf("base_url 域名解析失败: %w", err)
	}
	for _, ipStr := range ips {
		ip := net.ParseIP(ipStr)
		if ip == nil {
			continue
		}
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
			return fmt.Errorf("base_url 解析到内部地址，拒绝访问")
		}
	}

	return nil
}
