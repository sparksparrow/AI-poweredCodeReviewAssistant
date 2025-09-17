-- Code Analysis Service initial schema
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Code analyses table
CREATE TABLE IF NOT EXISTS code_analyses (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    repository_url VARCHAR(500) NOT NULL,
    branch VARCHAR(100) NOT NULL DEFAULT 'main',
    language VARCHAR(50) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    user_id UUID NOT NULL,
    results JSONB,
    config JSONB DEFAULT '{}',
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_code_analyses_user_id ON code_analyses(user_id);
CREATE INDEX IF NOT EXISTS idx_code_analyses_status ON code_analyses(status);
CREATE INDEX IF NOT EXISTS idx_code_analyses_language ON code_analyses(language);
CREATE INDEX IF NOT EXISTS idx_code_analyses_created_at ON code_analyses(created_at);

-- Analysis files table
CREATE TABLE IF NOT EXISTS analysis_files (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    analysis_id UUID NOT NULL REFERENCES code_analyses(id) ON DELETE CASCADE,
    file_path VARCHAR(500) NOT NULL,
    file_content TEXT,
    file_hash VARCHAR(64),
    size_bytes INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_analysis_files_analysis_id ON analysis_files(analysis_id);
CREATE INDEX IF NOT EXISTS idx_analysis_files_file_path ON analysis_files(file_path);

-- Analysis issues table
CREATE TABLE IF NOT EXISTS analysis_issues (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    analysis_id UUID NOT NULL REFERENCES code_analyses(id) ON DELETE CASCADE,
    file_path VARCHAR(500) NOT NULL,
    line_number INTEGER NOT NULL,
    column_number INTEGER,
    severity VARCHAR(20) NOT NULL,
    category VARCHAR(50) NOT NULL,
    message TEXT NOT NULL,
    description TEXT,
    rule_name VARCHAR(100),
    confidence DECIMAL(3,2) DEFAULT 0.0,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_analysis_issues_analysis_id ON analysis_issues(analysis_id);
CREATE INDEX IF NOT EXISTS idx_analysis_issues_severity ON analysis_issues(severity);
CREATE INDEX IF NOT EXISTS idx_analysis_issues_category ON analysis_issues(category);
CREATE INDEX IF NOT EXISTS idx_analysis_issues_file_path ON analysis_issues(file_path);
