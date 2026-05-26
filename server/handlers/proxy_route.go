package handlers

import (
	"encoding/json"
	"strings"

	"tokenmanager/models"
	"tokenmanager/repository"

	"github.com/gin-gonic/gin"
)

// resolveProviderFromContext 按优先级解析应该使用哪个上游供应商。
// 路由优先级（从高到低）：
//   1. Bearer token 直接匹配 — 请求头中的 API key 对应某个供应商
//   2. URL 路径指定 — /:provider/v1/messages 中显式指定供应商名
//   3. 模型名前缀 — "opencode/deepseek-v4" 中 "/" 前的部分作为供应商名
//   4. 模型列表匹配 — 遍历所有启用供应商的 models JSON 数组寻找精确匹配
// 返回值中的 resolvedModel 可能已去掉前缀（如 "opencode/gpt-4" → "gpt-4"）。
func resolveProviderFromContext(c *gin.Context, repo *repository.CachedProviderRepository, model, providerName string) (*models.Provider, string, error) {
	if auth := c.GetHeader("Authorization"); strings.HasPrefix(auth, "Bearer ") {
		token := strings.TrimPrefix(auth, "Bearer ")
		if p, err := repo.FindByToken(token); err == nil {
			return p, model, nil
		}
	}

	if providerName != "" {
		p, err := repo.FindByName(providerName)
		if err != nil || !p.IsEnabled {
			return nil, model, errProviderUnavailable(providerName)
		}
		return p, model, nil
	}

	if idx := strings.Index(model, "/"); idx > 0 {
		name := model[:idx]
		if p, err := repo.FindByName(name); err == nil {
			return p, model[idx+1:], nil
		}
	}

	providers, err := repo.FindAllEnabled()
	if err != nil || len(providers) == 0 {
		return nil, model, errNoProviders
	}

	if p := matchModelInList(providers, model); p != nil {
		return p, model, nil
	}

	return nil, model, errModelNotFound
}

// matchModelInList 遍历供应商列表，返回 models JSON 数组中包含目标模型名的第一个供应商。
// 供应商的 models 字段存储为 JSON 数组字符串，如 `["gpt-4","claude-3"]`。
func matchModelInList(providers []models.Provider, model string) *models.Provider {
	for _, p := range providers {
		var modelList []string
		if err := json.Unmarshal([]byte(p.Models), &modelList); err != nil {
			continue
		}
		for _, m := range modelList {
			if m == model {
				return &p
			}
		}
	}
	return nil
}
