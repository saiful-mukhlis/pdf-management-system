# PDF Management System REST API

REST API untuk sistem manajemen file PDF dengan fitur generate PDF report, upload, list, dan soft delete.

## Tech Stack

- **Language**: Golang (Go 1.21+)
- **Database**: PostgreSQL 14+
- **PDF Library**: [gofpdf](https://github.com/jung-kurt/gofpdf)
- **HTTP Router**: net/http (standard library)
- **Database Driver**: [lib/pq](https://github.com/lib/pq)

## Features

- ✅ Generate PDF report dengan custom header, content, dan footer
- ✅ Upload PDF file dengan validasi (extension & MIME type)
- ✅ List PDF files dengan pagination dan filter by status
- ✅ Soft delete (file tidak dihapus secara fisik)
- ✅ Database connection pooling
- ✅ Standardized JSON response format
- ✅ CORS support
- ✅ Environment-based configuration

## Prerequisites

Sebelum menjalankan project, pastikan sudah install:

- Go 1.21 atau lebih baru ([Download](https://golang.org/dl/))
- PostgreSQL 14+ ([Download](https://www.postgresql.org/download/))
- Git (optional, untuk clone repository)
- Postman (optional, untuk testing API)

## Installation

### 1. Clone Repository

```bash
git clone <repository-url>
cd tt
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Setup Database

**Create Database:**

```sql
CREATE DATABASE pdf_management;
```

**Run Migration:**

```bash
# Connect to PostgreSQL
psql -U postgres -d pdf_management

# Run migration file
\i migrations/001_create_pdf_files_table.sql
```

Atau langsung dari command line:

```bash
psql -U postgres -d pdf_management -f migrations/001_create_pdf_files_table.sql
```

### 4. Configure Environment

Copy `.env.example` ke `.env` dan sesuaikan dengan konfigurasi Anda:

```bash
cp .env.example .env
```

Edit file `.env`:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=pdf_management
SERVER_PORT=8080
```

### 5. Create Upload Directory

```bash
mkdir -p uploads/pdf
```

### 6. Run Server

```bash
go run main.go
```

Server akan berjalan di `http://localhost:8080`

Output:

```
✓ Database connection established successfully
✓ Server starting on http://localhost:8080
✓ API Documentation available at: http://localhost:8080/
```

## Project Structure

```
tt/
├── main.go                  # Entry point & routing
├── go.mod                   # Go module definition
├── go.sum                   # Dependency checksums
├── .env.example             # Environment variables template
├── .gitignore               # Git ignore rules
├── README.md                # Project documentation
├── config/
│   └── database.go         # Database connection setup
├── models/
│   └── pdf_file.go         # PdfFile model & constants
├── handlers/
│   ├── generate.go         # Generate PDF handler
│   ├── upload.go           # Upload PDF handler
│   ├── list.go             # List PDF handler
│   └── delete.go           # Delete PDF handler
├── services/
│   └── pdf_generator.go    # PDF generation logic
├── utils/
│   └── response.go         # Response helper functions
├── uploads/
│   └── pdf/                # Directory for stored PDF files
├── migrations/
│   └── 001_create_pdf_files_table.sql  # Database schema
└── docs/
    ├── API.md              # API documentation
    └── postman_collection.json  # Postman test collection
```

## API Endpoints

| Method | Endpoint          | Description                     |
| ------ | ----------------- | ------------------------------- |
| POST   | /api/pdf/generate | Generate PDF report from data   |
| POST   | /api/pdf/upload   | Upload PDF file                 |
| GET    | /api/pdf/list     | List all PDF files with filters |
| DELETE | /api/pdf/{id}     | Soft delete PDF file            |

Untuk dokumentasi API lengkap, lihat [docs/API.md](docs/API.md)

## Quick Test

### 1. Generate PDF

```bash
curl -X POST http://localhost:8080/api/pdf/generate \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Laporan Kunjungan Pasien",
    "institution_name": "RS Sehat Sentosa",
    "address": "Jl. Kesehatan No. 123, Jakarta",
    "phone": "(021) 123-4567",
    "content": "Berikut adalah laporan kunjungan pasien bulan Januari 2025..."
  }'
```

### 2. Upload PDF

```bash
curl -X POST http://localhost:8080/api/pdf/upload \
  -F "file=@/path/to/your/file.pdf"
```

### 3. List PDF Files

```bash
# List all
curl http://localhost:8080/api/pdf/list

# With filters
curl "http://localhost:8080/api/pdf/list?status=CREATED&page=1&limit=10"
```

### 4. Delete PDF

```bash
curl -X DELETE http://localhost:8080/api/pdf/1
```

## Testing with Postman

1. Import collection dari `docs/postman_collection.json`
2. Set environment variable:
   - `base_url`: `http://localhost:8080`
3. Run requests sesuai kebutuhan

## Error Handling

API menggunakan format error response yang konsisten:

```json
{
  "success": false,
  "message": "Error description",
  "error_code": "ERROR_CODE"
}
```

**Error Codes:**

- `INVALID_REQUEST` - Invalid request format/parameters
- `FILE_TOO_LARGE` - File exceeds 10MB limit
- `INVALID_FILE_TYPE` - Not a valid PDF file
- `FILE_NOT_FOUND` - PDF file not found
- `ALREADY_DELETED` - File already deleted
- `DATABASE_ERROR` - Database operation failed
- `INTERNAL_ERROR` - Internal server error

## Library yang Digunakan

### Core Libraries

- **github.com/jung-kurt/gofpdf v1.16.2** - Library untuk generate PDF file dengan fitur lengkap seperti header, footer, gambar, dan multi-cell text
- **github.com/lib/pq v1.10.9** - PostgreSQL driver untuk koneksi database Go
- **github.com/google/uuid v1.6.0** - Library untuk generate UUID yang digunakan sebagai unique identifier untuk PDF files
- **github.com/joho/godotenv v1.5.1** - Library untuk load environment variables dari file .env

### Standard Library

- **net/http** - HTTP server dan client untuk REST API
- **database/sql** - Interface untuk database operations
- **encoding/json** - JSON encoding dan decoding
- **log** - Logging utilities
- **os** - OS operations untuk file handling
- **fmt** - String formatting dan I/O operations
- **time** - Time dan date operations

## Development

### Build Binary

```bash
go build -o pdf-api.exe
```

### Run Binary

```bash
./pdf-api.exe
```

### Run Tests (if implemented)

```bash
go test ./...
```

## Security Notes

- ✅ MIME type validation (not just file extension)
- ✅ File size limit (10MB)
- ✅ Parameterized SQL queries (prevent SQL injection)
- ✅ Unique filename generation (prevent overwrite)
- ✅ Soft delete (audit trail)
- ⚠️ Production: Add authentication & authorization
- ⚠️ Production: Use HTTPS
- ⚠️ Production: Add rate limiting

## Performance Considerations

- Database connection pooling (25 max open, 5 max idle)
- Pagination for list endpoint
- Database indexes on frequently queried columns
- File size limit to prevent memory issues

## Troubleshooting

### Database Connection Error

```
Failed to initialize database: error connecting to database
```

**Solution:**

- Pastikan PostgreSQL berjalan
- Check credentials di `.env`
- Pastikan database `pdf_management` sudah dibuat

### Port Already in Use

```
bind: address already in use
```

**Solution:**

- Ubah `SERVER_PORT` di `.env`
- Atau kill process yang menggunakan port 8080

### Permission Denied (Upload Directory)

```
Failed to create upload directory
```

**Solution:**

```bash
mkdir -p uploads/pdf
chmod 755 uploads/pdf
```
