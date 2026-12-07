package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"business-scraping-service/backend/internal/service"
	"business-scraping-service/backend/internal/utils"
)

// APIKeyHandler lets admins create, list and revoke API keys for tools such as the WhatsApp bot.
type APIKeyHandler struct {
	svc *service.APIKeyService
}

func NewAPIKeyHandler(svc *service.APIKeyService) *APIKeyHandler {
	return &APIKeyHandler{svc: svc}
}

func (h *APIKeyHandler) List(w http.ResponseWriter, r *http.Request) {
	keys, err := h.svc.List(r.Context())
	if err != nil {
		respondErr(w, r, err, "Failed to load API keys")
		return
	}
	utils.RespondJSON(w, http.StatusOK, keys)
}

// Create returns the new key in full: the only time it is ever shown.
func (h *APIKeyHandler) Create(w http.ResponseWriter, r *http.Request) {
	actor := actingAdmin(r)
	if actor == nil {
		utils.RespondError(w, http.StatusUnauthorized, "Session required")
		return
	}
	var in service.CreateAPIKeyInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	k, err := h.svc.Create(r.Context(), *actor, in)
	if err != nil {
		respondErr(w, r, err, "Failed to create API key")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	utils.RespondSuccess(w, http.StatusCreated, "API key created; copy it now, it won't be shown again", k)
}

func (h *APIKeyHandler) Revoke(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Invalid key ID")
		return
	}
	if err := h.svc.Revoke(r.Context(), id); err != nil {
		respondErr(w, r, err, "Failed to revoke API key")
		return
	}
	utils.RespondSuccess(w, http.StatusOK, "API key revoked", nil)
}
