package services

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"html/template"
	"net/smtp"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/sol-jobqueue/notification-service/internal/config"
	"github.com/sol-jobqueue/notification-service/internal/models"
)

// EmailService handles email notifications
type EmailService struct {
	config *config.EmailConfig
	logger *logrus.Logger
}

// NewEmailService creates a new email service
func NewEmailService(cfg *config.EmailConfig, logger *logrus.Logger) *EmailService {
	return &EmailService{
		config: cfg,
		logger: logger,
	}
}

// SendNotification sends an email notification
func (s *EmailService) SendNotification(notification *models.Notification) error {
	if !s.config.Enabled {
		s.logger.Info("Email service is disabled, skipping notification")
		return nil
	}

	// Create email notification
	emailNotif := &models.EmailNotification{
		To:      notification.Recipients,
		Subject: notification.Subject,
		Body:    notification.Message,
	}

	// Add HTML body if available
	if htmlBody, ok := notification.Data["html_body"].(string); ok {
		emailNotif.HTMLBody = htmlBody
	}

	// Add CC recipients if available
	if cc, ok := notification.Data["cc"].([]string); ok {
		emailNotif.Cc = cc
	}

	// Add BCC recipients if available
	if bcc, ok := notification.Data["bcc"].([]string); ok {
		emailNotif.Bcc = bcc
	}

	// Add attachments if available
	if attachments, ok := notification.Data["attachments"].([]string); ok {
		emailNotif.Attachments = attachments
	}

	return s.sendEmailWithRetry(emailNotif)
}

// SendEmail sends a simple email
func (s *EmailService) SendEmail(to []string, subject, body string) error {
	emailNotif := &models.EmailNotification{
		To:      to,
		Subject: subject,
		Body:    body,
	}

	return s.sendEmailWithRetry(emailNotif)
}

// SendHTMLEmail sends an HTML email
func (s *EmailService) SendHTMLEmail(to []string, subject, htmlBody string) error {
	emailNotif := &models.EmailNotification{
		To:       to,
		Subject:  subject,
		HTMLBody: htmlBody,
	}

	return s.sendEmailWithRetry(emailNotif)
}

// sendEmailWithRetry sends an email with retry logic
func (s *EmailService) sendEmailWithRetry(emailNotif *models.EmailNotification) error {
	var lastErr error

	for attempt := 0; attempt <= s.config.MaxRetries; attempt++ {
		if attempt > 0 {
			s.logger.WithFields(logrus.Fields{
				"attempt": attempt,
				"to":      emailNotif.To,
			}).Info("Retrying email send")
			time.Sleep(s.config.RetryDelay)
		}

		err := s.sendEmail(emailNotif)
		if err == nil {
			s.logger.WithFields(logrus.Fields{
				"to":      emailNotif.To,
				"subject": emailNotif.Subject,
			}).Info("Email sent successfully")
			return nil
		}

		lastErr = err
		s.logger.WithFields(logrus.Fields{
			"attempt": attempt + 1,
			"error":   err.Error(),
			"to":      emailNotif.To,
		}).Error("Failed to send email")
	}

	return fmt.Errorf("failed to send email after %d attempts: %w", s.config.MaxRetries+1, lastErr)
}

