package logger

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"net/http"
	"time"
)

// RequestLogger is a middleware that logs HTTP requests
type RequestLogger struct {
	logger *Logger
}

// NewRequestLogger creates a new request logger middleware
func NewRequestLogger(logger *Logger) *RequestLogger {
	return &RequestLogger{
		logger: logger,
	}
}

// Middleware returns the HTTP middleware function
func (rl *RequestLogger) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Generate correlation ID
		correlationID := generateCorrelationID()
		ctx := context.WithValue(r.Context(), "correlation_id", correlationID)

		// Create response writer wrapper to capture status code
		wrappedWriter := &responseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		// Log request start
		rl.logger.WithContext(ctx).Info("HTTP request started",
			NewField("method", r.Method),
			NewField("path", r.URL.Path),
			NewField("query", r.URL.RawQuery),
			NewField("remote_addr", r.RemoteAddr),
			NewField("user_agent", r.UserAgent()),
			NewField("correlation_id", correlationID),
		)

		// Process request
		next.ServeHTTP(wrappedWriter, r.WithContext(ctx))

		// Calculate duration
		duration := time.Since(start)

		// Log request completion
		rl.logger.WithContext(ctx).Info("HTTP request completed",
			NewField("method", r.Method),
			NewField("path", r.URL.Path),
			NewField("status_code", wrappedWriter.statusCode),
			NewField("duration_ms", duration.Milliseconds()),
			NewField("correlation_id", correlationID),
		)
	})
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader captures the status code
func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// Write implements the http.ResponseWriter interface
func (rw *responseWriter) Write(b []byte) (int, error) {
	return rw.ResponseWriter.Write(b)
}

// Flush implements the http.Flusher interface
func (rw *responseWriter) Flush() {
	if flusher, ok := rw.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// Hijack implements the http.Hijacker interface
func (rw *responseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if hijacker, ok := rw.ResponseWriter.(http.Hijacker); ok {
		return hijacker.Hijack()
	}
	return nil, nil, fmt.Errorf("underlying ResponseWriter does not implement http.Hijacker")
}

// CloseNotify implements the http.CloseNotifier interface
func (rw *responseWriter) CloseNotify() <-chan bool {
	if notifier, ok := rw.ResponseWriter.(http.CloseNotifier); ok {
		return notifier.CloseNotify()
	}
	return nil
}

// LogRequest logs a single HTTP request
func (rl *RequestLogger) LogRequest(ctx context.Context, method, path, query, remoteAddr, userAgent string, statusCode int, duration time.Duration) {
	rl.logger.WithContext(ctx).Info("HTTP request",
		NewField("method", method),
		NewField("path", path),
		NewField("query", query),
		NewField("remote_addr", remoteAddr),
		NewField("user_agent", userAgent),
		NewField("status_code", statusCode),
		NewField("duration_ms", duration.Milliseconds()),
	)
}

// LogError logs an HTTP error
func (rl *RequestLogger) LogError(ctx context.Context, method, path string, statusCode int, err error, duration time.Duration) {
	rl.logger.WithContext(ctx).WithError(err).Error("HTTP request error",
		NewField("method", method),
		NewField("path", path),
		NewField("status_code", statusCode),
		NewField("duration_ms", duration.Milliseconds()),
	)
}

// LogSlowRequest logs slow HTTP requests
func (rl *RequestLogger) LogSlowRequest(ctx context.Context, method, path string, duration time.Duration, threshold time.Duration) {
	if duration > threshold {
		rl.logger.WithContext(ctx).Warn("Slow HTTP request",
			NewField("method", method),
			NewField("path", path),
			NewField("duration_ms", duration.Milliseconds()),
			NewField("threshold_ms", threshold.Milliseconds()),
		)
	}
}

// generateCorrelationID generates a simple correlation ID
func generateCorrelationID() string {
	return fmt.Sprintf("req_%d", time.Now().UnixNano())
}
