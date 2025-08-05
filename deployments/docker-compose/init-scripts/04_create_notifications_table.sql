-- Smart Job Queue System - Notifications Table Migration
-- This script creates the notifications table for managing job notifications

-- Create notifications table
CREATE TABLE IF NOT EXISTS notifications (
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
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    -- Constraints
    CONSTRAINT notifications_type_check CHECK (
        type IN ('email', 'slack', 'webhook', 'sms', 'push')
    ),
    CONSTRAINT notifications_status_check CHECK (
        status IN ('pending', 'sent', 'failed', 'retrying')
    ),
    CONSTRAINT notifications_retry_count_check CHECK (retry_count >= 0),
    CONSTRAINT notifications_max_retries_check CHECK (max_retries >= 0),
    CONSTRAINT notifications_recipient_check CHECK (
        (type = 'email' AND recipient_email IS NOT NULL) OR
        (type = 'sms' AND recipient_phone IS NOT NULL) OR
        (type = 'webhook' AND webhook_url IS NOT NULL) OR
        (type = 'slack' AND slack_webhook_url IS NOT NULL) OR
        (type = 'push')
    )
);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_notifications_status ON notifications(status);
CREATE INDEX IF NOT EXISTS idx_notifications_type ON notifications(type);
CREATE INDEX IF NOT EXISTS idx_notifications_job_id ON notifications(job_id);
CREATE INDEX IF NOT EXISTS idx_notifications_scheduled_at ON notifications(scheduled_at);
CREATE INDEX IF NOT EXISTS idx_notifications_sent_at ON notifications(sent_at);
CREATE INDEX IF NOT EXISTS idx_notifications_created_at ON notifications(created_at);
CREATE INDEX IF NOT EXISTS idx_notifications_next_retry_at ON notifications(next_retry_at);
CREATE INDEX IF NOT EXISTS idx_notifications_recipient_email ON notifications(recipient_email);
CREATE INDEX IF NOT EXISTS idx_notifications_recipient_phone ON notifications(recipient_phone);
CREATE INDEX IF NOT EXISTS idx_notifications_tags ON notifications USING GIN(tags);
CREATE INDEX IF NOT EXISTS idx_notifications_content ON notifications USING GIN(content);
CREATE INDEX IF NOT EXISTS idx_notifications_metadata ON notifications USING GIN(metadata);

-- Composite indexes for common query patterns
CREATE INDEX IF NOT EXISTS idx_notifications_status_type ON notifications(status, type);
CREATE INDEX IF NOT EXISTS idx_notifications_job_status ON notifications(job_id, status);
CREATE INDEX IF NOT EXISTS idx_notifications_scheduled_status ON notifications(scheduled_at, status);
CREATE INDEX IF NOT EXISTS idx_notifications_retry_status ON notifications(next_retry_at, status);

-- Partial indexes for pending notifications
CREATE INDEX IF NOT EXISTS idx_notifications_pending ON notifications(scheduled_at, id) 
WHERE status = 'pending' AND deleted_at IS NULL;

-- Partial indexes for retrying notifications
CREATE INDEX IF NOT EXISTS idx_notifications_retrying ON notifications(next_retry_at, id) 
WHERE status = 'retrying' AND deleted_at IS NULL;

-- Create trigger for updated_at
DROP TRIGGER IF EXISTS update_notifications_updated_at ON notifications;
CREATE TRIGGER update_notifications_updated_at
    BEFORE UPDATE ON notifications
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Create function to generate notification_id
CREATE OR REPLACE FUNCTION generate_notification_id(notification_type notification_type)
RETURNS VARCHAR(255) AS $$
DECLARE
    timestamp_part VARCHAR(20);
    random_part VARCHAR(10);
    notification_id VARCHAR(255);
BEGIN
    timestamp_part := to_char(NOW(), 'YYYYMMDD_HH24MISS');
    random_part := substr(md5(random()::text), 1, 8);
    notification_id := notification_type::text || '_' || timestamp_part || '_' || random_part;
    RETURN notification_id;
END;
$$ LANGUAGE plpgsql;

