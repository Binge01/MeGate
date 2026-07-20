package config

import "os"

type Config struct {
	DBPath    string
	JWTSecret string
	Listen    string
}

func Load() *Config {
	return &Config{
		DBPath:    getEnv("MEGATE_DB_PATH", "megate.db"),
		JWTSecret: getEnv("MEGATE_JWT_SECRET", "dev-secret-change-me"),
		Listen:    getEnv("MEGATE_LISTEN", ":8080"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
