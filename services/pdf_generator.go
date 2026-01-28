package services

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/jung-kurt/gofpdf"
)

// GeneratePDFRequest represents the request to generate PDF
type GeneratePDFRequest struct {
	Title           string `json:"title"`
	InstitutionName string `json:"institution_name"`
	Address         string `json:"address"`
	Phone           string `json:"phone"`
	LogoURL         string `json:"logo_url"`
	Content         string `json:"content"`
}

// GeneratePDF creates a PDF file with custom header, content, and footer
func GeneratePDF(req GeneratePDFRequest, outputPath string) error {
	// Create new PDF document
	pdf := gofpdf.New("P", "mm", "A4", "")

	// Add a new page
	pdf.AddPage()

	// Set margins
	pdf.SetMargins(20, 20, 20)
	pdf.SetAutoPageBreak(true, 25)

	// Set alias for total page count
	pdf.AliasNbPages("{nb}")

	// Add header
	addHeader(pdf, req)

	// Add content
	addContent(pdf, req)

	// Add footer function (will be called on each page)
	pdf.SetFooterFunc(func() {
		addFooter(pdf)
	})

	// Save PDF to file
	err := pdf.OutputFileAndClose(outputPath)
	if err != nil {
		return fmt.Errorf("error saving PDF: %w", err)
	}

	return nil
}

// addHeader adds header section to PDF
func addHeader(pdf *gofpdf.Fpdf, req GeneratePDFRequest) {
	// Set default logo if not provided
	logoURL := req.LogoURL
	if logoURL == "" {
		logoURL = "https://placehold.co/200x50/png"
	}

	// Try to download and add logo
	logoPath := downloadLogo(logoURL)
	if logoPath != "" {
		// Add logo on the left (20mm from left, 15mm from top, width 30mm)
		pdf.Image(logoPath, 20, 15, 30, 0, false, "", 0, "")
		// Clean up temp logo file
		defer os.Remove(logoPath)
	}

	// Institution name (centered, bold, larger font)
	pdf.SetFont("Arial", "B", 16)
	pdf.CellFormat(0, 10, req.InstitutionName, "", 1, "C", false, 0, "")

	// Address
	pdf.SetFont("Arial", "", 10)
	pdf.CellFormat(0, 6, req.Address, "", 1, "C", false, 0, "")

	// Phone
	pdf.CellFormat(0, 6, req.Phone, "", 1, "C", false, 0, "")

	// Add separator line
	pdf.Ln(5)
	pdf.SetLineWidth(0.5)
	pdf.Line(20, pdf.GetY(), 190, pdf.GetY())
	pdf.Ln(10)
}

// addContent adds main content to PDF
func addContent(pdf *gofpdf.Fpdf, req GeneratePDFRequest) {
	// Document title
	pdf.SetFont("Arial", "B", 14)
	pdf.CellFormat(0, 10, req.Title, "", 1, "L", false, 0, "")

	// Generate date
	pdf.SetFont("Arial", "I", 10)
	generateDate := time.Now().Format("02 January 2006, 15:04 WIB")
	pdf.CellFormat(0, 6, "Tanggal Generate: "+generateDate, "", 1, "L", false, 0, "")
	pdf.Ln(5)

	// Content body (multi-line text)
	pdf.SetFont("Arial", "", 11)
	pdf.MultiCell(0, 6, req.Content, "", "L", false)
}

// addFooter adds footer to each page
func addFooter(pdf *gofpdf.Fpdf) {
	pdf.SetY(-15)

	// Page number (left aligned)
	pdf.SetFont("Arial", "I", 8)
	pageNum := fmt.Sprintf("Page %d of {nb}", pdf.PageNo())
	pdf.CellFormat(90, 10, pageNum, "", 0, "L", false, 0, "")

	// Timestamp (right aligned)
	timestamp := time.Now().Format("02/01/2006 15:04:05")
	pdf.CellFormat(0, 10, "Generated: "+timestamp, "", 0, "R", false, 0, "")
}

// downloadLogo downloads logo from URL and saves to temp file
func downloadLogo(url string) string {
	// Create temp file
	tempFile, err := os.CreateTemp("", "logo-*.png")
	if err != nil {
		return ""
	}
	defer tempFile.Close()

	// Download image
	resp, err := http.Get(url)
	if err != nil {
		os.Remove(tempFile.Name())
		return ""
	}
	defer resp.Body.Close()

	// Check if response is successful
	if resp.StatusCode != http.StatusOK {
		os.Remove(tempFile.Name())
		return ""
	}

	// Copy to temp file
	_, err = io.Copy(tempFile, resp.Body)
	if err != nil {
		os.Remove(tempFile.Name())
		return ""
	}

	return tempFile.Name()
}

// GenerateUniqueFilename generates a unique filename for PDF
func GenerateUniqueFilename(prefix string) string {
    timestamp := time.Now().Format("20060102_150405")
    uniqueID := uuid.New().String()[:8] // 8 karakter pertama
    return fmt.Sprintf("%s_%s_%s.pdf", prefix, timestamp, uniqueID)
}

// GetUploadDir returns the upload directory path
func GetUploadDir() string {
	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./uploads/pdf"
	}
	return uploadDir
}

// EnsureUploadDirExists creates upload directory if it doesn't exist
func EnsureUploadDirExists() error {
	uploadDir := GetUploadDir()
	return os.MkdirAll(uploadDir, 0755)
}

// GetFullPath returns the full path for a filename
func GetFullPath(filename string) string {
	return filepath.Join(GetUploadDir(), filename)
}
