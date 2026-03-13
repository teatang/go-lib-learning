package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config 全局配置
type Config struct {
	// 数据库配置
	DBType string
	DBPath string

	// MySQL配置
	MySQLHost     string
	MySQLPort     int
	MySQLUser     string
	MySQLPassword string
	MySQLDatabase string

	// Redis配置
	RedisHost string
	RedisPort int

	// 应用配置
	AppHost    string
	AppPort    int
	AppDebug   bool
}

// Load 加载配置
func Load() *Config {
	// 加载 .env 文件（如果存在）
	_ = godotenv.Load()

	return &Config{
		// 数据库配置
		DBType: getEnv("DB_TYPE", "sqlite"),
		DBPath: getEnv("DB_PATH", ":memory:"),

		// MySQL配置
		MySQLHost:     getEnv("MYSQL_HOST", "localhost"),
		MySQLPort:     getEnvInt("MYSQL_PORT", 3306),
		MySQLUser:     getEnv("MYSQL_USER", "root"),
		MySQLPassword: getEnv("MYSQL_PASSWORD", ""),
		MySQLDatabase: getEnv("MYSQL_DATABASE", "test"),

		// Redis配置
		RedisHost: getEnv("REDIS_HOST", "localhost"),
		RedisPort: getEnvInt("REDIS_PORT", 6379),

		// 应用配置
		AppHost:  getEnv("APP_HOST", "0.0.0.0"),
		AppPort:  getEnvInt("APP_PORT", 8080),
		AppDebug: getEnvBool("APP_DEBUG", false),
	}
}

// 获取环境变量字符串
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// 获取环境变量整数
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		var intValue int
		if _, err := fmt.Sscanf(value, "%d", &intValue); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// 获取环境变量布尔值
func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		return value == "true" || value == "1" || value == "yes"
	}
	return defaultValue
}
