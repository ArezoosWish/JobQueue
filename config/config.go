package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds all configuration for the application
type Config struct {
	Environment string
	LogLevel    string

	// Database configuration
	Database DatabaseConfig

	// Redis configuration
	Redis RedisConfig

	// NATS configuration
	NATS NATSConfig

	// Server configuration
	Server ServerConfig

	// Worker configuration
	Worker WorkerConfig

	// Monitoring configuration
	Monitoring MonitoringConfig
}

// DatabaseConfig holds database connection settings
type DatabaseConfig struct {
	Host     string
	Port     int
	Name     string
	User     string
	Password string
	SSLMode  string
	MaxConns int
	Timeout  time.Duration
}

// RedisConfig holds Redis connection settings
type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
	Timeout  time.Duration
}

// NATSConfig holds NATS connection settings
type NATSConfig struct {
	URLs               []string        `json:"urls" env:"NATS_URLS" envDefault:"nats://localhost:4222"`
	ClusterID          string          `json:"cluster_id" env:"NATS_CLUSTER_ID" envDefault:"smart-job-queue"`
	ClientID           string          `json:"client_id" env:"NATS_CLIENT_ID"`
	Username           string          `json:"username" env:"NATS_USERNAME"`
	Password           string          `json:"password" env:"NATS_PASSWORD"`
	Token              string          `json:"token" env:"NATS_TOKEN"`
	CredsFile          string          `json:"creds_file" env:"NATS_CREDS_FILE"`
	NKeyFile           string          `json:"nkey_file" env:"NATS_NKEY_FILE"`
	ConnectTimeout     time.Duration   `json:"connect_timeout" env:"NATS_CONNECT_TIMEOUT" envDefault:"10s"`
	ReconnectWait      time.Duration   `json:"reconnect_wait" env:"NATS_RECONNECT_WAIT" envDefault:"2s"`
	MaxReconnects      int             `json:"max_reconnects" env:"NATS_MAX_RECONNECTS" envDefault:"60"`
	PingInterval       time.Duration   `json:"ping_interval" env:"NATS_PING_INTERVAL" envDefault:"30s"`
	MaxPingsOut        int             `json:"max_pings_out" env:"NATS_MAX_PINGS_OUT" envDefault:"3"`
	FlushTimeout       time.Duration   `json:"flush_timeout" env:"NATS_FLUSH_TIMEOUT" envDefault:"10s"`
	RequestTimeout     time.Duration   `json:"request_timeout" env:"NATS_REQUEST_TIMEOUT" envDefault:"30s"`
	MaxPendingMessages int             `json:"max_pending_messages" env:"NATS_MAX_PENDING_MESSAGES" envDefault:"65536"`
	MaxPendingBytes    int             `json:"max_pending_bytes" env:"NATS_MAX_PENDING_BYTES" envDefault:"67108864"`
	JetStream          JetStreamConfig `json:"jetstream"`
}

// JetStreamConfig represents JetStream configuration
type JetStreamConfig struct {
	Enabled           bool          `json:"enabled" env:"NATS_JETSTREAM_ENABLED" envDefault:"true"`
	Domain            string        `json:"domain" env:"NATS_JETSTREAM_DOMAIN"`
	MaxMemoryStore    int64         `json:"max_memory_store" env:"NATS_JETSTREAM_MAX_MEMORY_STORE" envDefault:"1073741824"` // 1GB
	MaxFileStore      int64         `json:"max_file_store" env:"NATS_JETSTREAM_MAX_FILE_STORE" envDefault:"10737418240"`    // 10GB
	MaxStreams        int           `json:"max_streams" env:"NATS_JETSTREAM_MAX_STREAMS" envDefault:"100"`
	MaxConsumers      int           `json:"max_consumers" env:"NATS_JETSTREAM_MAX_CONSUMERS" envDefault:"1000"`
	MaxMsgsPerSubject int64         `json:"max_msgs_per_subject" env:"NATS_JETSTREAM_MAX_MSGS_PER_SUBJECT" envDefault:"1000000"`
	MaxMsgSize        int32         `json:"max_msg_size" env:"NATS_JETSTREAM_MAX_MSG_SIZE" envDefault:"1048576"` // 1MB
	MaxAge            time.Duration `json:"max_age" env:"NATS_JETSTREAM_MAX_AGE" envDefault:"168h"`              // 7 days
	MaxBytes          int64         `json:"max_bytes" env:"NATS_JETSTREAM_MAX_BYTES" envDefault:"1073741824"`    // 1GB
	DuplicateWindow   time.Duration `json:"duplicate_window" env:"NATS_JETSTREAM_DUPLICATE_WINDOW" envDefault:"2m"`
	RetentionPolicy   string        `json:"retention_policy" env:"NATS_JETSTREAM_RETENTION_POLICY" envDefault:"limits"`
	StorageType       string        `json:"storage_type" env:"NATS_JETSTREAM_STORAGE_TYPE" envDefault:"file"`
	NumReplicas       int           `json:"num_replicas" env:"NATS_JETSTREAM_NUM_REPLICAS" envDefault:"1"`
}

