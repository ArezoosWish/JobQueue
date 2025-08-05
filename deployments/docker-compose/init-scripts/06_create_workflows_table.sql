-- Smart Job Queue System - Workflows Table Migration
-- This script creates the workflows table for managing complex job workflows and dependencies

-- Create workflows table
CREATE TABLE IF NOT EXISTS workflows (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    workflow_id VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    version VARCHAR(50) NOT NULL DEFAULT '1.0.0',
    
    -- Workflow definition
    definition JSONB NOT NULL, -- YAML workflow definition converted to JSON
    steps JSONB NOT NULL DEFAULT '[]', -- Array of workflow steps
    dependencies JSONB NOT NULL DEFAULT '{}', -- Step dependencies mapping
    
    -- Workflow status and execution
    status VARCHAR(50) NOT NULL DEFAULT 'draft', -- draft, active, running, completed, failed, cancelled
    current_step INTEGER NOT NULL DEFAULT 0,
    total_steps INTEGER NOT NULL DEFAULT 0,
    
    -- Execution tracking
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    timeout_at TIMESTAMP WITH TIME ZONE,
    
    -- Workflow configuration
    max_retries INTEGER NOT NULL DEFAULT 3,
    retry_delay INTERVAL NOT NULL DEFAULT '5 seconds',
    timeout_duration INTERVAL NOT NULL DEFAULT '1 hour',
    
    -- Input and output
    input_data JSONB NOT NULL DEFAULT '{}',
    output_data JSONB NOT NULL DEFAULT '{}',
    variables JSONB NOT NULL DEFAULT '{}', -- Workflow variables
    
    -- Error handling
    error_message TEXT,
    error_details JSONB,
    failed_step INTEGER,
    
    -- Metadata and categorization
    tags TEXT[] NOT NULL DEFAULT '{}',
    category VARCHAR(100),
    priority job_priority NOT NULL DEFAULT 'normal',
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    created_by VARCHAR(255),
    updated_by VARCHAR(255),
    
    -- Soft delete
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    -- Constraints
    CONSTRAINT workflows_status_check CHECK (
        status IN ('draft', 'active', 'running', 'completed', 'failed', 'cancelled', 'paused')
    ),
    CONSTRAINT workflows_current_step_check CHECK (current_step >= 0),
    CONSTRAINT workflows_total_steps_check CHECK (total_steps >= 0),
    CONSTRAINT workflows_max_retries_check CHECK (max_retries >= 0)
);

-- Create workflow steps table
CREATE TABLE IF NOT EXISTS workflow_steps (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    workflow_id UUID NOT NULL REFERENCES workflows(id) ON DELETE CASCADE,
    step_number INTEGER NOT NULL,
    step_name VARCHAR(255) NOT NULL,
    step_type VARCHAR(100) NOT NULL, -- job, condition, parallel, wait, etc.
    
    -- Step configuration
    config JSONB NOT NULL DEFAULT '{}',
    job_type job_type,
    job_payload JSONB,
    job_metadata JSONB,
    
    -- Step execution
    status VARCHAR(50) NOT NULL DEFAULT 'pending', -- pending, running, completed, failed, skipped
    job_id UUID REFERENCES jobs(id) ON DELETE SET NULL,
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    
    -- Step results
    result JSONB,
    error_message TEXT,
    error_details JSONB,
    
    -- Dependencies
    depends_on_steps INTEGER[], -- Array of step numbers this step depends on
    required_for_steps INTEGER[], -- Array of step numbers that depend on this step
    
    -- Retry configuration
    retry_count INTEGER NOT NULL DEFAULT 0,
    max_retries INTEGER NOT NULL DEFAULT 3,
    retry_delay INTERVAL NOT NULL DEFAULT '5 seconds',
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT workflow_steps_status_check CHECK (
        status IN ('pending', 'running', 'completed', 'failed', 'skipped')
    ),
    CONSTRAINT workflow_steps_step_number_check CHECK (step_number > 0),
    CONSTRAINT workflow_steps_retry_count_check CHECK (retry_count >= 0),
    CONSTRAINT workflow_steps_max_retries_check CHECK (max_retries >= 0),
    UNIQUE(workflow_id, step_number)
);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_workflows_status ON workflows(status);
CREATE INDEX IF NOT EXISTS idx_workflows_workflow_id ON workflows(workflow_id);
CREATE INDEX IF NOT EXISTS idx_workflows_created_at ON workflows(created_at);
CREATE INDEX IF NOT EXISTS idx_workflows_started_at ON workflows(started_at);
CREATE INDEX IF NOT EXISTS idx_workflows_completed_at ON workflows(completed_at);
CREATE INDEX IF NOT EXISTS idx_workflows_tags ON workflows USING GIN(tags);
CREATE INDEX IF NOT EXISTS idx_workflows_definition ON workflows USING GIN(definition);
CREATE INDEX IF NOT EXISTS idx_workflows_steps ON workflows USING GIN(steps);
CREATE INDEX IF NOT EXISTS idx_workflows_dependencies ON workflows USING GIN(dependencies);
CREATE INDEX IF NOT EXISTS idx_workflows_variables ON workflows USING GIN(variables);

