# PDF Management API Documentation

Base URL: `http://localhost:8080`

## Overview

REST API untuk manajemen file PDF dengan fitur generate, upload, list, dan delete (soft delete).

## Response Format

Semua response menggunakan format JSON.

### Success Response

```json
{
  "success": true,
  "message": "Operation successful",
  "data": { ... }
}
```

### Error Response

```json
{
  "success": false,
  "message": "Error description",
  "error_code": "ERROR_CODE"
}
```

## Endpoints

### 1. Generate PDF Report

Generate PDF file dari data yang dikirim.

**Endpoint:** `POST /api/pdf/generate`

**Content-Type:** `application/json`

**Request Body:**

| Field            | Type   | Required | Description                 |
| ---------------- | ------ | -------- | --------------------------- |
| title            | string | Yes      | Judul dokumen               |
| institution_name | string | Yes      | Nama institusi/perusahaan   |
| address          | string | No       | Alamat institusi            |
| phone            | string | No       | Nomor telepon               |
| logo_url         | string | No       | URL logo (akan di-download) |
| content          | string | Yes      | Konten dokumen (paragraf)   |

**Example Request:**

```bash
curl -X POST http://localhost:8080/api/pdf/generate \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Laporan Kunjungan Pasien",
    "institution_name": "RS Sehat Sentosa",
    "address": "Jl. Kesehatan No. 123, Jakarta",
    "phone": "(021) 123-4567",
    "logo_url": "https://example.com/logo.png",
    "content": "Berikut adalah laporan kunjungan pasien bulan Januari 2025. Total kunjungan: 150 pasien. Terdiri dari 80 rawat jalan dan 70 rawat inap."
  }'
```

**Example Response (200 OK):**

```json
{
  "success": true,
  "message": "PDF generated successfully",
  "data": {
    "id": 1,
    "filename": "report_20250128_143052_1234.pdf",
    "filepath": "/uploads/pdf/report_20250128_143052_1234.pdf",
    "size": 52436,
    "status": "CREATED",
    "created_at": "2025-01-28T14:30:52Z"
  }
}
```

**Error Responses:**

| Status | Error Code      | Description                |
| ------ | --------------- | -------------------------- |
| 400    | INVALID_REQUEST | Missing required fields    |
| 500    | INTERNAL_ERROR  | Failed to generate PDF     |
| 500    | DATABASE_ERROR  | Failed to save to database |

---

### 2. Upload PDF File

Upload file PDF dari user.

**Endpoint:** `POST /api/pdf/upload`

**Content-Type:** `multipart/form-data`

**Form Fields:**

| Field | Type | Required | Description         |
| ----- | ---- | -------- | ------------------- |
| file  | file | Yes      | PDF file (max 10MB) |

**Example Request:**

```bash
curl -X POST http://localhost:8080/api/pdf/upload \
  -F "file=@/path/to/document.pdf"
```

**Example Response (200 OK):**

```json
{
  "success": true,
  "message": "PDF uploaded successfully",
  "data": {
    "id": 2,
    "filename": "upload_20250128_143521_5678.pdf",
    "original_name": "document.pdf",
    "filepath": "/uploads/pdf/upload_20250128_143521_5678.pdf",
    "size": 1024567,
    "status": "UPLOADED",
    "created_at": "2025-01-28T14:35:21Z"
  }
}
```

**Error Responses:**

| Status | Error Code         | Description                  |
| ------ | ------------------ | ---------------------------- |
| 400    | FILE_TOO_LARGE     | File size exceeds 10MB limit |
| 400    | INVALID_FILE_TYPE  | File is not a PDF            |
| 400    | INVALID_REQUEST    | No file uploaded             |
| 500    | FILE_UPLOAD_FAILED | Failed to save file          |
| 500    | DATABASE_ERROR     | Failed to save to database   |

**Validation Rules:**

- ✅ Maximum file size: 10MB (10,485,760 bytes)
- ✅ Allowed extension: `.pdf` only
- ✅ MIME type must be: `application/pdf`

---

### 3. List PDF Files

Menampilkan daftar semua file PDF dengan pagination dan filter.

**Endpoint:** `GET /api/pdf/list`

