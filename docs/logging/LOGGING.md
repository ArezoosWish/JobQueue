# Logging System Documentation

This document provides a comprehensive guide to the Smart Job Queue System's structured logging implementation.

## Overview

The Smart Job Queue System uses a structured logging approach based on [Uber's Zap](https://github.com/uber-go/zap) library. The logging system provides:

- **Structured JSON logging** for production environments
- **Human-readable console logging** for development
- **Context-aware logging** with correlation IDs
- **Service-specific logging** with built-in fields
- **Performance optimized** logging with minimal overhead
- **Flexible configuration** via environment variables

## Features

### Core Features

1. **Structured Logging**: JSON format with consistent field structure
2. **Multiple Output Formats**: JSON and console formats
3. **Multiple Output Destinations**: stdout, stderr, and file
4. **Log Levels**: debug, info, warn, error, fatal, panic
5. **Context Support**: Correlation IDs, request IDs, user IDs
6. **Service Information**: Automatic service name, version, environment
7. **Performance Metrics**: Duration tracking, progress reporting
8. **Error Handling**: Structured error logging with stack traces

### Domain-Specific Features

1. **Job Logging**: Job-specific fields and methods
2. **Worker Logging**: Worker health and performance tracking
3. **Workflow Logging**: Workflow execution and step tracking
4. **Notification Logging**: Multi-channel notification tracking
5. **Schedule Logging**: Cron job execution tracking
6. **Queue Logging**: Queue status and performance metrics

## Quick Start

### Basic Usage

```go
package main

import (
    "smart-job-queue/pkg/logger"
)

func main() {
    // Create logger with default configuration
    log, err := logger.New(logger.DefaultConfig())
    if err != nil {
        panic(err)
    }
    defer log.Sync()

    // Basic logging
    log.Info("Application started")
    log.Debug("Debug information")
    log.Warn("Warning message")
    log.Error("Error occurred")
}
```

### Environment-Based Configuration

```go
// Load configuration from environment variables
config := logger.LoadConfigFromEnv()
log, err := logger.New(config)
if err != nil {
    panic(err)
}
```

### Service-Specific Logging

```go
// Create production logger for a specific service
log, err := logger.NewProductionLogger("job-api", "1.0.0", "production")
if err != nil {
    panic(err)
}
```

## Configuration

### Environment Variables

| Variable | Description | Default | Example |
|----------|-------------|---------|---------|
| `LOG_LEVEL` | Log level (debug, info, warn, error, fatal, panic) | `info` | `debug` |
| `LOG_FORMAT` | Log format (json, console) | `json` | `console` |
| `LOG_OUTPUT` | Output destination (stdout, stderr, file) | `stdout` | `file` |
| `LOG_FILE_PATH` | Log file path (required when output is file) | - | `/var/log/app.log` |
| `LOG_MAX_SIZE` | Maximum log file size in MB | `100` | `50` |
| `LOG_MAX_BACKUPS` | Maximum number of backup files | `3` | `5` |
| `LOG_MAX_AGE` | Maximum age of log files in days | `7` | `30` |
| `LOG_COMPRESS` | Compress rotated log files | `true` | `false` |
| `SERVICE_NAME` | Service name | `smart-job-queue` | `job-api` |
| `SERVICE_VERSION` | Service version | - | `1.0.0` |
| `ENVIRONMENT` | Environment name | `development` | `production` |

### Configuration Examples

#### Development Configuration

```bash
export LOG_LEVEL=debug
export LOG_FORMAT=console
export LOG_OUTPUT=stdout
export SERVICE_NAME=job-api
export SERVICE_VERSION=1.0.0
export ENVIRONMENT=development
```

#### Production Configuration

```bash
export LOG_LEVEL=info
export LOG_FORMAT=json
export LOG_OUTPUT=file
export LOG_FILE_PATH=/var/log/job-api.log
export LOG_MAX_SIZE=100
export LOG_MAX_BACKUPS=5
export LOG_MAX_AGE=30
export LOG_COMPRESS=true
export SERVICE_NAME=job-api
export SERVICE_VERSION=1.0.0
export ENVIRONMENT=production
```

## Usage Examples

### Basic Logging

```go
// Simple messages
log.Info("Application started")
log.Debug("Debug information")
log.Warn("Warning message")
log.Error("Error occurred")

// Messages with fields
log.Info("User action",
    logger.NewField("user_id", "12345"),
    logger.NewField("action", "login"),
    logger.NewField("ip_address", "192.168.1.1"),
)

// Multiple fields
fields := logger.NewFields(map[string]interface{}{
    "user_id": "12345",
    "action": "login",
    "ip_address": "192.168.1.1",
    "user_agent": "Mozilla/5.0...",
})
log.Info("User action", fields)
```

### Error Logging

```go
// Log with error
err := errors.New("database connection failed")
log.WithError(err).Error("Database operation failed",
    logger.NewField("operation", "user_lookup"),
    logger.NewField("database", "users_db"),
)

// Log with stack trace
log.WithError(err).WithStack().Error("Unexpected error occurred")
```

### Context-Aware Logging

```go
// Create context with correlation ID
ctx := context.WithValue(context.Background(), "correlation_id", "corr_12345")
ctx = context.WithValue(ctx, "user_id", "user_12345")

// Log with context
log.WithContext(ctx).Info("Request processed",
    logger.NewField("endpoint", "/api/users"),
    logger.NewField("method", "GET"),
    logger.NewField("status_code", 200),
)
```

### Job-Specific Logging

```go
// Create job logger
jobLogger := log.WithJob("job_12345", "image_resize")

// Job lifecycle logging
jobLogger.Info("Job created",
    logger.NewField("priority", "high"),
    logger.NewField("scheduled_at", time.Now().Add(5*time.Minute)),
)

jobLogger.Info("Job started")
jobLogger.WithProgress(50, 100).Info("Job progress")
jobLogger.WithDuration(2*time.Second).Info("Job completed")
```

### Worker-Specific Logging

```go
// Create worker logger
workerLogger := log.WithWorker("worker_001", "email-worker-1")

// Worker lifecycle logging
workerLogger.Info("Worker started")
workerLogger.WithMetrics(map[string]interface{}{
    "cpu_usage": 45.2,
    "memory_usage": 1024,
    "jobs_processed": 150,
}).Info("Worker metrics")
```

### Workflow-Specific Logging

```go
// Create workflow logger
workflowLogger := log.WithWorkflow("workflow_001", "data-processing")

// Workflow execution logging
workflowLogger.Info("Workflow started",
    logger.NewField("total_steps", 5),
    logger.NewField("input_data", map[string]interface{}{
        "files": []string{"file1.csv", "file2.csv"},
        "format": "csv",
    }),
)

workflowLogger.WithProgress(3, 5).Info("Workflow step completed")
```

### Notification Logging

```go
// Create notification logger
notificationLogger := log.WithNotification("notif_001", "email")

// Notification delivery logging
notificationLogger.Info("Notification sent",
    logger.NewField("recipient", "user@example.com"),
    logger.NewField("template", "welcome_email"),
)
```

### Schedule Logging

```go
// Create schedule logger
scheduleLogger := log.WithSchedule("schedule_001", "daily-cleanup")

// Schedule execution logging
scheduleLogger.Info("Schedule executed",
    logger.NewField("cron_expression", "0 2 * * *"),
    logger.NewField("execution_count", 15),
)
```

### Queue Logging

```go
// Create queue logger
queueLogger := log.WithQueue("high-priority")

// Queue status logging
queueLogger.Info("Queue status",
    logger.NewField("pending_jobs", 25),
    logger.NewField("active_jobs", 5),
    logger.NewField("completed_jobs", 150),
)
```

### Priority and Status Logging

```go
// Priority-specific logging
priorityLogger := log.WithPriority("critical")
priorityLogger.Error("Critical error occurred",
    logger.NewField("error_type", "system_failure"),
    logger.NewField("component", "database"),
)

// Status-specific logging
statusLogger := log.WithStatus("failed")
statusLogger.Error("Job failed",
    logger.NewField("failure_reason", "timeout"),
    logger.NewField("retry_count", 3),
)
```

### Retry and Duration Logging

```go
// Retry logging
retryLogger := log.WithRetry(2, 5)
retryLogger.Warn("Job retry attempt",
    logger.NewField("retry_delay", "30s"),
    logger.NewField("backoff_multiplier", 2.0),
)

// Duration logging
durationLogger := log.WithDuration(1500 * time.Millisecond)
durationLogger.Info("Operation completed",
    logger.NewField("operation", "file_upload"),
    logger.NewField("file_size", "2.5MB"),
)
```

## HTTP Request Logging

### Using Middleware

```go
package main

import (
    "net/http"
    "smart-job-queue/pkg/logger"
)

func main() {
    log, _ := logger.New(logger.DefaultConfig())
    
    // Create request logger
    requestLogger := logger.NewRequestLogger(log)
    
    // Use middleware
    http.HandleFunc("/api/users", func(w http.ResponseWriter, r *http.Request) {
        // Your handler logic
        w.Write([]byte("Users"))
    })
    
    // Apply middleware
    handler := requestLogger.Middleware(http.DefaultServeMux)
    http.ListenAndServe(":8080", handler)
}
```

### Manual Request Logging

```go
// Log individual requests
requestLogger.LogRequest(ctx, "GET", "/api/users", "limit=10", "192.168.1.1", "Mozilla/5.0...", 200, duration)

// Log slow requests
requestLogger.LogSlowRequest(ctx, "POST", "/api/upload", duration, 1*time.Second)

// Log errors
requestLogger.LogError(ctx, "GET", "/api/users", 500, err, duration)
```

## Log Output Formats

### JSON Format (Production)

```json
{
  "level": "INFO",
  "timestamp": "2023-12-01T14:30:22.123Z",
  "caller": "main.go:25",
  "msg": "Job created",
  "service": "job-api",
  "version": "1.0.0",
  "environment": "production",
  "hostname": "worker-001",
  "pid": 12345,
  "job_id": "job_20231201_143022_abc123",
  "job_type": "image_resize",
  "priority": "high",
  "correlation_id": "corr_12345"
}
```

### Console Format (Development)

```
2023-12-01T14:30:22.123Z	INFO	Job created	{"service": "job-api", "version": "1.0.0", "environment": "development", "hostname": "worker-001", "pid": 12345, "job_id": "job_20231201_143022_abc123", "job_type": "image_resize", "priority": "high", "correlation_id": "corr_12345"}
```

## Best Practices

### 1. Use Appropriate Log Levels

- **DEBUG**: Detailed information for debugging
- **INFO**: General application flow
- **WARN**: Unexpected but handled situations
- **ERROR**: Errors that don't stop the application
- **FATAL**: Errors that cause application shutdown
- **PANIC**: Unrecoverable errors

### 2. Include Relevant Context

```go
// Good: Include relevant context
log.WithJob(jobID, jobType).WithWorker(workerID, workerName).Info("Job processing started")

// Bad: Missing context
log.Info("Processing started")
```

### 3. Use Structured Fields

```go
// Good: Structured data
log.Info("User action",
    logger.NewField("user_id", "12345"),
    logger.NewField("action", "login"),
    logger.NewField("ip_address", "192.168.1.1"),
)

// Bad: String concatenation
log.Info("User 12345 performed login from 192.168.1.1")
```

### 4. Handle Errors Properly

```go
// Good: Include error details
if err != nil {
    log.WithError(err).Error("Database operation failed",
        logger.NewField("operation", "user_lookup"),
        logger.NewField("user_id", userID),
    )
    return err
}

// Bad: Generic error logging
if err != nil {
    log.Error("Error occurred")
    return err
}
```

### 5. Use Correlation IDs

```go
// Add correlation ID to context
ctx := context.WithValue(r.Context(), "correlation_id", generateCorrelationID())

// Use context in logging
log.WithContext(ctx).Info("Request processed")
```

### 6. Monitor Performance

```go
// Track operation duration
start := time.Now()
// ... operation ...
duration := time.Since(start)

log.WithDuration(duration).Info("Operation completed")
```

### 7. Avoid Sensitive Data

```go
// Good: Log safe information
log.Info("User authentication",
    logger.NewField("user_id", userID),
    logger.NewField("auth_method", "password"),
    logger.NewField("success", true),
)

// Bad: Log sensitive data
log.Info("User authentication",
    logger.NewField("password", password), // Don't log passwords!
    logger.NewField("token", authToken),   // Don't log tokens!
)
```

## Performance Considerations

### 1. Use Appropriate Log Levels

```go
// Only log debug information when needed
if log.IsDebugLevel() {
    log.Debug("Detailed debug information", logger.NewField("data", largeDataStructure))
}
```

### 2. Avoid Expensive Operations

```go
// Good: Lazy evaluation
log.Debug("Debug info", logger.NewField("expensive_data", getExpensiveData()))

// Better: Conditional logging
if log.IsDebugLevel() {
    log.Debug("Debug info", logger.NewField("expensive_data", getExpensiveData()))
}
```

### 3. Use Structured Logging

```go
// Good: Structured logging is faster
log.Info("Job completed", logger.NewField("duration_ms", duration.Milliseconds()))

// Bad: String formatting is slower
log.Infof("Job completed in %d ms", duration.Milliseconds())
```

## Monitoring and Alerting

### 1. Log Aggregation

Use log aggregation tools like:
- **ELK Stack** (Elasticsearch, Logstash, Kibana)
- **Fluentd** or **Fluent Bit**
- **Prometheus** with **Grafana**
- **Datadog** or **New Relic**

### 2. Error Rate Monitoring

Monitor error rates and set up alerts:

```go
// Log error metrics
log.WithMetrics(map[string]interface{}{
    "error_rate": 0.05,
    "error_count": 150,
    "total_requests": 3000,
}).Info("Error rate metrics")
```

### 3. Performance Monitoring

Track performance metrics:

```go
// Log performance metrics
log.WithMetrics(map[string]interface{}{
    "avg_response_time": 150.5,
    "p95_response_time": 300.0,
    "p99_response_time": 500.0,
    "requests_per_second": 100.0,
}).Info("Performance metrics")
```

## Troubleshooting

### Common Issues

1. **High Log Volume**: Adjust log levels and use sampling
2. **Slow Logging**: Use async logging or buffered writers
3. **Missing Context**: Ensure correlation IDs are propagated
4. **Sensitive Data**: Review logs for sensitive information
5. **Performance Impact**: Monitor logging overhead

### Debugging Tips

1. **Enable Debug Logging**: Set `LOG_LEVEL=debug`
2. **Use Console Format**: Set `LOG_FORMAT=console` for readability
3. **Add Stack Traces**: Use `WithStack()` for unexpected errors
4. **Correlation IDs**: Use correlation IDs to trace requests
5. **Structured Fields**: Use structured fields for better searchability

## Integration with Monitoring

### Prometheus Metrics

```go
// Log metrics for Prometheus
log.WithMetrics(map[string]interface{}{
    "prometheus_metric": map[string]interface{}{
        "name": "job_processing_duration_seconds",
        "value": duration.Seconds(),
        "labels": map[string]string{
            "job_type": jobType,
            "worker_id": workerID,
        },
    },
}).Info("Job processing metrics")
```

### Health Checks

```go
// Log health check results
log.WithMetrics(map[string]interface{}{
    "health_check": "database",
    "status": "healthy",
    "response_time": 50.0,
}).Info("Health check completed")
```

## Conclusion

The Smart Job Queue System's logging implementation provides a comprehensive, performant, and flexible logging solution. By following the best practices outlined in this document, you can ensure effective monitoring, debugging, and observability of your job queue system. 