-- Create function to get pending notifications
CREATE OR REPLACE FUNCTION get_pending_notifications()
RETURNS TABLE (
    id UUID,
    notification_id VARCHAR(255),
    type notification_type,
    title VARCHAR(255),
    message TEXT,
    recipient_email VARCHAR(255),
    recipient_phone VARCHAR(50),
    webhook_url TEXT,
    slack_channel VARCHAR(100),
    slack_webhook_url TEXT,
    content JSONB,
    template_data JSONB,
    priority job_priority,
    retry_count INTEGER,
    max_retries INTEGER,
    retry_delay INTERVAL
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        n.id,
        n.notification_id,
        n.type,
        n.title,
        n.message,
        n.recipient_email,
        n.recipient_phone,
        n.webhook_url,
        n.slack_channel,
        n.slack_webhook_url,
        n.content,
        n.template_data,
        n.priority,
        n.retry_count,
        n.max_retries,
        n.retry_delay
    FROM notifications n
    WHERE n.status = 'pending'
        AND n.deleted_at IS NULL
        AND (n.scheduled_at IS NULL OR n.scheduled_at <= NOW())
    ORDER BY 
        n.priority DESC,
        n.created_at ASC;
END;
$$ LANGUAGE plpgsql;

-- Create function to get retrying notifications
CREATE OR REPLACE FUNCTION get_retrying_notifications()
RETURNS TABLE (
    id UUID,
    notification_id VARCHAR(255),
    type notification_type,
    title VARCHAR(255),
    message TEXT,
    recipient_email VARCHAR(255),
    recipient_phone VARCHAR(50),
    webhook_url TEXT,
    slack_channel VARCHAR(100),
    slack_webhook_url TEXT,
    content JSONB,
    template_data JSONB,
    priority job_priority,
    retry_count INTEGER,
    max_retries INTEGER,
    retry_delay INTERVAL
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        n.id,
        n.notification_id,
        n.type,
        n.title,
        n.message,
        n.recipient_email,
        n.recipient_phone,
        n.webhook_url,
        n.slack_channel,
        n.slack_webhook_url,
        n.content,
        n.template_data,
        n.priority,
        n.retry_count,
        n.max_retries,
        n.retry_delay
    FROM notifications n
    WHERE n.status = 'retrying'
        AND n.deleted_at IS NULL
        AND n.next_retry_at <= NOW()
    ORDER BY 
        n.priority DESC,
        n.next_retry_at ASC;
END;
$$ LANGUAGE plpgsql;

-- Create function to update notification status
CREATE OR REPLACE FUNCTION update_notification_status(
    notification_uuid UUID,
    new_status notification_status,
    error_msg TEXT DEFAULT NULL
)
RETURNS VOID AS $$
BEGIN
    UPDATE notifications
    SET 
        status = new_status,
        sent_at = CASE WHEN new_status = 'sent' THEN NOW() ELSE sent_at END,
        delivered_at = CASE WHEN new_status = 'sent' THEN NOW() ELSE delivered_at END,
        error_message = error_msg,
        error_details = CASE WHEN error_msg IS NOT NULL THEN 
            jsonb_build_object('error', error_msg, 'timestamp', to_char(NOW(), 'YYYY-MM-DD"T"HH24:MI:SS"Z"'))
        ELSE error_details END
    WHERE id = notification_uuid;
END;
$$ LANGUAGE plpgsql;

-- Create function to increment retry count
CREATE OR REPLACE FUNCTION increment_notification_retry(
    notification_uuid UUID,
    next_retry_delay INTERVAL
)
RETURNS VOID AS $$
BEGIN
    UPDATE notifications
    SET 
        retry_count = retry_count + 1,
        status = CASE 
            WHEN retry_count + 1 >= max_retries THEN 'failed'
            ELSE 'retrying'
        END,
        next_retry_at = CASE 
            WHEN retry_count + 1 >= max_retries THEN NULL
            ELSE NOW() + next_retry_delay
        END
    WHERE id = notification_uuid;
END;
$$ LANGUAGE plpgsql;

-- Grant permissions
GRANT ALL PRIVILEGES ON TABLE notifications TO jobqueue_user; 