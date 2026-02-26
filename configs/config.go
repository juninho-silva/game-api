package configs

import "os"

type Config struct {
	ServerAddress string
	Environment   string
}

func LoadConfig() *Config {
	// Heroku (and other platforms) provide the listening port via PORT env var.
	port := os.Getenv("PORT")
	if port == "" {
		// fall back to custom SERVER_ADDRESS or default
		port = getEnvOrDefault("SERVER_ADDRESS", ":8080")
	} else {
		port = ":" + port
	}

	return &Config{
		ServerAddress: port,
		Environment:   getEnvOrDefault("ENVIRONMENT", "development"),
	}
}

func getEnvOrDefault(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
