// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"context"
	"encoding/json"
	"html/template"
	"net/http"
	"strings"
	"time"
)

const connectionsPath = "/connections"

var connectionsPage = template.Must(template.New("connections").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Connected Apps</title>
<style>
:root {
  color-scheme: light dark;
  --canvas: #f4f6fa;
  --surface: #fff;
  --panel: #f8f9fc;
  --ink: #1a2233;
  --muted: #546174;
  --border: #dbe2ec;
  --field-border: #7a889c;
  --accent: #264fba;
  --accent-hover: #1d3e96;
  --button-text: #fff;
  --success-bg: #e3f4ea;
  --success-ink: #1b6340;
  --warning-bg: #fff1da;
  --warning-ink: #784b0f;
  --danger: #a3263e;
  --danger-bg: #fcebf0;
}
@media (prefers-color-scheme: dark) {
  :root {
    --canvas: #121823;
    --surface: #1b2433;
    --panel: #202b3e;
    --ink: #edf2fb;
    --muted: #afbcd0;
    --border: #39465a;
    --field-border: #7f91ac;
    --accent: #a2baff;
    --accent-hover: #c2d0ff;
    --button-text: #142652;
    --success-bg: #233e35;
    --success-ink: #a3e6bd;
    --warning-bg: #433522;
    --warning-ink: #f8d596;
    --danger: #ffb2bd;
    --danger-bg: #442b38;
  }
}
* { box-sizing: border-box; }
body {
  margin: 0;
  background: var(--canvas);
  color: var(--ink);
  font: 1rem/1.5 system-ui, sans-serif;
}
main {
  width: min(100% - 2rem, 56rem);
  margin-inline: auto;
  padding-block: clamp(1.5rem, 5vw, 4rem);
}
a { color: var(--accent); text-underline-offset: .2em; }
a:hover { color: var(--accent-hover); }
:focus-visible { outline: 2px solid var(--accent); outline-offset: 3px; }
.back { font-size: .875rem; font-weight: 650; }
.page-header { margin-bottom: 1.75rem; }
h1 {
  margin: .75rem 0 .35rem;
  font-size: clamp(2rem, 5vw, 2.75rem);
  line-height: 1.13;
  letter-spacing: -.035em;
}
.account { margin: 0; color: var(--muted); overflow-wrap: anywhere; }
.account strong { color: var(--ink); font-weight: 600; }
.cards { display: grid; gap: 1.125rem; }
.app-card {
  scroll-margin-block: 1rem;
  min-width: 0;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 1rem;
}
.app-card:target { border-color: var(--accent); }
.app-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: .625rem;
  padding: 1rem 1.25rem;
  border-bottom: 1px solid var(--border);
}
h2 { margin: 0; font-size: 1.25rem; letter-spacing: -.02em; }
.status {
  padding: .25rem .625rem;
  border-radius: 2rem;
  background: var(--panel);
  color: var(--muted);
  font-size: .8125rem;
  font-weight: 650;
}
.status-personal { background: var(--success-bg); color: var(--success-ink); }
.status-shared { background: var(--warning-bg); color: var(--warning-ink); }
.app-body {
  display: grid;
  grid-template-columns: minmax(0, 4fr) minmax(0, 5fr);
  gap: 1.125rem;
  padding: 1.25rem;
  align-items: start;
}
.setup { min-width: 0; }
.setup p { margin: 0 0 .75rem; color: var(--muted); }
.setup a { font-weight: 600; }
.new-tab { font-size: .8125rem; font-weight: 400; }
code {
  border-radius: .3rem;
  background: var(--panel);
  color: var(--ink);
  padding: .12em .3em;
  box-decoration-break: clone;
  overflow-wrap: anywhere;
}
.credential {
  padding: 1rem;
  border: 1px solid var(--border);
  border-radius: .75rem;
  background: var(--panel);
}
.credential p:first-child { margin-top: 0; }
label { display: block; margin-bottom: .375rem; font-size: .875rem; font-weight: 650; }
.field {
  display: flex;
  align-items: stretch;
  flex-wrap: wrap;
  gap: .625rem;
}
input[type="password"] {
  flex: 1 1 12rem;
  width: 100%;
  min-width: 0;
  min-height: 2.75rem;
  padding: .55rem .65rem;
  border: 1px solid var(--field-border);
  border-radius: .5rem;
  background: var(--surface);
  color: var(--ink);
  font: inherit;
}
button {
  min-height: 2.75rem;
  padding: .55rem .85rem;
  border: 1px solid transparent;
  border-radius: .5rem;
  font: 650 .875rem/1.4 system-ui, sans-serif;
  cursor: pointer;
}
.save { background: var(--accent); color: var(--button-text); }
.save:hover { background: var(--accent-hover); }
.remove-form {
  margin-top: .875rem;
  padding-top: .75rem;
  border-top: 1px solid var(--border);
}
.remove-form:first-child { margin: 0; padding: 0; border: 0; }
.remove { background: transparent; color: var(--danger); }
.remove:hover { background: var(--danger-bg); }
.feedback {
  margin: .75rem 0 0;
  padding: .65rem .75rem;
  border-radius: .5rem;
  background: var(--danger-bg);
  color: var(--danger);
  font-size: .875rem;
}
@media (max-width: 43rem) {
  .app-body { grid-template-columns: minmax(0, 1fr); }
}
@media (max-width: 26rem) {
  .app-header, .app-body { padding: .875rem; }
  .field .save { width: 100%; }
}
</style>
</head>
<body>
<main>
<header class="page-header">
<a class="back" href="/"><span aria-hidden="true">← </span>Open WebUI</a>
<h1>Connected Apps</h1>
<p class="account">Signed in as <strong>{{.Email}}</strong></p>
</header>
<div class="cards">
{{range .Apps}}
<section class="app-card" id="{{.ID}}" aria-labelledby="heading-{{.ID}}">
<header class="app-header">
<h2 id="heading-{{.ID}}">{{.Name}}</h2>
{{if not .Enabled}}<span class="status">Unavailable</span>
{{else if .Connected}}<span class="status status-personal">Personal credential saved</span>
{{else if .Shared}}<span class="status status-shared">Using a shared credential</span>
{{else}}<span class="status">No credential saved</span>{{end}}
</header>
{{if or .Enabled .Connected .Message}}
<div class="app-body">
<div class="setup">
{{if .Enabled}}
<p>{{if eq .ID "obsidian"}}Create a Fast Note Sync API token with scope <code>p:rest c:openwebui-tools f:note_rw</code>.
{{else if eq .ID "mealie"}}Create an API token in your profile under <strong>API Tokens</strong>.
{{else}}Create an API key in <strong>Account Settings → API Keys</strong> with permissions for the actions you want to use.{{end}}</p>
{{if .Portal}}<a href="{{.Portal}}" target="_blank" rel="noopener noreferrer">Open {{.Name}} <span aria-hidden="true">↗</span><span class="new-tab"> (new tab)</span></a>{{end}}
{{end}}
</div>
<div class="credential">
{{if .Enabled}}
<form method="post" action="/connections">
<input type="hidden" name="app" value="{{.ID}}">
<label for="token-{{.ID}}">{{.Credential}}</label>
<div class="field">
<input id="token-{{.ID}}" name="token" type="password" autocomplete="off" required maxlength="8192">
<button class="save" name="action" value="connect">{{if .Connected}}Replace{{else}}Save{{end}}</button>
</div>
</form>
{{end}}
{{if .Connected}}
<form class="remove-form" method="post" action="/connections">
<input type="hidden" name="app" value="{{.ID}}">
<button class="remove" name="action" value="disconnect">Remove personal credential</button>
</form>
{{end}}
{{if .Message}}<p class="feedback" role="alert">{{.Message}}</p>{{end}}
</div>
</div>
{{end}}
</section>
{{end}}
</div>
</main>
</body>
</html>`))

var sessionClient = &http.Client{
	Timeout:       5 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

type connectionApp struct {
	ID, Name, Portal, Credential, Message string
	Enabled, Connected, Shared            bool
}

func (s *server) connectionApps() []connectionApp {
	return []connectionApp{
		{ID: "obsidian", Name: "Obsidian", Portal: s.cfg.FNSPortal, Credential: "Fast Note Sync API token", Enabled: s.cfg.FNSURL != ""},
		{ID: "mealie", Name: "Mealie", Portal: s.cfg.MealiePortal, Credential: "Mealie API token", Enabled: s.cfg.MealieURL != "", Shared: s.cfg.MealieToken != ""},
		{ID: "immich", Name: "Immich", Portal: s.cfg.ImmichPortal, Credential: "Immich API key", Enabled: s.cfg.ImmichURL != "", Shared: s.cfg.ImmichKey != ""},
	}
}

func (s *server) connections(w http.ResponseWriter, r *http.Request) {
	// Keep the edge from rewriting the account email into a script-dependent placeholder.
	w.Header().Set("Cache-Control", "no-store, no-transform")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "same-origin")
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.Method == http.MethodPost && r.Header.Get("Origin") != s.cfg.WebUIOrigin {
		http.Error(w, "Invalid request origin", http.StatusForbidden)
		return
	}
	cookie, err := r.Cookie("token")
	if err != nil || cookie.Value == "" {
		if r.Method == http.MethodGet {
			http.Redirect(w, r, "/auth?redirect=%2Fconnections", http.StatusSeeOther)
		} else {
			http.Error(w, "Sign in to Open WebUI first.", http.StatusUnauthorized)
		}
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, strings.TrimRight(s.cfg.WebUIURL, "/")+"/api/v1/auths/", nil)
	if err != nil {
		http.Error(w, "Open WebUI session verification is unavailable.", http.StatusBadGateway)
		return
	}
	req.AddCookie(cookie)
	resp, err := sessionClient.Do(req)
	if err != nil {
		http.Error(w, "Open WebUI session verification is unavailable.", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	var user struct {
		ID, Email, Role string
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&user) != nil ||
		user.ID == "" || (user.Role != "user" && user.Role != "admin") {
		http.Error(w, "Sign in to an approved Open WebUI account first.", http.StatusUnauthorized)
		return
	}

	apps := s.connectionApps()
	if r.Method == http.MethodPost {
		r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid form", http.StatusBadRequest)
			return
		}
		appID := r.PostForm.Get("app")
		var app *connectionApp
		for i := range apps {
			if apps[i].ID == appID {
				app = &apps[i]
				break
			}
		}
		if app == nil {
			http.Error(w, "Unknown app", http.StatusBadRequest)
			return
		}
		var token string
		switch r.PostForm.Get("action") {
		case "connect":
			token = strings.TrimSpace(r.PostForm.Get("token"))
			if !app.Enabled || token == "" || len(token) > 8192 {
				http.Error(w, "Invalid connection request", http.StatusBadRequest)
				return
			}
			if !s.verifyConnection(r.Context(), appID, token) {
				app.Message = app.Name + " could not verify the credential. Check that it is valid, then try again."
			}
		case "disconnect":
		default:
			http.Error(w, "Invalid action", http.StatusBadRequest)
			return
		}
		if app.Message == "" {
			if err := s.store.set(user.ID, appID, token); err != nil {
				app.Message = "Could not save the change. Try again."
			} else {
				http.Redirect(w, r, connectionsPath+"#"+appID, http.StatusSeeOther)
				return
			}
		}
	}
	for i := range apps {
		_, apps[i].Connected = s.store.get(user.ID, apps[i].ID)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = connectionsPage.Execute(w, struct {
		Email string
		Apps  []connectionApp
	}{Email: user.Email, Apps: apps})
}

func (s *server) verifyConnection(ctx context.Context, app, token string) bool {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	switch app {
	case "obsidian":
		body, err := s.fns.doToken(ctx, token, http.MethodGet, "/api/vault", nil)
		var result fnsEnvelope
		return err == nil && json.Unmarshal(body, &result) == nil && result.Status != nil && *result.Status
	case "mealie":
		var result struct{ ID string }
		return checkCredential(ctx, http.MethodGet, s.cfg.MealieURL, "/api/users/self", "Authorization", "Bearer "+token, &result) && result.ID != ""
	case "immich":
		var result struct{ AuthStatus bool }
		return checkCredential(ctx, http.MethodPost, s.cfg.ImmichURL, "/api/auth/validateToken", "x-api-key", token, &result) && result.AuthStatus
	}
	return false
}

func checkCredential(ctx context.Context, method, base, path, header, token string, result any) bool {
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(base, "/")+path, nil)
	if err != nil {
		return false
	}
	req.Header.Set(header, token)
	resp, err := sessionClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK && json.NewDecoder(resp.Body).Decode(result) == nil
}
