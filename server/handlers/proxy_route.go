package handlers

import (
	"strings"

	"tokenmanager/models"
	"tokenmanager/repository"

	"github.com/gin-gonic/gin"
)

// resolveProviderFromContext 只通过 Bearer token 精确匹配供应商。
func resolveProviderFromContext(c *gin.Context, repo *repository.CachedProviderRepository) (*models.Provider, error) {
	auth := c.GetHeader("Authorization")
	if !strings.HasPrefix(auth, "Bearer ") {
		return nil, errNoProviders
	}
	token := strings.TrimPrefix(auth, "Bearer ")
	return repo.FindByToken(token)
}
