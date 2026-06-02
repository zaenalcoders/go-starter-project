package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppName string
	AppEnv  string
	AppPort string
	AppURL  string

	DBHost      string
	DBPort      string
	DBName      string
	DBUser      string
	DBPassword  string
	DBCharset   string
	DBParseTime string
	DBLoc       string

	JWTSecret    string
	JWTExpiresIn time.Duration

	RedisAddr     string
	RedisPassword string
	RedisDB       int

	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string
	SMTPFromName string

	StorageDisk       string
	StoragePublicPath string
	StoragePublicURL  string
	MaxUploadMB       int
}

func Load() Config {
	_ = godotenv.Load()

	exp, err := time.ParseDuration(env("JWT_EXPIRES_IN", "24h"))
	if err != nil {
		exp = 24 * time.Hour
	}

	return Config{
		AppName: env("APP_NAME", "GoCrudApp"), AppEnv: env("APP_ENV", "development"), AppPort: env("APP_PORT", "8080"), AppURL: env("APP_URL", "http://localhost:8080"),
		DBHost: env("DB_HOST", "localhost"), DBPort: env("DB_PORT", "3306"), DBName: env("DB_NAME", "db_go_crud"), DBUser: env("DB_USER", ""), DBPassword: env("DB_PASSWORD", ""), DBCharset: env("DB_CHARSET", "utf8mb4"), DBParseTime: env("DB_PARSE_TIME", "true"), DBLoc: env("DB_LOC", "Local"),
		JWTSecret: env("JWT_SECRET", "change-me"), JWTExpiresIn: exp,
		RedisAddr: env("REDIS_ADDR", "localhost:6379"), RedisPassword: env("REDIS_PASSWORD", ""), RedisDB: envInt("REDIS_DB", 0),
		SMTPHost: env("SMTP_HOST", "localhost"), SMTPPort: envInt("SMTP_PORT", 1025), SMTPUser: env("SMTP_USER", ""), SMTPPassword: env("SMTP_PASSWORD", ""), SMTPFrom: env("SMTP_FROM", "no-reply@example.com"), SMTPFromName: env("SMTP_FROM_NAME", "Go Crud App"),
		StorageDisk: env("STORAGE_DISK", "local"), StoragePublicPath: env("STORAGE_PUBLIC_PATH", "storage/app/public"), StoragePublicURL: env("STORAGE_PUBLIC_URL", "/storage"), MaxUploadMB: envInt("MAX_UPLOAD_MB", 5),
	}
}

func (c Config) MySQLDSN() string {
	loc := url.QueryEscape(c.DBLoc)
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=%s&loc=%s", c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName, c.DBCharset, c.DBParseTime, loc)
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v, err := strconv.Atoi(env(key, ""))
	if err != nil {
		return fallback
	}
	return v
}
