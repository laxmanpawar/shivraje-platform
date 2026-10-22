package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port              string
	DBDriver          string
	DatabaseURL       string
	JWTSecret         string
	CORSOrigin        string
	Seed              bool
	SeedAdminCode     string
	SeedAdminMobile   string
	SeedAdminName     string
	SeedAdminPassword string
}

func Load() Config {
	_ = godotenv.Load()
	return Config{
		Port:              getenv("PORT", "8080"),
		DBDriver:          getenv("DB_DRIVER", "postgres"),
		DatabaseURL:       getenv("DATABASE_URL", "postgres://shivraje:shivraje@localhost:5432/shivraje?sslmode=disable"),
		JWTSecret:         getenv("JWT_SECRET", "dev-only-change-me"),
		CORSOrigin:        getenv("CORS_ORIGIN", "http://localhost:5173"),
		Seed:              getenv("SEED", "false") == "true",
		SeedAdminCode:     getenv("SEED_ADMIN_CODE", ""),
		SeedAdminMobile:   getenv("SEED_ADMIN_MOBILE", ""),
		SeedAdminName:     getenv("SEED_ADMIN_NAME", ""),
		SeedAdminPassword: getenv("SEED_ADMIN_PASSWORD", ""),
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
