# Sol JobQueue Makefile

.PHONY: help build up down logs clean test cli

# Default target
help:
	@echo "Sol JobQueue - Available Commands:"
	@echo ""
	@echo "Docker Operations:"
	@echo "  build    - Build all Docker images"
	@echo "  up       - Start all services"
	@echo "  down     - Stop all services"
	@echo "  logs     - Show logs for all services"
	@echo "  clean    - Remove all containers and volumes"
	@echo ""
	@echo "Development:"
	@echo "  test     - Run tests for all services"
	@echo "  cli      - Run CLI tool"
	@echo "  cli-test - Test CLI with sample commands"
	@echo ""
	@echo "Monitoring:"
	@echo "  monitoring - Start with monitoring stack (Prometheus + Grafana)"
	@echo ""
	@echo "Individual Services:"
	@echo "  build-job-service        - Build job service only"
	@echo "  build-worker-service     - Build worker service only"
	@echo "  build-notification-service - Build notification service only"
	@echo "  build-web-dashboard      - Build web dashboard only"
	@echo "  build-cli                - Build CLI tool only"

# Build all services
build:
	@echo "Building all Docker images..."
	docker-compose build

# Start all services
up:
	@echo "Starting Sol JobQueue services..."
	docker-compose up -d

# Start with monitoring
monitoring:
	@echo "Starting Sol JobQueue with monitoring stack..."
	docker-compose --profile monitoring up -d

# Stop all services
down:
	@echo "Stopping Sol JobQueue services..."
	docker-compose down

# Show logs
logs:
	@echo "Showing logs for all services..."
	docker-compose logs -f

# Clean everything
clean:
	@echo "Cleaning up Docker resources..."
	docker-compose down -v --remove-orphans
	docker system prune -f

# Run tests
test:
	@echo "Running tests for all services..."
	@echo "Job Service tests..."
	cd services/job-service && go test ./...
	@echo "Worker Service tests..."
	cd services/worker-service && go test ./...
	@echo "Notification Service tests..."
	cd services/notification-service && go test ./...
	@echo "Web Dashboard tests..."
	cd services/web && go test ./...
	@echo "CLI tests..."
	cd services/cli && go test ./...

# Run CLI tool
cli:
	@echo "Running CLI tool..."
	docker-compose run --rm cli

# Test CLI with sample commands
cli-test:
	@echo "Testing CLI with sample commands..."
	docker-compose run --rm cli job list
	docker-compose run --rm cli job submit email --priority high --data '{"to": "test@example.com"}'
	docker-compose run --rm cli system stats

# Individual service builds
build-job-service:
	@echo "Building job service..."
	docker-compose build job-service

build-worker-service:
	@echo "Building worker service..."
	docker-compose build worker-service

build-notification-service:
	@echo "Building notification service..."
	docker-compose build notification-service

build-web-dashboard:
	@echo "Building web dashboard..."
	docker-compose build web-dashboard

build-cli:
	@echo "Building CLI tool..."
	docker-compose build cli

# Health checks
health:
	@echo "Checking service health..."
	@echo "Job Service:"
	curl -f http://localhost:8081/health || echo "Job Service is not healthy"
	@echo "Worker Service:"
	curl -f http://localhost:8082/health || echo "Worker Service is not healthy"
	@echo "Notification Service:"
	curl -f http://localhost:8083/health || echo "Notification Service is not healthy"
	@echo "Web Dashboard:"
	curl -f http://localhost:8080/health || echo "Web Dashboard is not healthy"

# Database operations
db-shell:
	@echo "Opening PostgreSQL shell..."
	docker-compose exec postgres psql -U jobqueue -d sol_jobqueue

db-backup:
	@echo "Creating database backup..."
	docker-compose exec postgres pg_dump -U jobqueue sol_jobqueue > backup_$(shell date +%Y%m%d_%H%M%S).sql

# Development helpers
dev-setup:
	@echo "Setting up development environment..."
	@echo "Installing dependencies..."
	cd services/job-service && go mod tidy
	cd services/worker-service && go mod tidy
	cd services/notification-service && go mod tidy
	cd services/web && go mod tidy
	cd services/cli && go mod tidy
	@echo "Development environment ready!"

# Quick start for development
dev:
	@echo "Starting development environment..."
	make build
	make up
	@echo "Services are starting up..."
	@echo "Web Dashboard: http://localhost:8080"
	@echo "Job Service API: http://localhost:8081"
	@echo "Worker Service API: http://localhost:8082"
	@echo "Notification Service API: http://localhost:8083"
	@echo "NATS: localhost:4222"
	@echo "PostgreSQL: localhost:5432"
	@echo "Redis: localhost:6379"
	@echo ""
	@echo "Use 'make logs' to view logs"
	@echo "Use 'make down' to stop services" 