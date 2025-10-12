package utils

import (
	"os"
	"strconv"
)

// getEnvOrDefault returns environment variable value or default if not set
func GetEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// GetPortFromEnv returns the port number from the specified environment variable, or the default value if the variable is not set or invalid.
func GetPortFromEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if port, err := strconv.Atoi(value); err == nil {
			return port
		}
	}
	return defaultValue
}
