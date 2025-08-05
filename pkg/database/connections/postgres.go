package connections

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
	"go.uber.org/zap"

	"smart-job-queue/config"
)

// PostgresConnection represents a PostgreSQL database connection
type PostgresConnection struct {
	DB     *sql.DB
	config *config.DatabaseConfig
	logger *zap.Logger
}

// NewPostgresConnection creates a new PostgreSQL connection
func NewPostgresConnection(cfg *config.DatabaseConfig, logger *zap.Logger) (*PostgresConnection, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name, cfg.SSLMode)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(cfg.MaxConns)
	db.SetMaxIdleConns(cfg.MaxConns / 2)
	db.SetConnMaxLifetime(time.Hour)
	db.SetConnMaxIdleTime(30 * time.Minute)

	conn := &PostgresConnection{
		DB:     db,
		config: cfg,
		logger: logger,
	}

	// Test the connection
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logger.Info("PostgreSQL connection established",
		zap.String("host", cfg.Host),
		zap.Int("port", cfg.Port),
		zap.String("database", cfg.Name),
		zap.Int("max_connections", cfg.MaxConns),
	)

	return conn, nil
}

// Ping tests the database connection
func (p *PostgresConnection) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return p.DB.PingContext(ctx)
}

// Close closes the database connection
func (p *PostgresConnection) Close() error {
	if p.DB != nil {
		p.logger.Info("Closing PostgreSQL connection")
		return p.DB.Close()
	}
	return nil
}

// HealthCheck performs a comprehensive health check
func (p *PostgresConnection) HealthCheck(ctx context.Context) error {
	// Test basic connectivity
	if err := p.Ping(); err != nil {
		return fmt.Errorf("ping failed: %w", err)
	}

	// Test query execution
	var result int
	query := "SELECT 1"
	if err := p.DB.QueryRowContext(ctx, query).Scan(&result); err != nil {
		return fmt.Errorf("query test failed: %w", err)
	}

	// Check connection pool stats
	stats := p.DB.Stats()
	p.logger.Debug("Database connection pool stats",
		zap.Int("open_connections", stats.OpenConnections),
		zap.Int("in_use", stats.InUse),
		zap.Int("idle", stats.Idle),
		zap.Int64("wait_count", stats.WaitCount),
		zap.Duration("wait_duration", stats.WaitDuration),
	)

	return nil
}

// GetDB returns the underlying sql.DB instance
func (p *PostgresConnection) GetDB() *sql.DB {
	return p.DB
}

// BeginTx starts a new transaction
func (p *PostgresConnection) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	return p.DB.BeginTx(ctx, opts)
}

// ExecContext executes a query without returning rows
func (p *PostgresConnection) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	return p.DB.ExecContext(ctx, query, args...)
}

// QueryContext executes a query that returns rows
func (p *PostgresConnection) QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	return p.DB.QueryContext(ctx, query, args...)
}

// QueryRowContext executes a query that returns a single row
func (p *PostgresConnection) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
	return p.DB.QueryRowContext(ctx, query, args...)
}

// Stats returns database connection pool statistics
func (p *PostgresConnection) Stats() sql.DBStats {
	return p.DB.Stats()
}
