package config

import (
	"os"
	"strconv"
)

// Config 应用全局配置结构体
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	AI       AIConfig
}

// ServerConfig 服务端配置
type ServerConfig struct {
	Port string // 服务监听端口
	Mode string // 运行模式：debug（调试）、release（生产）
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	DSN string // 数据库连接字符串
}

// JWTConfig JWT 认证配置
type JWTConfig struct {
	Secret string // JWT 签名密钥
	Expire int    // 令牌有效期（单位：小时）
}

// AIConfig AI 大模型配置
type AIConfig struct {
	APIKey  string // AI API 密钥
	BaseURL string // AI API 接口地址
	Model   string // 使用的 AI 模型名称
}

// Load 从环境变量加载应用配置，未设置的环境变量使用默认值
func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
			Mode: getEnv("SERVER_MODE", "debug"),
		},
		Database: DatabaseConfig{
			DSN: getEnv("DB_DSN", "./data/interview.db"),
		},
		JWT: JWTConfig{
			Secret: getEnv("JWT_SECRET", "interview-pilot-secret-key-2026"),
			Expire: mustAtoi(getEnv("JWT_EXPIRE", "168")), // 默认7天
		},
		AI: AIConfig{
			APIKey:  getEnv("AI_API_KEY", ""),
			BaseURL: getEnv("AI_BASE_URL", "https://api.openai.com/v1"),
			Model:   getEnv("AI_MODEL", "gpt-3.5-turbo"),
		},
	}
}

// getEnv 读取环境变量，若未设置则返回默认值
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// mustAtoi 将字符串转换为整数，转换失败时返回0
func mustAtoi(s string) int {
	v, _ := strconv.Atoi(s)
	return v
}
