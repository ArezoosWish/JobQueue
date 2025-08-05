# Sol JobQueue Notification Service

The Notification Service is a core component of the Sol JobQueue system that handles all notification delivery including email notifications, webhook callbacks, and event streaming.

## 🚀 Features

### Core Functionality
- **Email Notifications** - SMTP-based email delivery with HTML templates
- **Webhook Callbacks** - HTTP callbacks to external systems with retry logic
- **Event Streaming** - Real-time event publishing via NATS
- **Multi-channel Support** - Support for multiple notification channels
- **Retry Logic** - Automatic retry with exponential backoff
- **Template System** - Reusable notification templates
- **Priority Handling** - Priority-based notification processing

### Advanced Features
- **Health Monitoring** - Comprehensive health checks and metrics
- **Graceful Shutdown** - Proper cleanup and resource management
- **Configuration Management** - Flexible configuration via YAML and environment variables
- **Logging** - Structured logging with multiple levels
- **Error Handling** - Robust error handling and recovery

## 📋 Prerequisites

- Go 1.21 or higher
- NATS Server running on `localhost:4222`
- SMTP server (optional, for email notifications)

## 🏗️ Architecture

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   Job Service   │    │  Worker Service  │    │ Scheduler       │
│                 │    │                  │    │ Service         │
└─────────┬───────┘    └──────────┬───────┘    └─────────┬───────┘
          │                       │                      │
          └───────────────────────┼──────────────────────┘
                                  │
                                  ▼
                        ┌─────────────────┐
                        │     NATS        │
                        │   (Events)      │
                        └─────────┬───────┘
                                  │
                                  ▼
                        ┌─────────────────┐
                        │  Notification   │
                        │    Service      │
                        └─────────┬───────┘
                                  │
                    ┌─────────────┼─────────────┐
                    │             │             │
                    ▼             ▼             ▼
            ┌─────────────┐ ┌─────────────┐ ┌─────────────┐
            │    Email    │ │   Webhook   │ │   Event     │
            │  Service    │ │   Service   │ │  Streaming  │
            └─────────────┘ └─────────────┘ └─────────────┘
```

## 🔧 Configuration

### Configuration File (`config/config.yaml`)

```yaml
server:
  port: 8083
  read_timeout: 30s
  write_timeout: 30s
  idle_timeout: 60s

nats:
  url: "nats://localhost:4222"
  cluster_id: "sol-jobqueue"
  client_id: "notification-service"
  connect_timeout: 10s
  reconnect_wait: 1s
  max_reconnects: -1

email:
  enabled: true
  smtp_host: "localhost"
  smtp_port: 1025
  username: ""
  password: ""
  from_email: "noreply@sol-jobqueue.local"
  from_name: "Sol JobQueue"
  timeout: 30s
  max_retries: 3
  retry_delay: 5s

webhook:
  enabled: true
  timeout: 30s
  max_retries: 3
  retry_delay: 5s
  max_body_size: 1048576

logging:
  level: "info"
  format: "json"

health:
  enabled: true
  port: 8084
  timeout: 5s
```

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `NOTIFICATION_SERVER_PORT` | HTTP server port | `8083` |
| `NATS_URL` | NATS server URL | `nats://localhost:4222` |
| `NATS_CLUSTER_ID` | NATS cluster ID | `sol-jobqueue` |
| `NOTIFICATION_CLIENT_ID` | NATS client ID | `notification-service` |
| `EMAIL_ENABLED` | Enable email notifications | `true` |
| `SMTP_HOST` | SMTP server host | `localhost` |
| `SMTP_PORT` | SMTP server port | `1025` |
| `SMTP_USERNAME` | SMTP username | `` |
| `SMTP_PASSWORD` | SMTP password | `` |
| `FROM_EMAIL` | From email address | `noreply@sol-jobqueue.local` |
| `FROM_NAME` | From name | `Sol JobQueue` |
| `WEBHOOK_ENABLED` | Enable webhook notifications | `true` |
| `WEBHOOK_TIMEOUT` | Webhook timeout | `30s` |
| `WEBHOOK_MAX_RETRIES` | Webhook max retries | `3` |
| `LOG_LEVEL` | Log level | `info` |
| `LOG_FORMAT` | Log format | `json` |

## 🚀 Running the Service

### Development

