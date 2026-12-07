package service

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"business-scraping-service/backend/internal/model"
	"business-scraping-service/backend/internal/repository"
)

// A key works as its admin until it is revoked, expires, or the admin is deactivated; only its
// hash is stored.
func TestAPIKeys_CreateAuthenticateRevoke(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := repository.InitDB(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	for _, q := range []string{`DELETE FROM api_keys`, `DELETE FROM admin_users`} {
		if _, err := pool.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	admins := repository.NewAdminRepository(pool)
	ayu := &model.AdminUser{Username: "ayu", Email: "ayu@example.com", PasswordHash: "x", IsActive: true}
	if err := admins.Create(ctx, ayu); err != nil {
		t.Fatal(err)
	}
	svc := NewAPIKeyService(repository.NewAPIKeyRepository(pool))

	if _, err := svc.Create(ctx, ayu.ID, CreateAPIKeyInput{Name: "  "}); err == nil {
		t.Error("blank name accepted")
	}
	if _, err := svc.Create(ctx, ayu.ID, CreateAPIKeyInput{Name: "x", Access: "admin"}); err == nil {
		t.Error("unknown access accepted")
	}

	k, err := svc.Create(ctx, ayu.ID, CreateAPIKeyInput{Name: "WA bot – Ayu", ExpiresInDays: 30})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(k.Key, "bsk_") || len(k.Key) < 40 || !strings.HasPrefix(k.Key, k.Prefix) || k.Access != "read_write" {
		t.Fatalf("created key: %+v", k)
	}
	if k.ExpiresAt == nil || time.Until(*k.ExpiresAt) < 29*24*time.Hour {
		t.Errorf("expiry: %v", k.ExpiresAt)
	}
	var stored int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM api_keys WHERE key_hash = $1 OR prefix = $1`, k.Key).Scan(&stored)
	if stored != 0 {
		t.Error("the full key is stored")
	}

	s, err := svc.Authenticate(ctx, k.Key, "10.0.0.7")
	if err != nil || s == nil {
		t.Fatalf("authenticate: %v %v", s, err)
	}
	if s.AdminID != ayu.ID || s.Username != "ayu" || s.APIKeyID == nil || *s.APIKeyID != k.ID || s.APIKeyName != "WA bot – Ayu" || s.APIKeyAccess != "read_write" {
		t.Errorf("session: %+v", s)
	}
	if s, _ := svc.Authenticate(ctx, k.Key+"x", ""); s != nil {
		t.Error("wrong key accepted")
	}

	// last use is recorded in the background
	deadline := time.Now().Add(3 * time.Second)
	for {
		list, _ := svc.List(ctx)
		if len(list) == 1 && list[0].LastUsedAt != nil && list[0].LastUsedIP == "10.0.0.7" && list[0].AdminName == "ayu" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("last use not recorded: %+v", list[0])
		}
		time.Sleep(50 * time.Millisecond)
	}

	// deactivated admin: the key stops working, and works again when reactivated
	_, _ = pool.Exec(ctx, `UPDATE admin_users SET is_active = false WHERE id = $1`, ayu.ID)
	if s, _ := svc.Authenticate(ctx, k.Key, ""); s != nil {
		t.Error("key of a deactivated admin accepted")
	}
	_, _ = pool.Exec(ctx, `UPDATE admin_users SET is_active = true WHERE id = $1`, ayu.ID)

	// expired
	_, _ = pool.Exec(ctx, `UPDATE api_keys SET expires_at = NOW() - INTERVAL '1 second' WHERE id = $1`, k.ID)
	if s, _ := svc.Authenticate(ctx, k.Key, ""); s != nil {
		t.Error("expired key accepted")
	}
	_, _ = pool.Exec(ctx, `UPDATE api_keys SET expires_at = NULL WHERE id = $1`, k.ID)
	if s, _ := svc.Authenticate(ctx, k.Key, ""); s == nil {
		t.Error("key without expiry rejected")
	}

	// revoked
	if err := svc.Revoke(ctx, k.ID); err != nil {
		t.Fatal(err)
	}
	if s, _ := svc.Authenticate(ctx, k.Key, ""); s != nil {
		t.Error("revoked key accepted")
	}
	if err := svc.Revoke(ctx, k.ID); err == nil {
		t.Error("revoking twice should say not found")
	}
}
