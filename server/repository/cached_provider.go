package repository

import (
	"sync"
	"time"

	"tokenmanager/models"
)

// CachedProviderRepository 在 ProviderRepository 之上添加短时内存缓存。
// Bearer token 和 name 查找是每个代理请求的热路径——在 4GB 内存服务器上，
// 避免对 SQLite 的频繁读查询可显著降低延迟和锁争用。
// 缓存条目默认 30 秒过期，供应商变更（CRUD）时主动失效。
// tokenCache 和 nameCache 最多各存 maxCacheSize 条，超限时清空重建。
const maxCacheSize = 1000

type CachedProviderRepository struct {
	repo *ProviderRepository
	ttl  time.Duration

	mu           sync.RWMutex
	tokenCache   map[string]*cachedEntry
	nameCache    map[string]*cachedEntry
	enabledCache *cachedListEntry
}

type cachedEntry struct {
	provider  *models.Provider
	expiresAt time.Time
}

type cachedListEntry struct {
	providers []models.Provider
	expiresAt time.Time
}

// NewCachedProviderRepository 创建带缓存的仓储实例
func NewCachedProviderRepository(repo *ProviderRepository, ttl time.Duration) *CachedProviderRepository {
	return &CachedProviderRepository{
		repo:       repo,
		ttl:        ttl,
		tokenCache: make(map[string]*cachedEntry),
		nameCache:  make(map[string]*cachedEntry),
	}
}

// Invalidate 清除所有缓存。供应商 Create/Update/Delete 后调用。
func (c *CachedProviderRepository) Invalidate() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.tokenCache = make(map[string]*cachedEntry)
	c.nameCache = make(map[string]*cachedEntry)
	c.enabledCache = nil
}

// FindByToken 从缓存查找，未命中则查询数据库并缓存结果
func (c *CachedProviderRepository) FindByToken(token string) (*models.Provider, error) {
	c.mu.RLock()
	if entry, ok := c.tokenCache[token]; ok && time.Now().Before(entry.expiresAt) {
		c.mu.RUnlock()
		if entry.provider == nil {
			return nil, nil
		}
		copied := *entry.provider
		return &copied, nil
	}
	c.mu.RUnlock()

	p, err := c.repo.FindByToken(token)
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	if len(c.tokenCache) >= maxCacheSize {
		c.tokenCache = make(map[string]*cachedEntry)
	}
	c.tokenCache[token] = &cachedEntry{provider: p, expiresAt: time.Now().Add(c.ttl)}
	c.mu.Unlock()

	if p == nil {
		return nil, nil
	}
	copied := *p
	return &copied, nil
}

// FindByName 从缓存查找，未命中则查询数据库
func (c *CachedProviderRepository) FindByName(name string) (*models.Provider, error) {
	c.mu.RLock()
	if entry, ok := c.nameCache[name]; ok && time.Now().Before(entry.expiresAt) {
		c.mu.RUnlock()
		if entry.provider == nil {
			return nil, nil
		}
		copied := *entry.provider
		return &copied, nil
	}
	c.mu.RUnlock()

	p, err := c.repo.FindByName(name)
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	if len(c.nameCache) >= maxCacheSize {
		c.nameCache = make(map[string]*cachedEntry)
	}
	c.nameCache[name] = &cachedEntry{provider: p, expiresAt: time.Now().Add(c.ttl)}
	c.mu.Unlock()

	if p == nil {
		return nil, nil
	}
	copied := *p
	return &copied, nil
}

// FindAllEnabled 缓存已启用供应商列表
func (c *CachedProviderRepository) FindAllEnabled() ([]models.Provider, error) {
	c.mu.RLock()
	if c.enabledCache != nil && time.Now().Before(c.enabledCache.expiresAt) {
		result := make([]models.Provider, len(c.enabledCache.providers))
		copy(result, c.enabledCache.providers)
		c.mu.RUnlock()
		return result, nil
	}
	c.mu.RUnlock()

	providers, err := c.repo.FindAllEnabled()
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	c.enabledCache = &cachedListEntry{
		providers: providers,
		expiresAt: time.Now().Add(c.ttl),
	}
	c.mu.Unlock()

	result := make([]models.Provider, len(providers))
	copy(result, providers)
	return result, nil
}

// FindByID 直接委托，非热路径不缓存
func (c *CachedProviderRepository) FindByID(id string) (*models.Provider, error) {
	return c.repo.FindByID(id)
}

// FindByIDForUser 直接委托
func (c *CachedProviderRepository) FindByIDForUser(id string, userID interface{}) (*models.Provider, error) {
	return c.repo.FindByIDForUser(id, userID)
}

// ListForUser 直接委托
func (c *CachedProviderRepository) ListForUser(userID interface{}) ([]models.Provider, error) {
	return c.repo.ListForUser(userID)
}

// ListAll 直接委托
func (c *CachedProviderRepository) ListAll() ([]models.Provider, error) {
	return c.repo.ListAll()
}
