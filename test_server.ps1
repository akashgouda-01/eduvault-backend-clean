# Quick Server Health Check Script for Windows
# Run this after starting the server to verify it's working

Write-Host "Testing EduVault Backend Server..." -ForegroundColor Cyan
Write-Host ""

$baseUrl = "http://localhost:8080"

# Test 1: Login endpoint
Write-Host "1. Testing Login endpoint..." -ForegroundColor Yellow
try {
    $loginBody = @{
        email = "test@example.com"
        password = "test123"
    } | ConvertTo-Json

    $response = Invoke-RestMethod -Uri "$baseUrl/auth/login" -Method POST -ContentType "application/json" -Body $loginBody -ErrorAction Stop
    Write-Host "   ✓ Login successful!" -ForegroundColor Green
    Write-Host "   Response: $($response | ConvertTo-Json -Compress)" -ForegroundColor Gray
} catch {
    Write-Host "   ✗ Login failed: $($_.Exception.Message)" -ForegroundColor Red
}

Write-Host ""

# Test 2: Protected endpoint (with dev auth)
Write-Host "2. Testing protected endpoint (List Certificates)..." -ForegroundColor Yellow
try {
    $headers = @{
        "X-User-Id" = "test-user-123"
    }
    $response = Invoke-RestMethod -Uri "$baseUrl/api/certificates" -Method GET -Headers $headers -ErrorAction Stop
    Write-Host "   ✓ Protected endpoint accessible!" -ForegroundColor Green
    Write-Host "   Response: $($response | ConvertTo-Json -Compress)" -ForegroundColor Gray
} catch {
    Write-Host "   ✗ Protected endpoint failed: $($_.Exception.Message)" -ForegroundColor Red
}

Write-Host ""

# Test 3: Server health (check if running)
Write-Host "3. Checking server status..." -ForegroundColor Yellow
try {
    $response = Invoke-WebRequest -Uri "$baseUrl/auth/login" -Method POST -ContentType "application/json" -Body '{"email":"health@check.com","password":"check"}' -UseBasicParsing -ErrorAction Stop
    if ($response.StatusCode -eq 200) {
        Write-Host "   ✓ Server is running and responding!" -ForegroundColor Green
    }
} catch {
    Write-Host "   ✗ Server is not responding: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "   Make sure the server is running with: go run cmd/server/main.go" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "Testing complete!" -ForegroundColor Cyan







