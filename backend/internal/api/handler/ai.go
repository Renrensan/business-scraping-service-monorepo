package handler

import (
	"net/http"

	"business-scraping-service/backend/internal/utils"
)

// AIManifest serves the instructions and tool definitions an AI assistant needs to use this API.
// Shown on the dashboard's AI Connect page; a bot can fetch it with its API key.
func (h *ScoringHandler) AIManifest(w http.ResponseWriter, r *http.Request) {
	m, err := h.svc.AIManifest(r.Context())
	if err != nil {
		respondErr(w, r, err, "Failed to build the AI manifest")
		return
	}
	utils.RespondJSON(w, http.StatusOK, m)
}
