# Quick Tesseract Installation Script
Write-Host "Installing Tesseract OCR..." -ForegroundColor Cyan

$tesseractUrl = "https://digi.bib.uni-mannheim.de/tesseract/tesseract-ocr-w64-setup-5.5.0.20241201.exe"
$installerPath = "$env:TEMP\tesseract-installer.exe"
$installPath = "C:\Program Files\Tesseract-OCR"

try {
    # Download installer
    Write-Host "Downloading Tesseract installer..." -ForegroundColor Yellow
    Invoke-WebRequest -Uri $tesseractUrl -OutFile $installerPath -UseBasicParsing
    
    # Install silently
    Write-Host "Installing Tesseract (this may take a minute)..." -ForegroundColor Yellow
    Start-Process -FilePath $installerPath -ArgumentList "/S", "/D=$installPath" -Wait
    
    # Add to PATH for current session
    $env:PATH += ";$installPath"
    
    # Add to system PATH permanently
    $currentPath = [Environment]::GetEnvironmentVariable("Path", "Machine")
    if ($currentPath -notlike "*$installPath*") {
        [Environment]::SetEnvironmentVariable("Path", "$currentPath;$installPath", "Machine")
    }
    
    Write-Host "`nTesseract installed successfully!" -ForegroundColor Green
    Write-Host "Please RESTART your terminal/IDE for PATH changes to take effect." -ForegroundColor Yellow
    Write-Host "Then verify with: tesseract --version" -ForegroundColor Cyan
    
} catch {
    Write-Host "`nInstallation failed: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "`nManual installation:" -ForegroundColor Yellow
    Write-Host "1. Download from: https://github.com/UB-Mannheim/tesseract/wiki" -ForegroundColor Cyan
    Write-Host "2. Run the installer" -ForegroundColor Cyan
    Write-Host "3. Add to PATH: C:\Program Files\Tesseract-OCR" -ForegroundColor Cyan
}







