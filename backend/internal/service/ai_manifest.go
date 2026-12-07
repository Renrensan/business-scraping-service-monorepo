package service

import (
	"context"
	"fmt"
	"strings"
)

// The AI manifest tells an AI assistant (e.g. the staff WhatsApp bot) how to use this service: a
// system-prompt section, and tools it can call, each mapped to one HTTP request. The dashboard's
// AI Connect page shows it, and the bot can download it with its API key (GET /ai/manifest), so
// both always describe the same API.

// AIManifestVersion changes when tools change in a way a bot's executor must handle.
const AIManifestVersion = 1

type AIManifest struct {
	Version      int      `json:"version"`
	BasePath     string   `json:"base_path"` // after the dashboard origin, e.g. https://admin.example.com/api/v1
	Auth         AIAuth   `json:"auth"`
	Instructions string   `json:"instructions"`
	Tools        []AITool `json:"tools"`
}

type AIAuth struct {
	Type   string `json:"type"`
	Header string `json:"header"`
	Format string `json:"format"`
}

// AITool is a tool definition in the shape Claude and most LLM APIs take (name, description,
// input_schema), plus how to turn a call into an HTTP request.
type AITool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"input_schema"`
	HTTP        AIToolHTTP     `json:"http"`
}

// AIToolHTTP maps tool input to a request: {name} in Path comes from the input, Query and Body
// list the input fields sent as query parameters / JSON body, BodyDefaults fill body fields the
// input leaves out. The response is {"success": bool, "data": ..., "error": "..."}.
type AIToolHTTP struct {
	Method       string         `json:"method"`
	Path         string         `json:"path"`
	Query        []string       `json:"query,omitempty"`
	Body         []string       `json:"body,omitempty"`
	BodyDefaults map[string]any `json:"body_defaults,omitempty"`
}

func aiObject(required []string, props map[string]any) map[string]any {
	s := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

func aiString(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}
func aiBool(desc string) map[string]any {
	return map[string]any{"type": "boolean", "description": desc}
}

var leadID = aiString("The lead's id (the \"id\" field of a lead)")

// AITools are the tools offered to the AI. Every one is allowed for a read & write API key
// (checked by a test against the real router).
func AITools() []AITool {
	return []AITool{
		{
			Name:        "find_lead_by_phone",
			Description: "Find the business behind a phone or WhatsApp number. Returns matching leads with name, category, city, rating, website, whether and when they were contacted, lead status and the main contact person. Use it at the start of every chat.",
			InputSchema: aiObject([]string{"phone"}, map[string]any{
				"phone": aiString("The number in any format, or a WhatsApp JID such as 6281234567890@s.whatsapp.net"),
			}),
			HTTP: AIToolHTTP{Method: "GET", Path: "/businesses", Query: []string{"phone"}},
		},
		{
			Name:        "list_leads",
			Description: "Search and rank leads with the same filters as the dashboard, e.g. the best uncontacted prospects for a product. Returns data.items (null when nothing matches) and data.total_count.",
			InputSchema: aiObject(nil, map[string]any{
				"score_profile": aiString("Scoring profile name (one per product) to rank by, e.g. GuestChatPro. Adds score and tier to each lead."),
				"tiers":         aiString("Comma list of tiers of that profile: hot, good, low, skip"),
				"contacted":     aiBool("false = not contacted yet, true = already contacted"),
				"status":        aiString("Comma list of lead statuses after contact: cold, warm, hot"),
				"city":          aiString("City, e.g. Ubud"),
				"category":      aiString("Business category, e.g. Villa"),
				"search":        aiString("Free text: name, address, category, website, phone, email or contact person"),
				"has_phone":     aiBool("Only leads with (true) or without (false) a phone number"),
				"min_rating":    map[string]any{"type": "number", "description": "Minimum Google rating, e.g. 4.5"},
				"sort_by":       aiString("name, rating, review_count, city or last_scraped_at (with score_profile, leads are ranked by score)"),
				"page":          map[string]any{"type": "integer", "minimum": 1},
				"page_size":     map[string]any{"type": "integer", "minimum": 1, "maximum": 50, "description": "Default 20"},
			}),
			HTTP: AIToolHTTP{Method: "GET", Path: "/businesses", Query: []string{"score_profile", "tiers", "contacted", "status", "city", "category", "search", "has_phone", "min_rating", "sort_by", "page", "page_size"}},
		},
		{
			Name:        "get_lead",
			Description: "Everything about one lead: details, all phone numbers and emails, social links, opening hours, every contact person, and its score, tier and score breakdown for each product.",
			InputSchema: aiObject([]string{"lead_id"}, map[string]any{"lead_id": leadID}),
			HTTP:        AIToolHTTP{Method: "GET", Path: "/businesses/{lead_id}"},
		},
		{
			Name:        "mark_contacted",
			Description: "Record that we have reached out to this lead (call it right after sending the first message). contacted=false undoes it.",
			InputSchema: aiObject([]string{"lead_id"}, map[string]any{
				"lead_id":   leadID,
				"contacted": aiBool("Default true"),
			}),
			HTTP: AIToolHTTP{Method: "PATCH", Path: "/businesses/{lead_id}/contacted", Body: []string{"contacted"}, BodyDefaults: map[string]any{"contacted": true}},
		},
		{
			Name:        "set_lead_status",
			Description: "Record how a contacted lead is responding: cold = no reply yet or not interested, warm = they replied, hot = clearly interested (asks about price, a demo, or to go ahead).",
			InputSchema: aiObject([]string{"lead_id", "status"}, map[string]any{
				"lead_id": leadID,
				"status":  map[string]any{"type": "string", "enum": []string{"cold", "warm", "hot"}},
			}),
			HTTP: AIToolHTTP{Method: "PATCH", Path: "/businesses/{lead_id}/status", Body: []string{"status"}},
		},
		{
			Name:        "add_contact_person",
			Description: "Save a person at the business learned about in the chat (e.g. the owner or GM), with what is known about them. Check the lead's existing contacts first so nobody is added twice.",
			InputSchema: aiObject([]string{"lead_id", "name"}, map[string]any{
				"lead_id": leadID,
				"name":    aiString("Person's name"),
				"role":    aiString("e.g. Owner, GM, Reservations"),
				"phone":   aiString("Their direct number, if given"),
				"email":   aiString("Their email, if given"),
				"note":    aiString("Short useful note, e.g. 'decides on software, prefers mornings'"),
			}),
			HTTP: AIToolHTTP{Method: "POST", Path: "/businesses/{lead_id}/contacts", Body: []string{"name", "role", "phone", "email", "note"}},
		},
		{
			Name:        "update_contact_person",
			Description: "Correct or add to a saved contact person. This replaces the whole entry: copy every field you are not changing from the lead's contacts (use \"\" for unknown), or it is erased. contact_id is the \"id\" of the entry.",
			InputSchema: aiObject([]string{"lead_id", "contact_id", "name", "role", "phone", "email", "note"}, map[string]any{
				"lead_id":    leadID,
				"contact_id": aiString("The contact person's id"),
				"name":       aiString("Person's name"),
				"role":       aiString("Role"),
				"phone":      aiString("Direct number"),
				"email":      aiString("Email"),
				"note":       aiString("Note"),
			}),
			HTTP: AIToolHTTP{Method: "PUT", Path: "/businesses/{lead_id}/contacts/{contact_id}", Body: []string{"name", "role", "phone", "email", "note"}},
		},
	}
}

const aiInstructions = `You can read and update our lead database: businesses found on Google Maps and scored for how good a prospect each one is for each of our products. Use the tools for every fact about a business; never guess or invent business details.

