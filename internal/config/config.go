package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort        string
	DBUrl          string
	JWTSecret      string
	JWTExpireHours int
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("Info: file .env tidak ditemukan")
	}

	expireHours, err := strconv.Atoi(getEnv("JWT_EXPIRE_HOURS", "24"))
	if err != nil {
		expireHours = 24
	}

	return &Config{
		AppPort:        getEnv("APP_PORT", "8080"),
		DBUrl:          getEnv("DB_URL", ""),
		JWTSecret:      getEnv("JWT_SECRET", ""),
		JWTExpireHours: expireHours,
	}
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}
