package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort               string
	DBUrl                 string
	JWTSecret             string
	JWTExpireHours        int
	SessionIdleHours      int
	EmailVerifyTTLMinutes int

	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	SMTPFrom     string
	SMTPFromName string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("Info: file .env tidak ditemukan")
	}

	return &Config{
		AppPort:               getEnv("APP_PORT", "8080"),
		DBUrl:                 getEnv("DB_URL", ""),
		JWTSecret:             getEnv("JWT_SECRET", ""),
		JWTExpireHours:        getEnvInt("JWT_EXPIRE_HOURS", 720),
		SessionIdleHours:      getEnvInt("SESSION_IDLE_HOURS", 720),
		EmailVerifyTTLMinutes: getEnvInt("EMAIL_VERIFY_TTL_MINUTES", 15),

		SMTPHost:     getEnv("SMTP_HOST", ""),
		SMTPPort:     getEnvInt("SMTP_PORT", 587),
		SMTPUsername: getEnv("SMTP_USERNAME", ""),
		SMTPPassword: getEnv("SMTP_PASSWORD", ""),
		SMTPFrom:     getEnv("SMTP_FROM", ""),
		SMTPFromName: getEnv("SMTP_FROM_NAME", "Manaduitnya"),
	}
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback
	}

	n, err := strconv.Atoi(strings.TrimSpace(val))
	if err != nil {
		log.Printf("Info: nilai %s tidak valid, memakai default %d", key, fallback)
		return fallback
	}
	return n
}
