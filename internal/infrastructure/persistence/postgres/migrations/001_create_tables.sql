CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Users table
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4 (),
    username VARCHAR(100) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    role VARCHAR(20) NOT NULL CHECK (
        role IN ('admin', 'user', 'viewer')
    ),
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Background jobs table
CREATE TABLE background_jobs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4 (),
    name VARCHAR(100) UNIQUE NOT NULL,
    schedule VARCHAR(100) NOT NULL,
    source_type VARCHAR(20) NOT NULL CHECK (
        source_type IN ('HTTP', 'GRPC', 'INTERNAL')
    ),
    endpoint VARCHAR(500) NOT NULL,
    method VARCHAR(10),
    input_data JSONB,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE' CHECK (
        status IN (
            'ACTIVE',
            'INACTIVE',
            'PAUSED',
            'DELETED'
        )
    ),
    creator_id UUID NOT NULL REFERENCES users (id),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    last_execution TIMESTAMP WITH TIME ZONE,
    next_execution TIMESTAMP WITH TIME ZONE
);

-- Job executions table
CREATE TABLE job_executions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4 (),
    job_id UUID NOT NULL REFERENCES background_jobs (id) ON DELETE CASCADE,
    start_time TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    end_time TIMESTAMP WITH TIME ZONE,
    status INTEGER NOT NULL DEFAULT 0, -- 0: pending, 1: running, 2: success, 3: failed
    result TEXT,
    error_msg TEXT,
    executed_by VARCHAR(100) NOT NULL,
    duration_ms BIGINT
);

-- Indexes for performance
CREATE INDEX idx_background_jobs_creator_id ON background_jobs (creator_id);

CREATE INDEX idx_background_jobs_status ON background_jobs (status);

CREATE INDEX idx_background_jobs_next_execution ON background_jobs (next_execution)
WHERE
    status = 'ACTIVE';

CREATE INDEX idx_background_jobs_name ON background_jobs (name);

CREATE INDEX idx_job_executions_job_id ON job_executions (job_id);

CREATE INDEX idx_job_executions_status ON job_executions (status);

CREATE INDEX idx_job_executions_start_time ON job_executions (start_time);

CREATE INDEX idx_users_username ON users (username);

CREATE INDEX idx_users_email ON users (email);

CREATE INDEX idx_users_role ON users (role);

-- Unique constraint for preventing duplicates
CREATE UNIQUE INDEX idx_jobs_unique_config ON background_jobs (
    name,
    schedule,
    source_type,
    endpoint,
    method,
    input_data
)
WHERE
    status != 'DELETED';

-- Insert default users
INSERT INTO
    users (id, username, email, role)
VALUES (
        '00000000-0000-0000-0000-000000000001',
        'admin',
        'admin@example.com',
        'admin'
    ),
    (
        '00000000-0000-0000-0000-000000000002',
        'user',
        'user@example.com',
        'user'
    ),
    (
        '00000000-0000-0000-0000-000000000003',
        'viewer',
        'viewer@example.com',
        'viewer'
    );

