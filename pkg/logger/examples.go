package logger

import (
	"context"
	"errors"
	"time"
)

// ExampleUsage demonstrates how to use the logger package
func ExampleUsage() {
	// Create a logger with default configuration
	logger, err := New(DefaultConfig())
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	// Basic logging
	logger.Info("Application started")
	logger.Debug("Debug information", NewField("debug_level", "verbose"))
	logger.Warn("Warning message", NewField("warning_code", "DEPRECATED_FEATURE"))
	logger.Error("Error occurred", NewField("error_code", "DATABASE_CONNECTION_FAILED"))

	// Logging with multiple fields
	logger.Info("User action",
		NewField("user_id", "12345"),
		NewField("action", "login"),
		NewField("ip_address", "192.168.1.1"),
		NewField("user_agent", "Mozilla/5.0..."),
	)

	// Logging with structured data
	logger.Info("Job created",
		NewField("job_id", "job_20231201_143022_abc123"),
		NewField("job_type", "image_resize"),
		NewField("priority", "high"),
		NewField("payload", map[string]interface{}{
			"image_url": "https://example.com/image.jpg",
			"width":     800,
			"height":    600,
		}),
	)

	// Logging with error
	err = errors.New("database connection failed")
	logger.WithError(err).Error("Database operation failed",
		NewField("operation", "user_lookup"),
		NewField("user_id", "12345"),
	)

	// Logging with context
	ctx := context.WithValue(context.Background(), "correlation_id", "corr_12345")
	ctx = context.WithValue(ctx, "user_id", "user_12345")

	logger.WithContext(ctx).Info("Request processed",
		NewField("endpoint", "/api/users"),
		NewField("method", "GET"),
		NewField("status_code", 200),
	)

	// Job-specific logging
	jobLogger := logger.WithJob("job_12345", "email_batch")
	jobLogger.Info("Job started")
	jobLogger.WithProgress(50, 100).Info("Job progress")
	jobLogger.WithDuration(2 * time.Second).Info("Job completed")

	// Worker-specific logging
	workerLogger := logger.WithWorker("worker_001", "email-worker-1")
	workerLogger.Info("Worker started")
	workerLogger.WithMetrics(map[string]interface{}{
		"cpu_usage":      45.2,
		"memory_usage":   1024,
		"jobs_processed": 150,
	}).Info("Worker metrics")

	// Workflow-specific logging
	workflowLogger := logger.WithWorkflow("workflow_001", "data-processing")
	workflowLogger.Info("Workflow started")
	workflowLogger.WithProgress(3, 5).Info("Workflow step completed")

	// Notification-specific logging
	notificationLogger := logger.WithNotification("notif_001", "email")
	notificationLogger.Info("Notification sent",
		NewField("recipient", "user@example.com"),
		NewField("template", "welcome_email"),
	)

	// Schedule-specific logging
	scheduleLogger := logger.WithSchedule("schedule_001", "daily-cleanup")
	scheduleLogger.Info("Schedule executed",
		NewField("cron_expression", "0 2 * * *"),
		NewField("execution_count", 15),
	)

	// Queue-specific logging
	queueLogger := logger.WithQueue("high-priority")
	queueLogger.Info("Queue status",
		NewField("pending_jobs", 25),
		NewField("active_jobs", 5),
		NewField("completed_jobs", 150),
	)

	// Priority-specific logging
	priorityLogger := logger.WithPriority("critical")
	priorityLogger.Error("Critical error occurred",
		NewField("error_type", "system_failure"),
		NewField("component", "database"),
	)

	// Status-specific logging
	statusLogger := logger.WithStatus("failed")
	statusLogger.Error("Job failed",
		NewField("failure_reason", "timeout"),
		NewField("retry_count", 3),
	)

	// Retry-specific logging
	retryLogger := logger.WithRetry(2, 5)
	retryLogger.Warn("Job retry attempt",
		NewField("retry_delay", "30s"),
		NewField("backoff_multiplier", 2.0),
	)

	// Duration-specific logging
	durationLogger := logger.WithDuration(1500 * time.Millisecond)
	durationLogger.Info("Operation completed",
		NewField("operation", "file_upload"),
		NewField("file_size", "2.5MB"),
	)

	// Stack trace logging
	logger.WithStack().Error("Unexpected error occurred")

	// JSON marshaling for complex objects
	complexData := map[string]interface{}{
		"user": map[string]interface{}{
			"id":    "12345",
			"name":  "John Doe",
			"email": "john@example.com",
		},
		"permissions": []string{"read", "write", "admin"},
		"metadata": map[string]interface{}{
			"created_at": time.Now(),
			"version":    "1.0.0",
		},
	}

	logger.Info("Complex data logged",
		NewField("data", JSONMarshal(complexData)),
	)
}

