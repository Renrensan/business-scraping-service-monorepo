package model

import (
	"time"

	"github.com/google/uuid"
)

type SessionData struct {
	AdminID      uuid.UUID `json:"admin_id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	Token        string    `json:"token"`
	CreatedAt    time.Time `json:"created_at"`
	LastActiveAt time.Time `json:"last_active_at"`

	// Set when the request was made with an API key instead of a login session.
	APIKeyID     *uuid.UUID `json:"api_key_id,omitempty"`
	APIKeyName   string     `json:"api_key_name,omitempty"`
	APIKeyAccess string     `json:"api_key_access,omitempty"`
}
