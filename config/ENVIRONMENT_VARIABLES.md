# Environment Variables Reference

This document provides a comprehensive reference for all environment variables used in the Smart Job Queue System.

## Overview

The Smart Job Queue System uses environment variables for configuration across all services. Variables are organized by service and functionality.

## Base Configuration

### Environment
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `ENVIRONMENT` | Environment name (development, staging, production, test) | `development` | Yes |
| `LOG_LEVEL` | Logging level (debug, info, warn, error) | `info` | No |
| `DEBUG` | Enable debug mode | `false` | No |

## Database Configuration

### PostgreSQL
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `DB_HOST` | Database host | `localhost` | Yes |
| `DB_PORT` | Database port | `5432` | No |
| `DB_NAME` | Database name | `jobqueue` | Yes |
| `DB_USER` | Database user | `jobqueue_user` | Yes |
| `DB_PASSWORD` | Database password | `jobqueue_password` | Yes |
| `DB_SSL_MODE` | SSL mode (disable, require, verify-ca, verify-full) | `disable` | No |
| `DB_MAX_CONNS` | Maximum database connections | `10` | No |
| `DB_TIMEOUT` | Database connection timeout | `30s` | No |

## Redis Configuration

### Redis
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `REDIS_HOST` | Redis host | `localhost` | Yes |
| `REDIS_PORT` | Redis port | `6379` | No |
| `REDIS_PASSWORD` | Redis password | `` | No |
| `REDIS_DB` | Redis database number | `0` | No |
| `REDIS_TIMEOUT` | Redis connection timeout | `5s` | No |

## NATS Configuration

### NATS JetStream
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `NATS_URL` | NATS server URL | `nats://localhost:4222` | Yes |
| `NATS_CLUSTER` | NATS cluster name | `jobqueue-cluster` | No |
| `NATS_CLIENT_ID` | NATS client ID | `jobqueue-client` | No |
| `NATS_TIMEOUT` | NATS connection timeout | `10s` | No |

## Service Configuration

### Service Identity
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `SERVICE_NAME` | Service name | - | Yes |
| `SERVICE_VERSION` | Service version | `1.0.0` | No |
| `SERVICE_PORT` | Service port | - | Yes |

## Job API Service

### API Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `API_PORT` | API server port | `8080` | No |
| `API_READ_TIMEOUT` | HTTP read timeout | `30s` | No |
| `API_WRITE_TIMEOUT` | HTTP write timeout | `30s` | No |
| `API_IDLE_TIMEOUT` | HTTP idle timeout | `60s` | No |
| `API_CORS_ENABLED` | Enable CORS | `true` | No |
| `API_CORS_ORIGINS` | CORS allowed origins | `http://localhost:3000` | No |

### Security Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `API_RATE_LIMIT_REQUESTS` | Rate limit requests per window | `100` | No |
| `API_RATE_LIMIT_WINDOW` | Rate limit window duration | `1m` | No |
| `API_JWT_SECRET` | JWT secret key | - | Yes |
| `API_JWT_EXPIRY` | JWT token expiry | `24h` | No |

### Job Queue Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `JOB_QUEUE_NAME` | Main job queue name | `jobs` | No |
| `JOB_DEAD_LETTER_QUEUE` | Dead letter queue name | `dead-letter` | No |
| `JOB_RETRY_ATTEMPTS` | Maximum retry attempts | `3` | No |
| `JOB_RETRY_DELAY` | Retry delay | `5s` | No |
| `JOB_TIMEOUT` | Job execution timeout | `5m` | No |

## Job Worker Service

### Worker Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `WORKER_POOL_SIZE` | Number of worker goroutines | `3` | No |
| `WORKER_MAX_RETRIES` | Maximum retry attempts | `3` | No |
| `WORKER_RETRY_DELAY` | Retry delay | `5s` | No |
| `WORKER_JOB_TIMEOUT` | Job execution timeout | `5m` | No |
| `WORKER_GRACE_PERIOD` | Graceful shutdown period | `30s` | No |
| `WORKER_HEARTBEAT_INTERVAL` | Worker heartbeat interval | `30s` | No |
| `WORKER_MAX_CONCURRENT_JOBS` | Maximum concurrent jobs | `10` | No |

### Job Processing Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `JOB_PRIORITY_QUEUES` | Priority queue names | `high,normal,low` | No |
| `JOB_BATCH_SIZE` | Job batch size | `10` | No |
| `JOB_POLLING_INTERVAL` | Job polling interval | `1s` | No |

