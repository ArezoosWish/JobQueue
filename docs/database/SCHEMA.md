# Database Schema Documentation

This document provides a comprehensive overview of the Smart Job Queue System database schema.

## Overview

The Smart Job Queue System uses PostgreSQL 15 as its primary database with the following key features:

- **ACID Compliance**: Full transaction support
- **JSON Support**: Native JSONB for flexible data storage
- **Custom Types**: PostgreSQL enums for type safety
- **Advanced Indexing**: GIN indexes for JSON and array fields
- **Stored Procedures**: PL/pgSQL functions for business logic
- **Triggers**: Automatic timestamp updates

## Database Architecture

### Core Tables

1. **jobs** - Main job queue table
2. **schedules** - Cron-based job scheduling
3. **notifications** - Job notification management
4. **workers** - Worker instance tracking
5. **workflows** - Complex job workflows
6. **workflow_steps** - Individual workflow steps

### Relationships

```
jobs (1) ←→ (1) notifications
jobs (1) ←→ (1) jobs (parent_job_id)
workflows (1) ←→ (n) workflow_steps
workflow_steps (1) ←→ (1) jobs
```

## Table Details

### 1. Jobs Table

The main table for storing job information and tracking job execution.

#### Schema

```sql
CREATE TABLE jobs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    job_id VARCHAR(255) UNIQUE NOT NULL,
    type job_type NOT NULL,
    priority job_priority NOT NULL DEFAULT 'normal',
    status job_status NOT NULL DEFAULT 'pending',
    
    -- Job data and configuration
    payload JSONB NOT NULL DEFAULT '{}',
    metadata JSONB NOT NULL DEFAULT '{}',
    config JSONB NOT NULL DEFAULT '{}',
    
    -- Scheduling and timing
    scheduled_at TIMESTAMP WITH TIME ZONE,
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    timeout_at TIMESTAMP WITH TIME ZONE,
    
    -- Retry configuration
    retry_count INTEGER NOT NULL DEFAULT 0,
    max_retries INTEGER NOT NULL DEFAULT 3,
    retry_delay INTERVAL NOT NULL DEFAULT '5 seconds',
    retry_backoff_multiplier DECIMAL(3,2) NOT NULL DEFAULT 2.0,
    
    -- Dependencies and relationships
    parent_job_id UUID REFERENCES jobs(id) ON DELETE CASCADE,
    depends_on JSONB NOT NULL DEFAULT '[]',
    dependent_jobs JSONB NOT NULL DEFAULT '[]',
    
    -- Worker and processing information
    worker_id VARCHAR(255),
    queue_name VARCHAR(100) NOT NULL DEFAULT 'default',
    processing_group VARCHAR(100),
    
    -- Results and error handling
    result JSONB,
    error_message TEXT,
    error_details JSONB,
    
    -- Progress tracking
    progress_percentage INTEGER CHECK (progress_percentage >= 0 AND progress_percentage <= 100),
    progress_message TEXT,
    
    -- Tags and categorization
    tags TEXT[] NOT NULL DEFAULT '{}',
    category VARCHAR(100),
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    created_by VARCHAR(255),
    updated_by VARCHAR(255),
    
    -- Soft delete
    deleted_at TIMESTAMP WITH TIME ZONE
);
```

#### Key Features

- **UUID Primary Key**: Globally unique identifiers
- **Job ID**: Human-readable unique identifier
- **JSONB Fields**: Flexible storage for job data
- **Dependencies**: Support for job dependencies
- **Progress Tracking**: Real-time progress updates
- **Soft Delete**: Data retention with logical deletion

#### Indexes

