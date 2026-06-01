package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// AppConfig holds all application configuration loaded from environment variables.
type AppConfig struct {
	AppName string
	AppEnv  string
	AppPort string

	JWTSecret      string
	JWTExpireHours int

	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string

	LobyDB  DBConfig
	LateDB  DBConfig
	AdminDB DBConfig
}

// DBConfig holds database connection configuration.
type DBConfig struct {
	Host     string
	Port     string
	Name     string
	User     string
	Password string
}

// App is the global application configuration instance.
var App AppConfig

// LoadEnv loads environment variables from .env file and validates required fields.
func LoadEnv() error {
	// Load .env file (ignore error if not found — rely on system env in production)
	_ = godotenv.Load()

	App = AppConfig{
		AppName: getEnv("APP_NAME", "GameServer"),
		AppEnv:  getEnv("APP_ENV", "development"),
		AppPort: getEnv("APP_PORT", "8080"),

		JWTSecret:      requireEnv("JWT_SECRET"),
		JWTExpireHours: getEnvInt("JWT_EXPIRE_HOURS", 720),

		GoogleClientID:     requireEnv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: requireEnv("GOOGLE_CLIENT_SECRET"),
		GoogleRedirectURL:  requireEnv("GOOGLE_REDIRECT_URL"),

		LobyDB: DBConfig{
			Host:     getEnv("LOBY_DB_HOST", "localhost"),
			Port:     getEnv("LOBY_DB_PORT", "3306"),
			Name:     requireEnv("LOBY_DB_NAME"),
			User:     getEnv("LOBY_DB_USER", "root"),
			Password: getEnv("LOBY_DB_PASSWORD", ""),
		},
		LateDB: DBConfig{
			Host:     getEnv("LATE_DB_HOST", "localhost"),
			Port:     getEnv("LATE_DB_PORT", "3306"),
			Name:     getEnv("LATE_DB_NAME", "late_db"),
			User:     getEnv("LATE_DB_USER", "root"),
			Password: getEnv("LATE_DB_PASSWORD", ""),
		},
		AdminDB: DBConfig{
			Host:     getEnv("ADMIN_DB_HOST", "localhost"),
			Port:     getEnv("ADMIN_DB_PORT", "3306"),
			Name:     getEnv("ADMIN_DB_NAME", "admin_db"),
			User:     getEnv("ADMIN_DB_USER", "root"),
			Password: getEnv("ADMIN_DB_PASSWORD", ""),
		},
	}

	return nil
}

// DSN returns the MySQL DSN string for a given DBConfig.
func (db DBConfig) DSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		db.User, db.Password, db.Host, db.Port, db.Name,
	)
}

// getEnv returns the value of an env variable or a fallback default.
func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

// requireEnv returns the value of an env variable or panics if not set.
func requireEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		panic(fmt.Sprintf("required environment variable %q is not set", key))
	}
	return val
}

// getEnvInt returns an integer env variable or a fallback default.
func getEnvInt(key string, fallback int) int {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	n, err := strconv.Atoi(val)
	if err != nil {
		return fallback
	}
	return n
}
