package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"business-scraping-service/backend/internal/model"
)

// APIKeyRepository stores API keys (hashes only).
type APIKeyRepository struct {
	db *pgxpool.Pool
}

func NewAPIKeyRepository(db *pgxpool.Pool) *APIKeyRepository {
	return &APIKeyRepository{db: db}
}

const apiKeyColumns = `k.id, k.admin_id, a.username, k.name, k.prefix, k.access, k.created_at,
	k.expires_at, k.last_used_at, k.last_used_ip, k.revoked_at`

func scanAPIKey(row pgx.Row) (*model.APIKey, error) {
	var k model.APIKey
	err := row.Scan(&k.ID, &k.AdminID, &k.AdminName, &k.Name, &k.Prefix, &k.Access, &k.CreatedAt,
		&k.ExpiresAt, &k.LastUsedAt, &k.LastUsedIP, &k.RevokedAt)
	if err != nil {
		return nil, err
	}
	return &k, nil
}

// Create stores a new key under its hash and fills in the id and created_at.
func (r *APIKeyRepository) Create(ctx context.Context, k *model.APIKey, keyHash string) error {
	return r.db.QueryRow(ctx, `
		INSERT INTO api_keys (admin_id, name, prefix, key_hash, access, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at`,
		k.AdminID, k.Name, k.Prefix, keyHash, k.Access, k.ExpiresAt,
	).Scan(&k.ID, &k.CreatedAt)
}

// List returns every key, newest first, revoked ones included (so the dashboard can show them).
func (r *APIKeyRepository) List(ctx context.Context) ([]*model.APIKey, error) {
	rows, err := r.db.Query(ctx, `SELECT `+apiKeyColumns+`
		FROM api_keys k JOIN admin_users a ON a.id = k.admin_id
		ORDER BY k.revoked_at IS NOT NULL, k.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	keys := []*model.APIKey{}
	for rows.Next() {
		k, err := scanAPIKey(rows)
		if err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	return keys, rows.Err()
}

// ActiveKey is a usable key with the admin it acts as.
type ActiveKey struct {
	Key   *model.APIKey
	Admin model.AdminUser
}

// GetActiveByHash returns the key with this hash if it is not revoked, not expired and its admin
// is active; otherwise nil.
func (r *APIKeyRepository) GetActiveByHash(ctx context.Context, keyHash string) (*ActiveKey, error) {
	var email string
	row := r.db.QueryRow(ctx, `SELECT `+apiKeyColumns+`, a.email
		FROM api_keys k JOIN admin_users a ON a.id = k.admin_id
		WHERE k.key_hash = $1 AND k.revoked_at IS NULL
		  AND (k.expires_at IS NULL OR k.expires_at > NOW())
		  AND a.is_active`, keyHash)
	var k model.APIKey
	err := row.Scan(&k.ID, &k.AdminID, &k.AdminName, &k.Name, &k.Prefix, &k.Access, &k.CreatedAt,
		&k.ExpiresAt, &k.LastUsedAt, &k.LastUsedIP, &k.RevokedAt, &email)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &ActiveKey{Key: &k, Admin: model.AdminUser{ID: k.AdminID, Username: k.AdminName, Email: email, IsActive: true}}, nil
}

// TouchUsed records when and from where a key was last used, at most once a minute per key
// so a busy bot doesn't write on every request.
func (r *APIKeyRepository) TouchUsed(ctx context.Context, id uuid.UUID, ip string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE api_keys SET last_used_at = NOW(), last_used_ip = $2
		WHERE id = $1 AND (last_used_at IS NULL OR last_used_at < NOW() - INTERVAL '1 minute' OR last_used_ip <> $2)`,
		id, ip)
	return err
}

// Revoke stops a key from working. It reports false if there is no such key or it was already revoked.
func (r *APIKeyRepository) Revoke(ctx context.Context, id uuid.UUID) (bool, error) {
	tag, err := r.db.Exec(ctx, `UPDATE api_keys SET revoked_at = $2 WHERE id = $1 AND revoked_at IS NULL`, id, time.Now().UTC())
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}