```sql
-- Performance indexes
CREATE INDEX idx_jobs_status ON jobs(status);
CREATE INDEX idx_jobs_priority ON jobs(priority);
CREATE INDEX idx_jobs_type ON jobs(type);
CREATE INDEX idx_jobs_queue_name ON jobs(queue_name);
CREATE INDEX idx_jobs_scheduled_at ON jobs(scheduled_at);

-- GIN indexes for JSON and arrays
CREATE INDEX idx_jobs_payload ON jobs USING GIN(payload);
CREATE INDEX idx_jobs_metadata ON jobs USING GIN(metadata);
CREATE INDEX idx_jobs_tags ON jobs USING GIN(tags);

-- Composite indexes
CREATE INDEX idx_jobs_status_priority ON jobs(status, priority);
CREATE INDEX idx_jobs_queue_status ON jobs(queue_name, status);

-- Partial indexes
CREATE INDEX idx_jobs_active ON jobs(status, priority, scheduled_at) 
WHERE status IN ('pending', 'scheduled', 'retrying');
```

### 2. Schedules Table

Manages cron-based job scheduling and recurring jobs.

#### Schema

```sql
CREATE TABLE schedules (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    schedule_id VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    
    -- Cron expression and timing
    cron_expression VARCHAR(100) NOT NULL,
    timezone VARCHAR(50) NOT NULL DEFAULT 'UTC',
    next_run_at TIMESTAMP WITH TIME ZONE,
    last_run_at TIMESTAMP WITH TIME ZONE,
    
    -- Job template configuration
    job_type job_type NOT NULL,
    job_priority job_priority NOT NULL DEFAULT 'normal',
    job_payload JSONB NOT NULL DEFAULT '{}',
    job_metadata JSONB NOT NULL DEFAULT '{}',
    job_config JSONB NOT NULL DEFAULT '{}',
    
    -- Schedule configuration
    queue_name VARCHAR(100) NOT NULL DEFAULT 'default',
    processing_group VARCHAR(100),
    tags TEXT[] NOT NULL DEFAULT '{}',
    
    -- Execution limits and settings
    max_executions INTEGER,
    execution_count INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT true,
    
    -- Retry configuration
    retry_count INTEGER NOT NULL DEFAULT 0,
    max_retries INTEGER NOT NULL DEFAULT 3,
    retry_delay INTERVAL NOT NULL DEFAULT '5 seconds',
    
    -- Dependencies
    depends_on_schedules JSONB NOT NULL DEFAULT '[]',
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    created_by VARCHAR(255),
    updated_by VARCHAR(255),
    
    -- Soft delete
    deleted_at TIMESTAMP WITH TIME ZONE
);
```

#### Key Features

- **Cron Expressions**: Standard cron syntax support
- **Timezone Support**: Multi-timezone scheduling
- **Job Templates**: Reusable job configurations
- **Execution Limits**: Control over schedule execution count
- **Schedule Dependencies**: Complex scheduling dependencies

### 3. Notifications Table

Manages job notifications across multiple channels.

#### Schema

```sql
CREATE TABLE notifications (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    notification_id VARCHAR(255) UNIQUE NOT NULL,
    job_id UUID REFERENCES jobs(id) ON DELETE CASCADE,
    
    -- Notification details
    type notification_type NOT NULL,
    status notification_status NOT NULL DEFAULT 'pending',
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    
    -- Recipient information
    recipient_email VARCHAR(255),
    recipient_phone VARCHAR(50),
    webhook_url TEXT,
    slack_channel VARCHAR(100),
    slack_webhook_url TEXT,
    
    -- Notification content
    content JSONB NOT NULL DEFAULT '{}',
    template_data JSONB NOT NULL DEFAULT '{}',
    
    -- Delivery configuration
    priority job_priority NOT NULL DEFAULT 'normal',
    scheduled_at TIMESTAMP WITH TIME ZONE,
    sent_at TIMESTAMP WITH TIME ZONE,
    delivered_at TIMESTAMP WITH TIME ZONE,
    
    -- Retry configuration
    retry_count INTEGER NOT NULL DEFAULT 0,
    max_retries INTEGER NOT NULL DEFAULT 3,
    retry_delay INTERVAL NOT NULL DEFAULT '5 seconds',
    next_retry_at TIMESTAMP WITH TIME ZONE,
    
    -- Error handling
    error_message TEXT,
    error_details JSONB,
    
    -- Metadata
    metadata JSONB NOT NULL DEFAULT '{}',
    tags TEXT[] NOT NULL DEFAULT '{}',
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    created_by VARCHAR(255),
    updated_by VARCHAR(255),
    
    -- Soft delete
    deleted_at TIMESTAMP WITH TIME ZONE
);
```

