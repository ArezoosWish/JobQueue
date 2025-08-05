#!/bin/bash

# Smart Job Queue System - Database Migration Runner
# This script runs database migrations in the correct order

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

# Function to show usage
show_usage() {
    echo "Usage: $0 [options]"
    echo ""
    echo "Options:"
    echo "  -h, --help              Show this help message"
    echo "  -e, --environment ENV   Environment (development, staging, production, test)"
    echo "  -d, --database DB       Database name (default: jobqueue)"
    echo "  -u, --user USER         Database user (default: jobqueue_user)"
    echo "  -p, --password PASS     Database password (default: jobqueue_password)"
    echo "  -H, --host HOST         Database host (default: localhost)"
    echo "  -P, --port PORT         Database port (default: 5432)"
    echo "  --dry-run               Show what would be executed without running"
    echo "  --force                 Force migration even if errors occur"
    echo ""
    echo "Examples:"
    echo "  $0 --environment development"
    echo "  $0 --environment production --host prod-db.example.com"
    echo "  $0 --dry-run --environment staging"
}

# Default values
ENVIRONMENT="development"
DB_NAME="jobqueue"
DB_USER="jobqueue_user"
DB_PASSWORD="jobqueue_password"
DB_HOST="localhost"
DB_PORT="5432"
DRY_RUN=false
FORCE=false

# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        -h|--help)
            show_usage
            exit 0
            ;;
        -e|--environment)
            ENVIRONMENT="$2"
            shift 2
            ;;
        -d|--database)
            DB_NAME="$2"
            shift 2
            ;;
        -u|--user)
            DB_USER="$2"
            shift 2
            ;;
        -p|--password)
            DB_PASSWORD="$2"
            shift 2
            ;;
        -H|--host)
            DB_HOST="$2"
            shift 2
            ;;
        -P|--port)
            DB_PORT="$2"
            shift 2
            ;;
        --dry-run)
            DRY_RUN=true
            shift
            ;;
        --force)
            FORCE=true
            shift
            ;;
        *)
            print_error "Unknown option: $1"
            show_usage
            exit 1
            ;;
    esac
done

# Migration files in order
MIGRATIONS=(
    "01_create_database.sql"
    "02_create_jobs_table.sql"
    "03_create_schedules_table.sql"
    "04_create_notifications_table.sql"
    "05_create_workers_table.sql"
    "06_create_workflows_table.sql"
)

# Function to check if PostgreSQL is available
check_postgres() {
    print_status "Checking PostgreSQL connection..."
    
    if ! command -v psql &> /dev/null; then
        print_error "psql command not found. Please install PostgreSQL client."
        exit 1
    fi
    
    # Test connection
    if ! PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "postgres" -c "SELECT 1;" &> /dev/null; then
        print_error "Cannot connect to PostgreSQL at $DB_HOST:$DB_PORT"
        print_error "Please check your database connection settings."
        exit 1
    fi
    
    print_status "PostgreSQL connection successful"
}

# Function to run a migration file
run_migration() {
    local migration_file="$1"
    local migration_path="deployments/docker-compose/init-scripts/$migration_file"
    
    if [[ ! -f "$migration_path" ]]; then
        print_error "Migration file not found: $migration_path"
        if [[ "$FORCE" == false ]]; then
            exit 1
        fi
        return 1
    fi
    
    print_status "Running migration: $migration_file"
    
    if [[ "$DRY_RUN" == true ]]; then
        print_warning "DRY RUN - Would execute: $migration_file"
        echo "Content preview:"
        head -20 "$migration_path"
        echo "..."
        return 0
    fi
    
    # Run the migration
    if PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -f "$migration_path"; then
        print_status "✓ Migration completed: $migration_file"
    else
        print_error "✗ Migration failed: $migration_file"
        if [[ "$FORCE" == false ]]; then
            exit 1
        fi
        return 1
    fi
}

# Function to create database if it doesn't exist
create_database() {
    print_status "Ensuring database exists: $DB_NAME"
    
    if [[ "$DRY_RUN" == true ]]; then
        print_warning "DRY RUN - Would create database: $DB_NAME"
        return 0
    fi
    
    # Check if database exists
    if PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "postgres" -tAc "SELECT 1 FROM pg_database WHERE datname = '$DB_NAME';" | grep -q 1; then
        print_status "Database already exists: $DB_NAME"
    else
        print_status "Creating database: $DB_NAME"
        PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "postgres" -c "CREATE DATABASE $DB_NAME;"
        print_status "✓ Database created: $DB_NAME"
    fi
}

# Function to verify migration results
verify_migration() {
    print_status "Verifying migration results..."
    
    if [[ "$DRY_RUN" == true ]]; then
        print_warning "DRY RUN - Skipping verification"
        return 0
    fi
    
    # Check if tables exist
    local tables=("jobs" "schedules" "notifications" "workers" "workflows" "workflow_steps")
    local missing_tables=()
    
    for table in "${tables[@]}"; do
        if ! PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -tAc "SELECT 1 FROM information_schema.tables WHERE table_name = '$table';" | grep -q 1; then
            missing_tables+=("$table")
        fi
    done
    
    if [[ ${#missing_tables[@]} -gt 0 ]]; then
        print_error "Missing tables: ${missing_tables[*]}"
        return 1
    fi
    
    print_status "✓ All tables created successfully"
    
    # Check if functions exist
    local functions=("update_updated_at_column" "generate_job_id" "check_job_dependencies" "get_next_job")
    local missing_functions=()
    
    for func in "${functions[@]}"; do
        if ! PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -tAc "SELECT 1 FROM pg_proc WHERE proname = '$func';" | grep -q 1; then
            missing_functions+=("$func")
        fi
    done
    
    if [[ ${#missing_functions[@]} -gt 0 ]]; then
        print_warning "Missing functions: ${missing_functions[*]}"
    else
        print_status "✓ All functions created successfully"
    fi
}

# Main execution
main() {
    print_header "Smart Job Queue System - Database Migration"
    
    print_status "Environment: $ENVIRONMENT"
    print_status "Database: $DB_NAME"
    print_status "Host: $DB_HOST:$DB_PORT"
    print_status "User: $DB_USER"
    
    if [[ "$DRY_RUN" == true ]]; then
        print_warning "DRY RUN MODE - No changes will be made"
    fi
    
    # Check PostgreSQL connection
    check_postgres
    
    # Create database if needed
    create_database
    
    # Run migrations
    print_header "Running Migrations"
    
    local failed_migrations=()
    
    for migration in "${MIGRATIONS[@]}"; do
        if ! run_migration "$migration"; then
            failed_migrations+=("$migration")
        fi
    done
    
    # Report results
    if [[ ${#failed_migrations[@]} -gt 0 ]]; then
        print_error "Failed migrations: ${failed_migrations[*]}"
        if [[ "$FORCE" == false ]]; then
            exit 1
        fi
    fi
    
    # Verify migration results
    verify_migration
    
    print_header "Migration Complete"
    print_status "Database schema has been successfully created"
    print_status "You can now start the Smart Job Queue System services"
}

# Run main function
main "$@" 