### Job Type Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `JOB_TYPE_IMAGE_RESIZE_ENABLED` | Enable image resize jobs | `true` | No |
| `JOB_TYPE_EMAIL_BATCH_ENABLED` | Enable email batch jobs | `true` | No |
| `JOB_TYPE_DATA_EXPORT_ENABLED` | Enable data export jobs | `true` | No |
| `JOB_TYPE_ML_INFERENCE_ENABLED` | Enable ML inference jobs | `true` | No |
| `JOB_TYPE_WEBHOOK_CALL_ENABLED` | Enable webhook call jobs | `true` | No |
| `JOB_TYPE_FILE_CLEANUP_ENABLED` | Enable file cleanup jobs | `true` | No |

### External Service Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `IMAGE_RESIZE_SERVICE_URL` | Image resize service URL | - | No |
| `EMAIL_SERVICE_URL` | Email service URL | - | No |
| `ML_SERVICE_URL` | ML service URL | - | No |
| `WEBHOOK_TIMEOUT` | Webhook timeout | `30s` | No |

## Job Scheduler Service

### Scheduler Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `SCHEDULER_INTERVAL` | Scheduler check interval | `1m` | No |
| `SCHEDULER_MAX_CONCURRENT_JOBS` | Maximum concurrent scheduled jobs | `50` | No |
| `SCHEDULER_ENABLE_CRON` | Enable cron scheduling | `true` | No |
| `SCHEDULER_ENABLE_DEPENDENCIES` | Enable job dependencies | `true` | No |
| `SCHEDULER_ENABLE_PRIORITY` | Enable priority scheduling | `true` | No |

### Cron Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `CRON_TIMEZONE` | Cron timezone | `UTC` | No |
| `CRON_MAX_JOBS_PER_SCHEDULE` | Maximum jobs per schedule | `100` | No |
| `CRON_ENABLE_LOGGING` | Enable cron logging | `true` | No |

### Job Dependency Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `DEPENDENCY_CHECK_INTERVAL` | Dependency check interval | `30s` | No |
| `DEPENDENCY_MAX_RETRIES` | Dependency check retries | `3` | No |
| `DEPENDENCY_TIMEOUT` | Dependency check timeout | `5m` | No |

### Priority Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `PRIORITY_LEVELS` | Priority levels | `critical,high,normal,low` | No |
| `PRIORITY_WEIGHTS` | Priority weights | `10,5,1,0.1` | No |
| `PRIORITY_QUEUE_ENABLED` | Enable priority queues | `true` | No |

### Workflow Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `WORKFLOW_ENABLED` | Enable workflow engine | `true` | No |
| `WORKFLOW_MAX_STEPS` | Maximum workflow steps | `20` | No |
| `WORKFLOW_TIMEOUT` | Workflow timeout | `30m` | No |
| `WORKFLOW_RETRY_ATTEMPTS` | Workflow retry attempts | `3` | No |

## Notification Service

### Notification Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `NOTIFICATION_QUEUE_NAME` | Notification queue name | `notifications` | No |
| `NOTIFICATION_RETRY_ATTEMPTS` | Notification retry attempts | `3` | No |
| `NOTIFICATION_RETRY_DELAY` | Notification retry delay | `5s` | No |
| `NOTIFICATION_TIMEOUT` | Notification timeout | `30s` | No |
| `NOTIFICATION_BATCH_SIZE` | Notification batch size | `10` | No |

### Email Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `EMAIL_ENABLED` | Enable email notifications | `true` | No |
| `EMAIL_SMTP_HOST` | SMTP host | `smtp.gmail.com` | No |
| `EMAIL_SMTP_PORT` | SMTP port | `587` | No |
| `EMAIL_SMTP_USERNAME` | SMTP username | - | No |
| `EMAIL_SMTP_PASSWORD` | SMTP password | - | No |
| `EMAIL_FROM_ADDRESS` | From email address | `noreply@yourdomain.com` | No |
| `EMAIL_FROM_NAME` | From name | `Job Queue System` | No |
| `EMAIL_TEMPLATE_DIR` | Email template directory | `./templates/email` | No |

### Slack Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `SLACK_ENABLED` | Enable Slack notifications | `false` | No |
| `SLACK_WEBHOOK_URL` | Slack webhook URL | - | No |
| `SLACK_CHANNEL` | Slack channel | `#general` | No |
| `SLACK_USERNAME` | Slack bot username | `Job Queue Bot` | No |
| `SLACK_ICON_EMOJI` | Slack bot icon | `:robot_face:` | No |

