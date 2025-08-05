-- Smart Job Queue System - Jobs Table Migration
-- This script creates the main jobs table with all necessary columns and indexes

-- Create jobs table
CREATE TABLE IF NOT EXISTS jobs (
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
    depends_on JSONB NOT NULL DEFAULT '[]', -- Array of job IDs this job depends on
    dependent_jobs JSONB NOT NULL DEFAULT '[]', -- Array of job IDs that depend on this job
    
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
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    -- Constraints
    CONSTRAINT jobs_status_check CHECK (
        status IN ('pending', 'running', 'completed', 'failed', 'cancelled', 'retrying', 'scheduled', 'paused')
    ),
    CONSTRAINT jobs_priority_check CHECK (
        priority IN ('critical', 'high', 'normal', 'low')
    ),
    CONSTRAINT jobs_type_check CHECK (
        type IN ('image_resize', 'email_batch', 'data_export', 'ml_inference', 'webhook_call', 'file_cleanup', 'custom')
    ),
    CONSTRAINT jobs_retry_count_check CHECK (retry_count >= 0),
    CONSTRAINT jobs_max_retries_check CHECK (max_retries >= 0),
    CONSTRAINT jobs_retry_backoff_check CHECK (retry_backoff_multiplier > 0)
);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_jobs_status ON jobs(status);
CREATE INDEX IF NOT EXISTS idx_jobs_priority ON jobs(priority);
CREATE INDEX IF NOT EXISTS idx_jobs_type ON jobs(type);
CREATE INDEX IF NOT EXISTS idx_jobs_queue_name ON jobs(queue_name);
CREATE INDEX IF NOT EXISTS idx_jobs_scheduled_at ON jobs(scheduled_at);
CREATE INDEX IF NOT EXISTS idx_jobs_created_at ON jobs(created_at);
CREATE INDEX IF NOT EXISTS idx_jobs_worker_id ON jobs(worker_id);
CREATE INDEX IF NOT EXISTS idx_jobs_processing_group ON jobs(processing_group);
CREATE INDEX IF NOT EXISTS idx_jobs_parent_job_id ON jobs(parent_job_id);
CREATE INDEX IF NOT EXISTS idx_jobs_tags ON jobs USING GIN(tags);
CREATE INDEX IF NOT EXISTS idx_jobs_payload ON jobs USING GIN(payload);
CREATE INDEX IF NOT EXISTS idx_jobs_metadata ON jobs USING GIN(metadata);
CREATE INDEX IF NOT EXISTS idx_jobs_depends_on ON jobs USING GIN(depends_on);
CREATE INDEX IF NOT EXISTS idx_jobs_dependent_jobs ON jobs USING GIN(dependent_jobs);

-- Composite indexes for common query patterns
CREATE INDEX IF NOT EXISTS idx_jobs_status_priority ON jobs(status, priority);
CREATE INDEX IF NOT EXISTS idx_jobs_status_scheduled_at ON jobs(status, scheduled_at);
CREATE INDEX IF NOT EXISTS idx_jobs_queue_status ON jobs(queue_name, status);
CREATE INDEX IF NOT EXISTS idx_jobs_type_status ON jobs(type, status);
CREATE INDEX IF NOT EXISTS idx_jobs_worker_status ON jobs(worker_id, status);

-- Partial indexes for active jobs
CREATE INDEX IF NOT EXISTS idx_jobs_active ON jobs(status, priority, scheduled_at) 
WHERE status IN ('pending', 'scheduled', 'retrying');

-- Partial indexes for completed jobs
CREATE INDEX IF NOT EXISTS idx_jobs_completed ON jobs(completed_at, type) 
WHERE status IN ('completed', 'failed', 'cancelled');

-- Create updated_at trigger function
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create trigger for updated_at
DROP TRIGGER IF EXISTS update_jobs_updated_at ON jobs;
CREATE TRIGGER update_jobs_updated_at
    BEFORE UPDATE ON jobs
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Create function to generate job_id
CREATE OR REPLACE FUNCTION generate_job_id(job_type job_type)
RETURNS VARCHAR(255) AS $$
DECLARE
    timestamp_part VARCHAR(20);
    random_part VARCHAR(10);
    job_id VARCHAR(255);
BEGIN
    timestamp_part := to_char(NOW(), 'YYYYMMDD_HH24MISS');
    random_part := substr(md5(random()::text), 1, 8);
    job_id := job_type::text || '_' || timestamp_part || '_' || random_part;
    RETURN job_id;
END;
$$ LANGUAGE plpgsql;

-- Create function to check job dependencies
CREATE OR REPLACE FUNCTION check_job_dependencies(job_uuid UUID)
RETURNS BOOLEAN AS $$
DECLARE
    depends_on_array JSONB;
    dependency_id UUID;
    dependency_status job_status;
BEGIN
    -- Get the depends_on array for the job
    SELECT depends_on INTO depends_on_array
    FROM jobs
    WHERE id = job_uuid;
    
    -- If no dependencies, return true
    IF depends_on_array IS NULL OR jsonb_array_length(depends_on_array) = 0 THEN
        RETURN TRUE;
    END IF;
    
    -- Check each dependency
    FOR dependency_id IN SELECT jsonb_array_elements_text(depends_on_array)::UUID
    LOOP
        SELECT status INTO dependency_status
        FROM jobs
        WHERE id = dependency_id;
        
        -- If dependency doesn't exist or is not completed, return false
        IF dependency_status IS NULL OR dependency_status != 'completed' THEN
            RETURN FALSE;
        END IF;
    END LOOP;
    
    RETURN TRUE;
END;
$$ LANGUAGE plpgsql;

-- Create function to get next job to process
CREATE OR REPLACE FUNCTION get_next_job(queue_name VARCHAR(100), worker_id VARCHAR(255))
RETURNS TABLE (
    id UUID,
    job_id VARCHAR(255),
    type job_type,
    priority job_priority,
    payload JSONB,
    config JSONB,
    retry_count INTEGER,
    max_retries INTEGER,
    retry_delay INTERVAL
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        j.id,
        j.job_id,
        j.type,
        j.priority,
        j.payload,
        j.config,
        j.retry_count,
        j.max_retries,
        j.retry_delay
    FROM jobs j
    WHERE j.status = 'pending'
        AND j.queue_name = get_next_job.queue_name
        AND (j.scheduled_at IS NULL OR j.scheduled_at <= NOW())
        AND check_job_dependencies(j.id)
        AND j.deleted_at IS NULL
    ORDER BY 
        j.priority DESC,
        j.created_at ASC
    LIMIT 1;
END;
$$ LANGUAGE plpgsql;

-- Grant permissions
GRANT ALL PRIVILEGES ON TABLE jobs TO jobqueue_user;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO jobqueue_user; 