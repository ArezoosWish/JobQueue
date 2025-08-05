package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// LoadFromFile loads configuration from a .env file
func LoadFromFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("failed to open config file %s: %w", filename, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse key=value pairs
		if strings.Contains(line, "=") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				key := strings.TrimSpace(parts[0])
				value := strings.TrimSpace(parts[1])

				// Remove quotes if present
				if len(value) >= 2 && (value[0] == '"' && value[len(value)-1] == '"') {
					value = value[1 : len(value)-1]
				}

				os.Setenv(key, value)
			}
		}
	}

	return scanner.Err()
}

// LoadEnvironment loads configuration for a specific environment
func LoadEnvironment(env string) error {
	configFile := fmt.Sprintf("config/%s.env", env)

	// Check if config file exists
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		return fmt.Errorf("config file %s does not exist", configFile)
	}

	return LoadFromFile(configFile)
}

// LoadDefault loads the default development configuration
func LoadDefault() error {
	return LoadEnvironment("development")
}

// GetEnvironment returns the current environment
func GetEnvironment() string {
	return getEnv("ENVIRONMENT", "development")
}

// ValidateConfig validates the loaded configuration
func ValidateConfig(config *Config) error {
	// Validate database configuration
	if config.Database.Host == "" {
		return fmt.Errorf("database host is required")
	}
	if config.Database.Port <= 0 {
		return fmt.Errorf("database port must be positive")
	}
	if config.Database.Name == "" {
		return fmt.Errorf("database name is required")
	}

	// Validate Redis configuration
	if config.Redis.Host == "" {
		return fmt.Errorf("redis host is required")
	}
	if config.Redis.Port <= 0 {
		return fmt.Errorf("redis port must be positive")
	}

	// Validate NATS configuration
	if len(config.NATS.URLs) == 0 {
		return fmt.Errorf("at least one NATS URL is required")
	}

	// Validate server configuration
	if config.Server.Port <= 0 {
		return fmt.Errorf("server port must be positive")
	}

	// Validate worker configuration
	if config.Worker.PoolSize <= 0 {
		return fmt.Errorf("worker pool size must be positive")
	}
	if config.Worker.MaxRetries < 0 {
		return fmt.Errorf("worker max retries cannot be negative")
	}

	return nil
}

// PrintConfig prints the current configuration (without sensitive data)
func PrintConfig(config *Config) {
	fmt.Printf("Environment: %s\n", config.Environment)
	fmt.Printf("Log Level: %s\n", config.LogLevel)
	fmt.Printf("Database: %s:%d/%s\n", config.Database.Host, config.Database.Port, config.Database.Name)
	fmt.Printf("Redis: %s:%d\n", config.Redis.Host, config.Redis.Port)
	fmt.Printf("NATS: %s\n", config.GetPrimaryNATSURL())
	fmt.Printf("Server Port: %d\n", config.Server.Port)
	fmt.Printf("Worker Pool Size: %d\n", config.Worker.PoolSize)
	fmt.Printf("Monitoring Enabled: %t\n", config.Monitoring.Enabled)
}
