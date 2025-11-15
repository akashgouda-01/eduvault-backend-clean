# Fix: Tesseract/Leptonica Compilation Error

## Problem
```
tessbridge.cpp:5:10: fatal error: leptonica/allheaders.h: No such file or directory
```

This error occurs because `gosseract` (the Go Tesseract wrapper) requires:
1. **Tesseract OCR** installed
2. **Leptonica** library (usually bundled with Tesseract)
3. **C++ compiler** (for CGO)

## Solution Options

### Option 1: Install Tesseract (Recommended)

#### Using Chocolatey (Easiest)
```powershell
# Install Chocolatey if not installed
# Visit: https://chocolatey.org/install

# Install Tesseract
choco install tesseract -y
```

#### Manual Installation
1. Download Tesseract installer from: https://github.com/UB-Mannheim/tesseract/wiki
2. Run the installer
3. **Important:** Add Tesseract to your PATH:
   - Usually installed to: `C:\Program Files\Tesseract-OCR`
   - Add to PATH: `C:\Program Files\Tesseract-OCR`
   - Add include path: `C:\Program Files\Tesseract-OCR\include`
   - Add lib path: `C:\Program Files\Tesseract-OCR\lib`

#### Verify Installation
```powershell
tesseract --version
```

### Option 2: Set Environment Variables

If Tesseract is installed but not found, set these environment variables:

```powershell
# Set Tesseract paths (adjust if installed elsewhere)
$env:CGO_CFLAGS = "-IC:/Program Files/Tesseract-OCR/include"
$env:CGO_LDFLAGS = "-LC:/Program Files/Tesseract-OCR/lib -ltesseract -llept"
$env:PATH += ";C:/Program Files/Tesseract-OCR"
```

Or create a `.env.build` file and source it before building.

### Option 3: Temporary Workaround (Skip OCR)

If you don't need OCR functionality immediately, you can temporarily disable it:

1. Comment out OCR usage in `internal/services/ocr.go`
2. Or use build tags to conditionally compile

### Option 4: Use Docker (Alternative)

If installation is problematic, consider running in Docker with Tesseract pre-installed.

## After Installation

1. **Restart your terminal/IDE** (important for PATH changes)
2. **Clean Go build cache:**
   ```powershell
   go clean -cache
   go clean -modcache
   ```
3. **Try building again:**
   ```powershell
   go build ./cmd/server
   ```

## Verify CGO Can Find Tesseract

Test if CGO can find the headers:

```powershell
# Check if headers exist
Test-Path "C:\Program Files\Tesseract-OCR\include\tesseract\capi.h"
Test-Path "C:\Program Files\Tesseract-OCR\include\leptonica\allheaders.h"
```

## Common Issues

### Issue: "Still can't find headers after installation"
**Solution:** 
- Restart terminal/IDE
- Check PATH includes Tesseract bin directory
- Set `CGO_CFLAGS` and `CGO_LDFLAGS` explicitly

### Issue: "C++ compiler not found"
**Solution:**
- Install Visual Studio Build Tools
- Or install MinGW-w64
- Or install TDM-GCC

### Issue: "Want to skip OCR for now"
**Solution:** See Option 3 above, or modify `internal/services/ocr.go` to return a stub.

## Quick Fix Script

Run the provided `install_tesseract_windows.ps1` script for automated installation (if Chocolatey is available).







