package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// EnvVars holds the validated environment variables required for application configuration.
var EnvVars = map[string]string{}

func init() {
	requiredVars := []string{"HOST", "PORT", "USER", "PASSWORD", "DBNAME", "SSLMODE"}

	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	for _, name := range requiredVars {
		value := os.Getenv(name)
		if strings.TrimSpace(value) == "" {
			log.Fatalf("%s cannot be empty", name)
		}
		EnvVars[name] = value
	}
}
