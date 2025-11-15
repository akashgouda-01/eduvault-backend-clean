# Testing Guide for EduVault Backend

## Prerequisites

1. **Go 1.25+** installed
2. **MongoDB** running (local or remote)
3. **Tesseract OCR** installed (for OCR functionality)
   - Windows: Download from [GitHub](https://github.com/UB-Mannheim/tesseract/wiki)
   - Or use: `choco install tesseract` (if you have Chocolatey)

## Setup Steps

### 1. Install Dependencies

```bash
go mod download
```

### 2. Create `.env` File

Create a `.env` file in the root directory with:

```env
MONGO_URI=mongodb://localhost:27017
DB_NAME=eduvault
PORT=8080
UPLOAD_DIR=./uploads
```

**Note:** Adjust `MONGO_URI` if your MongoDB is running elsewhere.

### 3. Verify MongoDB Connection

Make sure MongoDB is running:
```bash
# Check if MongoDB is running (Windows)
# MongoDB should be accessible at mongodb://localhost:27017
```

## Running the Server

### Start the Server

```bash
go run cmd/server/main.go
```

**Expected Output:**
```
Connected to MongoDB (mongodb://localhost:27017)
[GIN-debug] Listening and serving HTTP on :8080
```

### If you see errors:

- **"MONGO_URI not set"**: Check your `.env` file exists and has `MONGO_URI`
- **"mongo connect error"**: MongoDB is not running or URI is incorrect
- **Port already in use**: Change `PORT` in `.env` or stop the process using port 8080

## Testing the API

### 1. Test Authentication (Login)

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"test@example.com\",\"password\":\"test123\"}"
```

**Expected Response:**
```json
{
  "token": "dev-token",
  "user": {
    "id": "dev-user-id",
    "name": "Dev User",
    "email": "test@example.com",
    "role": "student"
  }
}
```

### 2. Test File Upload

```bash
curl -X POST http://localhost:8080/api/upload \
  -H "X-User-Id: test-user-123" \
  -F "file=@/path/to/your/certificate.pdf"
```

**Expected Response:**
```json
{
  "certificate_id": "...",
  "status": "processing"
}
```

**Note:** Replace `/path/to/your/certificate.pdf` with an actual file path.

### 3. List Certificates

```bash
curl -X GET http://localhost:8080/api/certificates \
  -H "X-User-Id: test-user-123"
```

### 4. Get Specific Certificate

```bash
curl -X GET http://localhost:8080/api/certificates/{certificate_id} \
  -H "X-User-Id: test-user-123"
```

### 5. Test Faculty Endpoints

```bash
# Get pending certificates
curl -X GET http://localhost:8080/api/faculty/pending \
  -H "X-User-Id: faculty-user-123"

# Verify a certificate
curl -X POST http://localhost:8080/api/faculty/{certificate_id}/verify \
  -H "X-User-Id: faculty-user-123"
```

### 6. Test Admin Endpoints

```bash
# Get analytics
curl -X GET http://localhost:8080/api/admin/analytics \
  -H "X-User-Id: admin-user-123"

# Export to Excel
curl -X POST http://localhost:8080/api/admin/export/excel \
  -H "X-User-Id: admin-user-123"
```

## Quick Health Check Script

Run this PowerShell script to quickly test if the server is responding:

```powershell
# Test if server is running
$response = Invoke-WebRequest -Uri "http://localhost:8080/auth/login" -Method POST -ContentType "application/json" -Body '{"email":"test@test.com","password":"test"}' -UseBasicParsing
Write-Host "Status: $($response.StatusCode)"
Write-Host "Response: $($response.Content)"
```

## Common Issues & Solutions

### Issue: "Tesseract not found"
**Solution:** Install Tesseract OCR and ensure it's in your PATH

### Issue: "Connection refused" on MongoDB
**Solution:** 
- Check if MongoDB service is running
- Verify `MONGO_URI` in `.env` is correct
- Try: `mongodb://127.0.0.1:27017` instead of `localhost`

### Issue: "Port 8080 already in use"
**Solution:** 
- Change `PORT` in `.env` to another port (e.g., `8081`)
- Or stop the process using port 8080

### Issue: Upload directory not found
**Solution:** The server will create `./uploads` automatically, but ensure write permissions

## Using Postman

1. Import the collection from `tests/postman_collection.json` (if available)
2. Set the base URL to `http://localhost:8080`
3. Add `X-User-Id` header to protected endpoints

## Monitoring Logs

Watch the server logs for:
- ✅ "Connected to MongoDB" - Database connection successful
- ✅ "processing cert..." - Worker is processing uploads
- ❌ Any error messages indicating issues

## Next Steps

Once basic endpoints work:
1. Test file upload with actual certificate images
2. Verify OCR extraction is working
3. Test the full workflow: Upload → Processing → Verification







