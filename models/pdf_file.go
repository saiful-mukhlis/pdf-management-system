package models

import (
	"database/sql"
	"time"
)

// PdfFile represents a PDF file record in database
type PdfFile struct {
	ID           int64          `json:"id"`
	Filename     string         `json:"filename"`
	OriginalName sql.NullString `json:"original_name,omitempty"`
	Filepath     string         `json:"filepath"`
	Size         sql.NullInt64  `json:"size,omitempty"`
	Status       string         `json:"status"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    sql.NullTime   `json:"updated_at,omitempty"`
	DeletedAt    sql.NullTime   `json:"deleted_at,omitempty"`
}

// PdfFileResponse represents the JSON response for a PDF file
type PdfFileResponse struct {
	ID           int64     `json:"id"`
	Filename     string    `json:"filename"`
	OriginalName *string   `json:"original_name"`
	Filepath     string    `json:"filepath"`
	Size         *int64    `json:"size,omitempty"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at,omitempty"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty"`
}

// ToResponse converts PdfFile to PdfFileResponse (for clean JSON output)
func (p *PdfFile) ToResponse() PdfFileResponse {
	resp := PdfFileResponse{
		ID:        p.ID,
		Filename:  p.Filename,
		Filepath:  p.Filepath,
		Status:    p.Status,
		CreatedAt: p.CreatedAt,
	}

	if p.OriginalName.Valid {
		resp.OriginalName = &p.OriginalName.String
	}

	if p.Size.Valid {
		resp.Size = &p.Size.Int64
	}

	if p.UpdatedAt.Valid {
		resp.UpdatedAt = &p.UpdatedAt.Time
	}

	if p.DeletedAt.Valid {
		resp.DeletedAt = &p.DeletedAt.Time
	}

	return resp
}

// Status constants
const (
	StatusCreated  = "CREATED"
	StatusUploaded = "UPLOADED"
	StatusDeleted  = "DELETED"
)