#### Key Features

- **Multi-channel Support**: Email, Slack, Webhook, SMS, Push
- **Template System**: Dynamic notification content
- **Retry Logic**: Automatic retry for failed notifications
- **Delivery Tracking**: Comprehensive delivery status tracking

### 4. Workers Table

Tracks worker instances and their capabilities.

#### Schema

```sql
CREATE TABLE workers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    worker_id VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    hostname VARCHAR(255) NOT NULL,
    ip_address INET,
    
    -- Worker status and health
    status VARCHAR(50) NOT NULL DEFAULT 'starting',
    is_active BOOLEAN NOT NULL DEFAULT true,
    last_heartbeat TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    heartbeat_interval INTERVAL NOT NULL DEFAULT '30 seconds',
    
    -- Worker capabilities
    supported_job_types job_type[] NOT NULL DEFAULT '{}',
    supported_queues TEXT[] NOT NULL DEFAULT '{}',
    max_concurrent_jobs INTEGER NOT NULL DEFAULT 10,
    current_job_count INTEGER NOT NULL DEFAULT 0,
    
    -- Performance metrics
    total_jobs_processed INTEGER NOT NULL DEFAULT 0,
    total_jobs_failed INTEGER NOT NULL DEFAULT 0,
    average_job_duration INTERVAL,
    last_job_processed_at TIMESTAMP WITH TIME ZONE,
    
    -- Resource usage
    cpu_usage_percent DECIMAL(5,2),
    memory_usage_mb INTEGER,
    disk_usage_percent DECIMAL(5,2),
    
    -- Configuration
    config JSONB NOT NULL DEFAULT '{}',
    metadata JSONB NOT NULL DEFAULT '{}',
    
    -- Process information
    process_id INTEGER,
    version VARCHAR(50),
    build_info JSONB NOT NULL DEFAULT '{}',
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    started_at TIMESTAMP WITH TIME ZONE,
    stopped_at TIMESTAMP WITH TIME ZONE
);
```

#### Key Features

- **Health Monitoring**: Heartbeat-based health checks
- **Capability Tracking**: Supported job types and queues
- **Performance Metrics**: Job processing statistics
- **Resource Monitoring**: CPU, memory, disk usage
- **Auto-cleanup**: Automatic cleanup of stale workers

### 5. Workflows Table

Manages complex job workflows with dependencies.

#### Schema

```sql
CREATE TABLE workflows (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    workflow_id VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    version VARCHAR(50) NOT NULL DEFAULT '1.0.0',
    
    -- Workflow definition
    definition JSONB NOT NULL,
    steps JSONB NOT NULL DEFAULT '[]',
    dependencies JSONB NOT NULL DEFAULT '{}',
    
    -- Workflow status and execution
    status VARCHAR(50) NOT NULL DEFAULT 'draft',
    current_step INTEGER NOT NULL DEFAULT 0,
    total_steps INTEGER NOT NULL DEFAULT 0,
    
    -- Execution tracking
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    timeout_at TIMESTAMP WITH TIME ZONE,
    
    -- Configuration
    max_retries INTEGER NOT NULL DEFAULT 3,
    retry_delay INTERVAL NOT NULL DEFAULT '5 seconds',
    timeout_duration INTERVAL NOT NULL DEFAULT '1 hour',
    
    -- Input and output
    input_data JSONB NOT NULL DEFAULT '{}',
    output_data JSONB NOT NULL DEFAULT '{}',
    variables JSONB NOT NULL DEFAULT '{}',
    
    -- Error handling
    error_message TEXT,
    error_details JSONB,
    failed_step INTEGER,
    
    -- Metadata
    tags TEXT[] NOT NULL DEFAULT '{}',
    category VARCHAR(100),
    priority job_priority NOT NULL DEFAULT 'normal',
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    created_by VARCHAR(255),
    updated_by VARCHAR(255),
    
    -- Soft delete
    deleted_at TIMESTAMP WITH TIME ZONE
);
```

