package logger

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger wraps zap.Logger to provide structured logging
type Logger struct {
	*zap.Logger
	sugar *zap.SugaredLogger
}

// Config holds logging configuration
type Config struct {
	Level      string `json:"level" yaml:"level"`
	Format     string `json:"format" yaml:"format"` // json, console
	Output     string `json:"output" yaml:"output"` // stdout, stderr, file
	FilePath   string `json:"file_path" yaml:"file_path"`
	MaxSize    int    `json:"max_size" yaml:"max_size"` // MB
	MaxBackups int    `json:"max_backups" yaml:"max_backups"`
	MaxAge     int    `json:"max_age" yaml:"max_age"` // days
	Compress   bool   `json:"compress" yaml:"compress"`

	// Service information
	ServiceName    string `json:"service_name" yaml:"service_name"`
	ServiceVersion string `json:"service_version" yaml:"service_version"`
	Environment    string `json:"environment" yaml:"environment"`

	// Additional fields
	DefaultFields map[string]interface{} `json:"default_fields" yaml:"default_fields"`
}

// Field represents a logging field
type Field struct {
	Key   string
	Value interface{}
}

// Fields represents multiple logging fields
type Fields map[string]interface{}

// NewField creates a new logging field
func NewField(key string, value interface{}) Field {
	return Field{Key: key, Value: value}
}

// NewFields creates new logging fields
func NewFields(fields map[string]interface{}) Fields {
	return Fields(fields)
}

// New creates a new logger instance
func New(config Config) (*Logger, error) {
	// Parse log level
	level, err := zapcore.ParseLevel(config.Level)
	if err != nil {
		return nil, fmt.Errorf("invalid log level: %w", err)
	}

	// Create encoder config
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.TimeKey = "timestamp"
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	encoderConfig.EncodeCaller = zapcore.ShortCallerEncoder
	encoderConfig.EncodeDuration = zapcore.StringDurationEncoder

	// Choose encoder based on format
	var encoder zapcore.Encoder
	switch config.Format {
	case "json":
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	case "console":
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	default:
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	}

	// Choose output based on configuration
	var writeSyncer zapcore.WriteSyncer
	switch config.Output {
	case "stdout":
		writeSyncer = zapcore.AddSync(os.Stdout)
	case "stderr":
		writeSyncer = zapcore.AddSync(os.Stderr)
	case "file":
		if config.FilePath == "" {
			return nil, fmt.Errorf("file path is required when output is 'file'")
		}
		file, err := os.OpenFile(config.FilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return nil, fmt.Errorf("failed to open log file: %w", err)
		}
		writeSyncer = zapcore.AddSync(file)
	default:
		writeSyncer = zapcore.AddSync(os.Stdout)
	}

	// Create core
	core := zapcore.NewCore(encoder, writeSyncer, level)

	// Create logger with default fields
	fields := []zap.Field{
		zap.String("service", config.ServiceName),
		zap.String("version", config.ServiceVersion),
		zap.String("environment", config.Environment),
	}

	// Add default fields
	for key, value := range config.DefaultFields {
		fields = append(fields, zap.Any(key, value))
	}

	// Create logger
	zapLogger := zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1), zap.Fields(fields...))

	return &Logger{
		Logger: zapLogger,
		sugar:  zapLogger.Sugar(),
	}, nil
}

// WithContext creates a logger with context information
func (l *Logger) WithContext(ctx context.Context) *Logger {
	if ctx == nil {
		return l
	}

	fields := []zap.Field{}

	// Add correlation ID if present
	if correlationID := ctx.Value("correlation_id"); correlationID != nil {
		fields = append(fields, zap.String("correlation_id", correlationID.(string)))
	}

	// Add request ID if present
	if requestID := ctx.Value("request_id"); requestID != nil {
		fields = append(fields, zap.String("request_id", requestID.(string)))
	}

	// Add user ID if present
	if userID := ctx.Value("user_id"); userID != nil {
		fields = append(fields, zap.String("user_id", userID.(string)))
	}

	if len(fields) > 0 {
		return &Logger{
			Logger: l.Logger.With(fields...),
			sugar:  l.sugar.With(),
		}
	}

	return l
}

