package nats

import (
	"context"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"

	"smart-job-queue/config"
)

// Connection represents a NATS connection with JetStream support
type Connection struct {
	nc     *nats.Conn
	js     nats.JetStreamContext
	config *config.NATSConfig
	logger *zap.Logger
	ctx    context.Context
	cancel context.CancelFunc
}

// NewConnection creates a new NATS connection
func NewConnection(cfg *config.NATSConfig, logger *zap.Logger) (*Connection, error) {
	ctx, cancel := context.WithCancel(context.Background())

	// Create NATS connection options
	opts := []nats.Option{
		nats.Name(cfg.ClientID),
		nats.Timeout(cfg.ConnectTimeout),
		nats.ReconnectWait(cfg.ReconnectWait),
		nats.MaxReconnects(cfg.MaxReconnects),
		nats.PingInterval(cfg.PingInterval),
		nats.FlusherTimeout(cfg.FlushTimeout),
		nats.ReconnectJitter(50*time.Millisecond, 100*time.Millisecond),
		nats.ReconnectHandler(func(nc *nats.Conn) {
			logger.Info("NATS reconnected",
				zap.String("url", nc.ConnectedUrl()),
				zap.String("client_id", cfg.ClientID),
			)
		}),
		nats.DisconnectHandler(func(nc *nats.Conn) {
			logger.Warn("NATS disconnected",
				zap.String("url", nc.ConnectedUrl()),
				zap.String("client_id", cfg.ClientID),
			)
		}),
		nats.ErrorHandler(func(nc *nats.Conn, sub *nats.Subscription, err error) {
			logger.Error("NATS error",
				zap.String("url", nc.ConnectedUrl()),
				zap.String("subject", sub.Subject),
				zap.Error(err),
			)
		}),
		nats.ClosedHandler(func(nc *nats.Conn) {
			logger.Info("NATS connection closed",
				zap.String("url", nc.ConnectedUrl()),
				zap.String("client_id", cfg.ClientID),
			)
		}),
	}

	// Add authentication if provided
	if cfg.Username != "" && cfg.Password != "" {
		opts = append(opts, nats.UserInfo(cfg.Username, cfg.Password))
	}

	if cfg.Token != "" {
		opts = append(opts, nats.Token(cfg.Token))
	}

	if cfg.CredsFile != "" {
		opts = append(opts, nats.UserCredentials(cfg.CredsFile))
	}

	// Connect to NATS
	urls := cfg.URLs
	if len(urls) == 0 {
		urls = []string{"nats://localhost:4222"}
	}

	nc, err := nats.Connect(urls[0], opts...)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}

	conn := &Connection{
		nc:     nc,
		config: cfg,
		logger: logger,
		ctx:    ctx,
		cancel: cancel,
	}

	// Initialize JetStream if enabled
	if cfg.JetStream.Enabled {
		js, err := nc.JetStream()
		if err != nil {
			cancel()
			nc.Close()
			return nil, fmt.Errorf("failed to initialize JetStream: %w", err)
		}
		conn.js = js

		logger.Info("NATS JetStream initialized",
			zap.String("url", nc.ConnectedUrl()),
			zap.String("client_id", cfg.ClientID),
			zap.String("domain", cfg.JetStream.Domain),
		)
	}

	logger.Info("NATS connection established",
		zap.String("url", nc.ConnectedUrl()),
		zap.String("client_id", cfg.ClientID),
		zap.Bool("jetstream_enabled", cfg.JetStream.Enabled),
	)

	return conn, nil
}

// GetConnection returns the underlying NATS connection
func (c *Connection) GetConnection() *nats.Conn {
	return c.nc
}

// GetJetStream returns the JetStream context
func (c *Connection) GetJetStream() nats.JetStreamContext {
	return c.js
}

// IsConnected returns true if the connection is connected
func (c *Connection) IsConnected() bool {
	return c.nc != nil && c.nc.IsConnected()
}

