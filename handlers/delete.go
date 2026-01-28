package handlers

import (
	"database/sql"
	"net/http"
	"pdf-management-api/config"
	"pdf-management-api/models"
	"pdf-management-api/utils"
	"strconv"
	"strings"
)

// HandleDelete handles DELETE /api/pdf/{id}
func HandleDelete(w http.ResponseWriter, r *http.Request) {
	// Only accept DELETE method
	if r.Method != http.MethodDelete {
		utils.SendError(w, http.StatusMethodNotAllowed, "Method not allowed", utils.ErrInvalidRequest)
		return
	}

	// Extract ID from URL path
	// Expected format: /api/pdf/{id}
	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) < 3 {
		utils.SendError(w, http.StatusBadRequest, "Invalid URL format. Expected /api/pdf/{id}", utils.ErrInvalidRequest)
		return
	}

	// Get the last part as ID
	idStr := pathParts[len(pathParts)-1]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid ID format", utils.ErrInvalidRequest)
		return
	}

	// Check exists + status
	var currentStatus string
	var filename string
	checkQuery := "SELECT status, filename FROM pdf_files WHERE id = $1"
	err = config.DB.QueryRow(checkQuery, id).Scan(&currentStatus, &filename)

	if err == sql.ErrNoRows {
		utils.SendError(w, http.StatusNotFound, "PDF file not found", utils.ErrFileNotFound)
		return
	}

	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to check file status", utils.ErrDatabaseError)
		return
	}

	// Check if already deleted
	if currentStatus == models.StatusDeleted {
		utils.SendError(w, http.StatusBadRequest, "PDF file is already deleted", utils.ErrAlreadyDeleted)
		return
	}

	// soft delete
	updateQuery := `
		UPDATE pdf_files
		SET status = $1, deleted_at = NOW(), updated_at = NOW()
		WHERE id = $2
		RETURNING id, filename, status, deleted_at
	`

	var pdfFile struct {
		ID        int64  `json:"id"`
		Filename  string `json:"filename"`
		Status    string `json:"status"`
		DeletedAt string `json:"deleted_at"`
	}

	err = config.DB.QueryRow(updateQuery, models.StatusDeleted, id).Scan(
		&pdfFile.ID,
		&pdfFile.Filename,
		&pdfFile.Status,
		&pdfFile.DeletedAt,
	)

	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to delete file", utils.ErrDatabaseError)
		return
	}

	utils.SendSuccess(w, "PDF deleted successfully", pdfFile)
}
