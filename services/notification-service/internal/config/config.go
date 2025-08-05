package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server  ServerConfig  `mapstructure:"server"`
	NATS    NATSConfig    `mapstructure:"nats"`
	Email   EmailConfig   `mapstructure:"email"`
	Webhook WebhookConfig `mapstructure:"webhook"`
	Logging LoggingConfig `mapstructure:"logging"`
	Health  HealthConfig  `mapstructure:"health"`
}

type ServerConfig struct {
	Port         int           `mapstructure:"port"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
	IdleTimeout  time.Duration `mapstructure:"idle_timeout"`
}

type NATSConfig struct {
	URL            string        `mapstructure:"url"`
	ClusterID      string        `mapstructure:"cluster_id"`
	ClientID       string        `mapstructure:"client_id"`
	ConnectTimeout time.Duration `mapstructure:"connect_timeout"`
	ReconnectWait  time.Duration `mapstructure:"reconnect_wait"`
	MaxReconnects  int           `mapstructure:"max_reconnects"`
}

type EmailConfig struct {
	Enabled    bool          `mapstructure:"enabled"`
	SMTPHost   string        `mapstructure:"smtp_host"`
	SMTPPort   int           `mapstructure:"smtp_port"`
	Username   string        `mapstructure:"username"`
	Password   string        `mapstructure:"password"`
	FromEmail  string        `mapstructure:"from_email"`
	FromName   string        `mapstructure:"from_name"`
	Timeout    time.Duration `mapstructure:"timeout"`
	MaxRetries int           `mapstructure:"max_retries"`
	RetryDelay time.Duration `mapstructure:"retry_delay"`
}

type WebhookConfig struct {
	Enabled     bool          `mapstructure:"enabled"`
	Timeout     time.Duration `mapstructure:"timeout"`
	MaxRetries  int           `mapstructure:"max_retries"`
	RetryDelay  time.Duration `mapstructure:"retry_delay"`
	MaxBodySize int64         `mapstructure:"max_body_size"`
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
	viper.SetDefault("server.port", 8083)
	viper.SetDefault("server.read_timeout", "30s")
	viper.SetDefault("server.write_timeout", "30s")
	viper.SetDefault("server.idle_timeout", "60s")

	// NATS defaults
	viper.SetDefault("nats.url", "nats://localhost:4222")
	viper.SetDefault("nats.cluster_id", "sol-jobqueue")
	viper.SetDefault("nats.client_id", "notification-service")
	viper.SetDefault("nats.connect_timeout", "10s")
	viper.SetDefault("nats.reconnect_wait", "1s")
	viper.SetDefault("nats.max_reconnects", -1)

	// Email defaults
	viper.SetDefault("email.enabled", true)
	viper.SetDefault("email.smtp_host", "localhost")
	viper.SetDefault("email.smtp_port", 1025)
	viper.SetDefault("email.from_email", "noreply@sol-jobqueue.local")
	viper.SetDefault("email.from_name", "Sol JobQueue")
	viper.SetDefault("email.timeout", "30s")
	viper.SetDefault("email.max_retries", 3)
	viper.SetDefault("email.retry_delay", "5s")

	// Webhook defaults
	viper.SetDefault("webhook.enabled", true)
	viper.SetDefault("webhook.timeout", "30s")
	viper.SetDefault("webhook.max_retries", 3)
	viper.SetDefault("webhook.retry_delay", "5s")
	viper.SetDefault("webhook.max_body_size", 1048576) // 1MB

	// Logging defaults
	viper.SetDefault("logging.level", "info")
	viper.SetDefault("logging.format", "json")

	// Health defaults
	viper.SetDefault("health.enabled", true)
	viper.SetDefault("health.port", 8084)
	viper.SetDefault("health.timeout", "5s")
}

func bindEnvVars() {
	// Server
	viper.BindEnv("server.port", "NOTIFICATION_SERVER_PORT")

	// NATS
	viper.BindEnv("nats.url", "NATS_URL")
	viper.BindEnv("nats.cluster_id", "NATS_CLUSTER_ID")
	viper.BindEnv("nats.client_id", "NOTIFICATION_CLIENT_ID")

	// Email
	viper.BindEnv("email.enabled", "EMAIL_ENABLED")
	viper.BindEnv("email.smtp_host", "SMTP_HOST")
	viper.BindEnv("email.smtp_port", "SMTP_PORT")
	viper.BindEnv("email.username", "SMTP_USERNAME")
	viper.BindEnv("email.password", "SMTP_PASSWORD")
	viper.BindEnv("email.from_email", "FROM_EMAIL")
	viper.BindEnv("email.from_name", "FROM_NAME")

	// Webhook
	viper.BindEnv("webhook.enabled", "WEBHOOK_ENABLED")
	viper.BindEnv("webhook.timeout", "WEBHOOK_TIMEOUT")
	viper.BindEnv("webhook.max_retries", "WEBHOOK_MAX_RETRIES")

	// Logging
	viper.BindEnv("logging.level", "LOG_LEVEL")
	viper.BindEnv("logging.format", "LOG_FORMAT")
}
