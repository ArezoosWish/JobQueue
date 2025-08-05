#!/bin/bash

# Load Environment Variables for Smart Job Queue System
# This script loads environment variables for all services

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

print_header() {
    echo -e "${BLUE}================================${NC}"
    echo -e "${BLUE}$1${NC}"
    echo -e "${BLUE}================================${NC}"
}

# Function to load environment file
load_env_file() {
    local env_file=$1
    local service_name=$2
    
    if [[ -f "$env_file" ]]; then
        print_status "Loading environment for $service_name from $env_file"
        
        # Export all variables from the file
        set -a
        source "$env_file"
        set +a
        
        print_status "Environment loaded for $service_name"
    else
        print_warning "Environment file $env_file not found for $service_name"
    fi
}

# Function to validate required environment variables
validate_env() {
    local service_name=$1
    local required_vars=("$@")
    
    print_status "Validating environment for $service_name"
    
    for var in "${required_vars[@]:1}"; do
        if [[ -z "${!var}" ]]; then
            print_warning "Required environment variable $var is not set for $service_name"
        else
            print_status "✓ $var is set"
        fi
    done
}

# Main execution
main() {
    print_header "Smart Job Queue System - Environment Loader"
    
    # Get environment from command line or default to development
    ENV=${1:-development}
    print_status "Loading environment: $ENV"
    
    # Load base environment
    BASE_ENV_FILE="config/$ENV.env"
    if [[ -f "$BASE_ENV_FILE" ]]; then
        print_status "Loading base environment from $BASE_ENV_FILE"
        set -a
        source "$BASE_ENV_FILE"
        set +a
    else
        print_error "Base environment file $BASE_ENV_FILE not found"
        exit 1
    fi
    
    # Load service-specific environments
    SERVICES=("job-api" "job-worker" "job-scheduler" "notification" "web")
    
    for service in "${SERVICES[@]}"; do
        SERVICE_ENV_FILE="config/services/$service.env"
        load_env_file "$SERVICE_ENV_FILE" "$service"
    done
    
    # Validate critical environment variables
    print_header "Validating Environment Variables"
    
    # Common required variables
    COMMON_VARS=("ENVIRONMENT" "LOG_LEVEL" "DB_HOST" "DB_PORT" "DB_NAME" "REDIS_HOST" "REDIS_PORT" "NATS_URL")
    validate_env "common" "${COMMON_VARS[@]}"
    
    # Service-specific validation
    print_status "Validating service-specific variables..."
    
    # Job API validation
    if [[ -n "$SERVICE_NAME" && "$SERVICE_NAME" == "job-api" ]]; then
        API_VARS=("API_PORT" "API_RATE_LIMIT_REQUESTS" "API_JWT_SECRET")
        validate_env "job-api" "${API_VARS[@]}"
    fi
    
    # Job Worker validation
    if [[ -n "$SERVICE_NAME" && "$SERVICE_NAME" == "job-worker" ]]; then
        WORKER_VARS=("WORKER_POOL_SIZE" "WORKER_MAX_RETRIES" "JOB_QUEUE_NAME")
        validate_env "job-worker" "${WORKER_VARS[@]}"
    fi
    
    # Job Scheduler validation
    if [[ -n "$SERVICE_NAME" && "$SERVICE_NAME" == "job-scheduler" ]]; then
        SCHEDULER_VARS=("SCHEDULER_INTERVAL" "CRON_TIMEZONE" "PRIORITY_LEVELS")
        validate_env "job-scheduler" "${SCHEDULER_VARS[@]}"
    fi
    
    # Notification validation
    if [[ -n "$SERVICE_NAME" && "$SERVICE_NAME" == "notification" ]]; then
        NOTIFICATION_VARS=("NOTIFICATION_QUEUE_NAME" "EMAIL_ENABLED" "SLACK_ENABLED")
        validate_env "notification" "${NOTIFICATION_VARS[@]}"
    fi
    
    # Web validation
    if [[ -n "$SERVICE_NAME" && "$SERVICE_NAME" == "web" ]]; then
        WEB_VARS=("WEB_PORT" "API_BASE_URL" "AUTH_JWT_SECRET")
        validate_env "web" "${WEB_VARS[@]}"
    fi
    
    print_header "Environment Loading Complete"
    print_status "Environment: $ENVIRONMENT"
    print_status "Log Level: $LOG_LEVEL"
    print_status "Database: $DB_HOST:$DB_PORT/$DB_NAME"
    print_status "Redis: $REDIS_HOST:$REDIS_PORT"
    print_status "NATS: $NATS_URL"
    
    if [[ -n "$SERVICE_NAME" ]]; then
        print_status "Service: $SERVICE_NAME"
        print_status "Service Port: $SERVICE_PORT"
    fi
}

# Function to show usage
show_usage() {
    echo "Usage: $0 [environment]"
    echo ""
    echo "Environments:"
    echo "  development  - Development environment (default)"
    echo "  staging      - Staging environment"
    echo "  production   - Production environment"
    echo "  test         - Test environment"
    echo ""
    echo "Examples:"
    echo "  $0                    # Load development environment"
    echo "  $0 production         # Load production environment"
    echo "  $0 staging           # Load staging environment"
}

# Check if help is requested
if [[ "$1" == "-h" || "$1" == "--help" ]]; then
    show_usage
    exit 0
fi

# Run main function
main "$@" 