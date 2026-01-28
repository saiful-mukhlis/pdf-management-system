-- Migration: Create pdf_files table
-- Description: Table for storing PDF file metadata with soft delete support

CREATE TABLE IF NOT EXISTS pdf_files (
    id BIGSERIAL PRIMARY KEY,
    filename VARCHAR(255) NOT NULL,
    original_name VARCHAR(255),
    filepath VARCHAR(500) NOT NULL,
    size BIGINT,
    status VARCHAR(20) NOT NULL CHECK (status IN ('CREATED', 'UPLOADED', 'DELETED')),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP,
    deleted_at TIMESTAMP
);

-- Indexes untuk optimize query performance
CREATE INDEX idx_pdf_files_status ON pdf_files(status);
CREATE INDEX idx_pdf_files_created_at ON pdf_files(created_at DESC);
CREATE INDEX idx_pdf_files_deleted_at ON pdf_files(deleted_at);

