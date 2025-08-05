# Smart Job Queue System - Makefile
# Development and deployment commands

.PHONY: help build test clean dev-start dev-stop dev-reset lint format

# Default target
help: ## Show this help message
	@echo "Smart Job Queue System - Available Commands:"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# Development Environment
dev-start: ## Start all services via docker-compose
	@echo "🚀 Starting Smart Job Queue System..."
	docker-compose -f deployments/docker-compose/docker-compose.yml up -d
	@echo "✅ Services started. Dashboard available at http://localhost:8080"

dev-stop: ## Stop all services
	@echo "🛑 Stopping Smart Job Queue System..."
	docker-compose -f deployments/docker-compose/docker-compose.yml down
	@echo "✅ Services stopped"

dev-reset: ## Reset databases and queues (WARNING: This will delete all data)
	@echo "⚠️  Resetting databases and queues..."
	docker-compose -f deployments/docker-compose/docker-compose.yml down -v
	docker-compose -f deployments/docker-compose/docker-compose.yml up -d
	@echo "✅ Reset complete"

# Building
build: ## Build all services
	@echo "🔨 Building all services..."
	@for service in services/*; do \
		if [ -d "$$service" ] && [ -f "$$service/go.mod" ]; then \
			echo "Building $$(basename $$service)..."; \
			cd $$service && go build -o bin/$$(basename $$service) . && cd ../..; \
		fi; \
	done
	@echo "✅ All services built"

build-job-api: ## Build job-api service
	@echo "🔨 Building job-api service..."
	cd services/job-api && go build -o bin/job-api .

build-job-worker: ## Build job-worker service
	@echo "🔨 Building job-worker service..."
	cd services/job-worker && go build -o bin/job-worker .

build-job-scheduler: ## Build job-scheduler service
	@echo "🔨 Building job-scheduler service..."
	cd services/job-scheduler && go build -o bin/job-scheduler .

build-notification: ## Build notification service
	@echo "🔨 Building notification service..."
	cd services/notification && go build -o bin/notification .

# Testing
test: ## Run all tests
	@echo "🧪 Running all tests..."
	@for service in services/*; do \
		if [ -d "$$service" ] && [ -f "$$service/go.mod" ]; then \
			echo "Testing $$(basename $$service)..."; \
			cd $$service && go test -v ./... && cd ../..; \
		fi; \
	done
	@echo "✅ All tests completed"

test-unit: ## Run unit tests only
	@echo "🧪 Running unit tests..."
	@for service in services/*; do \
		if [ -d "$$service" ] && [ -f "$$service/go.mod" ]; then \
			echo "Unit testing $$(basename $$service)..."; \
			cd $$service && go test -v -short ./... && cd ../..; \
		fi; \
	done

test-integration: ## Run integration tests
	@echo "🧪 Running integration tests..."
	@for service in services/*; do \
		if [ -d "$$service" ] && [ -f "$$service/go.mod" ]; then \
			echo "Integration testing $$(basename $$service)..."; \
			cd $$service && go test -v -tags=integration ./... && cd ../..; \
		fi; \
	done

test-coverage: ## Run tests with coverage report
	@echo "🧪 Running tests with coverage..."
	@for service in services/*; do \
		if [ -d "$$service" ] && [ -f "$$service/go.mod" ]; then \
			echo "Coverage for $$(basename $$service)..."; \
			cd $$service && go test -v -coverprofile=coverage.out ./... && go tool cover -html=coverage.out -o coverage.html && cd ../..; \
		fi; \
	done

# Code Quality
lint: ## Run linting and formatting
	@echo "🔍 Running linting and formatting..."
	@for service in services/*; do \
		if [ -d "$$service" ] && [ -f "$$service/go.mod" ]; then \
			echo "Linting $$(basename $$service)..."; \
			cd $$service && golangci-lint run && cd ../..; \
		fi; \
	done

format: ## Format all Go code
	@echo "🎨 Formatting Go code..."
	@for service in services/*; do \
		if [ -d "$$service" ] && [ -f "$$service/go.mod" ]; then \
			echo "Formatting $$(basename $$service)..."; \
			cd $$service && go fmt ./... && cd ../..; \
		fi; \
	done

# Dependencies
deps: ## Download and tidy dependencies
	@echo "📦 Managing dependencies..."
	@for service in services/*; do \
		if [ -d "$$service" ] && [ -f "$$service/go.mod" ]; then \
			echo "Managing deps for $$(basename $$service)..."; \
			cd $$service && go mod tidy && go mod download && cd ../..; \
		fi; \
	done

# Database
db-migrate: ## Run database migrations
	@echo "🗄️  Running database migrations..."
	@if [ -f "scripts/migrate.sh" ]; then \
		./scripts/migrate.sh up; \
	else \
		echo "⚠️  Migration script not found"; \
	fi

db-seed: ## Seed database with test data
	@echo "🌱 Seeding database..."
	@if [ -f "scripts/seed.sh" ]; then \
		./scripts/seed.sh; \
	else \
		echo "⚠️  Seed script not found"; \
	fi

# Docker
docker-build: ## Build all Docker images
	@echo "🐳 Building Docker images..."
	docker-compose -f deployments/docker-compose/docker-compose.yml build

docker-push: ## Push Docker images to registry
	@echo "📤 Pushing Docker images..."
	@echo "⚠️  Configure registry in docker-compose.yml first"

# Kubernetes
k8s-deploy: ## Deploy to Kubernetes
	@echo "☸️  Deploying to Kubernetes..."
	kubectl apply -f deployments/kubernetes/

k8s-delete: ## Delete Kubernetes deployment
	@echo "🗑️  Deleting Kubernetes deployment..."
	kubectl delete -f deployments/kubernetes/

# Monitoring
logs: ## Show logs from all services
	@echo "📋 Showing logs..."
	docker-compose -f deployments/docker-compose/docker-compose.yml logs -f

logs-job-api: ## Show job-api logs
	docker-compose -f deployments/docker-compose/docker-compose.yml logs -f job-api

logs-job-worker: ## Show job-worker logs
	docker-compose -f deployments/docker-compose/docker-compose.yml logs -f job-worker

# Cleanup
clean: ## Clean build artifacts
	@echo "🧹 Cleaning build artifacts..."
	@for service in services/*; do \
		if [ -d "$$service" ]; then \
			rm -rf $$service/bin; \
			rm -rf $$service/coverage.out; \
			rm -rf $$service/coverage.html; \
		fi; \
	done
	@echo "✅ Cleanup complete"

# Demo
demo: ## Run demo scenarios
	@echo "🎬 Running demo scenarios..."
	@if [ -f "scripts/demo.sh" ]; then \
		./scripts/demo.sh; \
	else \
		echo "⚠️  Demo script not found"; \
	fi

# Health checks
health: ## Check service health
	@echo "🏥 Checking service health..."
	@curl -f http://localhost:8080/health || echo "❌ Job API not healthy"
	@curl -f http://localhost:8081/health || echo "❌ Worker not healthy"
	@curl -f http://localhost:8082/health || echo "❌ Scheduler not healthy"
	@curl -f http://localhost:8083/health || echo "❌ Notification not healthy" 