```bash
# Navigate to service directory
cd services/notification-service

# Install dependencies
go mod tidy

# Run the service
go run cmd/main.go
```

### Production

```bash
# Build the service
go build -o notification-service cmd/main.go

# Run the service
./notification-service
```

### Docker

```bash
# Build Docker image
docker build -t sol-jobqueue-notification-service .

# Run container
docker run -p 8083:8083 sol-jobqueue-notification-service
```

## 📡 API Endpoints

### Health Checks

- `GET /health` - Health check
- `GET /ready` - Readiness check
- `GET /live` - Liveness check
- `GET /metrics` - Service metrics

### API Endpoints

- `GET /` - Service information
- `GET /api/v1/info` - API information
- `POST /api/v1/notifications/send` - Send notification
- `POST /api/v1/notifications/test/email` - Test email
- `POST /api/v1/notifications/test/webhook` - Test webhook

## 📨 Notification Types

### Job Events

The service automatically handles the following job events:

- `job.completed` - Job completed successfully
- `job.failed` - Job failed with error
- `job.started` - Job started execution
- `job.cancelled` - Job was cancelled
- `job.timeout` - Job timed out

### Notification Channels

- **Email** - SMTP-based email delivery
- **Webhook** - HTTP callbacks to external systems
- **Slack** - Slack integration (planned)
- **SMS** - SMS notifications (planned)

## 🔄 Retry Logic

### Email Retries
- **Max Retries**: 3 (configurable)
- **Retry Delay**: 5 seconds (configurable)
- **Backoff**: Linear

### Webhook Retries
- **Max Retries**: 3 (configurable)
- **Retry Delay**: 5 seconds (configurable)
- **Backoff**: Linear
- **Timeout**: 30 seconds (configurable)

## 📊 Monitoring

### Health Checks

The service provides comprehensive health checks:

```bash
# Health check
curl http://localhost:8083/health

# Readiness check
curl http://localhost:8083/ready

# Liveness check
curl http://localhost:8083/live

# Metrics
curl http://localhost:8083/metrics
```

### Metrics

The service exposes the following metrics:

- Worker count
- Queue size
- NATS connection status
- Email service status
- Webhook service status

## 🧪 Testing

### Unit Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests with verbose output
go test -v ./...
```

### Integration Tests

```bash
# Test email functionality
curl -X POST http://localhost:8083/api/v1/notifications/test/email \
  -H "Content-Type: application/json" \
  -d '{"to": ["test@example.com"], "subject": "Test", "body": "Test message"}'

# Test webhook functionality
curl -X POST http://localhost:8083/api/v1/notifications/test/webhook \
  -H "Content-Type: application/json" \
  -d '{"url": "https://httpbin.org/post", "method": "POST", "body": {"test": "data"}}'
```

## 🔧 Development

### Project Structure

```
services/notification-service/
├── cmd/
│   └── main.go                 # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go          # Configuration management
│   ├── handlers/
│   │   └── health_handler.go  # HTTP handlers
│   ├── models/
│   │   └── notification.go    # Data models
│   └── services/
│       ├── email_service.go   # Email service
│       ├── webhook_service.go # Webhook service
│       └── notification_manager.go # Main orchestrator
├── config/
│   └── config.yaml           # Configuration file
├── docs/
│   └── README.md             # Documentation
├── go.mod                    # Go module file
└── go.sum                    # Go module checksums
```

### Adding New Features

1. **New Notification Channel**
   - Add channel type to `models/notification.go`
   - Create service in `services/`
   - Update `notification_manager.go`

2. **New Event Type**
   - Add event type to NATS subscription
   - Update notification creation logic
   - Add appropriate templates

3. **New API Endpoint**
   - Add handler in `handlers/`
   - Update routes in `main.go`
   - Add tests

## 🐛 Troubleshooting

### Common Issues

1. **NATS Connection Failed**
   - Ensure NATS server is running
   - Check NATS URL configuration
   - Verify network connectivity

2. **Email Not Sending**
   - Check SMTP configuration
   - Verify SMTP server is accessible
   - Check authentication credentials

3. **Webhook Failures**
   - Verify webhook URL is accessible
   - Check network connectivity
   - Review webhook timeout settings

### Logs

The service uses structured logging. Enable debug logging for detailed information:

```bash
# Set log level to debug
export LOG_LEVEL=debug

# Run service
go run cmd/main.go
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details. 