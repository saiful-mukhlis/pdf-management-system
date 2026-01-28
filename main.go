package main

import (
	"log"
	"net/http"
	"os"
	"pdf-management-api/config"
	"pdf-management-api/handlers"
	"strings"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using default/system environment variables")
	}

	err = config.InitDB()
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer config.CloseDB()

	// Setup routes
	mux := http.NewServeMux()

	// API endpoints
	mux.HandleFunc("/api/pdf/generate", handlers.HandleGenerate)
	mux.HandleFunc("/api/pdf/upload", handlers.HandleUpload)
	mux.HandleFunc("/api/pdf/list", handlers.HandleList)
	mux.HandleFunc("/api/pdf/", handlePDFRouter) // Handles /api/pdf/{id} for delete

	// Root endpoint
	mux.HandleFunc("/", handleRoot)

	// CORS
	handler := enableCORS(mux)

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	// Start running server
	log.Printf("✓ Server starting on http://localhost:%s", port)
	log.Printf("✓ API Documentation available at: http://localhost:%s/", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}

// handlePDFRouter routes /api/pdf/* requests
func handlePDFRouter(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	// Check if it's a delete request with ID
	if strings.HasPrefix(path, "/api/pdf/") && path != "/api/pdf/" {
		// Extract everything after /api/pdf/
		id := strings.TrimPrefix(path, "/api/pdf/")

		// Make sure it's not one of the other endpoints
		if id != "generate" && id != "upload" && id != "list" {
			handlers.HandleDelete(w, r)
			return
		}
	}

	// If no match, return 404
	http.NotFound(w, r)
}

// handleRoot handles root endpoint
func handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{
  "name": "PDF Management API",
  "version": "1.0.0",
  "description": "PDF Management System REST API",
  "endpoints": {
    "generate": {
      "method": "POST",
      "path": "/api/pdf/generate",
      "description": "Generate a new PDF report from data"
    },
    "upload": {
      "method": "POST", 
      "path": "/api/pdf/upload",
      "description": "Upload a PDF file (multipart/form-data)"
    },
    "list": {
      "method": "GET",
      "path": "/api/pdf/list",
      "description": "List all PDF files with pagination",
      "query_params": {
        "status": "CREATED|UPLOADED|DELETED",
        "page": "1",
        "limit": "10"
      }
    },
    "delete": {
      "method": "DELETE",
      "path": "/api/pdf/{id}",
      "description": "Soft delete a PDF file by ID"
    }
  },
  "documentation": {
    "api_docs": "docs/API.md",
    "postman_collection": "docs/postman_collection.json"
  }
}`))
}

// enableCORS adds CORS headers to responses
func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Handle preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
