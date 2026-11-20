package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	DatabaseURL    string
	DatabaseDirect string
	JWTSecret      string
	SecureCookie   bool
}

func Load() Config {
	// Untuk dev. `neon deploy` menulis ke .env.local, jadi cek itu dulu.
	// godotenv tidak menimpa variabel yang sudah ada di environment.
	_ = godotenv.Load(".env.local", ".env")

	c := Config{
		Port:           getenv("PORT", "8080"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		DatabaseDirect: os.Getenv("DATABASE_URL_UNPOOLED"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		SecureCookie:   os.Getenv("APP_ENV") == "production",
	}

	if c.DatabaseURL == "" {
		log.Fatal("DATABASE_URL belum diisi (lihat .env.example)")
	}
	if c.JWTSecret == "" {
		log.Fatal("JWT_SECRET belum diisi (lihat .env.example)")
	}
	if c.DatabaseDirect == "" {
		c.DatabaseDirect = c.DatabaseURL
	}
	return c
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
