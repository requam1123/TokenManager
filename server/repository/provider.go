// Package repository 实现数据访问层，封装 SQL 查询逻辑。
// 通过统一的 scan 辅助函数消除 handler 层中的重复列扫描代码。
package repository

import (
	"database/sql"

	"tokenmanager/models"
)

// ProviderRepository 封装 providers 表的所有查询操作。
// 由 ProxyHandler 和 ProviderHandler 通过依赖注入使用。
type ProviderRepository struct {
	db *sql.DB
}

// NewProviderRepository 创建仓储实例。db 应为已初始化的 SQLite 连接。
func NewProviderRepository(db *sql.DB) *ProviderRepository {
	return &ProviderRepository{db: db}
}

// providerColumns 定义 SELECT 时的列顺序，与 scanProvider 的 Scan 顺序一致。
// 修改表结构时需同步更新此处和 scanProvider。
const providerColumns = `id, name, base_url, api_token, api_format, models,
	in_failover_queue, sort_index, is_enabled, notes, user_id, created_at, updated_at`

// scanProvider 将单行查询结果扫描为 Provider 结构体。
// 统一 13 列的 Scan 调用，消除原先分散在各 handler 中的重复代码。
func scanProvider(row interface{ Scan(...interface{}) error }) (*models.Provider, error) {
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

func scanProviders(rows *sql.Rows) ([]models.Provider, error) {
	providers := make([]models.Provider, 0)
	for rows.Next() {
		p, err := scanProvider(rows)
		if err != nil {
			continue
		}
		providers = append(providers, *p)
	}
	return providers, nil
}

// FindByToken 通过 API token 查找启用的供应商。
// 用于 Bearer token 路由：请求中的 Authorization header 直接匹配供应商的 api_token 字段。
func (r *ProviderRepository) FindByToken(token string) (*models.Provider, error) {
	row := r.db.QueryRow(
		`SELECT `+providerColumns+` FROM providers WHERE api_token = ? AND is_enabled = 1 LIMIT 1`,
		token,
	)
	return scanProvider(row)
}

// FindByName 按名称（大小写不敏感）查找启用的供应商。
// 用于 URL 路径路由：/:provider/v1/messages 中的 provider 参数。
func (r *ProviderRepository) FindByName(name string) (*models.Provider, error) {
	row := r.db.QueryRow(
		`SELECT `+providerColumns+` FROM providers WHERE LOWER(name) = LOWER(?) AND is_enabled = 1 LIMIT 1`,
		name,
	)
	return scanProvider(row)
}

// FindAllEnabled 返回所有启用的供应商，按 sort_index 排序。
// 用于模型名匹配路由：遍历所有供应商的 models 列表寻找匹配项。
func (r *ProviderRepository) FindAllEnabled() ([]models.Provider, error) {
	rows, err := r.db.Query(
		`SELECT `+providerColumns+` FROM providers WHERE is_enabled = 1 ORDER BY sort_index, created_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanProviders(rows)
}

func (r *ProviderRepository) FindByID(id string) (*models.Provider, error) {
	row := r.db.QueryRow(
		`SELECT `+providerColumns+` FROM providers WHERE id = ?`, id,
	)
	return scanProvider(row)
}

func (r *ProviderRepository) FindByIDForUser(id string, userID interface{}) (*models.Provider, error) {
	row := r.db.QueryRow(
		`SELECT `+providerColumns+` FROM providers WHERE id = ? AND user_id = ?`, id, userID,
	)
	return scanProvider(row)
}

func (r *ProviderRepository) ListForUser(userID interface{}) ([]models.Provider, error) {
	rows, err := r.db.Query(
		`SELECT `+providerColumns+` FROM providers WHERE user_id = ? ORDER BY sort_index, created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanProviders(rows)
}

func (r *ProviderRepository) ListAll() ([]models.Provider, error) {
	rows, err := r.db.Query(
		`SELECT ` + providerColumns + ` FROM providers ORDER BY sort_index, created_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanProviders(rows)
}
