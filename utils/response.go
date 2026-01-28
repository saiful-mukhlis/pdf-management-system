package utils

import (
	"encoding/json"
	"net/http"
)

// SuccessResponse represents a successful API response
type SuccessResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// ErrorResponse represents an error API response
type ErrorResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	ErrorCode string `json:"error_code,omitempty"`
}

// PaginationInfo represents pagination metadata
type PaginationInfo struct {
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}

// ListResponse represents a list response with pagination
type ListResponse struct {
	Success    bool           `json:"success"`
	Data       interface{}    `json:"data"`
	Pagination PaginationInfo `json:"pagination"`
}

// SendJSON sends a JSON response
func SendJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// SendSuccess sends a success response
func SendSuccess(w http.ResponseWriter, message string, data interface{}) {
	SendJSON(w, http.StatusOK, SuccessResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// SendError sends an error response
func SendError(w http.ResponseWriter, statusCode int, message string, errorCode string) {
	SendJSON(w, statusCode, ErrorResponse{
		Success:   false,
		Message:   message,
		ErrorCode: errorCode,
	})
}

// SendListResponse sends a list response with pagination
func SendListResponse(w http.ResponseWriter, data interface{}, pagination PaginationInfo) {
	SendJSON(w, http.StatusOK, ListResponse{
		Success:    true,
		Data:       data,
		Pagination: pagination,
	})
}

// Error codes
const (
	ErrInvalidRequest   = "INVALID_REQUEST"
	ErrFileTooLarge     = "FILE_TOO_LARGE"
	ErrInvalidFileType  = "INVALID_FILE_TYPE"
	ErrFileNotFound     = "FILE_NOT_FOUND"
	ErrAlreadyDeleted   = "ALREADY_DELETED"
	ErrDatabaseError    = "DATABASE_ERROR"
	ErrInternalError    = "INTERNAL_ERROR"
	ErrFileUploadFailed = "FILE_UPLOAD_FAILED"
)
