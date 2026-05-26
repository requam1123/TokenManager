package database

import (
	"database/sql"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// Seed 预置管理员账号（users 表为空时才写入）
func Seed(db *sql.DB, adminEmail, adminPassword string) error {
	return seedAdmin(db, adminEmail, adminPassword)
}

// seedAdmin 创建管理员账号
func seedAdmin(db *sql.DB, email, password string) error {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		return fmt.Errorf("check users: %w", err)
	}
	if count > 0 {
		return nil
	}

	hash := HashPassword(password)
	now := time.Now().Unix()
	_, err := db.Exec(
		"INSERT INTO users (username, email, password_hash, role, created_at, updated_at) VALUES ('admin', ?, ?, 'admin', ?, ?)",
		email, hash, now, now,
	)
	if err != nil {
		return fmt.Errorf("seed admin: %w", err)
	}
	return nil
}

// HashPassword bcrypt 哈希密码
func HashPassword(password string) string {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		panic(fmt.Sprintf("bcrypt hash failed: %v", err))
	}
	return string(bytes)
}

// CheckPassword 验证密码是否匹配 bcrypt 哈希
func CheckPassword(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
