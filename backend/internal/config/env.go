package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
	_ "time/tzdata"
)

type Config struct {
	DatabaseURL   string
	RedisURL      string
	Addr          string
	StaticDir     string
	ClinicZone    *time.Location
	SecureCookies bool
}

func FromEnv() (Config, error) {
	cfg := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		RedisURL:    os.Getenv("REDIS_URL"),
		Addr:        withDefault("ADDR", ":8080"),
		StaticDir:   withDefault("STATIC_DIR", "public"),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	zone, err := time.LoadLocation("Asia/Almaty")
	if err != nil {
		return Config{}, fmt.Errorf("load clinic time zone: %w", err)
	}
	cfg.ClinicZone = zone
	cfg.SecureCookies, err = strconv.ParseBool(withDefault("SECURE_COOKIES", "false"))
	if err != nil {
		return Config{}, errors.New("SECURE_COOKIES must be a boolean")
	}
	return cfg, nil
}

func withDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
