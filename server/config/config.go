// Package config 应用配置管理
// 所有配置从环境变量读取，敏感项（JWT_SECRET）必须设置，无默认值。
package config

import (
	"log"
	"os"
)

// Config 应用配置
type Config struct {
	Port          string // 监听端口，默认 8080
	DBPath        string // SQLite 文件路径，默认 ./data/tokenmanager.db
	JWTSecret     string // JWT 签名密钥，必须设置，不可为空
	AdminEmail    string // 管理员登录名（首次初始化用）
	AdminPassword string // 管理员密码（首次初始化用）
	RegisterCode  string // 注册邀请码
}

// Load 读取环境变量返回配置，JWT_SECRET 缺失时 log.Fatalf 退出
func Load() *Config {
	return &Config{
		Port:          getEnv("PORT", "8080"),
		DBPath:        getEnv("DB_PATH", "./data/tokenmanager.db"),
		JWTSecret:     getEnvRequired("JWT_SECRET"),
		AdminEmail:    getEnv("ADMIN_EMAIL", "admin"),
		AdminPassword: getEnvRequired("ADMIN_PASSWORD"),
		RegisterCode:  getEnvRequired("REGISTER_CODE"),
	}
}

// getEnv 读取环境变量，未设置时返回 fallback 默认值
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// getEnvRequired 读取环境变量，未设置时终止进程
// 用于 JWT_SECRET 等必须配置项
func getEnvRequired(key string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	log.Fatalf("环境变量 %s 必须设置", key)
	return ""
}
