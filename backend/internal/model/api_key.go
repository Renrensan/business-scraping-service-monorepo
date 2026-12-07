package model

import (
	"time"

	"github.com/google/uuid"
)

// API key access levels. No level can delete: keys are for tools, and deleting stays with people.
const (
	APIKeyAccessRead      = "read"       // GET only
	APIKeyAccessReadWrite = "read_write" // everything except deletes and admin/system settings
)

// APIKey is a key as listed in the dashboard. The key itself is never stored or returned again.
type APIKey struct {
	ID         uuid.UUID  `json:"id"`
	AdminID    uuid.UUID  `json:"admin_id"`
	AdminName  string     `json:"admin_name"`
	Name       string     `json:"name"`
	Prefix     string     `json:"prefix"`
	Access     string     `json:"access"`
	CreatedAt  time.Time  `json:"created_at"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	LastUsedIP string     `json:"last_used_ip"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
}

// CreatedAPIKey is returned once, on creation: the only time the full key is shown.
type CreatedAPIKey struct {
	APIKey
	Key string `json:"key"`
}