// WithFields creates a logger with additional fields
func (l *Logger) WithFields(fields Fields) *Logger {
	zapFields := make([]zap.Field, 0, len(fields))
	for key, value := range fields {
		zapFields = append(zapFields, zap.Any(key, value))
	}

	return &Logger{
		Logger: l.Logger.With(zapFields...),
		sugar:  l.sugar.With(),
	}
}

// WithField creates a logger with a single additional field
func (l *Logger) WithField(key string, value interface{}) *Logger {
	return &Logger{
		Logger: l.Logger.With(zap.Any(key, value)),
		sugar:  l.sugar.With(key, value),
	}
}

// WithError creates a logger with error information
func (l *Logger) WithError(err error) *Logger {
	return &Logger{
		Logger: l.Logger.With(zap.Error(err)),
		sugar:  l.sugar.With("error", err.Error()),
	}
}

// WithJob creates a logger with job information
func (l *Logger) WithJob(jobID string, jobType string) *Logger {
	return l.WithFields(Fields{
		"job_id":   jobID,
		"job_type": jobType,
	})
}

// WithWorker creates a logger with worker information
func (l *Logger) WithWorker(workerID string, workerName string) *Logger {
	return l.WithFields(Fields{
		"worker_id":   workerID,
		"worker_name": workerName,
	})
}

// WithWorkflow creates a logger with workflow information
func (l *Logger) WithWorkflow(workflowID string, workflowName string) *Logger {
	return l.WithFields(Fields{
		"workflow_id":   workflowID,
		"workflow_name": workflowName,
	})
}

// WithNotification creates a logger with notification information
func (l *Logger) WithNotification(notificationID string, notificationType string) *Logger {
	return l.WithFields(Fields{
		"notification_id":   notificationID,
		"notification_type": notificationType,
	})
}

// WithSchedule creates a logger with schedule information
func (l *Logger) WithSchedule(scheduleID string, scheduleName string) *Logger {
	return l.WithFields(Fields{
		"schedule_id":   scheduleID,
		"schedule_name": scheduleName,
	})
}

// WithQueue creates a logger with queue information
func (l *Logger) WithQueue(queueName string) *Logger {
	return l.WithField("queue_name", queueName)
}

// WithPriority creates a logger with priority information
func (l *Logger) WithPriority(priority string) *Logger {
	return l.WithField("priority", priority)
}

// WithStatus creates a logger with status information
func (l *Logger) WithStatus(status string) *Logger {
	return l.WithField("status", status)
}

// WithDuration creates a logger with duration information
func (l *Logger) WithDuration(duration time.Duration) *Logger {
	return l.WithField("duration_ms", duration.Milliseconds())
}

// WithRetry creates a logger with retry information
func (l *Logger) WithRetry(retryCount int, maxRetries int) *Logger {
	return l.WithFields(Fields{
		"retry_count":   retryCount,
		"max_retries":   maxRetries,
		"retry_attempt": retryCount + 1,
	})
}

// WithProgress creates a logger with progress information
func (l *Logger) WithProgress(progress int, total int) *Logger {
	percentage := 0
	if total > 0 {
		percentage = (progress * 100) / total
	}

	return l.WithFields(Fields{
		"progress":   progress,
		"total":      total,
		"percentage": percentage,
	})
}

// WithMetrics creates a logger with metrics information
func (l *Logger) WithMetrics(metrics map[string]interface{}) *Logger {
	return l.WithField("metrics", metrics)
}

// WithStack creates a logger with stack trace
func (l *Logger) WithStack() *Logger {
	// Get stack trace
	buf := make([]byte, 4096)
	n := runtime.Stack(buf, false)
	stack := string(buf[:n])

	return l.WithField("stack_trace", stack)
}

// Debug logs a debug message
func (l *Logger) Debug(msg string, fields ...Field) {
	l.logWithFields(zap.DebugLevel, msg, fields)
}