-- Workflow steps indexes
CREATE INDEX IF NOT EXISTS idx_workflow_steps_workflow_id ON workflow_steps(workflow_id);
CREATE INDEX IF NOT EXISTS idx_workflow_steps_status ON workflow_steps(status);
CREATE INDEX IF NOT EXISTS idx_workflow_steps_step_number ON workflow_steps(step_number);
CREATE INDEX IF NOT EXISTS idx_workflow_steps_job_id ON workflow_steps(job_id);
CREATE INDEX IF NOT EXISTS idx_workflow_steps_started_at ON workflow_steps(started_at);
CREATE INDEX IF NOT EXISTS idx_workflow_steps_completed_at ON workflow_steps(completed_at);
CREATE INDEX IF NOT EXISTS idx_workflow_steps_config ON workflow_steps USING GIN(config);
CREATE INDEX IF NOT EXISTS idx_workflow_steps_job_payload ON workflow_steps USING GIN(job_payload);
CREATE INDEX IF NOT EXISTS idx_workflow_steps_depends_on ON workflow_steps USING GIN(depends_on_steps);

-- Composite indexes for common query patterns
CREATE INDEX IF NOT EXISTS idx_workflows_status_priority ON workflows(status, priority);
CREATE INDEX IF NOT EXISTS idx_workflows_status_started_at ON workflows(status, started_at);
CREATE INDEX IF NOT EXISTS idx_workflows_status_completed_at ON workflows(status, completed_at);

CREATE INDEX IF NOT EXISTS idx_workflow_steps_workflow_status ON workflow_steps(workflow_id, status);
CREATE INDEX IF NOT EXISTS idx_workflow_steps_workflow_step ON workflow_steps(workflow_id, step_number);

-- Partial indexes for active workflows
CREATE INDEX IF NOT EXISTS idx_workflows_active ON workflows(started_at, id) 
WHERE status IN ('running', 'active') AND deleted_at IS NULL;

-- Partial indexes for completed workflows
CREATE INDEX IF NOT EXISTS idx_workflows_completed ON workflows(completed_at, id) 
WHERE status IN ('completed', 'failed', 'cancelled') AND deleted_at IS NULL;

-- Create triggers for updated_at
DROP TRIGGER IF EXISTS update_workflows_updated_at ON workflows;
CREATE TRIGGER update_workflows_updated_at
    BEFORE UPDATE ON workflows
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

DROP TRIGGER IF EXISTS update_workflow_steps_updated_at ON workflow_steps;
CREATE TRIGGER update_workflow_steps_updated_at
    BEFORE UPDATE ON workflow_steps
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Create function to generate workflow_id
CREATE OR REPLACE FUNCTION generate_workflow_id(workflow_name VARCHAR(255))
RETURNS VARCHAR(255) AS $$
DECLARE
    timestamp_part VARCHAR(20);
    random_part VARCHAR(10);
    workflow_id VARCHAR(255);
