package handlers

import (
	"net/http"
	"pdf-management-api/config"
	"pdf-management-api/models"
	"pdf-management-api/utils"
	"strconv"
)

// HandleList handles GET /api/pdf/list
func HandleList(w http.ResponseWriter, r *http.Request) {
	// Only accept GET method
	if r.Method != http.MethodGet {
		utils.SendError(w, http.StatusMethodNotAllowed, "Method not allowed", utils.ErrInvalidRequest)
		return
	}

	queryParams := r.URL.Query()

	statusFilter := queryParams.Get("status")
	var validStatuses = map[string]bool{
		models.StatusCreated:  true,
		models.StatusUploaded: true,
		models.StatusDeleted:  true,
	}

	if statusFilter != "" && !validStatuses[statusFilter] {
		utils.SendError(w, http.StatusBadRequest, 
			"Invalid status value. Must be CREATED, UPLOADED, or DELETED", 
			utils.ErrInvalidRequest)
		return
	}

	page, _ := strconv.Atoi(queryParams.Get("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(queryParams.Get("limit"))
	if limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	var countQuery, dataQuery string
	var args []interface{}

	if statusFilter != "" {
		countQuery = "SELECT COUNT(*) FROM pdf_files WHERE status = $1"
		dataQuery = `
			SELECT id, filename, original_name, filepath, size, status, created_at, updated_at, deleted_at
			FROM pdf_files
			WHERE status = $1
			ORDER BY created_at DESC
			LIMIT $2 OFFSET $3
		`
		args = []interface{}{statusFilter, limit, offset}
	} else {
		countQuery = "SELECT COUNT(*) FROM pdf_files"
		dataQuery = `
			SELECT id, filename, original_name, filepath, size, status, created_at, updated_at, deleted_at
			FROM pdf_files
			ORDER BY created_at DESC
			LIMIT $1 OFFSET $2
		`
		args = []interface{}{limit, offset}
	}

	// Get total count
	var total int64
	var countArgs []interface{}
	if statusFilter != "" {
		countArgs = []interface{}{statusFilter}
	}
	err := config.DB.QueryRow(countQuery, countArgs...).Scan(&total)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to count records", utils.ErrDatabaseError)
		return
	}

	// Get data
	rows, err := config.DB.Query(dataQuery, args...)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to fetch data", utils.ErrDatabaseError)
		return
	}
	defer rows.Close()

	// Scan results
	var pdfFiles []models.PdfFileResponse
	for rows.Next() {
		var pdfFile models.PdfFile
		err := rows.Scan(
			&pdfFile.ID,
			&pdfFile.Filename,
			&pdfFile.OriginalName,
			&pdfFile.Filepath,
			&pdfFile.Size,
			&pdfFile.Status,
			&pdfFile.CreatedAt,
			&pdfFile.UpdatedAt,
			&pdfFile.DeletedAt,
		)
		if err != nil {
			utils.SendError(w, http.StatusInternalServerError, "Failed to scan data", utils.ErrDatabaseError)
			return
		}
		pdfFiles = append(pdfFiles, pdfFile.ToResponse())
	}

	// Check for errors during iteration
	if err = rows.Err(); err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Error reading data", utils.ErrDatabaseError)
		return
	}

	// If no results, return empty array
	if pdfFiles == nil {
		pdfFiles = []models.PdfFileResponse{}
	}

	// Send response with pagination
	pagination := utils.PaginationInfo{
		Page:  page,
		Limit: limit,
		Total: total,
	}

	utils.SendListResponse(w, pdfFiles, pagination)
}
