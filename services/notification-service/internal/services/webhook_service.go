package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/sol-jobqueue/notification-service/internal/config"
	"github.com/sol-jobqueue/notification-service/internal/models"
)

// WebhookService handles webhook notifications
type WebhookService struct {
	config *config.WebhookConfig
	logger *logrus.Logger
	client *http.Client
}

// NewWebhookService creates a new webhook service
func NewWebhookService(cfg *config.WebhookConfig, logger *logrus.Logger) *WebhookService {
	client := &http.Client{
		Timeout: cfg.Timeout,
	}

	return &WebhookService{
		config: cfg,
		logger: logger,
		client: client,
	}
}

// SendNotification sends a webhook notification
func (s *WebhookService) SendNotification(notification *models.Notification) error {
	if !s.config.Enabled {
		s.logger.Info("Webhook service is disabled, skipping notification")
		return nil
	}

	// Extract webhook URL from notification data
	webhookURL, ok := notification.Data["webhook_url"].(string)
	if !ok {
		return fmt.Errorf("webhook_url not found in notification data")
	}

	// Create webhook notification
	webhookNotif := &models.WebhookNotification{
		URL:     webhookURL,
		Method:  "POST",
		Headers: make(map[string]string),
		Body:    notification,
		Timeout: s.config.Timeout,
		RetryPolicy: models.RetryPolicy{
			MaxRetries:  s.config.MaxRetries,
			RetryDelay:  s.config.RetryDelay,
			BackoffType: "linear",
		},
	}

	// Add custom headers if available
	if headers, ok := notification.Data["headers"].(map[string]string); ok {
		webhookNotif.Headers = headers
	}

	// Add custom method if available
	if method, ok := notification.Data["method"].(string); ok {
		webhookNotif.Method = method
	}

	// Add custom timeout if available
	if timeout, ok := notification.Data["timeout"].(time.Duration); ok {
		webhookNotif.Timeout = timeout
	}

	return s.sendWebhookWithRetry(webhookNotif)
}

// SendWebhook sends a webhook to a specific URL
func (s *WebhookService) SendWebhook(url, method string, headers map[string]string, body interface{}) error {
	webhookNotif := &models.WebhookNotification{
		URL:     url,
		Method:  method,
		Headers: headers,
		Body:    body,
		Timeout: s.config.Timeout,
		RetryPolicy: models.RetryPolicy{
			MaxRetries:  s.config.MaxRetries,
			RetryDelay:  s.config.RetryDelay,
			BackoffType: "linear",
		},
	}

	return s.sendWebhookWithRetry(webhookNotif)
}

// sendWebhookWithRetry sends a webhook with retry logic
func (s *WebhookService) sendWebhookWithRetry(webhookNotif *models.WebhookNotification) error {
	var lastErr error

	for attempt := 0; attempt <= webhookNotif.RetryPolicy.MaxRetries; attempt++ {
		if attempt > 0 {
			s.logger.WithFields(logrus.Fields{
				"attempt": attempt,
				"url":     webhookNotif.URL,
			}).Info("Retrying webhook send")
			time.Sleep(webhookNotif.RetryPolicy.RetryDelay)
		}

		err := s.sendWebhook(webhookNotif)
		if err == nil {
			s.logger.WithFields(logrus.Fields{
				"url":    webhookNotif.URL,
				"method": webhookNotif.Method,
			}).Info("Webhook sent successfully")
			return nil
		}

		lastErr = err
		s.logger.WithFields(logrus.Fields{
			"attempt": attempt + 1,
			"error":   err.Error(),
			"url":     webhookNotif.URL,
		}).Error("Failed to send webhook")
	}

	return fmt.Errorf("failed to send webhook after %d attempts: %w", webhookNotif.RetryPolicy.MaxRetries+1, lastErr)
}

// sendWebhook sends a single webhook
func (s *WebhookService) sendWebhook(webhookNotif *models.WebhookNotification) error {
	// Prepare request body
	var body io.Reader
	if webhookNotif.Body != nil {
		jsonData, err := json.Marshal(webhookNotif.Body)
		if err != nil {
			return fmt.Errorf("failed to marshal webhook body: %w", err)
		}
		body = bytes.NewBuffer(jsonData)
	}

	// Create request
	req, err := http.NewRequestWithContext(
		context.Background(),
		webhookNotif.Method,
		webhookNotif.URL,
		body,
	)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set default headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Sol-JobQueue-Notification-Service/1.0")

	// Set custom headers
	for key, value := range webhookNotif.Headers {
		req.Header.Set(key, value)
	}

	// Create client with timeout
	client := &http.Client{
		Timeout: webhookNotif.Timeout,
	}

	// Send request
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	// Check response status
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook returned status %d: %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// SendJobStatusWebhook sends a job status webhook
func (s *WebhookService) SendJobStatusWebhook(webhookURL string, jobData map[string]interface{}) error {
	payload := map[string]interface{}{
		"event_type": "job.status_update",
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
		"job":        jobData,
	}

	return s.SendWebhook(webhookURL, "POST", nil, payload)
}

// SendJobCompletedWebhook sends a job completed webhook
func (s *WebhookService) SendJobCompletedWebhook(webhookURL string, jobID, jobType string, result interface{}, duration time.Duration) error {
	payload := map[string]interface{}{
		"event_type": "job.completed",
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
		"job": map[string]interface{}{
			"id":           jobID,
			"type":         jobType,
			"status":       "completed",
			"result":       result,
			"duration":     duration.String(),
			"completed_at": time.Now().UTC().Format(time.RFC3339),
		},
	}

	return s.SendWebhook(webhookURL, "POST", nil, payload)
}

// SendJobFailedWebhook sends a job failed webhook
func (s *WebhookService) SendJobFailedWebhook(webhookURL string, jobID, jobType, errorMsg string, retryCount int) error {
	payload := map[string]interface{}{
		"event_type": "job.failed",
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
		"job": map[string]interface{}{
			"id":          jobID,
			"type":        jobType,
			"status":      "failed",
			"error":       errorMsg,
			"retry_count": retryCount,
			"failed_at":   time.Now().UTC().Format(time.RFC3339),
		},
	}

	return s.SendWebhook(webhookURL, "POST", nil, payload)
}

// ValidateWebhookURL validates a webhook URL
func (s *WebhookService) ValidateWebhookURL(url string) bool {
	// Simple URL validation
	return len(url) > 0 && (url[:7] == "http://" || url[:8] == "https://")
}

// TestWebhook sends a test webhook to verify connectivity
func (s *WebhookService) TestWebhook(url string) error {
	testPayload := map[string]interface{}{
		"event_type": "test",
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
		"message":    "Test webhook from Sol JobQueue Notification Service",
	}

	return s.SendWebhook(url, "POST", nil, testPayload)
}
