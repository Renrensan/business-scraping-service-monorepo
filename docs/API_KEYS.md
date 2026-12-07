# API keys (for the WhatsApp bot and other tools)

Everything below is also on the dashboard's **AI Connect** page (sidebar), with copy buttons, a
key tester and a ready-made Node.js file (`frontend/static/ai-connect/lead-tools.mjs`).

An admin creates a key on **AI Connect → API keys** (name, access, expiry). The full key is shown
**once**; copy it into the tool's config (e.g. an env var `LEADS_API_KEY`). Postgres keeps only
its SHA-256 hash in `api_keys`, so a lost key can't be recovered: revoke it and make a new one.

```
Authorization: Bearer bsk_...
Base URL:      https://<prod host>/api/v1
```

## What a key can do

A key acts as **the admin who created it**: leads it marks as contacted show that admin, and its
changes appear in the audit log as `ayu (API key: WA bot – Ayu)`.

| | read | read & write |
|---|---|---|
| Every `GET` (leads with all filters, lead detail, contacts, scoring, keywords, jobs, metrics, export) | ✅ | ✅ |
| Mark contacted, set lead status, add/edit contact people, tier/note override, keywords, scrapes | ❌ | ✅ |
| **Any delete** | ❌ | ❌ |
| Admins, API keys, login/password, audit log | ❌ | ❌ |
| System settings (Google key, budget, schedule) | read only | read only (+ start a scrape run) |

A key stops working when it is revoked, expires, or its admin is deactivated. `401` = bad key,
`403` = the key isn't allowed to do that (the message says why). `GET /auth/me` returns the admin
and an `apiKey` object (`name`, `access`), handy as a startup check.

## Leads: same filters as the dashboard

`GET /businesses` takes every filter the Leads / Prospects pages use:

| Param | Example | Meaning |
|---|---|---|
| `phone` | `6281234567890@s.whatsapp.net`, `+62 812-3456-7890`, `0812…` | Lead whose main number, other numbers or a contact person's number is this one, whatever format it was saved in |
| `search` | `ubud villa` | Name, address, city, category, website, phone, email, contact people |
| `score_profile` | `GuestChatPro` (name or id) | Rank by that scoring profile; adds `score` to each lead |
| `tiers` | `hot,good` | Only these tiers of the profile (`hot`, `good`, `low`, `skip`) |
| `score_area` | `Canggu` | Only this scoring area |
| `scored_only` | `true` | Only leads the profile applies to |
| `contacted` | `false` | Not yet contacted (`true` = already contacted) |
| `status` | `cold,warm,hot` | Lead status after contact |
| `category`, `city`, `state` | `Villa` | |
| `keywords` | repeatable | Leads found by these scrape keywords |
| `has_phone`, `has_email`, `has_website` | `true` / `false` | |
| `min_rating`, `max_reviews`, `only_new` | `4.5`, `30`, `true` | |
| `sort_by` / `sort_order` | `name`, `rating`, `review_count`, `city`, `last_scraped_at` / `asc` | |
| `page`, `page_size` | `1`, `20` | |

Response: `data.items`, `data.total_count`, `data.page`, `data.total_pages`. When nothing matches,
`items` is `null`, so treat it as empty.

## Endpoints the bot will usually need

```
GET   /businesses?phone=<number>                  who is this chat with?
GET   /businesses?score_profile=GuestChatPro&tiers=hot&contacted=false&page_size=20
GET   /businesses/{id}                            full lead with contacts and scores
GET   /businesses/{id}/contacts
PATCH /businesses/{id}/contacted                  {"contacted": true}
PATCH /businesses/{id}/status                     {"status": "cold" | "warm" | "hot"}
POST  /businesses/{id}/contacts                   {"name", "role", "phone", "email", "note"}
PUT   /businesses/{id}/contacts/{contactID}       same body
PATCH /businesses/{id}/scores/{profileID}         {"tier_override": "hot" | null, "note": "..."}
GET   /scoring/profiles                           profile ids and names
```

## Instructions and tools for the AI

`GET /ai/manifest` (works with any key) returns everything an AI needs, built from
`backend/internal/service/ai_manifest.go`:

- `instructions`: a system-prompt section explaining when to call each tool, what tiers and
  statuses mean, and the current product (scoring profile) names
- `tools`: `name`, `description`, `input_schema` (Claude tool format; for OpenAI use it as
  `parameters`) plus `http` showing how each call becomes a request: `{param}` in `path` comes from
  the input, `query` and `body` list the input fields to send, and `body_defaults` fills fields the
  input leaves out

Tools: `find_lead_by_phone`, `list_leads`, `get_lead`, `mark_contacted`, `set_lead_status`,
`add_contact_person`, `update_contact_person`. The per-profile note and tier override are left out
on purpose, because saving a note also overwrites a tier someone set by hand.

```js
import { loadLeadTools } from './lead-tools.mjs';  // from AI Connect → Ready-made code
const leads = await loadLeadTools();                   // reads LEADS_API_URL, LEADS_API_KEY
// system prompt += leads.instructions;  tools = leads.tools
// on a tool call: JSON.stringify(await leads.run(name, input)) back to the model
```

Each tool maps to one HTTP call above. Give each staff member's bot its own key so you can see in
the audit log and the key list (last used, from which IP) which one did what, and revoke one
without affecting the others.
