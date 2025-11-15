package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

type AIFields struct {
	Name             string                 `json:"name"`
	Institution      string                 `json:"institution"`
	CertificateTitle string                 `json:"certificate_title"`
	IssuedDate       string                 `json:"issued_date"`
	Confidence       float64                `json:"confidence"`
	Notes            string                 `json:"notes"`
	RawModelResponse string                 `json:"-"`
	_extra           map[string]interface{} `json:"-"`
}

func ExtractStructuredFields(rawText string) (map[string]interface{}, error) {
	mode := strings.TrimSpace(strings.ToLower(os.Getenv("AI_MODE")))
	if mode == "local" {
		// local model not implemented in this skeleton; fallback to stub
		return heuristicParse(rawText), nil
	}
	return callHF(rawText)
}

func callHF(rawText string) (map[string]interface{}, error) {
	apiKey := strings.TrimSpace(os.Getenv("HF_API_KEY"))
	if apiKey == "" {
		return nil, errors.New("HF_API_KEY unset")
	}
	model := os.Getenv("HF_MODEL")
	if model == "" {
		model = "google/flan-t5-small"
	}
	prompt := buildPrompt(rawText)

	url := "https://router.huggingface.co/hf-inference"
	payload := map[string]interface{}{
		"model":  model,
		"inputs": prompt,
		"parameters": map[string]interface{}{
			"max_new_tokens": 256,
			"temperature":    0.0,
		},
	}
	bodyBytes, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", url, bytes.NewReader(bodyBytes))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("hf error status=%d body=%s", resp.StatusCode, string(respBytes))
	}

	// Try to extract JSON substring
	textResp := string(respBytes)
	if m := extractJSON(textResp); m != "" {
		var generic map[string]interface{}
		if err := json.Unmarshal([]byte(m), &generic); err == nil {
			return generic, nil
		}
	}
	// Try parse as array [{"generated_text":"..."}]
	var arr []map[string]interface{}
	if err := json.Unmarshal(respBytes, &arr); err == nil && len(arr) > 0 {
		if g, ok := arr[0]["generated_text"].(string); ok {
			if m := extractJSON(g); m != "" {
				var generic map[string]interface{}
				if err := json.Unmarshal([]byte(m), &generic); err == nil {
					return generic, nil
				}
			}
		}
	}
	// Fallback: try to parse top-level map values for JSON string content
	var top map[string]interface{}
	if err := json.Unmarshal(respBytes, &top); err == nil {
		for _, v := range top {
			if s, ok := v.(string); ok {
				if m := extractJSON(s); m != "" {
					var generic map[string]interface{}
					if err := json.Unmarshal([]byte(m), &generic); err == nil {
						return generic, nil
					}
				}
			}
		}
	}
	// as ultimate fallback, return heuristic parse
	return heuristicParse(rawText), nil
}

func extractJSON(s string) string {
	re := regexp.MustCompile(`\{[\s\S]*\}`)
	m := re.FindString(s)
	return m
}

func heuristicParse(raw string) map[string]interface{} {
	out := map[string]interface{}{
		"name":              "",
		"institution":       "",
		"certificate_title": "",
		"issued_date":       "",
		"confidence":        0.0,
		"notes":             "heuristic fallback",
	}
	// naive heuristics: find lines with "Name", "Institution", "Date"
	lines := strings.Split(raw, "\n")
	for _, ln := range lines {
		l := strings.TrimSpace(ln)
		if strings.HasPrefix(strings.ToLower(l), "name") && out["name"] == "" {
			out["name"] = strings.TrimSpace(strings.TrimPrefix(l, "Name:"))
		}
		if strings.Contains(strings.ToLower(l), "institute") && out["institution"] == "" {
			out["institution"] = l
		}
		if (strings.Contains(l, "202") || strings.Contains(l, "20")) && out["issued_date"] == "" {
			out["issued_date"] = l
		}
	}
	return out
}

func buildPrompt(rawText string) string {
	return fmt.Sprintf(`Extract the following fields from the certificate text below and RETURN ONLY a JSON object EXACTLY in this format (no extra commentary):

{
  "name": "<student full name or empty string>",
  "institution": "<issuing institution or empty string>",
  "certificate_title": "<title of certificate or empty string>",
  "issued_date": "<YYYY-MM-DD or best guess>",
  "confidence": 0.0,
  "notes": "<short note, <= 80 chars>"
}

Text:
---BEGIN TEXT---
%s
---END TEXT---

Rules:
- If you cannot find a field, return an empty string for it and set confidence to 0.0.
- confidence should be a number between 0.0 and 1.0 representing how confident you are.
- Output must be valid JSON only.`, rawText)
}
