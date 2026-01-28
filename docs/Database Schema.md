## Database Schema

### Table: `pdf_files`

| Column        | Type         | Null | Description                     |
| ------------- | ------------ | ---- | ------------------------------- |
| id            | BIGSERIAL    | NO   | Primary key, auto increment     |
| filename      | VARCHAR(255) | NO   | Unique filename on server       |
| original_name | VARCHAR(255) | YES  | Original filename (upload only) |
| filepath      | VARCHAR(500) | NO   | Full path to file               |
| size          | BIGINT       | YES  | File size in bytes              |
| status        | VARCHAR(20)  | NO   | CREATED, UPLOADED, or DELETED   |
| created_at    | TIMESTAMP    | NO   | When file was created/uploaded  |
| updated_at    | TIMESTAMP    | YES  | Last update timestamp           |
| deleted_at    | TIMESTAMP    | YES  | Soft delete timestamp           |

**Indexes:**

- `idx_pdf_files_status` on `status`
- `idx_pdf_files_created_at` on `created_at DESC`
- `idx_pdf_files_deleted_at` on `deleted_at`
