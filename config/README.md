# Configuration System

This directory contains environment-specific configuration files for the Smart Job Queue System.

## Overview

The configuration system supports multiple environments and provides a centralized way to manage application settings. All configuration is loaded from environment variables with sensible defaults.

## Configuration Files

### Environment Files

- `development.env` - Local development settings
- `staging.env` - Staging environment settings
- `production.env` - Production environment settings
- `test.env` - Testing environment settings

### Go Files

- `config.go` - Main configuration structure and loading logic
- `loader.go` - Configuration file loading utilities

## Usage

### Loading Configuration

```go
package main

import (
    "log"
    "your-project/config"
)

func main() {
    // Load configuration from environment file
    err := config.LoadEnvironment("development")
    if err != nil {
        log.Fatal(err)
    }
    
    // Load configuration struct
    cfg, err := config.Load()
    if err != nil {
        log.Fatal(err)
    }
    
    // Validate configuration
    err = config.ValidateConfig(cfg)
    if err != nil {
        log.Fatal(err)
    }
    
    // Use configuration
    fmt.Printf("Server will run on port %d\n", cfg.Server.Port)
}
```

### Environment Variables

The system supports the following environment variables:

#### Database Configuration
- `DB_HOST` - Database host (default: localhost)
- `DB_PORT` - Database port (default: 5432)
- `DB_NAME` - Database name (default: jobqueue)
- `DB_USER` - Database user (default: jobqueue_user)
- `DB_PASSWORD` - Database password (default: jobqueue_password)
- `DB_SSL_MODE` - SSL mode (default: disable)
- `DB_MAX_CONNS` - Maximum connections (default: 10)
- `DB_TIMEOUT` - Connection timeout (default: 30s)

#### Redis Configuration
- `REDIS_HOST` - Redis host (default: localhost)
- `REDIS_PORT` - Redis port (default: 6379)
- `REDIS_PASSWORD` - Redis password (default: empty)
- `REDIS_DB` - Redis database number (default: 0)
- `REDIS_TIMEOUT` - Connection timeout (default: 5s)

#### NATS Configuration
- `NATS_URL` - NATS server URL (default: nats://localhost:4222)
- `NATS_CLUSTER` - NATS cluster name (default: jobqueue-cluster)
- `NATS_CLIENT_ID` - NATS client ID (default: jobqueue-client)
- `NATS_TIMEOUT` - Connection timeout (default: 10s)

#### Server Configuration
- `SERVER_PORT` - HTTP server port (default: 8080)
- `SERVER_READ_TIMEOUT` - Read timeout (default: 30s)
- `SERVER_WRITE_TIMEOUT` - Write timeout (default: 30s)
- `SERVER_IDLE_TIMEOUT` - Idle timeout (default: 60s)

#### Worker Configuration
- `WORKER_POOL_SIZE` - Number of worker goroutines (default: 3)
- `WORKER_MAX_RETRIES` - Maximum retry attempts (default: 3)
- `WORKER_RETRY_DELAY` - Delay between retries (default: 5s)
- `WORKER_JOB_TIMEOUT` - Job execution timeout (default: 5m)
- `WORKER_GRACE_PERIOD` - Graceful shutdown period (default: 30s)

#### Monitoring Configuration
- `MONITORING_ENABLED` - Enable monitoring (default: true)
- `MONITORING_PORT` - Monitoring port (default: 9090)
- `MONITORING_PATH` - Metrics path (default: /metrics)

#### General Configuration
- `ENVIRONMENT` - Environment name (default: development)
- `LOG_LEVEL` - Logging level (default: info)
- `DEBUG` - Enable debug mode (default: false)

## Environment-Specific Settings

### Development
- Debug mode enabled
- Swagger documentation enabled
- CORS enabled for localhost
- Lower connection limits
- Verbose logging

### Staging
- Debug mode enabled
- Swagger documentation enabled
- CORS enabled for staging domain
- Medium connection limits
- Debug logging

### Production
- Debug mode disabled
- Swagger documentation disabled
- CORS enabled for production domains
- High connection limits
- Info logging
- SSL required for database

### Test
- Debug mode enabled
- Swagger disabled
- CORS disabled
- Minimal connection limits
- Fast timeouts
- Separate test database

## Best Practices

1. **Never commit sensitive data** - Use environment variables for passwords and secrets
2. **Use appropriate defaults** - Provide sensible defaults for all configuration options
3. **Validate configuration** - Always validate configuration before starting the application
4. **Environment-specific files** - Use separate files for different environments
5. **Document changes** - Update this README when adding new configuration options

## Security Considerations

- Database passwords should be provided via environment variables
- SSL should be enabled in production
- CORS origins should be restricted in production
- Debug mode should be disabled in production
- Monitoring endpoints should be secured in production

## Examples

### Local Development
```bash
# Load development configuration
export $(cat config/development.env | xargs)

# Run application
go run main.go
```

### Docker Development
```bash
# Use docker-compose with development environment
docker-compose -f deployments/docker-compose/docker-compose.yml up
```

### Production Deployment
```bash
# Set production environment variables
export ENVIRONMENT=production
export DB_PASSWORD=your-secure-password
export REDIS_PASSWORD=your-redis-password

# Run application
./job-api
``` 