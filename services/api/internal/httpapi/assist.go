package httpapi

import (
	"encoding/json"
	"net/http"

	"atlas/api/internal/ai"
)

func (s *Server) handleOpsAssist(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Prompt string `json:"prompt"`
	}
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in)
	if in.Prompt == "" || len(in.Prompt) > 4000 {
		writeProblem(w, cid(r), 422, "Unprocessable", "prompt 1..4000 chars required")
		return
	}
	text, model, err := ai.Assist(r.Context(), in.Prompt)
	if err != nil {
		writeProblem(w, cid(r), 503, "Unavailable", "AI provider unavailable (stub fallback labeled)")
		return
	}
	writeJSON(w, 200, map[string]any{"assistant": text, "model": model, "mutated": false}, cid(r))
}