BEGIN
    timestamp_part := to_char(NOW(), 'YYYYMMDD_HH24MISS');
    random_part := substr(md5(random()::text), 1, 8);
    workflow_id := 'workflow_' || workflow_name || '_' || timestamp_part || '_' || random_part;
    RETURN workflow_id;
END;
$$ LANGUAGE plpgsql;

-- Create function to create workflow from definition
CREATE OR REPLACE FUNCTION create_workflow_from_definition(
    workflow_name VARCHAR(255),
    workflow_description TEXT,
    workflow_definition JSONB,
    workflow_version VARCHAR(50),
    workflow_input JSONB,
    workflow_variables JSONB,
    workflow_priority job_priority,
    workflow_tags TEXT[]
)
RETURNS UUID AS $$
DECLARE
    workflow_uuid UUID;
    generated_workflow_id VARCHAR(255);
    steps_array JSONB;
    total_steps_count INTEGER;
    step_record RECORD;
    step_number INTEGER := 1;
BEGIN
    generated_workflow_id := generate_workflow_id(workflow_name);
    steps_array := workflow_definition->'steps';
    total_steps_count := jsonb_array_length(steps_array);
    
    -- Insert workflow
    INSERT INTO workflows (
        workflow_id,
        name,
        description,
        version,
        definition,
        steps,
        total_steps,
        input_data,
        variables,
        priority,
        tags
    ) VALUES (
        generated_workflow_id,
        workflow_name,
        workflow_description,
        workflow_version,
        workflow_definition,
        steps_array,
        total_steps_count,
        workflow_input,
        workflow_variables,
        workflow_priority,
        workflow_tags
    ) RETURNING id INTO workflow_uuid;
    
    -- Create workflow steps
    FOR step_record IN SELECT * FROM jsonb_array_elements(steps_array)
    LOOP
        INSERT INTO workflow_steps (
            workflow_id,
            step_number,
            step_name,
            step_type,
            config,
            job_type,
            job_payload,
            job_metadata,
            depends_on_steps
        ) VALUES (
            workflow_uuid,
            step_number,
            step_record->>'name',
            step_record->>'type',
            COALESCE(step_record->'config', '{}'),
            (step_record->>'job_type')::job_type,
            COALESCE(step_record->'job_payload', '{}'),
            COALESCE(step_record->'job_metadata', '{}'),
            COALESCE(ARRAY(SELECT jsonb_array_elements_text(step_record->'depends_on')), '{}')
        );
        
        step_number := step_number + 1;
    END LOOP;
    
    RETURN workflow_uuid;
END;
$$ LANGUAGE plpgsql;

