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
const obsidianLinkPath = connectionsPath + "/obsidian"

var connectionsPage = template.Must(template.New("connections").Parse(`<!doctype html>
<html lang="en">
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Connected Apps</title>
<style>
body { font: 1rem/1.55 system-ui, sans-serif; color-scheme: light dark; max-width: 36rem; margin: 8vh auto; padding: 0 1.25rem; }
input { display: block; box-sizing: border-box; width: 100%; padding: .6rem; margin: .4rem 0 1rem; }
button { padding: .5rem 1rem; cursor: pointer; }
form + form { margin-top: 1rem; }
section { border-top: 1px solid GrayText; padding: .8rem 0 1.2rem; }
section h2 { margin-bottom: .25rem; }
</style>
<main>
<h1>Connected Apps</h1>
<p>Signed in to Open WebUI as {{.Email}}.</p>
{{range .Apps}}
<section id="{{.ID}}">
<h2>{{.Name}}</h2>
<p>{{if .Connected}}Personal credential saved.{{else if .Shared}}Using a shared credential.{{else}}No personal credential saved.{{end}}</p>
{{if .Message}}<p role="status">{{.Message}}</p>{{end}}
{{if .Enabled}}
<p>{{if .Portal}}<a href="{{.Portal}}" target="_blank" rel="noopener noreferrer">Open {{.Name}}</a>. {{end}}
{{if eq .ID "obsidian"}}Create a Fast Note Sync API token with scope <code>p:rest c:openwebui-tools f:note_rw</code>.
{{else if eq .ID "mealie"}}Create an API token under your profile's API Tokens settings.
{{else}}Create an API key under Account Settings → API Keys. Choose permissions for the actions you want to use.{{end}}</p>
<form method="post" action="/connections">
<input type="hidden" name="app" value="{{.ID}}">
<label for="token-{{.ID}}">{{.Credential}}</label>
<input id="token-{{.ID}}" name="token" type="password" autocomplete="off" required maxlength="8192">
<button name="action" value="connect">{{if .Connected}}Replace credential{{else}}Save credential{{end}}</button>
</form>
{{else}}<p>This app is unavailable.</p>{{end}}
{{if .Connected}}<form method="post" action="/connections">
<input type="hidden" name="app" value="{{.ID}}">
<button name="action" value="disconnect">Remove personal credential</button>
</form>{{end}}
</section>
{{end}}
<p><a href="/">Return to Open WebUI</a></p>
</main>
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
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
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
