package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"tokenmanager/database"
	"tokenmanager/models"
	"tokenmanager/proxy"

	"github.com/gin-gonic/gin"
)

// ModelsHandler 处理模型列表获取和供应商连通性测试
type ModelsHandler struct {
	DB *database.DB
}

type fetchModelsRequest struct {
	BaseURL   string `json:"base_url" binding:"required"`
	APIToken  string `json:"api_token" binding:"required"`
	APIFormat string `json:"api_format" binding:"required"`
}

// FetchModels POST /api/providers/fetch-models
// 用当前表单值（provider 可能尚未保存）向上游请求模型列表
func (h *ModelsHandler) FetchModels(c *gin.Context) {
	var req fetchModelsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求格式错误"})
		return
	}

	if err := validateBaseURL(req.BaseURL); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	modelIDs, err := fetchUpstreamModels(c.Request.Context(), req.BaseURL, req.APIToken, req.APIFormat)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"models": []string{}, "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"models": modelIDs})
}

// TestConnectivity POST /api/providers/:id/test
// 用已保存的供应商配置测试上游连通性
func (h *ModelsHandler) TestConnectivity(c *gin.Context) {
	id := c.Param("id")
	role, _ := c.Get("role")
	userID, _ := c.Get("user_id")

	var p models.Provider
	var err error
	if role == "admin" {
		err = h.DB.QueryRow(
			`SELECT id, name, base_url, api_token, api_format FROM providers WHERE id = ?`, id,
		).Scan(&p.ID, &p.Name, &p.BaseURL, &p.APIToken, &p.APIFormat)
	} else {
		err = h.DB.QueryRow(
			`SELECT id, name, base_url, api_token, api_format FROM providers WHERE id = ? AND user_id = ?`, id, userID,
		).Scan(&p.ID, &p.Name, &p.BaseURL, &p.APIToken, &p.APIFormat)
	}
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "供应商不存在"})
		return
	}

	start := time.Now()
	_, fetchErr := fetchUpstreamModels(c.Request.Context(), p.BaseURL, p.APIToken, p.APIFormat)
	latency := time.Since(start).Milliseconds()

	if fetchErr != nil {
		c.JSON(http.StatusOK, gin.H{
			"success":    false,
			"message":    fmt.Sprintf("连接失败: %s", fetchErr.Error()),
			"latency_ms": latency,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"message":    "连接成功",
		"latency_ms": latency,
	})
}

// fetchUpstreamModels 向上游 /v1/models 发起 GET 请求并提取模型 ID 列表
func fetchUpstreamModels(ctx context.Context, baseURL, apiToken, apiFormat string) ([]string, error) {
	resp, err := proxy.ForwardGET(ctx, baseURL, apiToken, apiFormat, "/v1/models")
	if err != nil {
		return nil, fmt.Errorf("请求上游失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("上游返回 %d: %s", resp.StatusCode, truncate(string(body), 200))
	}

	var result struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("响应格式错误")
	}

	ids := make([]string, 0, len(result.Data))
	for _, m := range result.Data {
		if m.ID != "" {
			ids = append(ids, m.ID)
		}
	}
	return ids, nil
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