-- Create function to get next workflow step
CREATE OR REPLACE FUNCTION get_next_workflow_step(workflow_uuid UUID)
RETURNS TABLE (
    id UUID,
    step_number INTEGER,
    step_name VARCHAR(255),
    step_type VARCHAR(100),
    config JSONB,
    job_type job_type,
    job_payload JSONB,
    job_metadata JSONB,
    depends_on_steps INTEGER[],
    max_retries INTEGER,
    retry_delay INTERVAL
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        ws.id,
        ws.step_number,
        ws.step_name,
        ws.step_type,
        ws.config,
        ws.job_type,
        ws.job_payload,
        ws.job_metadata,
        ws.depends_on_steps,
        ws.max_retries,
        ws.retry_delay
    FROM workflow_steps ws
    WHERE ws.workflow_id = workflow_uuid
        AND ws.status = 'pending'
        AND (
            ws.depends_on_steps IS NULL 
            OR array_length(ws.depends_on_steps, 1) IS NULL
            OR NOT EXISTS (
                SELECT 1 FROM workflow_steps ws2
                WHERE ws2.workflow_id = workflow_uuid
                    AND ws2.step_number = ANY(ws.depends_on_steps)
                    AND ws2.status != 'completed'
            )
        )
    ORDER BY ws.step_number
    LIMIT 1;
END;
$$ LANGUAGE plpgsql;

-- Create function to update workflow step status
CREATE OR REPLACE FUNCTION update_workflow_step_status(
    step_uuid UUID,
    new_status VARCHAR(50),
    job_uuid UUID DEFAULT NULL,
    step_result JSONB DEFAULT NULL,
    error_msg TEXT DEFAULT NULL
)
RETURNS VOID AS $$
DECLARE
    workflow_uuid UUID;
    step_number_val INTEGER;
    total_steps_val INTEGER;
    completed_steps_count INTEGER;
BEGIN
    -- Update step status
    UPDATE workflow_steps
    SET 
        status = new_status,
        job_id = COALESCE(job_uuid, job_id),
        result = COALESCE(step_result, result),
        error_message = error_msg,
        started_at = CASE WHEN new_status = 'running' THEN NOW() ELSE started_at END,
        completed_at = CASE WHEN new_status IN ('completed', 'failed', 'skipped') THEN NOW() ELSE completed_at END
    WHERE id = step_uuid
    RETURNING workflow_id, step_number INTO workflow_uuid, step_number_val;
    
    -- Update workflow current step and status
    IF new_status IN ('completed', 'failed', 'skipped') THEN
        -- Count completed steps
        SELECT COUNT(*) INTO completed_steps_count
        FROM workflow_steps
        WHERE workflow_id = workflow_uuid AND status = 'completed';
        
        -- Get total steps
        SELECT total_steps INTO total_steps_val
        FROM workflows
        WHERE id = workflow_uuid;
        
        -- Update workflow
        UPDATE workflows
        SET 
            current_step = completed_steps_count,
            status = CASE 
                WHEN completed_steps_count = total_steps_val THEN 'completed'
                WHEN new_status = 'failed' THEN 'failed'
                ELSE 'running'
            END,
            completed_at = CASE 
                WHEN completed_steps_count = total_steps_val THEN NOW()
                ELSE completed_at
            END,
            failed_step = CASE 
                WHEN new_status = 'failed' THEN step_number_val
                ELSE failed_step
            END,
            error_message = CASE 
                WHEN new_status = 'failed' THEN error_msg
                ELSE error_message
            END
        WHERE id = workflow_uuid;
    END IF;
END;
$$ LANGUAGE plpgsql;

-- Create function to get workflow progress
CREATE OR REPLACE FUNCTION get_workflow_progress(workflow_uuid UUID)
RETURNS TABLE (
    workflow_id UUID,
    workflow_name VARCHAR(255),
    status VARCHAR(50),
    current_step INTEGER,
    total_steps INTEGER,
    progress_percentage INTEGER,
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    estimated_completion TIMESTAMP WITH TIME ZONE
) AS $$
DECLARE
    workflow_record RECORD;
    avg_step_duration INTERVAL;
BEGIN
    -- Get workflow info
    SELECT * INTO workflow_record
    FROM workflows
    WHERE id = workflow_uuid;
    
    -- Calculate average step duration
    SELECT AVG(completed_at - started_at) INTO avg_step_duration
    FROM workflow_steps
    WHERE workflow_id = workflow_uuid 
        AND status = 'completed'
        AND completed_at IS NOT NULL
        AND started_at IS NOT NULL;
    
    RETURN QUERY
    SELECT 
        w.id,
        w.name,
        w.status,
        w.current_step,
        w.total_steps,
        CASE 
            WHEN w.total_steps = 0 THEN 0
            ELSE (w.current_step * 100) / w.total_steps
        END as progress_percentage,
        w.started_at,
        w.completed_at,
        CASE 
            WHEN w.status = 'running' AND avg_step_duration IS NOT NULL THEN
                w.started_at + (avg_step_duration * (w.total_steps - w.current_step))
            ELSE NULL
        END as estimated_completion
    FROM workflows w
    WHERE w.id = workflow_uuid;
END;
$$ LANGUAGE plpgsql;

-- Grant permissions
GRANT ALL PRIVILEGES ON TABLE workflows TO jobqueue_user;
GRANT ALL PRIVILEGES ON TABLE workflow_steps TO jobqueue_user; 