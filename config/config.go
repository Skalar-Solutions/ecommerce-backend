package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config nampung semua nilai environment yang dibutuhin aplikasi.
// Satu tempat baca env, bukan os.Getenv tersebar di banyak file.
type Config struct {
	ServerPort string
	AppEnv     string
	FrontendURL string

	DBHost string
	DBPort string
	DBUser string
	DBPass string
	DBName string

	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string
	XenditSecretKey     string
	XenditCallbackToken string

	JWTSecret string
}

// Load baca .env (kalau ada) lalu isi Config dari environment variable,
// fallback ke default kalau env-nya kosong.
func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system OS environment variables")
	}

	cfg := &Config{
		ServerPort: getEnv("SERVER_PORT", "8080"),
		AppEnv: getEnv("APP_ENV", "development"),
		FrontendURL:		getEnv("FRONTEND_URL", "http://localhost:5173"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPass:     getEnv("DB_PASS", "postgres"),
		DBName:     getEnv("DB_NAME", "satuklik"),

		GoogleClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret: getEnv("GOOGLE_CLIENT_SECRET", ""),
		GoogleRedirectURL:  getEnv("GOOGLE_REDIRECT_URL", "http://localhost:8080/auth/google/callback"),
		XenditSecretKey:     getEnv("XENDIT_SECRET_KEY", ""),
		XenditCallbackToken: getEnv("XENDIT_CALLBACK_TOKEN", ""),
		

		JWTSecret: getEnv("JWT_SECRET", ""),
	}

	return cfg
}

// DSN nyusun connection string Postgres dari Config ini.
func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		c.DBHost, c.DBPort, c.DBUser, c.DBPass, c.DBName,
	)
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
