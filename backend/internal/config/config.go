package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	// Server
	ServerPort  string
	FrontendURL string

	// Database
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	// JWT
	JWTSecret     string
	JWTExpiration time.Duration

	// Storage
	UploadDir  string
	BuildDir   string
	TeacherDir string

	// Build
	DefaultTimeout   time.Duration
	DefaultMaxMemory int
	WorkerPoolSize   int
}

func Load() *Config {
	return &Config{
		ServerPort:  getEnv("SERVER_PORT", "8080"),
		FrontendURL: getEnv("FRONTEND_URL", "http://localhost:5173"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "testforge"),
		DBPassword: getEnv("DB_PASSWORD", "testforge"),
		DBName:     getEnv("DB_NAME", "testforge"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		JWTSecret:     getEnv("JWT_SECRET", "change-me-in-production"),
		JWTExpiration: parseDuration(getEnv("JWT_EXPIRATION", "24h")),

		UploadDir:  getEnv("UPLOAD_DIR", "./data/uploads"),
		BuildDir:   getEnv("BUILD_DIR", "./data/builds"),
		TeacherDir: getEnv("TEACHER_DIR", "./data/teachers"),

		DefaultTimeout:   parseDuration(getEnv("DEFAULT_TIMEOUT", "180s")),
		DefaultMaxMemory: parseInt(getEnv("DEFAULT_MAX_MEMORY_MB", "512")),
		WorkerPoolSize:   parseInt(getEnv("WORKER_POOL_SIZE", "4")),
	}
}

func (c *Config) DSN() string {
	return "host=" + c.DBHost +
		" port=" + c.DBPort +
		" user=" + c.DBUser +
		" password=" + c.DBPassword +
		" dbname=" + c.DBName +
		" sslmode=" + c.DBSSLMode
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseDuration(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		return 180 * time.Second
	}
	return d
}

func parseInt(s string) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return 4
	}
	return v
}
