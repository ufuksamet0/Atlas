package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// Read-only ops assist via Muse Spark (never mutates deploys).
func Assist(ctx context.Context, prompt string) (string, string, error) {
	base := strings.TrimRight(firstNonEmpty(os.Getenv("AI_BASE_URL"), "https://api.meta.ai/v1"), "/")
	key := strings.TrimSpace(os.Getenv("AI_API_KEY"))
	model := strings.TrimSpace(os.Getenv("AI_MODEL"))
	if model == "" {
		model = "Muse Spark 1.2 Contributor"
	}
	if base == "" || model == "" {
		return "", "", fmt.Errorf("AI provider not configured")
	}
	payload := map[string]any{"model": model, "max_tokens": 512,
		"messages": []any{
			map[string]string{"role": "system", "content": "You are a read-only deploy advisor. Summarize capacity and risk. Never claim to deploy, rollback or mutate. Return plain text."},
			map[string]string{"role": "user", "content": prompt},
		}}
	raw, _ := json.Marshal(payload)
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "POST", base+"/chat/completions", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", model, fmt.Errorf("upstream unavailable")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", model, fmt.Errorf("provider HTTP %d", resp.StatusCode)
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Model string `json:"model"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 1<<20)).Decode(&out); err != nil || len(out.Choices) == 0 {
		return "", model, fmt.Errorf("bad upstream body")
	}
	used := out.Model
	if used == "" {
		used = model
	}
	return out.Choices[0].Message.Content, used, nil
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}
