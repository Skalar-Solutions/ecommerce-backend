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

	DBHost string
	DBPort string
	DBUser string
	DBPass string
	DBName string
}

// Load baca .env (kalau ada) lalu isi Config dari environment variable,
// fallback ke default kalau env-nya kosong.
func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system OS environment variables")
	}

	cfg := &Config{
		ServerPort: getEnv("SERVER_PORT", "8080"),
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPass:     getEnv("DB_PASS", "postgres"),
		DBName:     getEnv("DB_NAME", "satuklik"),
	}

	return cfg, nil
}

// DSN nyusun connection string Postgres dari Config ini.
// sslmode di-hardcode "disable" karena target sekarang cuma lokal & Docker
// Compose satu jaringan - begitu masuk ke deployment Biznet Gio NEO Lite
// (dua VPS terpisah), ini kemungkinan perlu diubah, jadi jangan disamain
// asumsinya nanti.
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