### Webhook Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `WEBHOOK_ENABLED` | Enable webhook notifications | `true` | No |
| `WEBHOOK_TIMEOUT` | Webhook timeout | `30s` | No |
| `WEBHOOK_MAX_RETRIES` | Webhook max retries | `3` | No |
| `WEBHOOK_RETRY_DELAY` | Webhook retry delay | `5s` | No |
| `WEBHOOK_BATCH_SIZE` | Webhook batch size | `5` | No |

### SMS Configuration (Optional)
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `SMS_ENABLED` | Enable SMS notifications | `false` | No |
| `SMS_PROVIDER` | SMS provider | `twilio` | No |
| `SMS_TWILIO_ACCOUNT_SID` | Twilio account SID | - | No |
| `SMS_TWILIO_AUTH_TOKEN` | Twilio auth token | - | No |
| `SMS_TWILIO_FROM_NUMBER` | Twilio from number | - | No |

### Push Notification Configuration (Optional)
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `PUSH_ENABLED` | Enable push notifications | `false` | No |
| `PUSH_FIREBASE_PROJECT_ID` | Firebase project ID | - | No |
| `PUSH_FIREBASE_PRIVATE_KEY` | Firebase private key | - | No |
| `PUSH_FIREBASE_CLIENT_EMAIL` | Firebase client email | - | No |

### Template Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `TEMPLATE_DIR` | Template directory | `./templates` | No |
| `TEMPLATE_CACHE_ENABLED` | Enable template caching | `true` | No |
| `TEMPLATE_CACHE_TTL` | Template cache TTL | `1h` | No |

## Web Frontend Service

### API Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `API_BASE_URL` | API base URL | `http://localhost:8080` | Yes |
| `API_TIMEOUT` | API timeout | `30s` | No |
| `API_RETRY_ATTEMPTS` | API retry attempts | `3` | No |
| `API_RETRY_DELAY` | API retry delay | `1s` | No |

### Web Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `WEB_PORT` | Web server port | `3000` | No |
| `WEB_HOST` | Web server host | `localhost` | No |
| `WEB_BASE_PATH` | Web base path | `/` | No |
| `WEB_ENABLE_HTTPS` | Enable HTTPS | `false` | No |
| `WEB_SSL_CERT_FILE` | SSL certificate file | - | No |
| `WEB_SSL_KEY_FILE` | SSL key file | - | No |

### Frontend Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `FRONTEND_TITLE` | Frontend title | `Smart Job Queue System` | No |
| `FRONTEND_DESCRIPTION` | Frontend description | `Enterprise-grade job queue management system` | No |
| `FRONTEND_VERSION` | Frontend version | `1.0.0` | No |
| `FRONTEND_ENABLE_DEBUG` | Enable frontend debug | `true` | No |
| `FRONTEND_ENABLE_HOT_RELOAD` | Enable hot reload | `true` | No |

### UI Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `UI_THEME` | UI theme | `light` | No |
| `UI_LANGUAGE` | UI language | `en` | No |
| `UI_TIMEZONE` | UI timezone | `UTC` | No |
| `UI_DATE_FORMAT` | Date format | `YYYY-MM-DD` | No |
| `UI_TIME_FORMAT` | Time format | `HH:mm:ss` | No |
| `UI_ENABLE_ANIMATIONS` | Enable animations | `true` | No |

### Authentication Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `AUTH_ENABLED` | Enable authentication | `true` | No |
| `AUTH_JWT_SECRET` | JWT secret key | - | Yes |
| `AUTH_JWT_EXPIRY` | JWT expiry | `24h` | No |
| `AUTH_REFRESH_TOKEN_EXPIRY` | Refresh token expiry | `7d` | No |
| `AUTH_SESSION_TIMEOUT` | Session timeout | `30m` | No |

### CORS Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `CORS_ENABLED` | Enable CORS | `true` | No |
| `CORS_ORIGINS` | CORS origins | `http://localhost:3000` | No |
| `CORS_METHODS` | CORS methods | `GET,POST,PUT,DELETE,OPTIONS` | No |
| `CORS_HEADERS` | CORS headers | `Content-Type,Authorization` | No |
| `CORS_CREDENTIALS` | CORS credentials | `true` | No |