// ExampleJobProcessing demonstrates job processing logging
func ExampleJobProcessing() {
	logger, _ := New(DefaultConfig())
	defer logger.Sync()

	jobID := "job_20231201_143022_abc123"
	jobType := "image_resize"
	workerID := "worker_001"

	// Job creation
	logger.WithJob(jobID, jobType).Info("Job created",
		NewField("priority", "high"),
		NewField("scheduled_at", time.Now().Add(5*time.Minute)),
	)

	// Job picked up by worker
	logger.WithJob(jobID, jobType).WithWorker(workerID, "image-worker-1").Info("Job picked up by worker")

	// Job processing started
	startTime := time.Now()
	logger.WithJob(jobID, jobType).WithWorker(workerID, "image-worker-1").Info("Job processing started")

	// Job progress updates
	logger.WithJob(jobID, jobType).WithProgress(25, 100).Info("Job progress update")
	logger.WithJob(jobID, jobType).WithProgress(50, 100).Info("Job progress update")
	logger.WithJob(jobID, jobType).WithProgress(75, 100).Info("Job progress update")

	// Job completed
	duration := time.Since(startTime)
	logger.WithJob(jobID, jobType).WithWorker(workerID, "image-worker-1").WithDuration(duration).Info("Job completed successfully",
		NewField("result", map[string]interface{}{
			"output_url": "https://example.com/resized/image.jpg",
			"new_width":  800,
			"new_height": 600,
		}),
	)
}

// ExampleErrorHandling demonstrates error handling logging
func ExampleErrorHandling() {
	logger, _ := New(DefaultConfig())
	defer logger.Sync()

	// Database error
	dbErr := errors.New("connection timeout")
	logger.WithError(dbErr).Error("Database operation failed",
		NewField("operation", "user_lookup"),
		NewField("database", "users_db"),
		NewField("query", "SELECT * FROM users WHERE id = ?"),
	)

	// Retry with backoff
	for attempt := 1; attempt <= 3; attempt++ {
		logger.WithRetry(attempt-1, 3).Warn("Retrying database operation",
			NewField("attempt", attempt),
			NewField("backoff_delay", time.Duration(attempt)*time.Second),
		)

		// Simulate retry
		time.Sleep(time.Duration(attempt) * time.Second)
	}

	// Final failure
	logger.WithRetry(3, 3).WithError(dbErr).Error("Database operation failed after all retries",
		NewField("total_attempts", 3),
		NewField("total_duration", 6*time.Second),
	)
}

// ExampleHTTPRequest demonstrates HTTP request logging
func ExampleHTTPRequest() {
	logger, _ := New(DefaultConfig())
	defer logger.Sync()

	// Create request logger
	requestLogger := NewRequestLogger(logger)

	// Simulate HTTP request context
	ctx := context.WithValue(context.Background(), "correlation_id", "corr_12345")
	ctx = context.WithValue(ctx, "user_id", "user_12345")

	// Log request start
	startTime := time.Now()
	requestLogger.LogRequest(ctx, "GET", "/api/users", "limit=10&offset=0", "192.168.1.1", "Mozilla/5.0...", 200, time.Since(startTime))

	// Log slow request
	slowDuration := 5 * time.Second
	requestLogger.LogSlowRequest(ctx, "POST", "/api/upload", slowDuration, 1*time.Second)

	// Log error request
	err := errors.New("internal server error")
	requestLogger.LogError(ctx, "GET", "/api/users", 500, err, 2*time.Second)
}

// ExampleWorkflow demonstrates workflow logging
func ExampleWorkflow() {
	logger, _ := New(DefaultConfig())
	defer logger.Sync()

	workflowID := "workflow_20231201_143022_abc123"
	workflowName := "data-processing"

	// Workflow started
	logger.WithWorkflow(workflowID, workflowName).Info("Workflow started",
		NewField("total_steps", 5),
		NewField("input_data", map[string]interface{}{
			"files":  []string{"file1.csv", "file2.csv"},
			"format": "csv",
		}),
	)

	// Step 1: Data validation
	logger.WithWorkflow(workflowID, workflowName).WithProgress(1, 5).Info("Step 1: Data validation started")
	time.Sleep(1 * time.Second)
	logger.WithWorkflow(workflowID, workflowName).WithProgress(1, 5).Info("Step 1: Data validation completed")

	// Step 2: Data transformation
	logger.WithWorkflow(workflowID, workflowName).WithProgress(2, 5).Info("Step 2: Data transformation started")
	time.Sleep(2 * time.Second)
	logger.WithWorkflow(workflowID, workflowName).WithProgress(2, 5).Info("Step 2: Data transformation completed")

	// Step 3: Data processing (with error)
	logger.WithWorkflow(workflowID, workflowName).WithProgress(3, 5).Info("Step 3: Data processing started")
	processingErr := errors.New("data processing failed")
	logger.WithWorkflow(workflowID, workflowName).WithError(processingErr).Error("Step 3: Data processing failed")

	// Workflow failed
	logger.WithWorkflow(workflowID, workflowName).WithError(processingErr).Error("Workflow failed",
		NewField("failed_step", 3),
		NewField("completed_steps", 2),
		NewField("total_duration", 3*time.Second),
	)
}
