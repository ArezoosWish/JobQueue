-- Smart Job Queue System - Workers Table Migration
-- This script creates the workers table for tracking worker instances and their status

-- Create workers table
CREATE TABLE IF NOT EXISTS workers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    worker_id VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    hostname VARCHAR(255) NOT NULL,
    ip_address INET,
    
    -- Worker status and health
    status VARCHAR(50) NOT NULL DEFAULT 'starting', -- starting, running, stopping, stopped, error
    is_active BOOLEAN NOT NULL DEFAULT true,
    last_heartbeat TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    heartbeat_interval INTERVAL NOT NULL DEFAULT '30 seconds',
    
    -- Worker capabilities and configuration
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
    
    -- Worker configuration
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
    stopped_at TIMESTAMP WITH TIME ZONE,
    
    -- Constraints
    CONSTRAINT workers_status_check CHECK (
        status IN ('starting', 'running', 'stopping', 'stopped', 'error')
    ),
    CONSTRAINT workers_current_job_count_check CHECK (current_job_count >= 0),
    CONSTRAINT workers_max_concurrent_jobs_check CHECK (max_concurrent_jobs > 0),
    CONSTRAINT workers_total_jobs_processed_check CHECK (total_jobs_processed >= 0),
    CONSTRAINT workers_total_jobs_failed_check CHECK (total_jobs_failed >= 0)
);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_workers_status ON workers(status);
CREATE INDEX IF NOT EXISTS idx_workers_is_active ON workers(is_active);
CREATE INDEX IF NOT EXISTS idx_workers_last_heartbeat ON workers(last_heartbeat);
CREATE INDEX IF NOT EXISTS idx_workers_hostname ON workers(hostname);
CREATE INDEX IF NOT EXISTS idx_workers_worker_id ON workers(worker_id);
CREATE INDEX IF NOT EXISTS idx_workers_created_at ON workers(created_at);
CREATE INDEX IF NOT EXISTS idx_workers_supported_job_types ON workers USING GIN(supported_job_types);
CREATE INDEX IF NOT EXISTS idx_workers_supported_queues ON workers USING GIN(supported_queues);
CREATE INDEX IF NOT EXISTS idx_workers_config ON workers USING GIN(config);
CREATE INDEX IF NOT EXISTS idx_workers_metadata ON workers USING GIN(metadata);

-- Composite indexes for common query patterns
CREATE INDEX IF NOT EXISTS idx_workers_active_status ON workers(is_active, status);
CREATE INDEX IF NOT EXISTS idx_workers_heartbeat_status ON workers(last_heartbeat, status);
CREATE INDEX IF NOT EXISTS idx_workers_job_count_status ON workers(current_job_count, status);

-- Partial index for active workers
CREATE INDEX IF NOT EXISTS idx_workers_active ON workers(last_heartbeat, id) 
WHERE is_active = true AND status = 'running';

-- Partial index for stale workers (no heartbeat for more than 2 minutes)
CREATE INDEX IF NOT EXISTS idx_workers_stale ON workers(last_heartbeat, id) 
WHERE is_active = true AND last_heartbeat < NOW() - INTERVAL '2 minutes';

-- Create trigger for updated_at
DROP TRIGGER IF EXISTS update_workers_updated_at ON workers;
CREATE TRIGGER update_workers_updated_at
    BEFORE UPDATE ON workers
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Create function to generate worker_id
CREATE OR REPLACE FUNCTION generate_worker_id(worker_name VARCHAR(255), hostname VARCHAR(255))
RETURNS VARCHAR(255) AS $$
DECLARE
    timestamp_part VARCHAR(20);
    random_part VARCHAR(10);
    worker_id VARCHAR(255);
BEGIN
    timestamp_part := to_char(NOW(), 'YYYYMMDD_HH24MISS');
    random_part := substr(md5(random()::text), 1, 8);
    worker_id := 'worker_' || worker_name || '_' || hostname || '_' || timestamp_part || '_' || random_part;
    RETURN worker_id;
END;
$$ LANGUAGE plpgsql;

-- Create function to register worker
CREATE OR REPLACE FUNCTION register_worker(
    worker_name VARCHAR(255),
    worker_hostname VARCHAR(255),
    worker_ip INET,
    supported_types job_type[],
    supported_queues TEXT[],
    max_jobs INTEGER,
    worker_config JSONB,
    worker_version VARCHAR(50)
)
RETURNS UUID AS $$
DECLARE
    worker_uuid UUID;
    generated_worker_id VARCHAR(255);
