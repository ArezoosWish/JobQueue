package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	NATS     NATSConfig     `mapstructure:"nats"`
	Services ServicesConfig `mapstructure:"services"`
	Logging  LoggingConfig  `mapstructure:"logging"`
	Health   HealthConfig   `mapstructure:"health"`
}

type ServerConfig struct {
	Port         int           `mapstructure:"port"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
	IdleTimeout  time.Duration `mapstructure:"idle_timeout"`
	StaticPath   string        `mapstructure:"static_path"`
	TemplatePath string        `mapstructure:"template_path"`
}

type NATSConfig struct {
	URL            string        `mapstructure:"url"`
	ClusterID      string        `mapstructure:"cluster_id"`
	ClientID       string        `mapstructure:"client_id"`
	ConnectTimeout time.Duration `mapstructure:"connect_timeout"`
	ReconnectWait  time.Duration `mapstructure:"reconnect_wait"`
	MaxReconnects  int           `mapstructure:"max_reconnects"`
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

type LoggingConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

type HealthConfig struct {
	Enabled bool          `mapstructure:"enabled"`
	Port    int           `mapstructure:"port"`
	Timeout time.Duration `mapstructure:"timeout"`
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("../../config")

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
	// Server defaults
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.read_timeout", "30s")
	viper.SetDefault("server.write_timeout", "30s")
	viper.SetDefault("server.idle_timeout", "60s")
	viper.SetDefault("server.static_path", "./static")
	viper.SetDefault("server.template_path", "./templates")

	// NATS defaults
	viper.SetDefault("nats.url", "nats://localhost:4222")
	viper.SetDefault("nats.cluster_id", "sol-jobqueue")
	viper.SetDefault("nats.client_id", "web-dashboard")
	viper.SetDefault("nats.connect_timeout", "10s")
	viper.SetDefault("nats.reconnect_wait", "1s")
	viper.SetDefault("nats.max_reconnects", -1)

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

	// Logging defaults
	viper.SetDefault("logging.level", "info")
	viper.SetDefault("logging.format", "json")

	// Health defaults
	viper.SetDefault("health.enabled", true)
	viper.SetDefault("health.port", 8086)
	viper.SetDefault("health.timeout", "5s")
}

func bindEnvVars() {
	// Server
	viper.BindEnv("server.port", "WEB_SERVER_PORT")

	// NATS
	viper.BindEnv("nats.url", "NATS_URL")
	viper.BindEnv("nats.cluster_id", "NATS_CLUSTER_ID")
	viper.BindEnv("nats.client_id", "WEB_CLIENT_ID")

	// Services
	viper.BindEnv("services.job_service.url", "JOB_SERVICE_URL")
	viper.BindEnv("services.worker_service.url", "WORKER_SERVICE_URL")
	viper.BindEnv("services.scheduler_service.url", "SCHEDULER_SERVICE_URL")
	viper.BindEnv("services.notification_service.url", "NOTIFICATION_SERVICE_URL")

	// Logging
	viper.BindEnv("logging.level", "LOG_LEVEL")
	viper.BindEnv("logging.format", "LOG_FORMAT")
}
