package api

import (
	"net/http"

	"business-scraping-service/backend/internal/api/handler"
	"business-scraping-service/backend/internal/api/middleware"
	"business-scraping-service/backend/internal/config"
	"business-scraping-service/backend/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

type Handlers struct {
	Auth     *handler.AuthHandler
	Job      *handler.JobHandler
	Business *handler.BusinessHandler
	Export   *handler.ExportHandler
	Metrics  *handler.MetricsHandler
	System   *handler.SystemHandler
	Keyword  *handler.KeywordHandler
	Area     *handler.AreaHandler
	Scoring  *handler.ScoringHandler
	Contact  *handler.ContactHandler
	Admin    *handler.AdminHandler
	APIKey   *handler.APIKeyHandler
}

type Services struct {
	Auth    *service.AuthService
	APIKeys *service.APIKeyService
	Audit   *middleware.Recorder
}

func CreateRouter(cfg *config.Config, h *Handlers, s *Services) http.Handler {
	r := chi.NewRouter()

	// Global Middlewares
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP) // trusts only nginx-set X-Real-IP; chi's RealIP accepts spoofable headers
	r.Use(middleware.Recovery)
	r.Use(middleware.HTTPLogger)

	// CORS Setup
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{cfg.FrontendURL, "https://admin.momos.asia", "http://admin.momos.asia", "http://localhost:5173", "http://localhost:3000", "http://127.0.0.1:5173", "http://127.0.0.1:3004"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
		ExposedHeaders:   []string{"Content-Disposition", "X-Export-Count", "X-Export-Skipped"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Root Healthcheck (supports GET and HEAD for docker healthchecks)
	r.Get("/health", h.System.GetHealth)
	r.Head("/health", h.System.GetHealth)

	registerRoutes := func(api chi.Router) {
		// Public Auth
		api.Post("/auth/login", h.Auth.Login)
		api.Get("/system/health", h.System.GetHealth)
		api.Head("/system/health", h.System.GetHealth)

		// Protected Routes (login session, or an API key limited by service.APIKeyAllows)
		api.Group(func(protected chi.Router) {
			protected.Use(middleware.AuthMiddleware(s.Auth, s.APIKeys))
			protected.Use(s.Audit.Audit) // records every change (and export) with the admin who made it

			// Admins and audit log
			protected.Get("/admins", h.Admin.List)
			protected.Post("/admins", h.Admin.Create)
			protected.Patch("/admins/{id}", h.Admin.Update)
			protected.Get("/audit", h.Admin.Audit)

			// API keys for tools (e.g. the WhatsApp bot); dashboard only, keys can't manage keys
			protected.Get("/api-keys", h.APIKey.List)
			protected.Post("/api-keys", h.APIKey.Create)
			protected.Delete("/api-keys/{id}", h.APIKey.Revoke)

			// What an AI assistant needs to use this API: instructions and tool definitions
			protected.Get("/ai/manifest", h.Scoring.AIManifest)

			// Auth Me & Logout
			protected.Get("/auth/me", h.Auth.GetMe)
			protected.Post("/auth/logout", h.Auth.Logout)
			protected.Post("/auth/change-password", h.Auth.ChangePassword)

			// Overview & Analytics
			protected.Get("/metrics/overview", h.Metrics.GetOverview)
			protected.Get("/metrics/categories", h.Metrics.GetCategoryStats)
			protected.Get("/metrics/locations", h.Metrics.GetLocationStats)

			// Scrape Jobs
			protected.Post("/jobs", h.Job.Create)
			protected.Get("/jobs", h.Job.List)
			protected.Get("/jobs/{id}", h.Job.GetByID)

			// Scraper Keywords & Cursor Registry
			protected.Get("/keywords", h.Keyword.List)
			protected.Post("/keywords", h.Keyword.Create)
			protected.Put("/keywords/{id}", h.Keyword.Update)
			protected.Patch("/keywords/{id}", h.Keyword.Update)
			protected.Post("/keywords/{id}/scrape", h.Keyword.Trigger)
			protected.Post("/keywords/{id}/trigger", h.Keyword.Trigger)
			protected.Post("/keywords/{id}/reset", h.Keyword.Reset)
			protected.Delete("/keywords/{id}", h.Keyword.Delete)
			protected.Get("/keywords/type-suggestion", h.Keyword.SuggestType)

			// Areas for term+type+area keywords
			protected.Get("/areas", h.Area.List)
			protected.Post("/areas", h.Area.Create)
			protected.Delete("/areas/{id}", h.Area.Delete)

			// Businesses / Leads Database
			protected.Get("/businesses", h.Business.List)
			protected.Get("/businesses/keywords", h.Business.GetKeywords)
			protected.Get("/businesses/categories", h.Business.GetCategories)
			protected.Get("/businesses/{id}", h.Business.GetByID)
			protected.Patch("/businesses/{id}/contacted", h.Business.PatchContacted)
			protected.Patch("/businesses/{id}/status", h.Business.PatchStatus)
			protected.Patch("/businesses/{id}/grouping", h.Scoring.SetLeadGrouping)
			protected.Get("/businesses/{id}/contacts", h.Contact.List)
			protected.Post("/businesses/{id}/contacts", h.Contact.Create)
			protected.Put("/businesses/{id}/contacts/{contactID}", h.Contact.Update)
			protected.Delete("/businesses/{id}/contacts/{contactID}", h.Contact.Delete)
			protected.Patch("/businesses/{id}/scores/{profileID}", h.Scoring.SetScoreOverride)

			// Scoring profiles (lead ranking, e.g. GuestChatPro)
			protected.Get("/scoring/options", h.Scoring.Options)
			protected.Get("/scoring/profiles", h.Scoring.ListProfiles)
			protected.Get("/scoring/profiles/{id}", h.Scoring.GetProfile)
			protected.Get("/scoring/profiles/{id}/summary", h.Scoring.Summary)
			protected.Post("/scoring/profiles", h.Scoring.CreateProfile)
			protected.Put("/scoring/profiles/{id}", h.Scoring.UpdateProfile)
			protected.Delete("/scoring/profiles/{id}", h.Scoring.DeleteProfile)
			protected.Post("/scoring/rescore", h.Scoring.Rescore)
			protected.Delete("/businesses/{id}", h.Business.Delete)

			// Export
			protected.Get("/export/csv", h.Export.ExportCSV)
			protected.Get("/export/wa-contacts", h.Export.ExportWAContacts)

			// System Settings & Scheduler
			protected.Get("/system/settings", h.System.GetSettings)
			protected.Post("/system/api-key", h.System.UpdateAPIKey)
			protected.Post("/system/places-budget", h.System.UpdatePlacesBudget)
			protected.Get("/system/scrape-health", h.System.GetScrapeHealth)
			protected.Get("/system/schedule", h.System.GetSchedule)
			protected.Post("/system/schedule", h.System.UpdateSchedule)
			protected.Post("/system/trigger-scrape", h.System.TriggerImmediateScrape)
		})
	}

	// Mount on all common prefix variations so any Nginx proxy_pass style works flawlessly
	r.Route("/api/v1", registerRoutes)
	r.Route("/v1", registerRoutes)
	r.Route("/api", registerRoutes)
	r.Group(registerRoutes)

	return r
}
