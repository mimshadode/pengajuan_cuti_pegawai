package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	ServerAddr string
	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string
	JWTSecret  string
	UploadDir  string
	CORSOrigin string
}

func Load() (Config, error) {
	return LoadFrom(os.Getenv)
}

func LoadFrom(getenv func(string) string) (Config, error) {
	required := []string{"DB_HOST", "DB_NAME", "DB_USER", "DB_PASS", "JWT_SECRET"}
	missing := make([]string, 0)
	for _, key := range required {
		if strings.TrimSpace(getenv(key)) == "" {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		return Config{}, fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}

	return Config{
		ServerAddr: valueOrDefault(getenv("SERVER_ADDR"), ":8080"),
		DBHost:     getenv("DB_HOST"),
		DBPort:     valueOrDefault(getenv("DB_PORT"), "5432"),
		DBName:     getenv("DB_NAME"),
		DBUser:     getenv("DB_USER"),
		DBPassword: getenv("DB_PASS"),
		JWTSecret:  getenv("JWT_SECRET"),
		UploadDir:  valueOrDefault(getenv("UPLOAD_DIR"), "./uploads"),
		CORSOrigin: valueOrDefault(getenv("CORS_ORIGIN"), "http://localhost:3000"),
	}, nil
}

func valueOrDefault(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
