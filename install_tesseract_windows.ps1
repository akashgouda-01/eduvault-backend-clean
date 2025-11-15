# Install Tesseract OCR for Windows
# This script helps install Tesseract OCR which is required for gosseract

Write-Host "Tesseract OCR Installation Guide for Windows" -ForegroundColor Cyan
Write-Host ""

# Check if Chocolatey is installed
$chocoInstalled = Get-Command choco -ErrorAction SilentlyContinue

if ($chocoInstalled) {
    Write-Host "Chocolatey detected! Installing Tesseract..." -ForegroundColor Green
    choco install tesseract -y
    Write-Host ""
    Write-Host "Tesseract installed! Please restart your terminal and try building again." -ForegroundColor Green
} else {
    Write-Host "Chocolatey not found. Manual installation required:" -ForegroundColor Yellow
    Write-Host ""
    Write-Host "Option 1: Install via Chocolatey (Recommended)" -ForegroundColor Cyan
    Write-Host "  1. Install Chocolatey: https://chocolatey.org/install"
    Write-Host "  2. Run: choco install tesseract -y"
    Write-Host ""
    Write-Host "Option 2: Manual Installation" -ForegroundColor Cyan
    Write-Host "  1. Download Tesseract from: https://github.com/UB-Mannheim/tesseract/wiki"
    Write-Host "  2. Install the .exe installer"
    Write-Host "  3. Add Tesseract to PATH (usually: C:\Program Files\Tesseract-OCR)"
    Write-Host ""
    Write-Host "Option 3: Use vcpkg" -ForegroundColor Cyan
    Write-Host "  vcpkg install tesseract:x64-windows"
    Write-Host ""
    Write-Host "After installation, verify with: tesseract --version" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "Note: Leptonica is included with Tesseract installer." -ForegroundColor Gray







