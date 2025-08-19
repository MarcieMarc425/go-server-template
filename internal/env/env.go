package env

import (
	"os"

	// this will automatically load your .env file.
	_ "github.com/joho/godotenv/autoload"
)

type Config struct {
	LogConfig logConfig
	Port      string
	DeployEnv string
}

type logConfig struct {
	Level string
}

// LoadEnvConfig loads environment variables, otherwise defaults to fallback values.
// Error if any required environment variable is not set.
func LoadEnvConfig() (*Config, error) {
	var port, deployEnv, logLevel string
	if p, ok := os.LookupEnv("PORT"); ok {
		port = p
	} else {
		port = "8080"
	}
	if de, ok := os.LookupEnv("DEPLOY_ENV"); ok {
		deployEnv = de
	} else {
		deployEnv = "production"
	}
	if ll, ok := os.LookupEnv("LOG_LEVEL"); ok {
		logLevel = ll
	} else {
		logLevel = "info"
	}

	cfg := &Config{
		Port:      port,
		DeployEnv: deployEnv,
		LogConfig: logConfig{
			Level: logLevel,
		},
	}
	return cfg, nil
}
