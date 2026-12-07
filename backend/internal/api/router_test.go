package api

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"business-scraping-service/backend/internal/config"
	"business-scraping-service/backend/internal/service"
)

var pathParam = regexp.MustCompile(`\{[A-Za-z_]+\}`)

// Every AI tool must call a route that exists and that a read & write API key may use, and every
// {param} in its path must be a required input.
func TestAITools_MatchRoutesAndKeyRules(t *testing.T) {
	r := CreateRouter(&config.Config{}, &Handlers{}, &Services{}).(chi.Routes)
	routes := map[string]bool{}
	_ = chi.Walk(r, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if strings.HasPrefix(route, "/api/v1/") {
			routes[method+" "+pathParam.ReplaceAllString(strings.TrimPrefix(route, "/api/v1"), "{}")] = true
		}
		return nil
	})
	if !routes["GET /ai/manifest"] {
		t.Fatal("GET /ai/manifest not routed")
	}
	if ok, why := service.APIKeyAllows("read", "GET", "/ai/manifest"); !ok {
		t.Errorf("a read key can't fetch the manifest: %s", why)
	}

	seen := map[string]bool{}
	for _, tool := range service.AITools() {
		if seen[tool.Name] {
			t.Errorf("duplicate tool %s", tool.Name)
		}
		seen[tool.Name] = true
		h := tool.HTTP
		if !routes[h.Method+" "+pathParam.ReplaceAllString(h.Path, "{}")] {
			t.Errorf("%s: no route %s %s", tool.Name, h.Method, h.Path)
		}
		// The key rules see the chi pattern, whose params are named {id}, {contactID}…; the rules
		// only look at prefixes and methods, so the tool's own path is equivalent.
		if ok, why := service.APIKeyAllows("read_write", h.Method, h.Path); !ok {
			t.Errorf("%s: a read & write key can't call it: %s", tool.Name, why)
		}
		props, _ := tool.InputSchema["properties"].(map[string]any)
		required, _ := tool.InputSchema["required"].([]string)
		for _, p := range pathParam.FindAllString(h.Path, -1) {
			name := strings.Trim(p, "{}")
			if props[name] == nil || !contains(required, name) {
				t.Errorf("%s: path param %s must be a required input", tool.Name, name)
			}
		}
		for _, f := range append(append([]string{}, h.Query...), h.Body...) {
			if props[f] == nil {
				t.Errorf("%s: %s is sent but not an input", tool.Name, f)
			}
		}
		for _, f := range required {
			if props[f] == nil {
				t.Errorf("%s: required %s is not a property", tool.Name, f)
			}
		}
	}
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
