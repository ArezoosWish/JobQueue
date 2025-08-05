package logger

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// LoadConfigFromEnv loads logging configuration from environment variables
func LoadConfigFromEnv() Config {
	config := DefaultConfig()

	// Basic configuration
	if level := os.Getenv("LOG_LEVEL"); level != "" {
		config.Level = level
	}

	if format := os.Getenv("LOG_FORMAT"); format != "" {
		config.Format = format
	}

	if output := os.Getenv("LOG_OUTPUT"); output != "" {
		config.Output = output
	}

	if filePath := os.Getenv("LOG_FILE_PATH"); filePath != "" {
		config.FilePath = filePath
	}

	// File rotation configuration
	if maxSize := os.Getenv("LOG_MAX_SIZE"); maxSize != "" {
		if size, err := strconv.Atoi(maxSize); err == nil {
			config.MaxSize = size
		}
	}

	if maxBackups := os.Getenv("LOG_MAX_BACKUPS"); maxBackups != "" {
		if backups, err := strconv.Atoi(maxBackups); err == nil {
			config.MaxBackups = backups
		}
	}

	if maxAge := os.Getenv("LOG_MAX_AGE"); maxAge != "" {
		if age, err := strconv.Atoi(maxAge); err == nil {
			config.MaxAge = age
		}
	}

	if compress := os.Getenv("LOG_COMPRESS"); compress != "" {
		config.Compress = strings.ToLower(compress) == "true"
	}

	// Service information
	if serviceName := os.Getenv("SERVICE_NAME"); serviceName != "" {
		config.ServiceName = serviceName
	}

	if serviceVersion := os.Getenv("SERVICE_VERSION"); serviceVersion != "" {
		config.ServiceVersion = serviceVersion
	}

	if environment := os.Getenv("ENVIRONMENT"); environment != "" {
		config.Environment = environment
	}

	// Add additional default fields
	if config.DefaultFields == nil {
		config.DefaultFields = make(map[string]interface{})
	}

	// Add process ID
	config.DefaultFields["pid"] = os.Getpid()

	// Add hostname if not already set
	if _, exists := config.DefaultFields["hostname"]; !exists {
		config.DefaultFields["hostname"] = getHostname()
	}

	return config
}

// ValidateConfig validates the logging configuration
func ValidateConfig(config Config) error {
	// Validate log level
	validLevels := []string{"debug", "info", "warn", "error", "fatal", "panic"}
	levelValid := false
	for _, level := range validLevels {
		if config.Level == level {
			levelValid = true
			break
		}
	}
	if !levelValid {
		return fmt.Errorf("invalid log level: %s (valid levels: %v)", config.Level, validLevels)
	}

	// Validate format
	validFormats := []string{"json", "console"}
	formatValid := false
	for _, format := range validFormats {
		if config.Format == format {
			formatValid = true
			break
		}
	}
	if !formatValid {
		return fmt.Errorf("invalid log format: %s (valid formats: %v)", config.Format, validFormats)
	}

	// Validate output
	validOutputs := []string{"stdout", "stderr", "file"}
	outputValid := false
	for _, output := range validOutputs {
		if config.Output == output {
			outputValid = true
			break
		}
	}
	if !outputValid {
		return fmt.Errorf("invalid log output: %s (valid outputs: %v)", config.Output, validOutputs)
	}

	// Validate file path for file output
	if config.Output == "file" && config.FilePath == "" {
		return fmt.Errorf("file path is required when output is 'file'")
	}

	// Validate numeric values
	if config.MaxSize <= 0 {
		return fmt.Errorf("max size must be positive, got: %d", config.MaxSize)
	}

	if config.MaxBackups < 0 {
		return fmt.Errorf("max backups cannot be negative, got: %d", config.MaxBackups)
	}

	if config.MaxAge < 0 {
		return fmt.Errorf("max age cannot be negative, got: %d", config.MaxAge)
	}

	// Validate service information
	if config.ServiceName == "" {
		return fmt.Errorf("service name is required")
	}

	if config.ServiceVersion == "" {
		return fmt.Errorf("service version is required")
	}

	if config.Environment == "" {
		return fmt.Errorf("environment is required")
	}

	return nil
}

// GetLogLevelFromString converts a string to zap log level
func GetLogLevelFromString(level string) (string, error) {
	validLevels := map[string]string{
		"debug": "debug",
		"info":  "info",
		"warn":  "warn",
		"error": "error",
		"fatal": "fatal",
		"panic": "panic",
	}

	if validLevel, exists := validLevels[strings.ToLower(level)]; exists {
		return validLevel, nil
	}

	return "", fmt.Errorf("invalid log level: %s", level)
}

// IsDebugLevel checks if the current log level is debug
func IsDebugLevel(level string) bool {
	return strings.ToLower(level) == "debug"
}

// IsInfoLevel checks if the current log level is info or lower
func IsInfoLevel(level string) bool {
	levels := []string{"debug", "info", "warn", "error", "fatal", "panic"}
	levelLower := strings.ToLower(level)

	for _, l := range levels {
		if l == levelLower {
			return true
		}
	}
	return false
}

// IsWarnLevel checks if the current log level is warn or lower
func IsWarnLevel(level string) bool {
	levels := []string{"warn", "error", "fatal", "panic"}
	levelLower := strings.ToLower(level)

	for _, l := range levels {
		if l == levelLower {
			return true
		}
	}
	return false
}

// IsErrorLevel checks if the current log level is error or lower
func IsErrorLevel(level string) bool {
	levels := []string{"error", "fatal", "panic"}
	levelLower := strings.ToLower(level)

	for _, l := range levels {
		if l == levelLower {
			return true
		}
	}
	return false
}