// Info logs an info message
func (l *Logger) Info(msg string, fields ...Field) {
	l.logWithFields(zap.InfoLevel, msg, fields)
}

// Warn logs a warning message
func (l *Logger) Warn(msg string, fields ...Field) {
	l.logWithFields(zap.WarnLevel, msg, fields)
}

// Error logs an error message
func (l *Logger) Error(msg string, fields ...Field) {
	l.logWithFields(zap.ErrorLevel, msg, fields)
}

// Fatal logs a fatal message and exits
func (l *Logger) Fatal(msg string, fields ...Field) {
	l.logWithFields(zap.FatalLevel, msg, fields)
	os.Exit(1)
}

// Panic logs a panic message and panics
func (l *Logger) Panic(msg string, fields ...Field) {
	l.logWithFields(zap.PanicLevel, msg, fields)
	panic(msg)
}

// Debugf logs a formatted debug message
func (l *Logger) Debugf(format string, args ...interface{}) {
	l.sugar.Debugf(format, args...)
}

// Infof logs a formatted info message
func (l *Logger) Infof(format string, args ...interface{}) {
	l.sugar.Infof(format, args...)
}

// Warnf logs a formatted warning message
func (l *Logger) Warnf(format string, args ...interface{}) {
	l.sugar.Warnf(format, args...)
}

// Errorf logs a formatted error message
func (l *Logger) Errorf(format string, args ...interface{}) {
	l.sugar.Errorf(format, args...)
}

// Fatalf logs a formatted fatal message and exits
func (l *Logger) Fatalf(format string, args ...interface{}) {
	l.sugar.Fatalf(format, args...)
}

// Panicf logs a formatted panic message and panics
func (l *Logger) Panicf(format string, args ...interface{}) {
	l.sugar.Panicf(format, args...)
}

// Sync flushes any buffered log entries
func (l *Logger) Sync() error {
	return l.Logger.Sync()
}

// logWithFields logs a message with fields
func (l *Logger) logWithFields(level zapcore.Level, msg string, fields []Field) {
	zapFields := make([]zap.Field, len(fields))
	for i, field := range fields {
		zapFields[i] = zap.Any(field.Key, field.Value)
	}

	if ce := l.Logger.Check(level, msg); ce != nil {
		ce.Write(zapFields...)
	}
}

// JSONMarshal marshals an object to JSON for logging
func JSONMarshal(v interface{}) string {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("{\"error\": \"failed to marshal: %v\"}", err)
	}
	return string(data)
}

// JSONMarshalIndent marshals an object to indented JSON for logging
func JSONMarshalIndent(v interface{}) string {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Sprintf("{\"error\": \"failed to marshal: %v\"}", err)
	}
	return string(data)
}

// DefaultConfig returns a default logging configuration
func DefaultConfig() Config {
	return Config{
		Level:       "info",
		Format:      "json",
		Output:      "stdout",
		MaxSize:     100,
		MaxBackups:  3,
		MaxAge:      7,
		Compress:    true,
		ServiceName: "smart-job-queue",
		Environment: "development",
		DefaultFields: map[string]interface{}{
			"hostname": getHostname(),
		},
	}
}

// getHostname returns the current hostname
func getHostname() string {
	hostname, err := os.Hostname()
	if err != nil {
		return "unknown"
	}
	return hostname
}

// NewNopLogger creates a no-op logger for testing
func NewNopLogger() *Logger {
	return &Logger{
		Logger: zap.NewNop(),
		sugar:  zap.NewNop().Sugar(),
	}
}

// NewDevelopmentLogger creates a development logger
func NewDevelopmentLogger() (*Logger, error) {
	config := DefaultConfig()
	config.Level = "debug"
	config.Format = "console"
	return New(config)
}

// NewProductionLogger creates a production logger
func NewProductionLogger(serviceName, serviceVersion, environment string) (*Logger, error) {
	config := DefaultConfig()
	config.ServiceName = serviceName
	config.ServiceVersion = serviceVersion
	config.Environment = environment
	config.Level = "info"
	config.Format = "json"
	return New(config)
}
