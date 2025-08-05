-- Smart Job Queue System - Schedules Table Migration
-- This script creates the schedules table for cron-based job scheduling

-- Create schedules table
CREATE TABLE IF NOT EXISTS schedules (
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
    max_executions INTEGER, -- NULL means unlimited
    execution_count INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT true,
    
    -- Retry configuration for scheduled jobs
    retry_count INTEGER NOT NULL DEFAULT 0,
    max_retries INTEGER NOT NULL DEFAULT 3,
    retry_delay INTERVAL NOT NULL DEFAULT '5 seconds',
    
    -- Dependencies and relationships
    depends_on_schedules JSONB NOT NULL DEFAULT '[]', -- Array of schedule IDs this schedule depends on
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    created_by VARCHAR(255),
    updated_by VARCHAR(255),
    
    -- Soft delete
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    -- Constraints
    CONSTRAINT schedules_cron_expression_check CHECK (
        cron_expression ~ '^(\*|[0-9,\-\*/]+)\s+(\*|[0-9,\-\*/]+)\s+(\*|[0-9,\-\*/]+)\s+(\*|[0-9,\-\*/]+)\s+(\*|[0-9,\-\*/]+)$'
    ),
    CONSTRAINT schedules_execution_count_check CHECK (execution_count >= 0),
    CONSTRAINT schedules_max_executions_check CHECK (max_executions IS NULL OR max_executions > 0),
    CONSTRAINT schedules_retry_count_check CHECK (retry_count >= 0),
    CONSTRAINT schedules_max_retries_check CHECK (max_retries >= 0)
);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_schedules_active ON schedules(is_active);
CREATE INDEX IF NOT EXISTS idx_schedules_next_run_at ON schedules(next_run_at);
CREATE INDEX IF NOT EXISTS idx_schedules_cron_expression ON schedules(cron_expression);
CREATE INDEX IF NOT EXISTS idx_schedules_job_type ON schedules(job_type);
CREATE INDEX IF NOT EXISTS idx_schedules_queue_name ON schedules(queue_name);
CREATE INDEX IF NOT EXISTS idx_schedules_created_at ON schedules(created_at);
CREATE INDEX IF NOT EXISTS idx_schedules_tags ON schedules USING GIN(tags);
CREATE INDEX IF NOT EXISTS idx_schedules_job_payload ON schedules USING GIN(job_payload);
CREATE INDEX IF NOT EXISTS idx_schedules_job_metadata ON schedules USING GIN(job_metadata);

-- Composite indexes for common query patterns
CREATE INDEX IF NOT EXISTS idx_schedules_active_next_run ON schedules(is_active, next_run_at);
CREATE INDEX IF NOT EXISTS idx_schedules_type_active ON schedules(job_type, is_active);
CREATE INDEX IF NOT EXISTS idx_schedules_queue_active ON schedules(queue_name, is_active);

-- Partial index for active schedules that are due to run
CREATE INDEX IF NOT EXISTS idx_schedules_due ON schedules(next_run_at, id) 
WHERE is_active = true AND deleted_at IS NULL;

-- Create trigger for updated_at
DROP TRIGGER IF EXISTS update_schedules_updated_at ON schedules;
CREATE TRIGGER update_schedules_updated_at
    BEFORE UPDATE ON schedules
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Create function to generate schedule_id
CREATE OR REPLACE FUNCTION generate_schedule_id(schedule_name VARCHAR(255))
RETURNS VARCHAR(255) AS $$
DECLARE
    timestamp_part VARCHAR(20);
    random_part VARCHAR(10);
    schedule_id VARCHAR(255);
BEGIN
    timestamp_part := to_char(NOW(), 'YYYYMMDD_HH24MISS');
    random_part := substr(md5(random()::text), 1, 8);
    schedule_id := 'schedule_' || timestamp_part || '_' || random_part;
    RETURN schedule_id;
END;
$$ LANGUAGE plpgsql;

-- Create function to calculate next run time from cron expression
CREATE OR REPLACE FUNCTION calculate_next_run_time(cron_expr VARCHAR(100), tz VARCHAR(50))
RETURNS TIMESTAMP WITH TIME ZONE AS $$
DECLARE
    parts TEXT[];
    minute_part TEXT;
    hour_part TEXT;
    day_part TEXT;
    month_part TEXT;
    weekday_part TEXT;
    next_run TIMESTAMP WITH TIME ZONE;
    current_time TIMESTAMP WITH TIME ZONE;
BEGIN
    -- Split cron expression into parts
    parts := string_to_array(cron_expr, ' ');
    
    IF array_length(parts, 1) != 5 THEN
        RAISE EXCEPTION 'Invalid cron expression: %', cron_expr;
    END IF;
    
    minute_part := parts[1];
    hour_part := parts[2];
    day_part := parts[3];
    month_part := parts[4];
    weekday_part := parts[5];
    
            -- Get current time in specified timezone
        current_time := NOW();
    
    -- For now, return a simple calculation
    -- In a real implementation, you would use a proper cron parser
    -- This is a simplified version for demonstration
    next_run := current_time + INTERVAL '1 minute';
    
    RETURN next_run AT TIME ZONE tz;
END;
$$ LANGUAGE plpgsql;

-- Create function to get due schedules
CREATE OR REPLACE FUNCTION get_due_schedules()
RETURNS TABLE (
    id UUID,
    schedule_id VARCHAR(255),
    name VARCHAR(255),
    cron_expression VARCHAR(100),
    timezone VARCHAR(50),
    job_type job_type,
    job_priority job_priority,
    job_payload JSONB,
    job_metadata JSONB,
    job_config JSONB,
    queue_name VARCHAR(100),
    processing_group VARCHAR(100),
    tags TEXT[],
    max_retries INTEGER,
    retry_delay INTERVAL
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        s.id,
        s.schedule_id,
        s.name,
        s.cron_expression,
        s.timezone,
        s.job_type,
        s.job_priority,
        s.job_payload,
        s.job_metadata,
        s.job_config,
        s.queue_name,
        s.processing_group,
        s.tags,
        s.max_retries,
        s.retry_delay
    FROM schedules s
    WHERE s.is_active = true
        AND s.deleted_at IS NULL
        AND (s.next_run_at IS NULL OR s.next_run_at <= NOW())
        AND (s.max_executions IS NULL OR s.execution_count < s.max_executions);
END;
$$ LANGUAGE plpgsql;

-- Create function to update schedule execution
CREATE OR REPLACE FUNCTION update_schedule_execution(schedule_uuid UUID)
RETURNS VOID AS $$
BEGIN
    UPDATE schedules
    SET 
        last_run_at = NOW(),
        execution_count = execution_count + 1,
        next_run_at = calculate_next_run_time(cron_expression, timezone)
    WHERE id = schedule_uuid;
END;
$$ LANGUAGE plpgsql;

-- Grant permissions
GRANT ALL PRIVILEGES ON TABLE schedules TO jobqueue_user; 