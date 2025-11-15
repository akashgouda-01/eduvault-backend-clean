package services

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ConvertPDFToPNG converts first page of PDF to PNG using pdftoppm (poppler).
func ConvertPDFToPNG(pdfPath string) (string, error) {
	if _, err := os.Stat(pdfPath); err != nil {
		return "", fmt.Errorf("pdf not found: %w", err)
	}
	outPrefix := strings.TrimSuffix(filepath.Join(os.TempDir(), filepath.Base(pdfPath)), filepath.Ext(pdfPath))
	cmd := exec.Command("pdftoppm", "-png", "-singlefile", pdfPath, outPrefix)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("pdftoppm failed: %v - %s", err, stderr.String())
	}
	outPath := outPrefix + ".png"
	if _, err := os.Stat(outPath); err != nil {
		return "", fmt.Errorf("converted png not found: %s", outPath)
	}
	return outPath, nil
}
