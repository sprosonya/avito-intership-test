package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Logging  LoggingConfig  `yaml:"logging"`
}

type ServerConfig struct {
	Port        string `yaml:"port"`
	Environment string `yaml:"environment"`
}

type DatabaseConfig struct {
	Host            string        `yaml:"host"`
	Port            int           `yaml:"port"`
	Name            string        `yaml:"name"`
	Username        string        `yaml:"username"`
	Password        string        `yaml:"password"`
	SSLMode         string        `yaml:"ssl_mode"`
	MaxOpenConns    int           `yaml:"max_open_conns"`
	MaxIdleConns    int           `yaml:"max_idle_conns"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime"`
}

type LoggingConfig struct {
	Level string `yaml:"level"`
}

func (c *Config) DatabaseURL() string {
	// Получаем значения из переменных окружения или используем значения из конфига
	host := getEnv("DB_HOST", c.Database.Host)
	port := getEnvInt("DB_PORT", c.Database.Port)
	username := getEnv("DB_USERNAME", c.Database.Username)
	password := getEnv("DB_PASSWORD", c.Database.Password)
	name := getEnv("DB_NAME", c.Database.Name)
	sslMode := getEnv("DB_SSLMODE", c.Database.SSLMode)

	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		username,
		password,
		host,
		port,
		name,
		sslMode,
	)
}

// Вспомогательные функции для работы с переменными окружения
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		var result int
		fmt.Sscanf(value, "%d", &result)
		return result
	}
	return defaultValue
}

func Load() *Config {
	data, err := os.ReadFile("config/config.yaml")
	if err != nil {
		panic(fmt.Sprintf("Failed to read config: %v", err))
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		panic(fmt.Sprintf("Failed to parse config: %v", err))
	}

	return &cfg
}
