// Package database 提供 SQLite 数据库的连接、迁移和通用工具
// 使用 modernc.org/sqlite 纯 Go 驱动，无需 CGO 编译。WAL 模式 + MaxOpenConns=1。
package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// DB 封装的标准数据库连接
type DB struct {
	*sql.DB
}

// New 创建并初始化数据库连接
// 自动创建数据库父目录，启用 WAL/外键约束，执行 schema 迁移。
func New(path string) (*DB, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}

	db, err := sql.Open("sqlite", path+"?_journal_mode=WAL&_foreign_keys=on&_busy_timeout=5000")
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(1) // SQLite 写锁限制，串行化写入

	if err := runMigrations(db); err != nil {
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	return &DB{db}, nil
}

// runMigrations 执行 schema 建表语句
func runMigrations(db *sql.DB) error {
	for _, stmt := range schema {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("migration: %w\nsql: %s", err, stmt)
		}
	}
	return nil
}
