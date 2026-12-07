package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"business-scraping-service/backend/internal/model"
	"business-scraping-service/backend/internal/service"
	"business-scraping-service/backend/internal/utils"
)

// SessionContextKey holds the request's session in its context.
const SessionContextKey contextKey = "session_data"

// SessionCookieName is the cookie that carries the session token.
const SessionCookieName = "bizscrape_session"

// AuthMiddleware accepts a login session (cookie or Bearer token) or an API key (Bearer bsk_...).
// API keys act as the admin who created them, limited by service.APIKeyAllows.
func AuthMiddleware(authSvc *service.AuthService, keySvc *service.APIKeyService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if key := bearerToken(r); service.IsAPIKey(key) {
				sessionData, err := keySvc.Authenticate(r.Context(), key, clientIP(r))
				if err != nil || sessionData == nil {
					utils.RespondError(w, http.StatusUnauthorized, "Unauthorized: API key invalid, revoked or expired")
					return
				}
				if ok, why := apiKeyMayCall(r, sessionData); !ok {
					utils.RespondError(w, http.StatusForbidden, "Forbidden: "+why)
					return
				}
				ctx := context.WithValue(r.Context(), SessionContextKey, sessionData)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			token := extractToken(r)
			if token == "" {
				utils.RespondError(w, http.StatusUnauthorized, "Unauthorized: session required")
				return
			}

			sessionData, err := authSvc.ValidateSession(r.Context(), token)
			if err != nil || sessionData == nil {
				utils.RespondError(w, http.StatusUnauthorized, "Unauthorized: session invalid or expired")
				return
			}

			ctx := context.WithValue(r.Context(), SessionContextKey, sessionData)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// apiKeyMayCall applies the API key rules (service.APIKeyAllows) to the route this request matched.
func apiKeyMayCall(r *http.Request, s *model.SessionData) (bool, string) {
	return service.APIKeyAllows(s.APIKeyAccess, r.Method, routeFor(r))
}

// routeFor is the matched route pattern without its API prefix (e.g. "/businesses/{id}"). This
// middleware runs inside a chi Group, so routing is already done and the pattern is exactly what
// will run: tricks like "//admins" or percent-encoding can't make it differ from the handler.
func routeFor(r *http.Request) string {
	if rctx := chi.RouteContext(r.Context()); rctx != nil {
		if p := rctx.RoutePattern(); p != "" {
			return stripAPIPrefix(p)
		}
	}
	return stripAPIPrefix(r.URL.Path)
}

func GetSessionFromContext(ctx context.Context) *model.SessionData {
	if ctx == nil {
		return nil
	}
	if s, ok := ctx.Value(SessionContextKey).(*model.SessionData); ok {
		return s
	}
	return nil
}

func extractToken(r *http.Request) string {
	if cookie, err := r.Cookie(SessionCookieName); err == nil && cookie.Value != "" {
		return cookie.Value
	}
	return bearerToken(r)
}

func bearerToken(r *http.Request) string {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	}
	return ""
}