// IsJetStreamEnabled returns true if JetStream is enabled
func (c *Connection) IsJetStreamEnabled() bool {
	return c.js != nil
}

// HealthCheck performs a health check on the NATS connection
func (c *Connection) HealthCheck(ctx context.Context) error {
	if !c.IsConnected() {
		return fmt.Errorf("NATS connection is not connected")
	}

	// Test basic connectivity
	if err := c.nc.FlushTimeout(c.config.FlushTimeout); err != nil {
		return fmt.Errorf("NATS flush failed: %w", err)
	}

	// Test JetStream if enabled
	if c.IsJetStreamEnabled() {
		info, err := c.js.AccountInfo()
		if err != nil {
			return fmt.Errorf("JetStream account info failed: %w", err)
		}

		c.logger.Debug("NATS JetStream health check",
			zap.Uint64("memory_used", info.Memory),
			zap.Uint64("storage_used", info.Store),
			zap.Int("streams", info.Streams),
			zap.Int("consumers", info.Consumers),
		)
	}

	return nil
}

// Publish publishes a message to a subject
func (c *Connection) Publish(subject string, data []byte) error {
	return c.nc.Publish(subject, data)
}

// PublishAsync publishes a message asynchronously
func (c *Connection) PublishAsync(subject string, data []byte) error {
	return c.nc.Publish(subject, data)
}

// Subscribe creates a subscription to a subject
func (c *Connection) Subscribe(subject string, handler nats.MsgHandler) (*nats.Subscription, error) {
	return c.nc.Subscribe(subject, handler)
}

// QueueSubscribe creates a queue subscription to a subject
func (c *Connection) QueueSubscribe(subject, queue string, handler nats.MsgHandler) (*nats.Subscription, error) {
	return c.nc.QueueSubscribe(subject, queue, handler)
}

// Request sends a request and waits for a response
func (c *Connection) Request(subject string, data []byte, timeout time.Duration) (*nats.Msg, error) {
	return c.nc.Request(subject, data, timeout)
}

// RequestWithContext sends a request with context
func (c *Connection) RequestWithContext(ctx context.Context, subject string, data []byte) (*nats.Msg, error) {
	return c.nc.RequestWithContext(ctx, subject, data)
}

// Flush flushes the connection
func (c *Connection) Flush() error {
	return c.nc.Flush()
}

// FlushWithTimeout flushes the connection with a timeout
func (c *Connection) FlushWithTimeout(timeout time.Duration) error {
	return c.nc.FlushTimeout(timeout)
}

// Close closes the NATS connection
func (c *Connection) Close() error {
	c.cancel()

	if c.nc != nil {
		c.logger.Info("Closing NATS connection")
		c.nc.Close()
	}

	return nil
}

// GetStats returns connection statistics
func (c *Connection) GetStats() nats.Statistics {
	if c.nc != nil {
		return c.nc.Stats()
	}
	return nats.Statistics{}
}

// GetConnectedURL returns the currently connected URL
func (c *Connection) GetConnectedURL() string {
	if c.nc != nil {
		return c.nc.ConnectedUrl()
	}
	return ""
}

// GetServerInfo returns server information
func (c *Connection) GetServerInfo() string {
	if c.nc != nil {
		return c.nc.ConnectedUrl()
	}
	return ""
}

// GetLastError returns the last error
func (c *Connection) GetLastError() error {
	if c.nc != nil {
		return c.nc.LastError()
	}
	return nil
}

// IsReconnecting returns true if the connection is reconnecting
func (c *Connection) IsReconnecting() bool {
	if c.nc != nil {
		return c.nc.IsReconnecting()
	}
	return false
}

// IsClosed returns true if the connection is closed
func (c *Connection) IsClosed() bool {
	if c.nc != nil {
		return c.nc.IsClosed()
	}
	return true
}

// GetContext returns the connection context
func (c *Connection) GetContext() context.Context {
	return c.ctx
}

// GetConfig returns the NATS configuration
func (c *Connection) GetConfig() *config.NATSConfig {
	return c.config
}
