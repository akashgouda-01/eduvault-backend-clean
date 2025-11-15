package services

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/disintegration/imaging"
)

// ExtractText runs simple preprocessing and OCR, returning extracted text or error.
func ExtractText(imgPath string) (string, error) {
	if _, err := os.Stat(imgPath); err != nil {
		return "", fmt.Errorf("file not found: %w", err)
	}

	img, err := imaging.Open(imgPath)
	if err != nil {
		return "", fmt.Errorf("open image failed: %w", err)
	}

	gray := imaging.Grayscale(img)
	if gray.Bounds().Dx() < 1200 {
		gray = imaging.Resize(gray, gray.Bounds().Dx()*2, 0, imaging.Lanczos)
	}
	gray = imaging.Sharpen(gray, 0.6)

	tmp := filepath.Join(os.TempDir(), "eduvault_ocr_tmp.png")
	if err := imaging.Save(gray, tmp); err != nil {
		return "", fmt.Errorf("save tmp failed: %w", err)
	}
	defer os.Remove(tmp)

	// OCR functionality temporarily disabled - requires Tesseract development headers
	// To enable: Install Tesseract with development headers and uncomment gosseract usage
	return "", fmt.Errorf("OCR functionality is currently disabled. Install Tesseract OCR development headers to enable. File processed: %s", tmp)
}

// HeuristicExtractFields does a simple parse on rawText to find name & date.
// Returns a map of fields (best-effort).
func HeuristicExtractFields(rawText string) map[string]interface{} {
	out := map[string]interface{}{}
	// try find line with "Name" or "This is to certify" or Capitalized phrases
	lines := regexp.MustCompile(`\r?\n`).Split(rawText, -1)
	// find first sufficiently long line that looks like a name (2 words, capitalized)
	nameRe := regexp.MustCompile(`^[A-Z][a-z]+(?:\s+[A-Z][a-z]+)+`)
	dateRe := regexp.MustCompile(`\b(\d{1,2}[-/]\d{1,2}[-/]\d{2,4}|\d{4}[-/]\d{1,2}[-/]\d{1,2}|\b\d{1,2}\s+[A-Za-z]{3,9}\s+\d{4})\b`)
	for _, ln := range lines {
		ln = strings.TrimSpace(ln)
		if ln == "" {
			continue
		}
		if _, ok := out["name"]; !ok {
			if m := nameRe.FindString(ln); m != "" && len(strings.Fields(m)) <= 4 {
				out["name"] = m
			}
		}
		if _, ok := out["date"]; !ok {
			if m := dateRe.FindString(ln); m != "" {
				out["date"] = m
			}
		}
		if len(out) >= 2 {
			break
		}
	}
	// fallback: raw snippet
	if _, ok := out["name"]; !ok {
		// pick longest line
		longest := ""
		for _, ln := range lines {
			if len(ln) > len(longest) {
				longest = strings.TrimSpace(ln)
			}
		}
		if longest != "" {
			out["candidate"] = longest
		}
	}
	return out
}
