package conf

import (
	"os"
)

type Config struct {
	Env      string
	HTTPPort string
	DBURL    string
}

func Load() Config {
	return Config{
		Env:      pick("APP_ENV", "development"),
		HTTPPort: pick("HTTP_PORT", "8080"),
		DBURL:    pick("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/banjay?sslmode=disable"),
	}
}

func pick(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
