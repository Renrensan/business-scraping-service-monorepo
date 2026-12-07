package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"business-scraping-service/backend/internal/apperr"
	"business-scraping-service/backend/internal/model"
	"business-scraping-service/backend/internal/repository"
)

// APIKeyPrefix starts every API key, so a key is recognisable (and a session token never is).
const APIKeyPrefix = "bsk_"

// apiKeyShownPrefixLen is how much of the key the dashboard shows to tell keys apart.
const apiKeyShownPrefixLen = len(APIKeyPrefix) + 8

// APIKeyService creates, checks and revokes API keys.
type APIKeyService struct {
	repo *repository.APIKeyRepository
}

func NewAPIKeyService(repo *repository.APIKeyRepository) *APIKeyService {
	return &APIKeyService{repo: repo}
}

type CreateAPIKeyInput struct {
	Name          string `json:"name"`
	Access        string `json:"access"`          // read | read_write (default)
	ExpiresInDays int    `json:"expires_in_days"` // 0 = never
}

// IsAPIKey reports whether a bearer token is an API key rather than a session token.
func IsAPIKey(token string) bool { return strings.HasPrefix(token, APIKeyPrefix) }

func hashAPIKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

// Create makes a key for the admin. The returned key is the only copy: it is not stored.
func (s *APIKeyService) Create(ctx context.Context, adminID uuid.UUID, in CreateAPIKeyInput) (*model.CreatedAPIKey, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, apperr.Invalid("give the key a name, e.g. \"WA bot – Ayu\"")
	}
	if len(name) > 100 {
		return nil, apperr.Invalid("the name is too long (100 characters at most)")
	}
	access := in.Access
	if access == "" {
		access = model.APIKeyAccessReadWrite
	}
	if access != model.APIKeyAccessRead && access != model.APIKeyAccessReadWrite {
		return nil, apperr.Invalid("access must be read or read_write")
	}
	if in.ExpiresInDays < 0 || in.ExpiresInDays > 3650 {
		return nil, apperr.Invalid("expiry must be between 1 and 3650 days, or 0 for never")
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, fmt.Errorf("generating key: %w", err)
	}
	key := APIKeyPrefix + base64.RawURLEncoding.EncodeToString(raw)

	k := &model.APIKey{AdminID: adminID, Name: name, Prefix: key[:apiKeyShownPrefixLen], Access: access}
	if in.ExpiresInDays > 0 {
		t := time.Now().UTC().AddDate(0, 0, in.ExpiresInDays)
		k.ExpiresAt = &t
	}
	if err := s.repo.Create(ctx, k, hashAPIKey(key)); err != nil {
		return nil, fmt.Errorf("saving key: %w", err)
	}
	return &model.CreatedAPIKey{APIKey: *k, Key: key}, nil
}

func (s *APIKeyService) List(ctx context.Context) ([]*model.APIKey, error) {
	return s.repo.List(ctx)
}

func (s *APIKeyService) Revoke(ctx context.Context, id uuid.UUID) error {
	ok, err := s.repo.Revoke(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return apperr.NotFound("key not found or already revoked")
	}
	return nil
}

// Authenticate turns an API key into the session of the admin it acts as, or nil if the key is
// unknown, revoked, expired, or its admin is inactive.
func (s *APIKeyService) Authenticate(ctx context.Context, key, ip string) (*model.SessionData, error) {
	ak, err := s.repo.GetActiveByHash(ctx, hashAPIKey(key))
	if err != nil || ak == nil {
		return nil, err
	}
	// Recording last use must not slow down or fail the request.
	go func(id uuid.UUID) {
		tctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := s.repo.TouchUsed(tctx, id, ip); err != nil {
			slog.Warn("failed to record API key use", "key", ak.Key.Prefix, "error", err)
		}
	}(ak.Key.ID)

	id := ak.Key.ID
	now := time.Now().UTC()
	return &model.SessionData{
		AdminID:      ak.Admin.ID,
		Username:     ak.Admin.Username,
		Email:        ak.Admin.Email,
		CreatedAt:    ak.Key.CreatedAt,
		LastActiveAt: now,
		APIKeyID:     &id,
		APIKeyName:   ak.Key.Name,
		APIKeyAccess: ak.Key.Access,
	}, nil
}

// apiKeyBlocked are areas an API key can never reach, whatever its access: managing people,
// keys and logins, and the audit log.
var apiKeyBlocked = []string{"/admins", "/audit", "/auth", "/api-keys"}

// APIKeyAllows reports whether a key with this access may make the request, and if not, why.
// path is the route without its /api/v1 (or /v1, /api) prefix.
//
//   - No key can delete anything.
//   - No key can manage admins, API keys, logins, or read the audit log (GET /auth/me is allowed,
//     so a tool can check which key it is using).
//   - No key can change system settings (Google key, budget, schedule); it can read them and
//     start a scrape run.
//   - A read key can only read.
func APIKeyAllows(access, method, path string) (bool, string) {
	isRead := method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions
	if method == http.MethodDelete {
		return false, "API keys can't delete; do this in the dashboard"
	}
	if path == "/auth/me" && isRead {
		return true, ""
	}
	for _, p := range apiKeyBlocked {
		if path == p || strings.HasPrefix(path, p+"/") {
			return false, "API keys can't use " + p
		}
	}
	if isRead {
		return true, ""
	}
	if access != model.APIKeyAccessReadWrite {
		return false, "this API key is read-only"
	}
	if strings.HasPrefix(path, "/system/") && path != "/system/trigger-scrape" {
		return false, "API keys can't change system settings"
	}
	return true, ""
}
