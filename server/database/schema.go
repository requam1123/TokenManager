package database

// schema 基础建表语句，启动时自动执行
var schema = []string{
	// 用户表
	`CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL DEFAULT '',
		email TEXT NOT NULL DEFAULT '',
		password_hash TEXT NOT NULL,
		role TEXT NOT NULL DEFAULT 'user',
		created_at INTEGER NOT NULL,
		updated_at INTEGER NOT NULL
	)`,
	// 供应商表
	`CREATE TABLE IF NOT EXISTS providers (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL UNIQUE,
		base_url TEXT NOT NULL,
		api_token TEXT NOT NULL,
		api_format TEXT NOT NULL DEFAULT 'openai_chat',
		models TEXT NOT NULL DEFAULT '[]',
		in_failover_queue INTEGER NOT NULL DEFAULT 0,
		sort_index INTEGER,
		is_enabled INTEGER NOT NULL DEFAULT 1,
		notes TEXT DEFAULT '',
		user_id INTEGER NOT NULL DEFAULT 0,
		created_at INTEGER NOT NULL,
		updated_at INTEGER NOT NULL
	)`,
	// 用量记录表
	`CREATE TABLE IF NOT EXISTS usage_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		request_id TEXT NOT NULL,
		user_id INTEGER NOT NULL DEFAULT 0,
		provider_id TEXT NOT NULL,
		model TEXT NOT NULL,
		request_model TEXT DEFAULT '',
		input_tokens INTEGER NOT NULL DEFAULT 0,
		output_tokens INTEGER NOT NULL DEFAULT 0,
		cache_read_tokens INTEGER NOT NULL DEFAULT 0,
		cache_creation_tokens INTEGER NOT NULL DEFAULT 0,
		input_cost_usd TEXT NOT NULL DEFAULT '0',
		output_cost_usd TEXT NOT NULL DEFAULT '0',
		cache_read_cost_usd TEXT NOT NULL DEFAULT '0',
		cache_creation_cost_usd TEXT NOT NULL DEFAULT '0',
		total_cost_usd TEXT NOT NULL DEFAULT '0',
		latency_ms INTEGER NOT NULL DEFAULT 0,
		is_streaming INTEGER NOT NULL DEFAULT 0,
		status_code INTEGER NOT NULL,
		error_message TEXT DEFAULT '',
		created_at INTEGER NOT NULL
	)`,
	// 用量查询索引
	`CREATE INDEX IF NOT EXISTS idx_usage_logs_created_at ON usage_logs(created_at)`,
	`CREATE INDEX IF NOT EXISTS idx_usage_logs_user_id ON usage_logs(user_id)`,
	`CREATE INDEX IF NOT EXISTS idx_usage_logs_provider ON usage_logs(provider_id)`,
	`CREATE INDEX IF NOT EXISTS idx_usage_logs_model ON usage_logs(model)`,

	// 设置表（key-value 存储，预留）
	`CREATE TABLE IF NOT EXISTS settings (
		key TEXT PRIMARY KEY,
		value TEXT
	)`,
}