### 6. Workflow Steps Table

Individual steps within a workflow.

#### Schema

```sql
CREATE TABLE workflow_steps (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    workflow_id UUID NOT NULL REFERENCES workflows(id) ON DELETE CASCADE,
    step_number INTEGER NOT NULL,
    step_name VARCHAR(255) NOT NULL,
    step_type VARCHAR(100) NOT NULL,
    
    -- Step configuration
    config JSONB NOT NULL DEFAULT '{}',
    job_type job_type,
    job_payload JSONB,
    job_metadata JSONB,
    
    -- Step execution
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    job_id UUID REFERENCES jobs(id) ON DELETE SET NULL,
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    
    -- Step results
    result JSONB,
    error_message TEXT,
    error_details JSONB,
    
    -- Dependencies
    depends_on_steps INTEGER[],
    required_for_steps INTEGER[],
    
    -- Retry configuration
    retry_count INTEGER NOT NULL DEFAULT 0,
    max_retries INTEGER NOT NULL DEFAULT 3,
    retry_delay INTERVAL NOT NULL DEFAULT '5 seconds',
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    UNIQUE(workflow_id, step_number)
);
```

## Custom Types

### Enums

```sql
-- Job status enum
CREATE TYPE job_status AS ENUM (
    'pending', 'running', 'completed', 'failed', 
    'cancelled', 'retrying', 'scheduled', 'paused'
);

-- Job priority enum
CREATE TYPE job_priority AS ENUM (
    'critical', 'high', 'normal', 'low'
);

-- Job type enum
CREATE TYPE job_type AS ENUM (
    'image_resize', 'email_batch', 'data_export', 
    'ml_inference', 'webhook_call', 'file_cleanup', 'custom'
);

-- Notification type enum
CREATE TYPE notification_type AS ENUM (
    'email', 'slack', 'webhook', 'sms', 'push'
);

-- Notification status enum
CREATE TYPE notification_status AS ENUM (
    'pending', 'sent', 'failed', 'retrying'
);
```

## Stored Procedures

### Core Functions

#### Job Management

```sql
-- Generate unique job ID
CREATE FUNCTION generate_job_id(job_type job_type) RETURNS VARCHAR(255);

-- Check job dependencies
CREATE FUNCTION check_job_dependencies(job_uuid UUID) RETURNS BOOLEAN;

-- Get next job to process
CREATE FUNCTION get_next_job(queue_name VARCHAR(100), worker_id VARCHAR(255)) 
RETURNS TABLE (...);
```

#### Schedule Management

```sql
-- Calculate next run time from cron expression
CREATE FUNCTION calculate_next_run_time(cron_expr VARCHAR(100), tz VARCHAR(50)) 
RETURNS TIMESTAMP WITH TIME ZONE;

-- Get due schedules
CREATE FUNCTION get_due_schedules() RETURNS TABLE (...);

-- Update schedule execution
CREATE FUNCTION update_schedule_execution(schedule_uuid UUID) RETURNS VOID;
```

#### Notification Management

```sql
-- Get pending notifications
CREATE FUNCTION get_pending_notifications() RETURNS TABLE (...);

-- Get retrying notifications
CREATE FUNCTION get_retrying_notifications() RETURNS TABLE (...);

-- Update notification status
CREATE FUNCTION update_notification_status(
    notification_uuid UUID,
    new_status notification_status,
    error_msg TEXT DEFAULT NULL
) RETURNS VOID;
```

#### Worker Management

```sql
-- Register worker
CREATE FUNCTION register_worker(...) RETURNS UUID;

-- Update worker heartbeat
CREATE FUNCTION update_worker_heartbeat(...) RETURNS VOID;

-- Get available workers
CREATE FUNCTION get_available_workers(
    job_type_param job_type,
    queue_name_param VARCHAR(100)
) RETURNS TABLE (...);

-- Clean up stale workers
CREATE FUNCTION cleanup_stale_workers() RETURNS INTEGER;
```

#### Workflow Management