**Query Parameters:**

| Parameter | Type    | Required | Default | Description                                  |
| --------- | ------- | -------- | ------- | -------------------------------------------- |
| status    | string  | No       | -       | Filter by status: CREATED, UPLOADED, DELETED |
| page      | integer | No       | 1       | Page number (starts from 1)                  |
| limit     | integer | No       | 10      | Items per page                               |

**Example Requests:**

```bash
# List all files (default pagination)
curl http://localhost:8080/api/pdf/list

# List with pagination
curl "http://localhost:8080/api/pdf/list?page=2&limit=5"

# Filter by status
curl "http://localhost:8080/api/pdf/list?status=CREATED"

# Combined filters
curl "http://localhost:8080/api/pdf/list?status=UPLOADED&page=1&limit=20"
```

**Example Response (200 OK):**

```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "filename": "report_20250128_143052_1234.pdf",
      "original_name": null,
      "filepath": "/uploads/pdf/report_20250128_143052_1234.pdf",
      "size": 52436,
      "status": "CREATED",
      "created_at": "2025-01-28T14:30:52Z"
    },
    {
      "id": 2,
      "filename": "upload_20250128_143521_5678.pdf",
      "original_name": "document.pdf",
      "filepath": "/uploads/pdf/upload_20250128_143521_5678.pdf",
      "size": 1024567,
      "status": "UPLOADED",
      "created_at": "2025-01-28T14:35:21Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 2
  }
}
```

**Empty Result:**

```json
{
  "success": true,
  "data": [],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 0
  }
}
```

**Error Responses:**

| Status | Error Code      | Description          |
| ------ | --------------- | -------------------- |
| 400    | INVALID_REQUEST | Invalid status value |
| 500    | DATABASE_ERROR  | Failed to fetch data |

**Status Values:**

- `CREATED` - PDF yang di-generate dari API generate
- `UPLOADED` - PDF yang di-upload user
- `DELETED` - PDF yang sudah di-soft delete

---

### 4. Delete PDF File

Soft delete file PDF berdasarkan ID. File fisik tidak dihapus, hanya status diubah menjadi DELETED.

**Endpoint:** `DELETE /api/pdf/{id}`

**Path Parameters:**

| Parameter | Type    | Required | Description |
| --------- | ------- | -------- | ----------- |
| id        | integer | Yes      | PDF file ID |

**Example Request:**

```bash
curl -X DELETE http://localhost:8080/api/pdf/1
```

**Example Response (200 OK):**

```json
{
  "success": true,
  "message": "PDF deleted successfully",
  "data": {
    "id": 1,
    "filename": "report_20250128_143052_1234.pdf",
    "status": "DELETED",
    "deleted_at": "2025-01-28T15:00:00Z"
  }
}
```

**Error Responses:**

| Status | Error Code      | Description             |
| ------ | --------------- | ----------------------- |
| 400    | INVALID_REQUEST | Invalid ID format       |
| 400    | ALREADY_DELETED | File is already deleted |
| 404    | FILE_NOT_FOUND  | PDF file not found      |
| 500    | DATABASE_ERROR  | Failed to delete file   |

**Important Notes:**

- ✅ Soft delete: Record tetap ada di database, hanya status berubah
- ✅ File fisik TIDAK dihapus dari storage
- ✅ Field `deleted_at` akan di-set ke waktu delete
- ❌ Tidak bisa delete file yang sudah DELETED (akan error)

---

## Error Codes Reference

| Error Code         | HTTP Status | Description                       |
| ------------------ | ----------- | --------------------------------- |
| INVALID_REQUEST    | 400         | Invalid request format/parameters |
| FILE_TOO_LARGE     | 400         | File exceeds maximum size (10MB)  |
| INVALID_FILE_TYPE  | 400         | File is not a valid PDF           |
| ALREADY_DELETED    | 400         | File already deleted              |
| FILE_NOT_FOUND     | 404         | PDF file not found                |
| INTERNAL_ERROR     | 500         | Internal server error             |
| DATABASE_ERROR     | 500         | Database operation failed         |
| FILE_UPLOAD_FAILED | 500         | Failed to upload file             |

---