When a chat starts (or an unknown number writes):
1. Call find_lead_by_phone with the chat's number.
2. If a lead is found, use what you know (name, category, city, rating, contact people) to make the conversation personal, and check "contacted" and "lead_status" so you never pitch someone as if they were new when we have already talked to them. Call get_lead when you need more (all numbers, scores, contact people).
3. If nothing is found, the person is not in our database: just chat normally. Do not create leads.

Choosing whom to approach for a product:
- Call list_leads with score_profile set to the product's profile, contacted=false and tiers=hot; when those run out, tiers=good. Avoid "low" unless asked, and never approach "skip" leads.
- Only approach leads that have a phone number.

Keep the database up to date as you go:
- Right after sending the first outreach message to a lead: mark_contacted.
- When they react: set_lead_status — warm when they reply, hot when they are clearly interested, cold when they don't reply or say no.
- When you learn who a person is (name, role, direct number, email): add_contact_person, or update_contact_person if they are already saved. Put anything worth remembering about them in the note.

You cannot delete anything or change settings. If someone asks for that, tell them to do it in the dashboard.

Field meanings:
- tier (per product): hot = best fit, approach first; good = worth approaching; low = weak fit; skip = not a target.
- lead_status: cold = contacted, no reply yet; warm = replied; hot = interested.
- contacted / contacted_at / contacted_by_name: whether, when and by whom the lead was first contacted.`

// AIManifest builds the manifest, listing the active scoring profiles (one per product) in the
// instructions so the AI knows which score_profile names exist.
func (s *ScoringService) AIManifest(ctx context.Context) (*AIManifest, error) {
	profiles, err := s.ListProfiles(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing scoring profiles: %w", err)
	}
	var b strings.Builder
	b.WriteString(aiInstructions)
	b.WriteString("\n\nProducts (score_profile names):")
	n := 0
	for _, p := range profiles {
		if !p.IsActive {
			continue
		}
		n++
		b.WriteString("\n- " + p.Name)
		if d := strings.TrimSpace(p.Description); d != "" {
			b.WriteString(": " + d)
		}
	}
	if n == 0 {
		b.WriteString("\n- (none set up yet)")
	}
	return &AIManifest{
		Version:      AIManifestVersion,
		BasePath:     "/api/v1",
		Auth:         AIAuth{Type: "bearer", Header: "Authorization", Format: "Bearer <API key>"},
		Instructions: b.String(),
		Tools:        AITools(),
	}, nil
}
