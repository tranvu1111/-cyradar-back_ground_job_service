package migrations

import (
    "database/sql"
)

func InitSchema(db *sql.DB) error {
    _, err := db.Exec(`
        CREATE TABLE IF NOT EXISTS background_jobs (
            id UUID PRIMARY KEY,
            name VARCHAR(255) NOT NULL,
            schedule VARCHAR(100) NOT NULL,
            source_type VARCHAR(50) NOT NULL,
            endpoint VARCHAR(255) NOT NULL,
            method VARCHAR(10) NOT NULL,
            input_data JSONB,
            status VARCHAR(20) NOT NULL,
            creator_id UUID NOT NULL,
            created_at TIMESTAMP NOT NULL,
            updated_at TIMESTAMP NOT NULL,
            last_execution TIMESTAMP,
            next_execution TIMESTAMP,
            UNIQUE(name)
        );

        CREATE INDEX IF NOT EXISTS idx_background_jobs_status 
        ON background_jobs(status);

        CREATE INDEX IF NOT EXISTS idx_background_jobs_next_execution 
        ON background_jobs(next_execution);

        CREATE TABLE IF NOT EXISTS job_executions (
            id UUID PRIMARY KEY,
            job_id UUID NOT NULL REFERENCES background_jobs(id),
            start_time TIMESTAMP NOT NULL,
            end_time TIMESTAMP,
            status INTEGER NOT NULL,
            result TEXT,
            error_msg TEXT,
            executed_by TEXT NOT NULL,
            duration_ms BIGINT,
            created_at TIMESTAMP NOT NULL,
            CONSTRAINT fk_job FOREIGN KEY (job_id) 
            REFERENCES background_jobs(id) ON DELETE CASCADE
        );

        CREATE INDEX IF NOT EXISTS idx_job_executions_job_id 
        ON job_executions(job_id);

        CREATE INDEX IF NOT EXISTS idx_job_executions_status 
        ON job_executions(status);
    `)
    
    return err
}