// ServerConfig holds HTTP server settings
type ServerConfig struct {
	Port         int
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

// WorkerConfig holds worker pool settings
type WorkerConfig struct {
	PoolSize    int
	MaxRetries  int
	RetryDelay  time.Duration
	JobTimeout  time.Duration
	GracePeriod time.Duration
}

// MonitoringConfig holds monitoring settings
type MonitoringConfig struct {
	Enabled bool
	Port    int
	Path    string
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	config := &Config{
		Environment: getEnv("ENVIRONMENT", "development"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),

		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvAsInt("DB_PORT", 5432),
			Name:     getEnv("DB_NAME", "jobqueue"),
			User:     getEnv("DB_USER", "jobqueue_user"),
			Password: getEnv("DB_PASSWORD", "jobqueue_password"),
			SSLMode:  getEnv("DB_SSL_MODE", "disable"),
			MaxConns: getEnvAsInt("DB_MAX_CONNS", 10),
			Timeout:  getEnvAsDuration("DB_TIMEOUT", 30*time.Second),
		},

		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnvAsInt("REDIS_PORT", 6379),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvAsInt("REDIS_DB", 0),
			Timeout:  getEnvAsDuration("REDIS_TIMEOUT", 5*time.Second),
		},

		NATS: NATSConfig{
			URLs:               []string{getEnv("NATS_URL", "nats://localhost:4222")},
			ClusterID:          getEnv("NATS_CLUSTER_ID", "smart-job-queue"),
			ClientID:           getEnv("NATS_CLIENT_ID", "jobqueue-client"),
			Username:           getEnv("NATS_USERNAME", ""),
			Password:           getEnv("NATS_PASSWORD", ""),
			Token:              getEnv("NATS_TOKEN", ""),
			CredsFile:          getEnv("NATS_CREDS_FILE", ""),
			NKeyFile:           getEnv("NATS_NKEY_FILE", ""),
			ConnectTimeout:     getEnvAsDuration("NATS_CONNECT_TIMEOUT", 10*time.Second),
			ReconnectWait:      getEnvAsDuration("NATS_RECONNECT_WAIT", 2*time.Second),
			MaxReconnects:      getEnvAsInt("NATS_MAX_RECONNECTS", 60),
			PingInterval:       getEnvAsDuration("NATS_PING_INTERVAL", 30*time.Second),
			MaxPingsOut:        getEnvAsInt("NATS_MAX_PINGS_OUT", 3),
			FlushTimeout:       getEnvAsDuration("NATS_FLUSH_TIMEOUT", 10*time.Second),
			RequestTimeout:     getEnvAsDuration("NATS_REQUEST_TIMEOUT", 30*time.Second),
			MaxPendingMessages: getEnvAsInt("NATS_MAX_PENDING_MESSAGES", 65536),
			MaxPendingBytes:    getEnvAsInt("NATS_MAX_PENDING_BYTES", 67108864),
			JetStream: JetStreamConfig{
				Enabled:           getEnvAsBool("NATS_JETSTREAM_ENABLED", true),
				Domain:            getEnv("NATS_JETSTREAM_DOMAIN", ""),
				MaxMemoryStore:    int64(getEnvAsInt("NATS_JETSTREAM_MAX_MEMORY_STORE", 1073741824)),
				MaxFileStore:      int64(getEnvAsInt("NATS_JETSTREAM_MAX_FILE_STORE", 10737418240)),
				MaxStreams:        getEnvAsInt("NATS_JETSTREAM_MAX_STREAMS", 100),
				MaxConsumers:      getEnvAsInt("NATS_JETSTREAM_MAX_CONSUMERS", 1000),
				MaxMsgsPerSubject: int64(getEnvAsInt("NATS_JETSTREAM_MAX_MSGS_PER_SUBJECT", 1000000)),
				MaxMsgSize:        int32(getEnvAsInt("NATS_JETSTREAM_MAX_MSG_SIZE", 1048576)),
				MaxAge:            getEnvAsDuration("NATS_JETSTREAM_MAX_AGE", 168*time.Hour),
				MaxBytes:          int64(getEnvAsInt("NATS_JETSTREAM_MAX_BYTES", 1073741824)),
				DuplicateWindow:   getEnvAsDuration("NATS_JETSTREAM_DUPLICATE_WINDOW", 2*time.Minute),
				RetentionPolicy:   getEnv("NATS_JETSTREAM_RETENTION_POLICY", "limits"),
				StorageType:       getEnv("NATS_JETSTREAM_STORAGE_TYPE", "file"),
				NumReplicas:       getEnvAsInt("NATS_JETSTREAM_NUM_REPLICAS", 1),
			},
		},

		Server: ServerConfig{
			Port:         getEnvAsInt("SERVER_PORT", 8080),
			ReadTimeout:  getEnvAsDuration("SERVER_READ_TIMEOUT", 30*time.Second),
			WriteTimeout: getEnvAsDuration("SERVER_WRITE_TIMEOUT", 30*time.Second),
			IdleTimeout:  getEnvAsDuration("SERVER_IDLE_TIMEOUT", 60*time.Second),
		},

		Worker: WorkerConfig{
			PoolSize:    getEnvAsInt("WORKER_POOL_SIZE", 3),
			MaxRetries:  getEnvAsInt("WORKER_MAX_RETRIES", 3),
			RetryDelay:  getEnvAsDuration("WORKER_RETRY_DELAY", 5*time.Second),
			JobTimeout:  getEnvAsDuration("WORKER_JOB_TIMEOUT", 5*time.Minute),
			GracePeriod: getEnvAsDuration("WORKER_GRACE_PERIOD", 30*time.Second),
		},

		Monitoring: MonitoringConfig{
			Enabled: getEnvAsBool("MONITORING_ENABLED", true),
			Port:    getEnvAsInt("MONITORING_PORT", 9090),
			Path:    getEnv("MONITORING_PATH", "/metrics"),
		},
	}

	return config, nil
}