// sendEmail sends a single email
func (s *EmailService) sendEmail(emailNotif *models.EmailNotification) error {
	// Create message
	message := fmt.Sprintf("From: %s <%s>\r\n", s.config.FromName, s.config.FromEmail)
	message += fmt.Sprintf("To: %s\r\n", strings.Join(emailNotif.To, ", "))
	if len(emailNotif.Cc) > 0 {
		message += fmt.Sprintf("Cc: %s\r\n", strings.Join(emailNotif.Cc, ", "))
	}
	message += fmt.Sprintf("Subject: %s\r\n", emailNotif.Subject)
	message += "Content-Type: text/plain; charset=UTF-8\r\n"
	message += "\r\n"
	message += emailNotif.Body

	// Determine authentication method
	var auth smtp.Auth
	if s.config.Username != "" && s.config.Password != "" {
		auth = smtp.PlainAuth("", s.config.Username, s.config.Password, s.config.SMTPHost)
	}

	// Send email
	addr := fmt.Sprintf("%s:%d", s.config.SMTPHost, s.config.SMTPPort)

	// Use TLS if port is 587 or 465
	if s.config.SMTPPort == 587 || s.config.SMTPPort == 465 {
		tlsConfig := &tls.Config{
			ServerName: s.config.SMTPHost,
		}
		conn, err := tls.Dial("tcp", addr, tlsConfig)
		if err != nil {
			return fmt.Errorf("failed to connect to SMTP server: %w", err)
		}
		defer conn.Close()

		client, err := smtp.NewClient(conn, s.config.SMTPHost)
		if err != nil {
			return fmt.Errorf("failed to create SMTP client: %w", err)
		}
		defer client.Close()

		if auth != nil {
			if err := client.Auth(auth); err != nil {
				return fmt.Errorf("failed to authenticate: %w", err)
			}
		}

		if err := client.Mail(s.config.FromEmail); err != nil {
			return fmt.Errorf("failed to set sender: %w", err)
		}

		for _, recipient := range emailNotif.To {
			if err := client.Rcpt(recipient); err != nil {
				return fmt.Errorf("failed to set recipient %s: %w", recipient, err)
			}
		}

		w, err := client.Data()
		if err != nil {
			return fmt.Errorf("failed to start data transfer: %w", err)
		}
		defer w.Close()

		_, err = w.Write([]byte(message))
		if err != nil {
			return fmt.Errorf("failed to write message: %w", err)
		}
	} else {
		// Plain SMTP
		err := smtp.SendMail(addr, auth, s.config.FromEmail, emailNotif.To, []byte(message))
		if err != nil {
			return fmt.Errorf("failed to send email: %w", err)
		}
	}

	return nil
}

// SendTemplateEmail sends an email using a template
func (s *EmailService) SendTemplateEmail(to []string, subject, templateName string, data interface{}) error {
	// Load template
	tmpl, err := s.loadTemplate(templateName)
	if err != nil {
		return fmt.Errorf("failed to load template: %w", err)
	}

	// Execute template
	var body bytes.Buffer
	err = tmpl.Execute(&body, data)
	if err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	// Send email
	return s.SendHTMLEmail(to, subject, body.String())
}

// loadTemplate loads an email template
func (s *EmailService) loadTemplate(templateName string) (*template.Template, error) {
	// For now, we'll use inline templates
	// In a real implementation, you'd load from files or database
	templates := map[string]string{
		"job_completed": `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Job Completed</title>
</head>
<body>
    <h2>Job Completed Successfully</h2>
    <p><strong>Job ID:</strong> {{.JobID}}</p>
    <p><strong>Job Type:</strong> {{.JobType}}</p>
    <p><strong>Completed At:</strong> {{.CompletedAt}}</p>
    <p><strong>Duration:</strong> {{.Duration}}</p>
    {{if .Result}}
    <h3>Result:</h3>
    <pre>{{.Result}}</pre>
    {{end}}
</body>
</html>`,
		"job_failed": `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Job Failed</title>
</head>
<body>
    <h2>Job Failed</h2>
    <p><strong>Job ID:</strong> {{.JobID}}</p>
    <p><strong>Job Type:</strong> {{.JobType}}</p>
    <p><strong>Failed At:</strong> {{.FailedAt}}</p>
    <p><strong>Error:</strong> {{.Error}}</p>
    {{if .RetryCount}}
    <p><strong>Retry Count:</strong> {{.RetryCount}}</p>
    {{end}}
</body>
</html>`,
	}

	templateContent, exists := templates[templateName]
	if !exists {
		return nil, fmt.Errorf("template '%s' not found", templateName)
	}

	return template.New(templateName).Parse(templateContent)
}

// ValidateEmail validates an email address
func (s *EmailService) ValidateEmail(email string) bool {
	// Simple email validation
	return strings.Contains(email, "@") && strings.Contains(email, ".")
}

// GetDefaultRecipients returns default recipients for system notifications
func (s *EmailService) GetDefaultRecipients() []string {
	// In a real implementation, this would come from configuration
	return []string{"admin@sol-jobqueue.local"}
}
