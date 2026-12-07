package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"business-scraping-service/backend/internal/model"
	"business-scraping-service/backend/internal/utils"
)

// keyRouter mounts routes like the real router, behind a stand-in for AuthMiddleware that has
// already accepted an API key with the given access and then applies the same access check.
func keyRouter(access string) http.Handler {
	r := chi.NewRouter()
	routes := func(api chi.Router) {
		api.Group(func(p chi.Router) {
			p.Use(func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					id := uuid.New()
					s := &model.SessionData{AdminID: uuid.New(), Username: "adiztraa", APIKeyID: &id, APIKeyName: "WA bot", APIKeyAccess: access}
					if ok, why := apiKeyMayCall(r, s); !ok {
						utils.RespondError(w, http.StatusForbidden, why)
						return
					}
					next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), SessionContextKey, s)))
				})
			})
			ok := func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }
			p.Get("/businesses", ok)
			p.Get("/businesses/{id}", ok)
			p.Patch("/businesses/{id}/contacted", ok)
			p.Post("/businesses/{id}/contacts", ok)
			p.Delete("/businesses/{id}", ok)
			p.Delete("/businesses/{id}/contacts/{contactID}", ok)
			p.Get("/admins", ok)
			p.Post("/admins", ok)
			p.Get("/audit", ok)
			p.Get("/auth/me", ok)
			p.Post("/auth/change-password", ok)
			p.Get("/api-keys", ok)
			p.Post("/api-keys", ok)
			p.Get("/system/settings", ok)
			p.Post("/system/api-key", ok)
			p.Post("/system/trigger-scrape", ok)
			p.Get("/export/csv", ok)
		})
	}
	r.Route("/api/v1", routes)
	r.Route("/v1", routes)
	r.Route("/api", routes)
	r.Group(routes)
	return r
}

func TestAPIKeyAccess(t *testing.T) {
	lead := uuid.New().String()
	cases := []struct {
		access, method, path string
		want                 int
	}{
		// read_write: everything except deletes, admin/key/audit areas and system settings
		{"read_write", "GET", "/v1/businesses?score_profile=GuestChatPro&tiers=hot&contacted=false", 200},
		{"read_write", "GET", "/businesses/" + lead, 200},
		{"read_write", "PATCH", "/api/v1/businesses/" + lead + "/contacted", 200},
		{"read_write", "POST", "/api/businesses/" + lead + "/contacts", 200},
		{"read_write", "GET", "/v1/auth/me", 200},
		{"read_write", "GET", "/v1/system/settings", 200},
		{"read_write", "POST", "/v1/system/trigger-scrape", 200},
		{"read_write", "GET", "/v1/export/csv", 200},
		{"read_write", "DELETE", "/v1/businesses/" + lead, 403},
		{"read_write", "DELETE", "/v1/businesses/" + lead + "/contacts/" + lead, 403},
		{"read_write", "GET", "/v1/admins", 403},
		{"read_write", "POST", "/admins", 403},
		{"read_write", "GET", "/api/v1/audit", 403},
		{"read_write", "POST", "/v1/auth/change-password", 403},
		{"read_write", "GET", "/v1/api-keys", 403},
		{"read_write", "POST", "/v1/api-keys", 403},
		{"read_write", "POST", "/v1/system/api-key", 403},
		// read: GETs only
		{"read", "GET", "/v1/businesses", 200},
		{"read", "PATCH", "/v1/businesses/" + lead + "/contacted", 403},
		{"read", "POST", "/v1/system/trigger-scrape", 403},
		{"read", "GET", "/v1/admins", 403},
		// path tricks reach no handler, or are still checked against the route they match
		{"read_write", "GET", "/v1/admins/", 404},
		{"read_write", "GET", "/v1//admins", 404},
		{"read_write", "GET", "/v1/%61dmins", 404},
		{"read_write", "GET", "/api/v1/../admins", 404},
	}
	for _, c := range cases {
		h := keyRouter(c.access)
		req := httptest.NewRequest(c.method, "http://x"+c.path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		// A 404 for a path trick is fine: the point is that it never reaches the admin handler.
		if rec.Code != c.want {
			t.Errorf("%s %s %s: got %d, want %d (%s)", c.access, c.method, c.path, rec.Code, c.want, rec.Body.String())
		}
	}
}