// GetDatabaseURL returns the database connection URL
func (c *Config) GetDatabaseURL() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.Database.User,
		c.Database.Password,
		c.Database.Host,
		c.Database.Port,
		c.Database.Name,
		c.Database.SSLMode,
	)
}

// GetRedisURL returns the Redis connection URL
func (c *Config) GetRedisURL() string {
	if c.Redis.Password != "" {
		return fmt.Sprintf("redis://:%s@%s:%d/%d",
			c.Redis.Password,
			c.Redis.Host,
			c.Redis.Port,
			c.Redis.DB,
		)
	}
	return fmt.Sprintf("redis://%s:%d/%d",
		c.Redis.Host,
		c.Redis.Port,
		c.Redis.DB,
	)
}

// IsDevelopment returns true if running in development mode
func (c *Config) IsDevelopment() bool {
	return c.Environment == "development"
}

// IsProduction returns true if running in production mode
func (c *Config) IsProduction() bool {
	return c.Environment == "production"
}

// GetNATSURLs returns the NATS URLs as a slice
func (c *Config) GetNATSURLs() []string {
	if len(c.NATS.URLs) == 0 {
		return []string{"nats://localhost:4222"}
	}
	return c.NATS.URLs
}

// GetPrimaryNATSURL returns the primary NATS URL
func (c *Config) GetPrimaryNATSURL() string {
	urls := c.GetNATSURLs()
	if len(urls) > 0 {
		return urls[0]
	}
	return "nats://localhost:4222"
}

// IsJetStreamEnabled returns whether JetStream is enabled
func (c *Config) IsJetStreamEnabled() bool {
	return c.NATS.JetStream.Enabled
}

// GetJetStreamDomain returns the JetStream domain
func (c *Config) GetJetStreamDomain() string {
	return c.NATS.JetStream.Domain
}

// Helper functions
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
