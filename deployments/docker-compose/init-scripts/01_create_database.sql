-- Smart Job Queue System - Database Initialization
-- This script creates the initial database and user

-- Create database if it doesn't exist
SELECT 'CREATE DATABASE jobqueue'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'jobqueue')\gexec

-- Create user if it doesn't exist
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_user WHERE usename = 'jobqueue_user') THEN
        CREATE USER jobqueue_user WITH PASSWORD 'jobqueue_password';
    END IF;
END
$$;

-- Grant privileges to the user
GRANT ALL PRIVILEGES ON DATABASE jobqueue TO jobqueue_user;

-- Connect to the jobqueue database
\c jobqueue;

-- Grant schema privileges
GRANT ALL ON SCHEMA public TO jobqueue_user;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO jobqueue_user;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO jobqueue_user;

-- Set default privileges for future objects
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON TABLES TO jobqueue_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON SEQUENCES TO jobqueue_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON FUNCTIONS TO jobqueue_user;

-- Enable required extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "btree_gin";

-- Create custom types
DO $$
BEGIN
    -- Job status enum
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'job_status') THEN
        CREATE TYPE job_status AS ENUM (
            'pending',
            'running',
            'completed',
            'failed',
            'cancelled',
            'retrying',
            'scheduled',
            'paused'
        );
    END IF;

    -- Job priority enum
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'job_priority') THEN
        CREATE TYPE job_priority AS ENUM (
            'critical',
            'high',
            'normal',
            'low'
        );
    END IF;

    -- Job type enum
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'job_type') THEN
        CREATE TYPE job_type AS ENUM (
            'image_resize',
            'email_batch',
            'data_export',
            'ml_inference',
            'webhook_call',
            'file_cleanup',
            'custom'
        );
    END IF;

    -- Notification type enum
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'notification_type') THEN
        CREATE TYPE notification_type AS ENUM (
            'email',
            'slack',
            'webhook',
            'sms',
            'push'
        );
    END IF;

    -- Notification status enum
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'notification_status') THEN
        CREATE TYPE notification_status AS ENUM (
            'pending',
            'sent',
            'failed',
            'retrying'
        );
    END IF;
END
$$; 