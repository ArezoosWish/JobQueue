package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// NotificationType represents the type of notification
type NotificationType string

const (
	NotificationTypeJobCompleted NotificationType = "job.completed"
	NotificationTypeJobFailed    NotificationType = "job.failed"
	NotificationTypeJobStarted   NotificationType = "job.started"
	NotificationTypeJobCancelled NotificationType = "job.cancelled"
	NotificationTypeJobTimeout   NotificationType = "job.timeout"
)

// NotificationPriority represents the priority of the notification
type NotificationPriority string

const (
	PriorityLow    NotificationPriority = "low"
	PriorityMedium NotificationPriority = "medium"
	PriorityHigh   NotificationPriority = "high"
	PriorityUrgent NotificationPriority = "urgent"
)

// NotificationChannel represents the delivery channel
type NotificationChannel string

const (
	ChannelEmail   NotificationChannel = "email"
	ChannelWebhook NotificationChannel = "webhook"
	ChannelSlack   NotificationChannel = "slack"
	ChannelSMS     NotificationChannel = "sms"
)

// Notification represents a notification to be sent
type Notification struct {
	ID          string                 `json:"id"`
	Type        NotificationType       `json:"type"`
	Priority    NotificationPriority   `json:"priority"`
	Channels    []NotificationChannel  `json:"channels"`
	Recipients  []string               `json:"recipients"`
	Subject     string                 `json:"subject"`
	Message     string                 `json:"message"`
	Data        map[string]interface{} `json:"data"`
	JobID       string                 `json:"job_id"`
	CreatedAt   time.Time              `json:"created_at"`
	ScheduledAt *time.Time             `json:"scheduled_at,omitempty"`
	RetryCount  int                    `json:"retry_count"`
	MaxRetries  int                    `json:"max_retries"`
	Status      NotificationStatus     `json:"status"`
}

// NotificationStatus represents the delivery status
type NotificationStatus string

const (
	StatusPending   NotificationStatus = "pending"
	StatusSending   NotificationStatus = "sending"
	StatusDelivered NotificationStatus = "delivered"
	StatusFailed    NotificationStatus = "failed"
	StatusRetrying  NotificationStatus = "retrying"
)

// EmailNotification represents email-specific notification data
type EmailNotification struct {
	To          []string `json:"to"`
	Cc          []string `json:"cc,omitempty"`
	Bcc         []string `json:"bcc,omitempty"`
	Subject     string   `json:"subject"`
	Body        string   `json:"body"`
	HTMLBody    string   `json:"html_body,omitempty"`
	Attachments []string `json:"attachments,omitempty"`
}

// WebhookNotification represents webhook-specific notification data
type WebhookNotification struct {
	URL         string            `json:"url"`
	Method      string            `json:"method"`
	Headers     map[string]string `json:"headers"`
	Body        interface{}       `json:"body"`
	Timeout     time.Duration     `json:"timeout"`
	RetryPolicy RetryPolicy       `json:"retry_policy"`
}

// RetryPolicy defines retry behavior
type RetryPolicy struct {
	MaxRetries  int           `json:"max_retries"`
	RetryDelay  time.Duration `json:"retry_delay"`
	BackoffType string        `json:"backoff_type"` // linear, exponential
}

// NotificationTemplate represents a reusable notification template
type NotificationTemplate struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Type        NotificationType       `json:"type"`
	Channels    []NotificationChannel  `json:"channels"`
	Subject     string                 `json:"subject"`
	Message     string                 `json:"message"`
	HTMLMessage string                 `json:"html_message,omitempty"`
	Variables   []string               `json:"variables"`
	DefaultData map[string]interface{} `json:"default_data"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// NotificationDelivery represents a delivery attempt
type NotificationDelivery struct {
	ID             string              `json:"id"`
	NotificationID string              `json:"notification_id"`
	Channel        NotificationChannel `json:"channel"`
	Recipient      string              `json:"recipient"`
	Status         DeliveryStatus      `json:"status"`
	AttemptedAt    time.Time           `json:"attempted_at"`
	DeliveredAt    *time.Time          `json:"delivered_at,omitempty"`
	Error          string              `json:"error,omitempty"`
	ResponseCode   int                 `json:"response_code,omitempty"`
	ResponseBody   string              `json:"response_body,omitempty"`
	RetryCount     int                 `json:"retry_count"`
}

// DeliveryStatus represents the status of a delivery attempt
type DeliveryStatus string

const (
	DeliveryStatusPending   DeliveryStatus = "pending"
	DeliveryStatusSending   DeliveryStatus = "sending"
	DeliveryStatusDelivered DeliveryStatus = "delivered"
	DeliveryStatusFailed    DeliveryStatus = "failed"
	DeliveryStatusRetrying  DeliveryStatus = "retrying"
)

// NewNotification creates a new notification
func NewNotification(notificationType NotificationType, priority NotificationPriority, channels []NotificationChannel) *Notification {
	return &Notification{
		ID:         uuid.New().String(),
		Type:       notificationType,
		Priority:   priority,
		Channels:   channels,
		Recipients: []string{},
		Data:       make(map[string]interface{}),
		CreatedAt:  time.Now(),
		Status:     StatusPending,
		RetryCount: 0,
		MaxRetries: 3,
	}
}

// AddRecipient adds a recipient to the notification
func (n *Notification) AddRecipient(recipient string) {
	n.Recipients = append(n.Recipients, recipient)
}

// AddData adds key-value data to the notification
func (n *Notification) AddData(key string, value interface{}) {
	if n.Data == nil {
		n.Data = make(map[string]interface{})
	}
	n.Data[key] = value
}

// SetJobID sets the associated job ID
func (n *Notification) SetJobID(jobID string) {
	n.JobID = jobID
}

// Schedule schedules the notification for later delivery
func (n *Notification) Schedule(at time.Time) {
	n.ScheduledAt = &at
}

// ShouldRetry checks if the notification should be retried
func (n *Notification) ShouldRetry() bool {
	return n.RetryCount < n.MaxRetries
}

// IncrementRetry increments the retry count
func (n *Notification) IncrementRetry() {
	n.RetryCount++
}

// ToJSON converts the notification to JSON
func (n *Notification) ToJSON() ([]byte, error) {
	return json.Marshal(n)
}

// FromJSON creates a notification from JSON
func FromJSON(data []byte) (*Notification, error) {
	var notification Notification
	err := json.Unmarshal(data, &notification)
	if err != nil {
		return nil, err
	}
	return &notification, nil
}