BEGIN
    generated_worker_id := generate_worker_id(worker_name, worker_hostname);
    
    INSERT INTO workers (
        worker_id,
        name,
        hostname,
        ip_address,
        status,
        is_active,
        supported_job_types,
        supported_queues,
        max_concurrent_jobs,
        config,
        version,
        started_at
    ) VALUES (
        generated_worker_id,
        worker_name,
        worker_hostname,
        worker_ip,
        'running',
        true,
        supported_types,
        supported_queues,
        max_jobs,
        worker_config,
        worker_version,
        NOW()
    ) RETURNING id INTO worker_uuid;
    
    RETURN worker_uuid;
END;
$$ LANGUAGE plpgsql;

-- Create function to update worker heartbeat
CREATE OR REPLACE FUNCTION update_worker_heartbeat(
    worker_uuid UUID,
    current_jobs INTEGER,
    cpu_usage DECIMAL(5,2),
    memory_usage INTEGER,
    disk_usage DECIMAL(5,2)
)
RETURNS VOID AS $$
BEGIN
    UPDATE workers
    SET 
        last_heartbeat = NOW(),
        current_job_count = current_jobs,
        cpu_usage_percent = cpu_usage,
        memory_usage_mb = memory_usage,
        disk_usage_percent = disk_usage,
        status = CASE 
            WHEN status = 'starting' THEN 'running'
            ELSE status
        END
    WHERE id = worker_uuid;
END;
$$ LANGUAGE plpgsql;

-- Create function to get available workers
CREATE OR REPLACE FUNCTION get_available_workers(
    job_type_param job_type,
    queue_name_param VARCHAR(100)
)
RETURNS TABLE (
    id UUID,
    worker_id VARCHAR(255),
    name VARCHAR(255),
    hostname VARCHAR(255),
    current_job_count INTEGER,
    max_concurrent_jobs INTEGER,
    last_heartbeat TIMESTAMP WITH TIME ZONE,
    cpu_usage_percent DECIMAL(5,2),
    memory_usage_mb INTEGER
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        w.id,
        w.worker_id,
        w.name,
        w.hostname,
        w.current_job_count,
        w.max_concurrent_jobs,
        w.last_heartbeat,
        w.cpu_usage_percent,
        w.memory_usage_mb
    FROM workers w
    WHERE w.is_active = true
        AND w.status = 'running'
        AND w.last_heartbeat > NOW() - INTERVAL '2 minutes'
        AND w.current_job_count < w.max_concurrent_jobs
        AND (job_type_param = ANY(w.supported_job_types) OR array_length(w.supported_job_types, 1) IS NULL)
        AND (queue_name_param = ANY(w.supported_queues) OR array_length(w.supported_queues, 1) IS NULL)
    ORDER BY 
        w.current_job_count ASC,
        w.last_heartbeat DESC;
END;
$$ LANGUAGE plpgsql;

-- Create function to mark worker as stopped
CREATE OR REPLACE FUNCTION stop_worker(worker_uuid UUID)
RETURNS VOID AS $$
BEGIN
    UPDATE workers
    SET 
        status = 'stopped',
        is_active = false,
        stopped_at = NOW()
    WHERE id = worker_uuid;
END;
$$ LANGUAGE plpgsql;

-- Create function to increment job counters
CREATE OR REPLACE FUNCTION increment_worker_job_counters(
    worker_uuid UUID,
    job_success BOOLEAN,
    job_duration INTERVAL
)
RETURNS VOID AS $$
BEGIN
    UPDATE workers
    SET 
        total_jobs_processed = total_jobs_processed + 1,
        total_jobs_failed = total_jobs_failed + CASE WHEN job_success THEN 0 ELSE 1 END,
        last_job_processed_at = NOW(),
        average_job_duration = CASE 
            WHEN average_job_duration IS NULL THEN job_duration
            ELSE (average_job_duration + job_duration) / 2
        END
    WHERE id = worker_uuid;
END;
$$ LANGUAGE plpgsql;

-- Create function to clean up stale workers
CREATE OR REPLACE FUNCTION cleanup_stale_workers()
RETURNS INTEGER AS $$
DECLARE
    cleaned_count INTEGER;
BEGIN
    UPDATE workers
    SET 
        status = 'error',
        is_active = false,
        stopped_at = NOW()
    WHERE is_active = true 
        AND last_heartbeat < NOW() - INTERVAL '5 minutes';
    
    GET DIAGNOSTICS cleaned_count = ROW_COUNT;
    RETURN cleaned_count;
END;
$$ LANGUAGE plpgsql;

-- Grant permissions
GRANT ALL PRIVILEGES ON TABLE workers TO jobqueue_user; 