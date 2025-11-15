package ocr

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func ExtractText(filePath string) (string, error) {
	tmpOut := filePath + "_ocr"

	cmd := exec.Command("tesseract", filePath, tmpOut, "--dpi", "300", "--psm", "6")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("tesseract error: %v, output: %s", err, string(out))
	}

	data, err := os.ReadFile(tmpOut + ".txt")
	if err != nil {
		return "", err
	}

	os.Remove(tmpOut + ".txt")

	return strings.TrimSpace(string(data)), nil
}
