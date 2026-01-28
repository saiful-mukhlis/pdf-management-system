package handlers

import (
	"encoding/json"
	"net/http"
	"os"
	"pdf-management-api/config"
	"pdf-management-api/models"
	"pdf-management-api/services"
	"pdf-management-api/utils"
)

// HandleGenerate handles POST /api/pdf/generate
func HandleGenerate(w http.ResponseWriter, r *http.Request) {
	// Only accept POST method
	if r.Method != http.MethodPost {
		utils.SendError(w, http.StatusMethodNotAllowed, "Method not allowed", utils.ErrInvalidRequest)
		return
	}

	// Parse request body
	var req services.GeneratePDFRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Invalid request body", utils.ErrInvalidRequest)
		return
	}

	// Validate required fields
	if req.Title == "" || req.InstitutionName == "" || req.Content == "" {
		utils.SendError(w, http.StatusBadRequest, "Missing required fields: title, institution_name, content", utils.ErrInvalidRequest)
		return
	}

	// Ensure upload directory exists
	err = services.EnsureUploadDirExists()
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to create upload directory", utils.ErrInternalError)
		return
	}

	// Generate unique filename
	filename := services.GenerateUniqueFilename("report")
	fullPath := services.GetFullPath(filename)

	// Generate PDF
	err = services.GeneratePDF(req, fullPath)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to generate PDF: "+err.Error(), utils.ErrInternalError)
		return
	}

	// Get file size
	fileInfo, err := os.Stat(fullPath)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to read file info", utils.ErrInternalError)
		return
	}
	fileSize := fileInfo.Size()

	// Save to database
	filepath := "/uploads/pdf/" + filename
	query := `
		INSERT INTO pdf_files (filename, filepath, size, status, created_at)
		VALUES ($1, $2, $3, $4, NOW())
		RETURNING id, filename, filepath, size, status, created_at
	`

	var pdfFile models.PdfFile
	err = config.DB.QueryRow(
		query,
		filename,
		filepath,
		fileSize,
		models.StatusCreated,
	).Scan(
		&pdfFile.ID,
		&pdfFile.Filename,
		&pdfFile.Filepath,
		&pdfFile.Size,
		&pdfFile.Status,
		&pdfFile.CreatedAt,
	)

	if err != nil {
		// Clean up file if database insert fails
		os.Remove(fullPath)
		utils.SendError(w, http.StatusInternalServerError, "Failed to save to database", utils.ErrDatabaseError)
		return
	}

	// Send success response
	utils.SendSuccess(w, "PDF generated successfully", pdfFile.ToResponse())
}