### WebSocket Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `WEBSOCKET_ENABLED` | Enable WebSocket | `true` | No |
| `WEBSOCKET_PORT` | WebSocket port | `3001` | No |
| `WEBSOCKET_PATH` | WebSocket path | `/ws` | No |
| `WEBSOCKET_HEARTBEAT_INTERVAL` | WebSocket heartbeat | `30s` | No |

### Real-time Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `REALTIME_ENABLED` | Enable real-time updates | `true` | No |
| `REALTIME_UPDATE_INTERVAL` | Update interval | `5s` | No |
| `REALTIME_ENABLE_NOTIFICATIONS` | Enable notifications | `true` | No |
| `REALTIME_ENABLE_SOUND` | Enable sound | `true` | No |

### Dashboard Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `DASHBOARD_ENABLE_CHARTS` | Enable charts | `true` | No |
| `DASHBOARD_ENABLE_REAL_TIME_UPDATES` | Enable real-time updates | `true` | No |
| `DASHBOARD_REFRESH_INTERVAL` | Refresh interval | `10s` | No |
| `DASHBOARD_MAX_HISTORY_ITEMS` | Max history items | `1000` | No |

### File Upload Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `FILE_UPLOAD_ENABLED` | Enable file upload | `true` | No |
| `FILE_UPLOAD_MAX_SIZE` | Max file size | `10MB` | No |
| `FILE_UPLOAD_ALLOWED_TYPES` | Allowed file types | `image/*,application/pdf,text/*` | No |
| `FILE_UPLOAD_STORAGE_PATH` | Storage path | `./uploads` | No |

## Monitoring Configuration

### General Monitoring
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `MONITORING_ENABLED` | Enable monitoring | `true` | No |
| `MONITORING_PORT` | Monitoring port | `9090` | No |
| `MONITORING_PATH` | Metrics path | `/metrics` | No |

### Health Check Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `HEALTH_CHECK_ENABLED` | Enable health checks | `true` | No |
| `HEALTH_CHECK_INTERVAL` | Health check interval | `30s` | No |
| `HEALTH_CHECK_TIMEOUT` | Health check timeout | `10s` | No |
| `HEALTH_CHECK_RETRIES` | Health check retries | `3` | No |

### Development Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `ENABLE_HEALTH_CHECK` | Enable health check endpoint | `true` | No |
| `ENABLE_METRICS` | Enable metrics endpoint | `true` | No |
| `ENABLE_SWAGGER` | Enable Swagger documentation | `true` | No |
| `ENABLE_LOGGING` | Enable structured logging | `true` | No |

### Logging Configuration
| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `LOG_FORMAT` | Log format (json, text) | `json` | No |
| `LOG_OUTPUT` | Log output (stdout, stderr, file) | `stdout` | No |

## Environment-Specific Files

The system includes environment-specific configuration files:

- `config/development.env` - Development environment
- `config/staging.env` - Staging environment  
- `config/production.env` - Production environment
- `config/test.env` - Test environment
- `config/docker.env` - Docker environment

## Service-Specific Files

Service-specific environment files are located in `config/services/`:

- `config/services/job-api.env` - Job API service
- `config/services/job-worker.env` - Job Worker service
- `config/services/job-scheduler.env` - Job Scheduler service
- `config/services/notification.env` - Notification service
- `config/services/web.env` - Web Frontend service

## Usage Examples

### Loading Environment Variables

```bash
# Load development environment
source scripts/load-env.sh development

# Load production environment
source scripts/load-env.sh production

# Load specific service environment
export $(cat config/services/job-api.env | xargs)
```

### Docker Compose

```yaml
version: '3.8'
services:
  job-api:
    environment:
      - ENVIRONMENT=docker
      - DB_HOST=postgres
      - REDIS_HOST=redis
      - NATS_URL=nats://nats:4222
    env_file:
      - config/docker.env
      - config/services/job-api.env
```

### Kubernetes

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: job-api-config
data:
  ENVIRONMENT: "production"
  DB_HOST: "postgres-service"
  REDIS_HOST: "redis-service"
  NATS_URL: "nats://nats-service:4222"
```

## Security Considerations

1. **Never commit sensitive data** - Use environment variables for secrets
2. **Use strong passwords** - Generate secure passwords for production
3. **Enable SSL in production** - Use `DB_SSL_MODE=require` for production databases
4. **Restrict CORS origins** - Limit CORS origins in production
5. **Secure JWT secrets** - Use strong, unique JWT secrets
6. **Monitor environment variables** - Log configuration changes
7. **Use secrets management** - Consider using Kubernetes secrets or external secret managers 