```sql
-- Create workflow from definition
CREATE FUNCTION create_workflow_from_definition(...) RETURNS UUID;

-- Get next workflow step
CREATE FUNCTION get_next_workflow_step(workflow_uuid UUID) RETURNS TABLE (...);

-- Update workflow step status
CREATE FUNCTION update_workflow_step_status(...) RETURNS VOID;

-- Get workflow progress
CREATE FUNCTION get_workflow_progress(workflow_uuid UUID) RETURNS TABLE (...);
```

## Triggers

### Automatic Timestamp Updates

```sql
-- Update updated_at column automatically
CREATE FUNCTION update_updated_at_column() RETURNS TRIGGER;

-- Apply to all tables
CREATE TRIGGER update_jobs_updated_at ON jobs
    BEFORE UPDATE FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
```

## Indexing Strategy

### Performance Indexes

1. **Status-based queries**: `idx_jobs_status`, `idx_schedules_active`
2. **Priority-based queries**: `idx_jobs_priority`
3. **Time-based queries**: `idx_jobs_scheduled_at`, `idx_jobs_created_at`
4. **Queue-based queries**: `idx_jobs_queue_name`

### GIN Indexes

1. **JSON fields**: `idx_jobs_payload`, `idx_jobs_metadata`
2. **Array fields**: `idx_jobs_tags`, `idx_workers_supported_job_types`

### Composite Indexes

1. **Common query patterns**: `idx_jobs_status_priority`
2. **Multi-column filters**: `idx_jobs_queue_status`

### Partial Indexes

1. **Active jobs**: Only indexes pending/scheduled jobs
2. **Completed jobs**: Only indexes completed/failed jobs
3. **Stale workers**: Only indexes workers without recent heartbeats

## Data Retention

### Soft Delete

All tables support soft delete using `deleted_at` timestamp:

```sql
-- Soft delete a job
UPDATE jobs SET deleted_at = NOW() WHERE id = ?;

-- Query active jobs only
SELECT * FROM jobs WHERE deleted_at IS NULL;
```

### Archival Strategy

1. **Completed jobs**: Archive after 90 days
2. **Failed jobs**: Archive after 30 days
3. **Old notifications**: Archive after 60 days
4. **Worker logs**: Archive after 7 days

## Security

### Row Level Security (RLS)

```sql
-- Enable RLS on jobs table
ALTER TABLE jobs ENABLE ROW LEVEL SECURITY;

-- Create policy for job access
CREATE POLICY job_access_policy ON jobs
    FOR ALL
    USING (created_by = current_user);
```

### Data Encryption

1. **Sensitive fields**: Encrypt passwords and tokens
2. **Connection encryption**: SSL/TLS for database connections
3. **Backup encryption**: Encrypted database backups

## Monitoring

### Performance Metrics

1. **Query performance**: Monitor slow queries
2. **Index usage**: Track index effectiveness
3. **Table sizes**: Monitor table growth
4. **Connection pools**: Track connection usage

### Health Checks

1. **Database connectivity**: Regular connection tests
2. **Migration status**: Verify schema consistency
3. **Data integrity**: Check for orphaned records
4. **Performance alerts**: Monitor query performance

## Backup and Recovery

### Backup Strategy

1. **Full backups**: Daily full database backups
2. **Incremental backups**: Hourly incremental backups
3. **WAL archiving**: Continuous WAL archiving
4. **Point-in-time recovery**: Support for PITR

### Recovery Procedures

1. **Full restore**: Complete database restoration
2. **Partial restore**: Restore specific tables
3. **Point-in-time restore**: Restore to specific timestamp
4. **Schema-only restore**: Restore schema without data

## Migration Management

### Version Control

1. **Migration files**: Versioned SQL migration files
2. **Migration tracking**: Track applied migrations
3. **Rollback support**: Support for migration rollbacks
4. **Environment-specific**: Different migrations per environment

### Migration Tools

1. **Migration runner**: Automated migration execution
2. **Dry-run mode**: Test migrations without execution
3. **Verification**: Post-migration verification
4. **Rollback**: Automated rollback procedures 