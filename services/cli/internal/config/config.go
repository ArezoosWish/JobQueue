package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Services ServicesConfig `mapstructure:"services"`
	Output   OutputConfig   `mapstructure:"output"`
	Logging  LoggingConfig  `mapstructure:"logging"`
}

type ServicesConfig struct {
	JobService          ServiceEndpoint `mapstructure:"job_service"`
	WorkerService       ServiceEndpoint `mapstructure:"worker_service"`
	SchedulerService    ServiceEndpoint `mapstructure:"scheduler_service"`
	NotificationService ServiceEndpoint `mapstructure:"notification_service"`
}

type ServiceEndpoint struct {
	URL     string        `mapstructure:"url"`
	Timeout time.Duration `mapstructure:"timeout"`
	Enabled bool          `mapstructure:"enabled"`
}

type OutputConfig struct {
	Format string `mapstructure:"format"` // json, table, yaml
	Color  bool   `mapstructure:"color"`
	Quiet  bool   `mapstructure:"quiet"`
}

type LoggingConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("../../config")
	viper.AddConfigPath("$HOME/.sol-jobqueue")

	// Set defaults
	setDefaults()

	// Read config file
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	// Bind environment variables
	bindEnvVars()

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &config, nil
}

func setDefaults() {
	// Services defaults
	viper.SetDefault("services.job_service.url", "http://localhost:8081")
	viper.SetDefault("services.job_service.timeout", "10s")
	viper.SetDefault("services.job_service.enabled", true)

	viper.SetDefault("services.worker_service.url", "http://localhost:8082")
	viper.SetDefault("services.worker_service.timeout", "10s")
	viper.SetDefault("services.worker_service.enabled", true)

	viper.SetDefault("services.scheduler_service.url", "http://localhost:8085")
	viper.SetDefault("services.scheduler_service.timeout", "10s")
	viper.SetDefault("services.scheduler_service.enabled", true)

	viper.SetDefault("services.notification_service.url", "http://localhost:8083")
	viper.SetDefault("services.notification_service.timeout", "10s")
	viper.SetDefault("services.notification_service.enabled", true)

	// Output defaults
	viper.SetDefault("output.format", "table")
	viper.SetDefault("output.color", true)
	viper.SetDefault("output.quiet", false)

	// Logging defaults
	viper.SetDefault("logging.level", "info")
	viper.SetDefault("logging.format", "text")
}

func bindEnvVars() {
	// Services
	viper.BindEnv("services.job_service.url", "JOB_SERVICE_URL")
	viper.BindEnv("services.worker_service.url", "WORKER_SERVICE_URL")
	viper.BindEnv("services.scheduler_service.url", "SCHEDULER_SERVICE_URL")
	viper.BindEnv("services.notification_service.url", "NOTIFICATION_SERVICE_URL")

	// Output
	viper.BindEnv("output.format", "OUTPUT_FORMAT")
	viper.BindEnv("output.color", "OUTPUT_COLOR")
	viper.BindEnv("output.quiet", "OUTPUT_QUIET")

	// Logging
	viper.BindEnv("logging.level", "LOG_LEVEL")
	viper.BindEnv("logging.format", "LOG_FORMAT")
}
