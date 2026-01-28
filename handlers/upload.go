package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"pdf-management-api/config"
	"pdf-management-api/models"
	"pdf-management-api/services"
	"pdf-management-api/utils"
	"strings"
)

const MaxUploadSize = 10 * 1024 * 1024 // 10MB

// HandleUpload handles POST /api/pdf/upload
func HandleUpload(w http.ResponseWriter, r *http.Request) {
	// Only accept POST method
	if r.Method != http.MethodPost {
		utils.SendError(w, http.StatusMethodNotAllowed, "Method not allowed", utils.ErrInvalidRequest)
		return
	}

	// Parse multipart form with size limit
	r.Body = http.MaxBytesReader(w, r.Body, MaxUploadSize)
	err := r.ParseMultipartForm(MaxUploadSize)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "File size exceeds maximum limit (10MB)", utils.ErrFileTooLarge)
		return
	}

	// Get file from form
	file, header, err := r.FormFile("file")
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "No file uploaded or invalid form field name (use 'file')", utils.ErrInvalidRequest)
		return
	}
	defer file.Close()

	// Get original filename
	originalFilename := header.Filename

	// Validate file extension
	ext := strings.ToLower(filepath.Ext(originalFilename))
	if ext != ".pdf" {
		utils.SendError(w, http.StatusBadRequest, "Invalid file type. Only PDF files are allowed", utils.ErrInvalidFileType)
		return
	}

	// Validate MIME type
	buffer := make([]byte, 512)
	_, err = file.Read(buffer)
	if err != nil {
		utils.SendError(w, http.StatusBadRequest, "Failed to read file", utils.ErrInvalidRequest)
		return
	}

	// Reset file pointer to beginning
	file.Seek(0, 0)

	mimeType := http.DetectContentType(buffer)
	if mimeType != "application/pdf" {
		utils.SendError(w, http.StatusBadRequest, "Invalid MIME type. File must be a valid PDF (application/pdf)", utils.ErrInvalidFileType)
		return
	}

	// Ensure upload directory exists
	err = services.EnsureUploadDirExists()
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to create upload directory", utils.ErrInternalError)
		return
	}

	// Generate unique filename
	filename := services.GenerateUniqueFilename("upload")
	fullPath := services.GetFullPath(filename)

	// Create destination file
	destFile, err := os.Create(fullPath)
	if err != nil {
		utils.SendError(w, http.StatusInternalServerError, "Failed to create file on server", utils.ErrFileUploadFailed)
		return
	}
	defer destFile.Close()

	// Copy uploaded file to destination
	fileSize, err := io.Copy(destFile, file)
	if err != nil {
		os.Remove(fullPath)
		utils.SendError(w, http.StatusInternalServerError, "Failed to save file", utils.ErrFileUploadFailed)
		return
	}

	// Save to database
	filepath := "/uploads/pdf/" + filename
	query := `
		INSERT INTO pdf_files (filename, original_name, filepath, size, status, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id, filename, original_name, filepath, size, status, created_at
	`

	var pdfFile models.PdfFile
	err = config.DB.QueryRow(
		query,
		filename,
		originalFilename,
		filepath,
		fileSize,
		models.StatusUploaded,
	).Scan(
		&pdfFile.ID,
		&pdfFile.Filename,
		&pdfFile.OriginalName,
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
	utils.SendSuccess(w, "PDF uploaded successfully", pdfFile.ToResponse())
}
