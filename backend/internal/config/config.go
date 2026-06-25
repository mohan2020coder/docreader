package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type AppConfig struct {
	Name  string `json:"name"`
	Env   string `json:"env"`
	Port  int    `json:"port"`
	Debug bool   `json:"debug"`
}

type DatabaseConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	Name     string `json:"name"`
	URL      string `json:"url"`
}

type RedisConfig struct {
	Host string `json:"host"`
	Port int    `json:"port"`
	URL  string `json:"url"`
}

type JWTConfig struct {
	Secret            string        `json:"secret"`
	Expiration        time.Duration `json:"expiration"`
	RefreshExpiration time.Duration `json:"refresh_expiration"`
}

type MinIOConfig struct {
	Endpoint  string `json:"endpoint"`
	AccessKey string `json:"access_key"`
	SecretKey string `json:"secret_key"`
	Bucket    string `json:"bucket"`
	SSL       bool   `json:"ssl"`
	Region    string `json:"region"`
}

type QdrantConfig struct {
	Host    string `json:"host"`
	Port    int    `json:"port"`
	APIKey  string `json:"api_key"`
	UseTLS  bool   `json:"use_tls"`
}

type RateLimitConfig struct {
	Enabled bool `json:"enabled"`
	Limit   int  `json:"limit"`
	Window  int  `json:"window"`
}

type Config struct {
	App            AppConfig      `json:"app"`
	Database       DatabaseConfig `json:"database"`
	Redis          RedisConfig    `json:"redis"`
	JWT            JWTConfig      `json:"jwt"`
	MinIO          MinIOConfig    `json:"minio"`
	Qdrant         QdrantConfig   `json:"qdrant"`
	AIServiceURL   string         `json:"ai_service_url"`
	CORSOrigins    []string       `json:"cors_origins"`
	RateLimit      RateLimitConfig `json:"rate_limit"`
	StorageDriver  string         `json:"storage_driver"`
	UploadMaxSize  int64          `json:"upload_max_size"`
	ProcessWorkers int            `json:"process_workers"`
}

func getEnvOrDefault(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvAsInt(key string, defaultVal int) int {
	if val := os.Getenv(key); val != "" {
		i, err := strconv.Atoi(val)
		if err == nil {
			return i
		}
	}
	return defaultVal
}

func getEnvAsBool(key string, defaultVal bool) bool {
	if val := os.Getenv(key); val != "" {
		b, err := strconv.ParseBool(val)
		if err == nil {
			return b
		}
	}
	return defaultVal
}

func getEnvAsDuration(key string, defaultVal time.Duration) time.Duration {
	if val := os.Getenv(key); val != "" {
		d, err := time.ParseDuration(val)
		if err == nil {
			return d
		}
	}
	return defaultVal
}

func Load() *Config {
	cfg := &Config{
		App: AppConfig{
			Name:  getEnvOrDefault("APP_NAME", "docreader"),
			Env:   getEnvOrDefault("APP_ENV", "development"),
			Port:  getEnvAsInt("APP_PORT", 8080),
			Debug: getEnvAsBool("APP_DEBUG", false),
		},
		Database: DatabaseConfig{
			Host:     getEnvOrDefault("DB_HOST", "localhost"),
			Port:     getEnvAsInt("DB_PORT", 5432),
			User:     getEnvOrDefault("DB_USER", "postgres"),
			Password: getEnvOrDefault("DB_PASSWORD", "postgres"),
			Name:     getEnvOrDefault("DB_NAME", "docreader"),
		},
		Redis: RedisConfig{
			Host: getEnvOrDefault("REDIS_HOST", "localhost"),
			Port: getEnvAsInt("REDIS_PORT", 6379),
		},
		JWT: JWTConfig{
			Secret:            getEnvOrDefault("JWT_SECRET", "change-me-in-production"),
			Expiration:        getEnvAsDuration("JWT_EXPIRATION", 15*time.Minute),
			RefreshExpiration: getEnvAsDuration("JWT_REFRESH_EXPIRATION", 7*24*time.Hour),
		},
		MinIO: MinIOConfig{
			Endpoint:  getEnvOrDefault("MINIO_ENDPOINT", "localhost:9000"),
			AccessKey: getEnvOrDefault("MINIO_ACCESS_KEY", "minioadmin"),
			SecretKey: getEnvOrDefault("MINIO_SECRET_KEY", "minioadmin"),
			Bucket:    getEnvOrDefault("MINIO_BUCKET", "documents"),
			SSL:       getEnvAsBool("MINIO_SSL", false),
			Region:    getEnvOrDefault("MINIO_REGION", "us-east-1"),
		},
		Qdrant: QdrantConfig{
			Host:   getEnvOrDefault("QDRANT_HOST", "localhost"),
			Port:   getEnvAsInt("QDRANT_PORT", 6334),
			APIKey: getEnvOrDefault("QDRANT_API_KEY", ""),
			UseTLS: getEnvAsBool("QDRANT_USE_TLS", false),
		},
		AIServiceURL:  getEnvOrDefault("AI_SERVICE_URL", "http://localhost:8000"),
		CORSOrigins:   strings.Split(getEnvOrDefault("CORS_ORIGINS", "http://localhost:3000"), ","),
		StorageDriver: getEnvOrDefault("STORAGE_DRIVER", "minio"),
		UploadMaxSize: int64(getEnvAsInt("UPLOAD_MAX_SIZE", 50 * 1024 * 1024)),
		RateLimit: RateLimitConfig{
			Enabled: getEnvAsBool("RATE_LIMIT_ENABLED", true),
			Limit:   getEnvAsInt("RATE_LIMIT_LIMIT", 100),
			Window:  getEnvAsInt("RATE_LIMIT_WINDOW", 60),
		},
		ProcessWorkers: getEnvAsInt("PROCESS_WORKERS", 4),
	}

	if cfg.Database.URL == "" {
		cfg.Database.URL = fmt.Sprintf(
			"postgres://%s:%s@%s:%d/%s?sslmode=disable",
			cfg.Database.User, cfg.Database.Password,
			cfg.Database.Host, cfg.Database.Port,
			cfg.Database.Name,
		)
	}

	if cfg.Redis.URL == "" {
		cfg.Redis.URL = fmt.Sprintf("redis://%s:%d/0", cfg.Redis.Host, cfg.Redis.Port)
	}

	return cfg
}

func (c *Config) IsProduction() bool {
	return c.App.Env == "production"
}

func (c *Config) DSN() string {
	return c.Database.URL
}

func (c *Config) RedisURL() string {
	return c.Redis.URL
}

func (a AppConfig) Addr() string {
	return fmt.Sprintf(":%d", a.Port)
}

func (r RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}
