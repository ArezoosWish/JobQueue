package services

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/nats-io/nats.go"
	"github.com/sirupsen/logrus"
	"github.com/sol-jobqueue/notification-service/internal/config"
	"github.com/sol-jobqueue/notification-service/internal/models"
)

// NotificationManager orchestrates all notification channels
type NotificationManager struct {
	config         *config.Config
	logger         *logrus.Logger
	natsConn       *nats.Conn
	emailService   *EmailService
	webhookService *WebhookService
	notificationCh chan *models.Notification
	workerCount    int
	workers        []*NotificationWorker
	ctx            context.Context
	cancel         context.CancelFunc
	wg             sync.WaitGroup
}

// NotificationWorker processes notifications
type NotificationWorker struct {
	id      int
	manager *NotificationManager
	notifCh chan *models.Notification
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

// NewNotificationManager creates a new notification manager
func NewNotificationManager(cfg *config.Config, logger *logrus.Logger) *NotificationManager {
	ctx, cancel := context.WithCancel(context.Background())

	manager := &NotificationManager{
		config:         cfg,
		logger:         logger,
		notificationCh: make(chan *models.Notification, 1000),
		workerCount:    5, // Default worker count
		ctx:            ctx,
		cancel:         cancel,
	}

	// Initialize services
	manager.emailService = NewEmailService(&cfg.Email, logger)
	manager.webhookService = NewWebhookService(&cfg.Webhook, logger)

	return manager
}

// Start starts the notification manager
func (m *NotificationManager) Start() error {
	// Connect to NATS
	if err := m.connectNATS(); err != nil {
		return fmt.Errorf("failed to connect to NATS: %w", err)
	}

	// Subscribe to notification events
	if err := m.subscribeToEvents(); err != nil {
		return fmt.Errorf("failed to subscribe to events: %w", err)
	}

	// Start workers
	m.startWorkers()

	m.logger.Info("Notification manager started successfully")
	return nil
}

// Stop stops the notification manager
func (m *NotificationManager) Stop() error {
	m.logger.Info("Stopping notification manager...")

	// Cancel context
	m.cancel()

	// Close NATS connection
	if m.natsConn != nil {
		m.natsConn.Close()
	}

	// Wait for workers to finish
	m.wg.Wait()

	m.logger.Info("Notification manager stopped")
	return nil
}

// connectNATS connects to NATS server
func (m *NotificationManager) connectNATS() error {
	opts := []nats.Option{
		nats.Name(m.config.NATS.ClientID),
		nats.Timeout(m.config.NATS.ConnectTimeout),
		nats.ReconnectWait(m.config.NATS.ReconnectWait),
		nats.MaxReconnects(m.config.NATS.MaxReconnects),
		nats.DisconnectErrHandler(func(nc *nats.Conn, err error) {
			m.logger.WithError(err).Error("NATS disconnected")
		}),
		nats.ReconnectHandler(func(nc *nats.Conn) {
			m.logger.Info("NATS reconnected")
		}),
		nats.ErrorHandler(func(nc *nats.Conn, sub *nats.Subscription, err error) {
			m.logger.WithError(err).Error("NATS error")
		}),
	}

	conn, err := nats.Connect(m.config.NATS.URL, opts...)
	if err != nil {
		return fmt.Errorf("failed to connect to NATS: %w", err)
	}

	m.natsConn = conn
	return nil
}

// subscribeToEvents subscribes to NATS events
func (m *NotificationManager) subscribeToEvents() error {
	// Subscribe to job events
	subjects := []string{
		"job.completed",
		"job.failed",
		"job.started",
		"job.cancelled",
		"job.timeout",
	}

	for _, subject := range subjects {
		_, err := m.natsConn.Subscribe(subject, func(msg *nats.Msg) {
			m.handleJobEvent(subject, msg.Data)
		})
		if err != nil {
			return fmt.Errorf("failed to subscribe to %s: %w", subject, err)
		}
		m.logger.WithField("subject", subject).Info("Subscribed to NATS subject")
	}

	return nil
}

// handleJobEvent handles incoming job events
func (m *NotificationManager) handleJobEvent(subject string, data []byte) {
	m.logger.WithFields(logrus.Fields{
		"subject": subject,
		"data":    string(data),
	}).Debug("Received job event")

	// Parse job data
	var jobData map[string]interface{}
	if err := json.Unmarshal(data, &jobData); err != nil {
		m.logger.WithError(err).Error("Failed to parse job event data")
		return
	}

	// Create notification based on event type
	notification := m.createNotificationFromJobEvent(subject, jobData)
	if notification == nil {
		return
	}

	// Send to notification channel
	select {
	case m.notificationCh <- notification:
		m.logger.WithField("notification_id", notification.ID).Debug("Notification queued")
	case <-m.ctx.Done():
		m.logger.Warn("Notification manager stopped, dropping notification")
	}
}

// createNotificationFromJobEvent creates a notification from job event
func (m *NotificationManager) createNotificationFromJobEvent(eventType string, jobData map[string]interface{}) *models.Notification {
	// Extract job information
	jobID, _ := jobData["id"].(string)
	jobType, _ := jobData["type"].(string)
	priority, _ := jobData["priority"].(string)

	// Determine notification type
	var notificationType models.NotificationType
	switch eventType {
	case "job.completed":
		notificationType = models.NotificationTypeJobCompleted
	case "job.failed":
		notificationType = models.NotificationTypeJobFailed
	case "job.started":
		notificationType = models.NotificationTypeJobStarted
	case "job.cancelled":
		notificationType = models.NotificationTypeJobCancelled
	case "job.timeout":
		notificationType = models.NotificationTypeJobTimeout
	default:
		m.logger.WithField("event_type", eventType).Warn("Unknown event type")
		return nil
	}

	// Determine priority
	var notificationPriority models.NotificationPriority
	switch priority {
	case "high":
		notificationPriority = models.PriorityHigh
	case "medium":
		notificationPriority = models.PriorityMedium
	case "low":
		notificationPriority = models.PriorityLow
	default:
		notificationPriority = models.PriorityMedium
	}

	// Create notification
	notification := models.NewNotification(
		notificationType,
		notificationPriority,
		[]models.NotificationChannel{models.ChannelEmail, models.ChannelWebhook},
	)

	// Set job ID
	notification.SetJobID(jobID)

	// Set subject and message
	notification.Subject = m.generateSubject(notificationType, jobType, jobID)
	notification.Message = m.generateMessage(notificationType, jobData)

	// Add job data
	for key, value := range jobData {
		notification.AddData(key, value)
	}

	// Add recipients if available
	if recipients, ok := jobData["notify_recipients"].([]string); ok {
		for _, recipient := range recipients {
			notification.AddRecipient(recipient)
		}
	}

	// Add webhook URL if available
	if webhookURL, ok := jobData["webhook_url"].(string); ok {
		notification.AddData("webhook_url", webhookURL)
	}

	return notification
}

// generateSubject generates notification subject
func (m *NotificationManager) generateSubject(notificationType models.NotificationType, jobType, jobID string) string {
	switch notificationType {
	case models.NotificationTypeJobCompleted:
		return fmt.Sprintf("Job Completed: %s (%s)", jobType, jobID)
	case models.NotificationTypeJobFailed:
		return fmt.Sprintf("Job Failed: %s (%s)", jobType, jobID)
	case models.NotificationTypeJobStarted:
		return fmt.Sprintf("Job Started: %s (%s)", jobType, jobID)
	case models.NotificationTypeJobCancelled:
		return fmt.Sprintf("Job Cancelled: %s (%s)", jobType, jobID)
	case models.NotificationTypeJobTimeout:
		return fmt.Sprintf("Job Timeout: %s (%s)", jobType, jobID)
	default:
		return fmt.Sprintf("Job Update: %s (%s)", jobType, jobID)
	}
}

// generateMessage generates notification message
func (m *NotificationManager) generateMessage(notificationType models.NotificationType, jobData map[string]interface{}) string {
	jobID, _ := jobData["id"].(string)
	jobType, _ := jobData["type"].(string)

	switch notificationType {
	case models.NotificationTypeJobCompleted:
		duration, _ := jobData["duration"].(string)
		return fmt.Sprintf("Job %s (%s) completed successfully in %s", jobType, jobID, duration)
	case models.NotificationTypeJobFailed:
		errorMsg, _ := jobData["error"].(string)
		return fmt.Sprintf("Job %s (%s) failed: %s", jobType, jobID, errorMsg)
	case models.NotificationTypeJobStarted:
		return fmt.Sprintf("Job %s (%s) started execution", jobType, jobID)
	case models.NotificationTypeJobCancelled:
		return fmt.Sprintf("Job %s (%s) was cancelled", jobType, jobID)
	case models.NotificationTypeJobTimeout:
		return fmt.Sprintf("Job %s (%s) timed out", jobType, jobID)
	default:
		return fmt.Sprintf("Job %s (%s) status updated", jobType, jobID)
	}
}

// startWorkers starts notification workers
func (m *NotificationManager) startWorkers() {
	for i := 0; i < m.workerCount; i++ {
		worker := &NotificationWorker{
			id:      i,
			manager: m,
			notifCh: make(chan *models.Notification, 100),
		}
		worker.ctx, worker.cancel = context.WithCancel(m.ctx)

		m.workers = append(m.workers, worker)
		m.wg.Add(1)

		go worker.start()
	}
}

// start starts the notification worker
func (w *NotificationWorker) start() {
	defer w.manager.wg.Done()

	w.manager.logger.WithField("worker_id", w.id).Info("Notification worker started")

	for {
		select {
		case notification := <-w.manager.notificationCh:
			w.processNotification(notification)
		case <-w.ctx.Done():
			w.manager.logger.WithField("worker_id", w.id).Info("Notification worker stopped")
			return
		}
	}
}

// processNotification processes a single notification
func (w *NotificationWorker) processNotification(notification *models.Notification) {
	w.manager.logger.WithFields(logrus.Fields{
		"worker_id":       w.id,
		"notification_id": notification.ID,
		"type":            notification.Type,
		"channels":        notification.Channels,
	}).Debug("Processing notification")

	// Process each channel
	for _, channel := range notification.Channels {
		switch channel {
		case models.ChannelEmail:
			if err := w.manager.emailService.SendNotification(notification); err != nil {
				w.manager.logger.WithError(err).Error("Failed to send email notification")
			}
		case models.ChannelWebhook:
			if err := w.manager.webhookService.SendNotification(notification); err != nil {
				w.manager.logger.WithError(err).Error("Failed to send webhook notification")
			}
		default:
			w.manager.logger.WithField("channel", channel).Warn("Unsupported notification channel")
		}
	}
}

// SendNotification sends a notification immediately
func (m *NotificationManager) SendNotification(notification *models.Notification) error {
	select {
	case m.notificationCh <- notification:
		return nil
	case <-m.ctx.Done():
		return fmt.Errorf("notification manager stopped")
	default:
		return fmt.Errorf("notification channel full")
	}
}

// GetStats returns notification manager statistics
func (m *NotificationManager) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"worker_count":    m.workerCount,
		"queue_size":      len(m.notificationCh),
		"nats_connected":  m.natsConn != nil && m.natsConn.IsConnected(),
		"email_enabled":   m.config.Email.Enabled,
		"webhook_enabled": m.config.Webhook.Enabled,
	}
}
