# Quick Tesseract Installation (2 minutes)

## Fastest Method:

1. **Download:** https://github.com/UB-Mannheim/tesseract/wiki
   - Click "tesseract-ocr-w64-setup-5.5.0.20241201.exe" (or latest version)
   - Direct link usually: https://digi.bib.uni-mannheim.de/tesseract/

2. **Install:**
   - Run the downloaded .exe
   - **IMPORTANT:** Check "Add to PATH" during installation
   - Or install to: `C:\Program Files\Tesseract-OCR`

3. **Restart Terminal/IDE** (required for PATH)

4. **Verify:**
   ```powershell
   tesseract --version
   ```

## Alternative: Skip OCR for Now

Your code will compile and run without Tesseract. OCR will return an error when used, but all other features work.







