package config

import (
	"bufio"
	"os"
	"strings"
	"time"
)

type Config struct {
	Port           string
	FrontendOrigin string
	MongoURI       string
	JWTSecret      string
	JWTExpiresIn   time.Duration
	NodeEnv        string
}

func Load() Config {
	loadDotEnv(".env")

	expiresIn, err := time.ParseDuration(getenv("JWT_EXPIRES_IN", "2h"))
	if err != nil {
		expiresIn = 2 * time.Hour
	}

	return Config{
		Port:           getenv("PORT", "4000"),
		FrontendOrigin: getenv("FRONTEND_ORIGIN", "http://localhost:3001"),
		MongoURI:       getenv("MONGODB_URI", "mongodb://127.0.0.1:27017/support_ticket_security"),
		JWTSecret:      getenv("JWT_SECRET", "secret"),
		JWTExpiresIn:   expiresIn,
		NodeEnv:        getenv("NODE_ENV", "development"),
	}
}

func loadDotEnv(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if key != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, value)
		}
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
